// Package tinker is the Tinker's code on the generic player (coac/generic): the class tree, which its specs share, and
// the specs. The data plays the spells it can alone; this plays the rest, as the server's scripts do
// (AscensionTinker*.cpp; see each spec's notes in docs, demolition-notes.md first).
package tinker

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Tinker's class and its specs, by ID.
const (
	ClassTinker    = 28
	SpecDemolition = 49
	SpecMechanics  = 50
	SpecInvention  = 51

	familyTinker = 34
)

func RegisterAll() {
	for _, spec := range []int{SpecDemolition, SpecMechanics, SpecInvention} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newTinker(g, spec) })
	}
}

// Tinker is a Tinker of any spec. Everything is gated on the talents and spells the character has, so the specs share
// one type: a spec's own spells are nil for the others.
type Tinker struct {
	*classkit.Kit
	mana *core.ResourceMetrics
	// inProc is true while what a hit brings plays, which brings no more.
	inProc bool

	class
	guns
	demolition
	suit
	devices
	gadgets
}

// newTinker puts what the generic player doesn't read onto the character, before its stats are worked out.
func newTinker(g *generic.Generic, spec int) *Tinker {
	p := &Tinker{Kit: classkit.New(g, spec, familyTinker)}
	p.Coefficients, p.OwnChances = coefficients, true
	p.MoreDamage, p.MoreCrit, p.ArmorLeft = p.moreDamage, p.moreCrit, p.armorLeft
	p.CostShare, p.Modify, p.AfterCast = p.costShare, p.modify, p.afterCast

	if p.pierces() {
		cut := p.Value(piercingPassive, 0)
		g.AddStat(stats.ArmorPenetration, cut*core.ArmorPenPerPercentArmor)
		if p.Has(augmentor) {
			g.PseudoStats.RangedSpeedMultiplier *= 1 + p.Value(augmentor, 0)/100
		}
	}
	return p
}

// Initialize registers the auras the Tinker's spells read, the spells, then what its hits do.
func (p *Tinker) Initialize(_ *generic.Generic) {
	p.mana = p.G.NewManaMetrics(core.ActionID{SpellID: energizedMana})
	p.registerClass()
	p.registerGuns()
	p.registerDemolition()
	p.registerSuit()
	p.registerDevices()
	p.registerGadgets()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *Tinker) Reset(sim *core.Simulation) {
	p.Kit.Reset()
	p.inProc = false
	p.beginSuit(sim)
	p.deploy(sim)
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *Tinker) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *Tinker) is(a *coac.Ability, roots ...int) bool {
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

// restores gives the character a share, in percent, of its most mana.
func (p *Tinker) restores(sim *core.Simulation, pct float64) {
	if p.G.HasManaBar() {
		p.G.AddMana(sim, p.G.MaxMana()*pct/100, p.mana)
	}
}

// proc plays what a hit brings, whose own hits bring no more.
func (p *Tinker) proc(do func()) {
	was := p.inProc
	p.inProc = true
	do()
	p.inProc = was
}

// apart plays a spell that goes off by itself, after what set it off is over: its hits bring what any hit does.
func (p *Tinker) apart(do func()) {
	was := p.inProc
	p.inProc = false
	do()
	p.inProc = was
}

// base is the damage of effect i of one of the spells, with what the character's stats add.
func (p *Tinker) base(a *coac.Ability, i int) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	share := 1.0
	if scaledDown[a.ID] {
		share = levelShare
	}
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, i)*share + p.Power(a, i, false, spell)
	}
}

// one and all are how many enemies a strike reaches.
func one() int { return 1 }
func all() int { return 0 }
