// Package witchhunter is the Witch Hunter's code on the generic player (coac/generic): the class tree, which its specs
// share, and the specs. The data plays the spells it can alone; this plays the rest, as the server's scripts do
// (AscensionWitchHunter*.cpp; see each spec's notes in docs, inquisition-notes.md first).
package witchhunter

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Witch Hunter's class and its specs, by ID.
const (
	ClassWitchHunter = 15
	SpecBoltslinger  = 10
	SpecHoundmaster  = 11
	SpecInquisition  = 12
	SpecBlackKnight  = 97

	familyWitchHunter = 21
)

func RegisterAll() {
	for _, spec := range []int{SpecBoltslinger, SpecHoundmaster, SpecInquisition, SpecBlackKnight} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newWitchHunter(g, spec) })
	}
}

// WitchHunter is a Witch Hunter of any spec. Everything is gated on the talents and spells the character has, so the
// specs share one type: a spec's own spells are nil for the others.
type WitchHunter struct {
	*classkit.Kit
	mana *core.ResourceMetrics
	rage *core.ResourceMetrics
	// inProc is true while what a hit brings plays, which brings no more.
	inProc bool

	class
	tonics
	traps
	bolts
	hounds
	inquisition
	knight
}

// newWitchHunter puts what the generic player doesn't read onto the character, before its stats are worked out. It has
// Rage beside its mana (witch_hunter_resources).
func newWitchHunter(g *generic.Generic, spec int) *WitchHunter {
	p := &WitchHunter{Kit: classkit.New(g, spec, familyWitchHunter)}
	p.Coefficients = p.coefficients()
	p.MoreDamage, p.MoreCrit, p.ArmorLeft = p.moreDamage, p.moreCrit, p.armorLeft
	p.CostShare, p.Modify, p.AfterCast = p.costShare, p.modify, p.afterCast
	p.MorePower, p.MoreCritDamage = p.morePower, p.moreCritDamage

	bar := core.RageBarOptions{RageMultiplier: 1}
	if mh := g.GetMHWeapon(); mh != nil {
		bar.MHSwingSpeed = mh.SwingSpeed
	}
	if oh := g.GetOHWeapon(); oh != nil {
		bar.OHSwingSpeed = oh.SwingSpeed
	}
	g.EnableRageBar(bar)

	if id := p.Rank(brooding2, brooding1); id != 0 {
		p.OffHandMore(p.Value(id, 0))
	}
	if id := p.Rank(penance2, penance1); id != 0 {
		// The server has it raise Agility, where the data says Strength.
		more := 1 + p.Value(id, 2)/100
		g.MultiplyStat(stats.Agility, more)
		g.MultiplyStat(stats.Strength, 1/more)
	}
	// The character sheet leaves out the damage of crits and the armor penetration that these passives give.
	if p.Has(devil) {
		p.Harder(classkit.Shadow, p.Value(devil, 0), nil)
	}
	if g.HasRangedWeapon() {
		shot := g.AutoAttacks.RangedConfig()
		shot.CritMultiplier = 1 + (shot.CritMultiplier-1)*(1+p.heartless())
	}
	if p.Has(enchantedBolts) {
		g.AddStat(stats.ArmorPenetration, p.Value(enchantedBolts, 1)*core.ArmorPenPerPercentArmor)
	}
	if p.Has(neverSleeps) {
		// The raid fights at night.
		g.MultiplyStat(stats.Agility, 1+p.Value(nightHunter, 0)/100)
	}
	return p
}

// heartless is the share that Heartless adds to the bonus of Physical ranged crits, Auto Shot's too.
func (p *WitchHunter) heartless() float64 {
	if id := p.Rank(heartless2, heartless1); id != 0 {
		return p.Value(id, 0) / 100
	}
	return 0
}

// moreCritDamage is Heartless's share for one of the class's spells.
func (p *WitchHunter) moreCritDamage(a *coac.Ability, _ *core.Unit) float64 {
	if a.DmgClass == coac.DmgClassRanged && a.SchoolMask&classkit.Physical != 0 {
		return p.heartless()
	}
	return 0
}

// morePower is Malice's spell power for Fire spells, from Agility.
func (p *WitchHunter) morePower(a *coac.Ability, _ *core.Spell) float64 {
	if !p.Has(malice) || a.SchoolMask&classkit.Fire == 0 {
		return 0
	}
	return p.Value(malice, 0) / 100 * p.Stat(stats.Agility)
}

// Initialize registers the auras the Witch Hunter's spells read, the spells, then what its hits do.
func (p *WitchHunter) Initialize(_ *generic.Generic) {
	p.mana = p.G.NewManaMetrics(core.ActionID{SpellID: brimmed})
	p.rage = p.G.NewRageMetrics(core.ActionID{SpellID: brimmed})
	p.registerClass()
	p.registerTraps()
	p.registerBolts()
	p.registerHounds()
	p.registerInquisition()
	p.registerKnight()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *WitchHunter) Reset(sim *core.Simulation) {
	p.Kit.Reset()
	p.inProc = false
	p.begin(sim)
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *WitchHunter) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *WitchHunter) is(a *coac.Ability, roots ...int) bool {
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

// ranged says whether the spec fights from afar.
func (p *WitchHunter) ranged() bool { return p.Spec == SpecBoltslinger || p.Spec == SpecHoundmaster }

// enrage gives the character Rage, which the server's data has in tenths.
func (p *WitchHunter) enrage(sim *core.Simulation, tenths float64) {
	if tenths > 0 {
		p.G.AddRage(sim, tenths/10, p.rage)
	}
}

// restore gives the character a percent of its mana.
func (p *WitchHunter) restore(sim *core.Simulation, pct float64) {
	if pct > 0 {
		p.G.AddMana(sim, p.G.MaxMana()*pct/100, p.mana)
	}
}

// proc plays what a hit brings, whose own hits bring no more.
func (p *WitchHunter) proc(do func()) {
	was := p.inProc
	p.inProc = true
	do()
	p.inProc = was
}

// sooner takes time off the cooldown of one of the character's spells.
func (p *WitchHunter) sooner(sim *core.Simulation, id int, by time.Duration) {
	classkit.Sooner(sim, p.Casts[id], by)
}

// unholy says whether the enemy is a demon or undead.
func unholy(target *core.Unit) bool {
	return target.MobType == proto.MobType_MobTypeUndead || target.MobType == proto.MobType_MobTypeDemon
}

// one and all are how many enemies a strike reaches.
func one() int { return 1 }
func all() int { return 0 }
