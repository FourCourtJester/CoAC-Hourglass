// Package guardian is the Guardian's code on the generic player (coac/generic): the class tree, which its specs
// share, and the specs. The data plays the spells it can alone; this plays the rest, as the server's scripts do
// (AscensionGuardian*.cpp and the Guardian's parts of AscensionClassMechanics.cpp; see each spec's notes in docs,
// gladiator-notes.md first).
package guardian

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Guardian's class and its specs, by ID.
const (
	ClassGuardian   = 18
	SpecGladiator   = 19
	SpecInspiration = 20
	SpecVanguard    = 21

	familyGuardian = 24
)

func RegisterAll() {
	for _, spec := range []int{SpecGladiator, SpecInspiration, SpecVanguard} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newGuardian(g, spec) })
	}
}

// Guardian is a Guardian of any spec. Everything is gated on the talents and spells the character has, so the
// specs share one type: a spec's own spells are nil for the others.
type Guardian struct {
	*classkit.Kit
	energy *core.ResourceMetrics
	// extra is true while extra attacks swing, which bring no more of them.
	extra bool

	formations
	class
	standards
	gladiator
	inspiration
	vanguard
}

// newGuardian puts what the generic player doesn't read onto the character, before its stats are worked out.
func newGuardian(g *generic.Generic, spec int) *Guardian {
	p := &Guardian{Kit: classkit.New(g, spec, familyGuardian)}
	p.MoreDamage, p.MoreCrit, p.MoreCritDamage = p.moreDamage, p.moreCrit, p.moreCritDamage
	p.Gate, p.CostShare, p.AfterCast, p.ArmorLeft = p.gate, p.costShare, p.afterCast, p.armorLeft

	if id := p.Rank(herosTale2, herosTale1); id != 0 {
		g.EnergyTickMultiplier *= 1 + p.Value(id, 0)/100
	}
	if p.Has(knightlyDemeanor) {
		g.AddStatDependency(stats.Armor, stats.AttackPower, 1/p.Value(knightlyDemeanor, 0))
	}
	if p.Has(bulwark) {
		g.PseudoStats.BlockValueMultiplier *= 1 + p.Value(bulwark, 0)/100
		for _, hit := range []stats.Stat{stats.MeleeHit, stats.SpellHit} {
			g.AddStatDependency(stats.Stamina, hit, p.Value(bulwark, 2)/100)
		}
	}
	p.weaponPassives()
	p.leaveFormation()
	return p
}

// weaponPassives are the passives for the weapon in hand, less what the character sheet counts of them.
func (p *Guardian) weaponPassives() {
	if id := p.Rank(maceTraining3, maceTraining2, maceTraining1); id != 0 && p.wields(proto.WeaponType_WeaponTypeMace) {
		p.G.AddStat(stats.ArmorPenetration, p.Value(id, 0)*core.ArmorPenPerPercentArmor)
	}
	if id := p.Rank(axeTraining3, axeTraining2, axeTraining1); id != 0 && p.wields(proto.WeaponType_WeaponTypeAxe) {
		p.Harder(classkit.AllSchools, p.Value(id, 1), nil)
	}
	if p.Has(warsMuse) {
		p.Harder(classkit.AllSchools, p.Value(warsMuse, 0), nil)
	}
}

// wields says whether the main hand holds a weapon of the kind.
func (p *Guardian) wields(kind proto.WeaponType) bool {
	mh := p.G.GetMHWeapon()
	return mh != nil && mh.WeaponType == kind
}

// Initialize registers the auras the Guardian's spells read, the spells, then what its hits do.
func (p *Guardian) Initialize(_ *generic.Generic) {
	p.energy = p.G.NewEnergyMetrics(core.ActionID{SpellID: reprisalEnergy})
	p.registerFormations()
	p.registerClass()
	p.registerStandards()
	p.registerGladiator()
	p.registerInspiration()
	p.registerVanguard()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *Guardian) Reset(sim *core.Simulation) {
	p.Kit.Reset()
	p.form(sim, p.first)
	p.extra = false
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *Guardian) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *Guardian) is(a *coac.Ability, roots ...int) bool {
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
func (p *Guardian) restore(sim *core.Simulation, amount float64) {
	p.G.AddEnergy(sim, amount, p.energy)
}

// swing has the main hand strike the target n more times, at once. Extra attacks bring no more of themselves
// (Spell::EffectAddExtraAttacks).
func (p *Guardian) swing(sim *core.Simulation, target *core.Unit, n int) {
	auto := p.G.AutoAttacks.MHAuto()
	if p.extra || auto == nil {
		return
	}
	p.extra = true
	for i := 0; i < n; i++ {
		auto.Cast(sim, target)
	}
	p.extra = false
}

// plus is a hit's base damage and more on top.
func plus(base func(*core.Simulation, *core.Spell, *core.Unit) float64, more func() float64) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	return func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
		return base(sim, spell, target) + more()
	}
}

// moreCritDamage is Centurion Strike's with an axe.
func (p *Guardian) moreCritDamage(a *coac.Ability, _ *core.Unit) float64 {
	if p.is(a, centurion) && p.wields(proto.WeaponType_WeaponTypeAxe) {
		return p.Value(centurionAxe, 1) / 100
	}
	return 0
}
