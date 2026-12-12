// Package felsworn is the Felsworn's code on the generic player (coac/generic): the class tree, which its specs
// share, and the specs. The data plays the spells it can alone; this plays the rest, as the server's scripts do
// (AscensionFelsworn*.cpp; see each spec's notes in docs, slayer-notes.md first).
package felsworn

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The Felsworn's class and its specs, by ID.
const (
	ClassFelsworn = 14
	SpecInfernal  = 7
	SpecSlayer    = 8
	SpecTyrant    = 9

	familyFelsworn = 20
)

func RegisterAll() {
	for _, spec := range []int{SpecInfernal, SpecSlayer, SpecTyrant} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newFelsworn(g, spec) })
	}
}

// Felsworn is a Felsworn of any spec. Everything is gated on the talents and spells the character has, so the specs
// share one type: a spec's own spells are nil for the others.
type Felsworn struct {
	*classkit.Kit
	energy *core.ResourceMetrics
	// inProc is true while one of the talents' procs plays, which brings no other (FelswornState::event).
	inProc bool
	// offHand is the share of its weapon's damage that the off hand deals.
	offHand float64

	fury
	class
	slayer
	infernalist
	tyrant
}

// newFelsworn puts what the generic player doesn't read onto the character, before its stats are worked out.
func newFelsworn(g *generic.Generic, spec int) *Felsworn {
	p := &Felsworn{Kit: classkit.New(g, spec, familyFelsworn), offHand: 0.5}
	p.Coefficients, p.OwnChances = coefficients(), true
	p.MoreDamage, p.MoreCrit, p.MoreCritDamage, p.ArmorLeft = p.moreDamage, p.moreCrit, p.moreCritDamage, p.armorLeft
	p.Gate, p.CostShare, p.Modify, p.AfterCast = p.gate, p.costShare, p.modify, p.afterCast

	if id := p.Rank(demonborn2, demonborn1); id != 0 {
		g.EnergyTickMultiplier *= 1 + p.Value(id, 0)/100
	}
	more := 1.0
	if id := p.Rank(sliceAndDice2, sliceAndDice1); id != 0 {
		more *= 1 + p.Value(id, 0)/100
	}
	if p.Has(constitution) {
		more *= 1 + p.Value(constitution, 1)/100
	}
	p.offHand *= more
	if p.G.HasOHWeapon() {
		p.G.AutoAttacks.OHConfig().DamageMultiplier *= more
	}
	if p.Has(darkLord) {
		// Nothing hurts the character, so it stays above 75% health.
		g.PseudoStats.DamageDealtMultiplier *= 1 + darkLordDamage
	}
	if id := p.Rank(azzinothsRage3, azzinothsRage2, azzinothsRage1); id != 0 {
		g.AddStat(armorPenetration, p.Value(id, 0)*core.ArmorPenPerPercentArmor)
	}
	p.correctSheet()
	for talent, school := range map[int]int{elementalBane: 1, manari: 0} {
		if p.Has(talent) {
			p.Harder(classkit.AllSchools, p.Value(talent, school), nil)
		}
	}
	return p
}

// correctSheet takes off what the character sheet counts as always there of the debuffs two talents bring, which their
// auras give, and adds what a talent has for the character's level.
func (p *Felsworn) correctSheet() {
	if p.Has(felshock) {
		p.G.AddStat(spellHit, -p.Value(shocked, 0)*core.SpellHitRatingPerHitChance)
	}
	if p.Has(expose) {
		p.G.AddStats(classkit.CritChance(-p.Value(exposed, 1)))
	}
	if p.Has(unphased) {
		base := float64(p.Spells.Spell(unphased).Effects()[0].Value())
		p.G.AddStat(spellPenetration, base-p.Value(unphased, 0))
	}
}

// darkLordDamage is what Dark Lord adds to the character's damage while it's healthy.
const darkLordDamage = 0.05

// Initialize registers the auras the Felsworn's spells read, the spells, then what its hits do.
func (p *Felsworn) Initialize(_ *generic.Generic) {
	p.energy = p.G.NewEnergyMetrics(core.ActionID{SpellID: innerDemon})
	p.registerFury()
	p.registerClass()
	p.registerSlayer()
	p.registerInfernal()
	p.registerTyrant()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *Felsworn) Reset(_ *core.Simulation) {
	p.Kit.Reset()
	p.inProc = false
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *Felsworn) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *Felsworn) is(a *coac.Ability, roots ...int) bool {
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

// restore gives the character Energy.
func (p *Felsworn) restore(sim *core.Simulation, amount float64) {
	p.G.AddEnergy(sim, amount, p.energy)
}

// proc plays one of the talents' procs, whose own hits bring no other.
func (p *Felsworn) proc(do func()) {
	was := p.inProc
	p.inProc = true
	do()
	p.inProc = was
}

// flowing has the aura speed the Energy coming back by pct for every stack.
func (p *Felsworn) flowing(aura *core.Aura, pct float64) *core.Aura {
	given := 1.0
	classkit.PerStack(aura, func(_ *core.Simulation, stacks float64) {
		now := 1 + pct/100*stacks
		p.G.EnergyTickMultiplier *= now / given
		given = now
	})
	return aura
}
