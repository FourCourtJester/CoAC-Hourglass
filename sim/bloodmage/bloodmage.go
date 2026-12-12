// Package bloodmage is the Bloodmage's code on the generic player (coac/generic): the class tree, which its specs
// share, and the specs. The data plays the spells it can alone; this plays the rest, as the server's scripts do
// (AscensionBloodmage*.cpp; see each spec's notes in docs, sanguine-notes.md first).
package bloodmage

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Bloodmage's class and its specs, by ID.
const (
	ClassBloodmage  = 20
	SpecFleshweaver = 25
	SpecSanguine    = 26
	SpecAccursed    = 27
	SpecEternal     = 99

	familyBloodmage = 26
)

func RegisterAll() {
	for _, spec := range []int{SpecFleshweaver, SpecSanguine, SpecAccursed, SpecEternal} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newBloodmage(g, spec) })
	}
}

// Bloodmage is a Bloodmage of any spec. Everything is gated on the talents and spells the character has, so the specs
// share one type: a spec's own spells are nil for the others.
type Bloodmage struct {
	*classkit.Kit
	rage *core.ResourceMetrics
	// inProc is true while what a hit brings plays, which brings no more.
	inProc bool

	class
	sanguine
	cursed
	eternity
	flesh
}

// newBloodmage puts what the generic player doesn't read onto the character, before its stats are worked out.
func newBloodmage(g *generic.Generic, spec int) *Bloodmage {
	p := &Bloodmage{Kit: classkit.New(g, spec, familyBloodmage)}
	p.Coefficients, p.OwnChances = coefficients, true
	p.MoreDamage, p.MoreCrit = p.moreDamage, p.moreCrit
	p.CostShare, p.Modify, p.Gate = p.costShare, p.modify, p.gate
	p.BeforeCast, p.AfterCast = p.beforeCast, p.afterCast

	if !g.HasRageBar() {
		g.EnableRageBar(core.RageBarOptions{RageMultiplier: 1})
	}
	if p.Has(nightTalent) {
		// The raid is in a dungeon.
		g.PseudoStats.DamageDealtMultiplier *= 1 + p.Value(nightStalker, 0)/100
	}
	// The character sheet leaves out the spell power and the armor penetration that Accursed's passives give.
	if id := p.Rank(rageful2, rageful1); id != 0 {
		g.AddStatDependency(stats.AttackPower, stats.SpellPower, p.Value(id, 0)/100)
	}
	if id := p.Rank(barelyHuman2, barelyHuman1); id != 0 {
		g.AddStat(stats.ArmorPenetration, p.Value(id, 0)*core.ArmorPenPerPercentArmor)
	}
	if p.Has(eternalTalent) {
		// The tank fights in Eternal Curse all along: its damage is the aura's (registerEternity).
		g.MultiplyStat(stats.Stamina, 1+p.Value(eternal, 0)/100)
		g.AddStatDependency(stats.Agility, stats.AttackPower, p.Value(eternalArmor, 1)/100)
		g.AddStatDependency(stats.Strength, stats.AttackPower, p.Value(eternalArmor, 2)/100)
	}
	return p
}

// Initialize registers the auras the Bloodmage's spells read, the spells, then what its hits do.
func (p *Bloodmage) Initialize(_ *generic.Generic) {
	p.rage = p.G.NewRageMetrics(core.ActionID{SpellID: moonRage})
	p.registerClass()
	p.registerSanguine()
	p.registerCursed()
	p.registerEternity()
	p.registerFlesh()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *Bloodmage) Reset(sim *core.Simulation) {
	p.Kit.Reset()
	p.inProc = false
	if p.curse != nil {
		p.curse.Activate(sim)
	}
	if p.Has(darkPact) {
		classkit.Every(sim, pactEvery, 0, false, func(sim *core.Simulation) { p.enrage(sim, p.Value(darkPact, 1)) })
	}
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *Bloodmage) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *Bloodmage) is(a *coac.Ability, roots ...int) bool {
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

// enrage gives the character Rage, which the server's data has in tenths.
func (p *Bloodmage) enrage(sim *core.Simulation, tenths float64) {
	if tenths > 0 {
		p.G.AddRage(sim, tenths/10, p.rage)
	}
}

// proc plays what a hit brings, whose own hits bring no more.
func (p *Bloodmage) proc(do func()) {
	was := p.inProc
	p.inProc = true
	do()
	p.inProc = was
}

// apart plays a spell that goes off by itself, after what set it off is over: its hits bring what any hit does.
func (p *Bloodmage) apart(do func()) {
	was := p.inProc
	p.inProc = false
	do()
	p.inProc = was
}

// copies deals a share of a hit again, which nothing changes, and which the plagues that gather damage count too.
func (p *Bloodmage) copies(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) {
	p.gathers(target, classkit.CopyHit(sim, spell, target, amount))
}

// sooner takes time off the cooldown of one of the character's spells.
func (p *Bloodmage) sooner(sim *core.Simulation, id int, by time.Duration) {
	classkit.Sooner(sim, p.Casts[id], by)
}

// isType says whether the target is one of these kinds of creature.
func isType(target *core.Unit, types ...proto.MobType) bool {
	for _, kind := range types {
		if target.MobType == kind {
			return true
		}
	}
	return false
}

// pactEvery is how often Dark Pact gives its Rage.
const pactEvery = 5 * time.Second

// one and all are how many enemies a strike reaches.
func one() int { return 1 }
func all() int { return 0 }

// millis is a number of the data's as a time.
func millis(ms float64) time.Duration { return time.Duration(ms) * time.Millisecond }
