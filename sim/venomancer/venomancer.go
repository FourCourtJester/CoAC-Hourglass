// Package venomancer is the Venomancer's code on the generic player (coac/generic): the class tree, which its specs
// share, and the specs. The data plays the spells it can alone; this plays the rest, as the server's scripts do
// (AscensionVenomancer*.cpp; see each spec's notes in docs, rot-notes.md first).
package venomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Venomancer's class and its specs, by ID.
const (
	ClassVenomancer = 29
	SpecFortitude   = 52
	SpecStalking    = 53
	SpecRot         = 54
	SpecVizier      = 101

	familyVenomancer = 35
)

func RegisterAll() {
	for _, spec := range []int{SpecFortitude, SpecStalking, SpecRot, SpecVizier} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newVenomancer(g, spec) })
	}
}

// Venomancer is a Venomancer of any spec. Everything is gated on the talents and spells the character has, so the
// specs share one type: a spec's own spells are nil for the others.
type Venomancer struct {
	*classkit.Kit
	mana   *core.ResourceMetrics
	energy *core.ResourceMetrics
	rage   *core.ResourceMetrics
	// form is the form the character fights in: Spider or Beetle Form, or 0 for neither.
	form int
	// inProc is true while what a hit brings plays, which brings no more (VenomancerState::event).
	inProc bool

	class
	rot
	fungi
	stalking
	fortitude
	skulking
}

// baseEnergy is the most Energy a character has before its talents.
const baseEnergy = 100

// newVenomancer puts what the generic player doesn't read onto the character, before its stats are worked out. It fights
// in its form: a spider has Energy beside its mana, and a beetle Rage (Player::InitDisplayIds' power by form).
func newVenomancer(g *generic.Generic, spec int) *Venomancer {
	form := fightingForm(g, spec)
	if form == spiderForm {
		g.EnableEnergyBar(baseEnergy)
	}
	if form == spiderForm || form == beetleForm && !g.AutoAttacks.AutoSwingMelee {
		// A spider bites and a beetle claws, whatever the spec's main attribute is.
		g.EnableAutoAttacks(g, core.AutoAttackOptions{MainHand: g.WeaponFromMainHand(g.DefaultMeleeCritMultiplier()), AutoSwingMelee: true})
	}
	p := &Venomancer{Kit: classkit.New(g, spec, familyVenomancer), form: form}
	p.Coefficients, p.OwnChances = p.coefficients(), true
	p.MoreDamage, p.MoreCrit, p.MoreCritDamage = p.moreDamage, p.moreCrit, p.moreCritDamage
	p.CostShare, p.Modify, p.AfterCast = p.costShare, p.modify, p.afterCast
	p.Gate = p.gate

	if form == beetleForm {
		bar := core.RageBarOptions{StartingRage: g.StartingRage(), RageMultiplier: 1}
		if mh := g.GetMHWeapon(); mh != nil {
			bar.MHSwingSpeed = mh.SwingSpeed
		}
		if oh := g.GetOHWeapon(); oh != nil {
			bar.OHSwingSpeed = oh.SwingSpeed
		}
		g.EnableRageBar(bar)
	}
	if form != 0 && p.Has(reinforced) {
		// No one dodges a spider or a beetle.
		g.PseudoStats.DodgeReduction++
	}
	if p.Has(hallucinogenic) {
		g.PseudoStats.SpiritRegenRateCasting += p.Value(hallucinogenic, 0) / 100
	}
	if form == beetleForm && p.Has(shell) {
		// In Beetle Form, every attribute, and hit rating from their sum.
		for _, stat := range attributes {
			g.MultiplyStat(stat, 1+shellAttributes)
		}
	}
	return p
}

// fightingForm is the form the character fights in: the Spider or Beetle Form switched on in the planner, else its
// spec's. The other forms carry it over land or water, which a fight doesn't need.
func fightingForm(g *generic.Generic, spec int) int {
	_, spells := coac.SimData()
	for _, b := range g.Coac.ClassBuffs {
		if id := spells.FirstRank(b.ID); id == spiderForm || id == beetleForm {
			return id
		}
	}
	switch spec {
	case SpecStalking:
		return spiderForm
	case SpecFortitude:
		return beetleForm
	}
	return 0
}

// attributes are the primary attributes.
var attributes = [...]stats.Stat{stats.Strength, stats.Agility, stats.Stamina, stats.Intellect, stats.Spirit}

// shellAttributes is what Magic Shell adds to the attributes, as a share.
const shellAttributes = 0.15

// Initialize registers the auras the Venomancer's spells read, the spells, then what its hits do.
func (p *Venomancer) Initialize(_ *generic.Generic) {
	p.mana = p.G.NewManaMetrics(core.ActionID{SpellID: weaverMana})
	p.energy = p.G.NewEnergyMetrics(core.ActionID{SpellID: erupted})
	p.rage = p.G.NewRageMetrics(core.ActionID{SpellID: catalyst})
	p.registerClass()
	p.registerFungi()
	p.registerRot()
	p.registerStalking()
	p.registerFortitude()
	p.registerSkulk()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *Venomancer) Reset(sim *core.Simulation) {
	p.Kit.Reset()
	p.inProc = false
	if p.skulks != nil {
		p.skulks.Begin(sim)
	}
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *Venomancer) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *Venomancer) is(a *coac.Ability, roots ...int) bool {
	if a == nil {
		return false
	}
	first := p.First(a)
	for _, root := range roots {
		if first == root || a.ID == root {
			return true
		}
	}
	return false
}

// restore gives the character a percent of its mana.
func (p *Venomancer) restore(sim *core.Simulation, pct float64) {
	if pct > 0 {
		p.G.AddMana(sim, p.G.MaxMana()*pct/100, p.mana)
	}
}

// invigorate gives the character Energy.
func (p *Venomancer) invigorate(sim *core.Simulation, amount float64) {
	if amount > 0 && p.G.HasEnergyBar() {
		p.G.AddEnergy(sim, amount, p.energy)
	}
}

// enrage gives the character Rage.
func (p *Venomancer) enrage(sim *core.Simulation, amount float64) {
	if amount > 0 && p.G.HasRageBar() {
		p.G.AddRage(sim, amount, p.rage)
	}
}

// proc plays what a hit brings, whose own hits bring no more.
func (p *Venomancer) proc(do func()) {
	was := p.inProc
	p.inProc = true
	do()
	p.inProc = was
}

// apart plays a spell that goes off by itself, after what set it off is over: its hits bring what any hit does.
func (p *Venomancer) apart(do func()) {
	was := p.inProc
	p.inProc = false
	do()
	p.inProc = was
}

// sooner takes time off the cooldown of one of the character's spells.
func (p *Venomancer) sooner(sim *core.Simulation, id int, by time.Duration) {
	classkit.Sooner(sim, p.Casts[id], by)
}

// one and all are how many enemies a strike reaches.
func one() int { return 1 }
func all() int { return 0 }
