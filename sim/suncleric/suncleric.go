// Package suncleric is the Sun Cleric's code on the generic player (coac/generic): the class tree, which its specs
// share, and the specs. The data plays the spells it can alone; this plays the rest, as the server's scripts do
// (AscensionSunCleric*.cpp; see each spec's notes in docs, piety-notes.md first).
package suncleric

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Sun Cleric's class and its specs, by ID.
const (
	ClassSunCleric = 27
	SpecPiety      = 46
	SpecValkyrie   = 47
	SpecSeraphim   = 48
	SpecBlessings  = 98

	familySunCleric = 33
)

func RegisterAll() {
	for _, spec := range []int{SpecPiety, SpecValkyrie, SpecSeraphim, SpecBlessings} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newSunCleric(g, spec) })
	}
}

// SunCleric is a Sun Cleric of any spec. Everything is gated on the talents and spells the character has, so the specs
// share one type: a spec's own spells are nil for the others.
type SunCleric struct {
	*classkit.Kit
	mana *core.ResourceMetrics
	// inProc is true while what a hit brings plays, which brings no more (SunClericState::event).
	inProc bool

	dawn
	vows
	class
	piety
	valkyrie
	seraphim
	blessings
}

// newSunCleric puts what the generic player doesn't read onto the character, before its stats are worked out.
func newSunCleric(g *generic.Generic, spec int) *SunCleric {
	p := &SunCleric{Kit: classkit.New(g, spec, familySunCleric)}
	p.Coefficients, p.OwnChances = p.coefficients(), true
	p.MoreDamage, p.MoreCrit, p.ArmorLeft = p.moreDamage, p.moreCrit, p.armorLeft
	if p.Has(struck) {
		p.MorePower = p.struckPower
	}
	p.Gate, p.CostShare, p.Modify = p.gate, p.costShare, p.modify
	p.BeforeCast, p.AfterCast = p.beforeCast, p.afterCast

	if p.Has(blessedArmor) {
		g.AddStatDependency(stats.Armor, stats.SpellPower, armorPower)
	}
	if p.Has(pureLight) {
		// Nothing hurts the character, so it stays above 80% health.
		g.PseudoStats.DamageDealtMultiplier *= 1 + p.Value(pureLightBuff, 0)/100
	}
	if id := p.Rank(valkyrsGrip2, valkyrsGrip1); id != 0 {
		p.OffHandMore(p.Value(id, 0))
	}
	if p.Has(clarity) {
		g.AddStatDependency(stats.Intellect, stats.BlockValue, 1)
	}
	if p.Has(pious) {
		p.Harder(classkit.AllSchools, p.Value(pious, 1), nil)
	}
	return p
}

// struckPower is Struck by the Sun: a share of the character's Intellect as spell power for its Holy and Fire spells.
func (p *SunCleric) struckPower(a *coac.Ability, _ *core.Spell) float64 {
	if a.SchoolMask&(classkit.Holy|classkit.Fire) == 0 {
		return 0
	}
	return p.G.GetStat(stats.Intellect) * p.Value(struck, 2) / 100
}

// armorPower is the spell power Blessed Armor gives for each point of armor.
const armorPower = 3.0 / 125

// Initialize registers the auras the Sun Cleric's spells read, the spells, then what its hits do.
func (p *SunCleric) Initialize(_ *generic.Generic) {
	p.mana = p.G.NewManaMetrics(core.ActionID{SpellID: missingMana})
	p.registerDawn()
	p.registerVows()
	p.registerClass()
	p.registerPiety()
	p.registerValkyrie()
	p.registerSeraphim()
	p.registerBlessings()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *SunCleric) Reset(sim *core.Simulation) {
	p.Kit.Reset()
	p.inProc = false
	p.swear(sim, p.firstVow())
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *SunCleric) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *SunCleric) is(a *coac.Ability, roots ...int) bool {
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

// gavel says whether the ability is one of the three Gavels, and invocation one of the Solar Invocations.
func (p *SunCleric) gavel(a *coac.Ability) bool {
	return p.is(a, gavelOfLight, gavelOfGrace, gavelOfWrath)
}
func (p *SunCleric) invocation(a *coac.Ability) bool { return p.is(a, invocations[:]...) }

var (
	gavels      = [...]int{gavelOfLight, gavelOfGrace, gavelOfWrath}
	invocations = [...]int{conquest, ascension, revelation, resplendence}
)

// restore gives the character mana.
func (p *SunCleric) restore(sim *core.Simulation, amount float64) {
	if amount > 0 {
		p.G.AddMana(sim, amount, p.mana)
	}
}

// restoreMissing gives the character a percent of the mana it's missing.
func (p *SunCleric) restoreMissing(sim *core.Simulation, pct float64) {
	p.restore(sim, (p.G.MaxMana()-p.G.CurrentMana())*pct/100)
}

// proc plays what a hit brings, whose own hits bring no more.
func (p *SunCleric) proc(do func()) {
	was := p.inProc
	p.inProc = true
	do()
	p.inProc = was
}

// apart plays a spell that lands by itself after what set it off is over: its hits bring what any hit does, but not
// what the cast being made has from Dawn.
func (p *SunCleric) apart(do func()) {
	was, now := p.inProc, p.moment
	p.inProc, p.moment = false, moment{}
	do()
	p.inProc, p.moment = was, now
}

// lit plays a spell apart that has Dawn's charge, without using one, while Dawn is up or if the cast that set it off
// used Dawn's last: Solar Flare and Herald of Dawn's second Dawnsear.
func (p *SunCleric) lit(do func()) {
	dawned := p.up.IsActive() || p.moment.spent
	p.apart(func() {
		if dawned {
			p.moment = moment{spent: true, fulfils: true}
		}
		do()
	})
}

// sooner takes time off the cooldown of one of the character's spells, and lessen a percent of what's left of it.
func (p *SunCleric) sooner(sim *core.Simulation, id int, by time.Duration) {
	classkit.Sooner(sim, p.Casts[id], by)
}
func (p *SunCleric) lessen(sim *core.Simulation, id int, pct float64) {
	if spell := p.Casts[id]; spell != nil {
		left := classkit.CooldownLeft(sim, spell)
		classkit.Sooner(sim, spell, time.Duration(float64(left)*pct/100))
	}
}
