// Package xoroth is the Knight of Xoroth's code on the generic player (coac/generic): the class tree, which its specs
// share, and the specs. The data plays the spells it can alone; this plays the rest, as the server's scripts do
// (AscensionXoroth*.cpp; see each spec's notes in docs, war-notes.md first).
package xoroth

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Knight of Xoroth's class and its specs, by ID.
const (
	ClassKnightOfXoroth = 17
	SpecHellfire        = 16
	SpecDefiance        = 17
	SpecWar             = 18

	familyXoroth = 23
)

func RegisterAll() {
	for _, spec := range []int{SpecHellfire, SpecDefiance, SpecWar} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newKnight(g, spec) })
	}
}

// Knight is a Knight of Xoroth of any spec. Everything is gated on the talents and spells the character has, so the
// specs share one type: a spec's own spells are nil for the others.
type Knight struct {
	*classkit.Kit
	rage *core.ResourceMetrics
	// inProc is true while what a hit brings plays, which brings no more (XorothState::event).
	inProc bool

	fire
	class
	pestilence
	war
	hellfire
	defiance
	demons
}

// newKnight puts what the generic player doesn't read onto the character, before its stats are worked out.
func newKnight(g *generic.Generic, spec int) *Knight {
	p := &Knight{Kit: classkit.New(g, spec, familyXoroth)}
	p.Coefficients, p.OwnChances = p.coefficients(), true
	p.MoreDamage, p.MoreCrit, p.MoreCritDamage = p.moreDamage, p.moreCrit, p.moreCritDamage
	p.Gate, p.CostShare, p.Modify = p.gate, p.costShare, p.modify
	p.BeforeCast, p.AfterCast = p.beforeCast, p.afterCast

	if p.Has(jagged) {
		g.AddRageFromDamageDealt(p.Value(jagged, 0))
	}
	if p.Has(cinderblade) {
		// The character sheet leaves it out for its schools, which the server doesn't ask for.
		g.AddStat(stats.SpellHit, p.Value(cinderblade, 1)*core.SpellHitRatingPerHitChance)
	}
	if p.Has(crusher) {
		p.Harder(classkit.AllSchools, p.Value(crusher, 1), nil)
	}
	if p.Has(brute) {
		p.Harder(classkit.Physical, p.Value(brute, 0), nil)
	}
	return p
}

// resolveStrength is the share of block rating in Hellfire Resolve's Strength.
const resolveStrength = 0.50

// Initialize registers the auras the Knight's spells read, the spells, then what its hits do.
func (p *Knight) Initialize(_ *generic.Generic) {
	p.rage = p.G.NewRageMetrics(core.ActionID{SpellID: bloodRage})
	p.registerFire()
	p.registerPestilences()
	p.registerClass()
	p.registerWar()
	p.registerHellfire()
	p.registerDefiance()
	p.registerDemons()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *Knight) Reset(sim *core.Simulation) {
	p.Kit.Reset()
	p.inProc = false
	if p.Has(resolve) {
		// The sim can't have Strength depend on block rating, which no fight changes.
		p.G.AddStatDynamic(sim, stats.Strength, resolveStrength*p.Stat(stats.Block))
	}
	p.emanate(sim, p.firstPestilence())
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *Knight) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *Knight) is(a *coac.Ability, roots ...int) bool {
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
func (p *Knight) enrage(sim *core.Simulation, tenths float64) {
	if tenths > 0 {
		p.G.AddRage(sim, tenths/10, p.rage)
	}
}

// proc plays what a hit brings, whose own hits bring no more.
func (p *Knight) proc(do func()) {
	was := p.inProc
	p.inProc = true
	do()
	p.inProc = was
}

// apart plays a spell that goes off by itself, after what set it off is over: its hits bring what any hit does.
func (p *Knight) apart(do func()) {
	was := p.inProc
	p.inProc = false
	do()
	p.inProc = was
}

// sooner takes time off the cooldown of one of the character's spells.
func (p *Knight) sooner(sim *core.Simulation, id int, by time.Duration) {
	classkit.Sooner(sim, p.Casts[id], by)
}
