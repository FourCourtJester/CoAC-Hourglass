// Package pyromancer is the Pyromancer's code on the generic player (coac/generic): the class tree, which its
// specs share, and the specs. The data plays the spells it can alone; this plays the rest, as the server's
// scripts do (AscensionPyromancer*.cpp; see each spec's notes in docs, incineration-notes.md first).
package pyromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Pyromancer's class and its specs, by ID.
const (
	ClassPyromancer  = 24
	SpecFlameweaving = 37
	SpecIncineration = 38
	SpecDraconic     = 39

	familyPyromancer = 30
)

func RegisterAll() {
	for _, spec := range []int{SpecFlameweaving, SpecIncineration, SpecDraconic} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newPyromancer(g, spec) })
	}
}

// Pyromancer is a Pyromancer of any spec. Everything is gated on the talents and spells the character has, so
// the specs share one type: a spec's own spells are nil for the others.
type Pyromancer struct {
	*classkit.Kit
	mana *core.ResourceMetrics
	// inProc is true while one of the talents' procs plays, which brings no other (PyromancerState::event).
	inProc bool

	embers
	class
	incineration
	draconic
	flameweaving
}

// newPyromancer puts what the generic player doesn't read onto the character, before its stats are worked out.
func newPyromancer(g *generic.Generic, spec int) *Pyromancer {
	p := &Pyromancer{Kit: classkit.New(g, spec, familyPyromancer)}
	p.Coefficients, p.OwnChances = coefficients(), true
	for _, id := range []int{flareBolt, lavaShard} {
		// Searing Power and Searing Flames raise the share of spell power itself.
		key := classkit.Effect{Spell: id}
		c := p.Coefficients[key]
		c.SP = p.Ability(id).Mods.Apply(coac.SpellModBonusMultiplier, 100*c.SP) / 100
		p.Coefficients[key] = c
	}
	p.MoreDamage, p.MoreCrit, p.MoreCritDamage = p.moreDamage, p.moreCrit, p.moreCritDamage
	p.Gate, p.CostShare, p.Modify, p.AfterCast = p.gate, p.costShare, p.modify, p.afterCast

	p.correctSheet()
	if p.Has(dragonsEdge) {
		// Its Intellect is as much as the character's spell crit rating, which the server asks for over and
		// over; the gear's is nearly all of it.
		g.AddStat(stats.Intellect, g.Gear.Equipment.Stats().Add(g.Gear.SetStats)[stats.SpellCrit])
	}
	if p.Has(draconicTalent) {
		// Draconic Aspect is a form a Draconic never leaves.
		g.AddStatDependency(stats.Intellect, stats.SpellPower, p.Value(draconicAspect, 2)/100)
	}
	return p
}

// correctSheet takes off what the character sheet counts that the talents don't give all the time, and adds what
// it leaves out.
func (p *Pyromancer) correctSheet() {
	if p.Has(incinerator) {
		// It grows with the character's level, and the sheet has what it starts at.
		base := -float64(p.Spells.Spell(incinerator).Effects()[0].Value())
		p.G.AddStat(stats.SpellPenetration, -p.Value(incinerator, 0)-base)
	}
	if p.Has(meltingPoint) {
		// The crit chance of its debuff, which moreCrit has for as long as that's up.
		p.G.AddStats(spellCrit(-p.Value(meltingDebuff, 0)))
	}
	if p.Has(tempest) {
		// The hit chance of its debuff, likewise.
		p.G.AddStat(stats.SpellHit, -p.Value(tempestDebuff, 0)*core.SpellHitRatingPerHitChance)
	}
}

// Initialize registers the auras the Pyromancer's spells read, the spells, then what its hits do.
func (p *Pyromancer) Initialize(_ *generic.Generic) {
	p.mana = p.G.NewManaMetrics(core.ActionID{SpellID: emberAura})
	p.registerEmbers()
	p.registerClass()
	p.registerIncineration()
	p.registerDraconic()
	p.registerFlameweaving()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *Pyromancer) Reset(_ *core.Simulation) {
	p.Kit.Reset()
	p.inProc = false
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *Pyromancer) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// proc plays one of the talents' procs, whose own hits bring no other.
func (p *Pyromancer) proc(do func()) {
	was := p.inProc
	p.inProc = true
	do()
	p.inProc = was
}

// restore gives the character mana.
func (p *Pyromancer) restore(sim *core.Simulation, amount float64) {
	if amount > 0 && p.G.HasManaBar() {
		p.G.AddMana(sim, amount, p.mana)
	}
}

// missing is the mana the character is short of.
func (p *Pyromancer) missing() float64 { return p.G.MaxMana() - p.G.CurrentMana() }

// is says whether the ability is one of the spells, of any rank.
func (p *Pyromancer) is(a *coac.Ability, firsts ...int) bool {
	first := p.First(a)
	for _, id := range firsts {
		if first == id || a.ID == id {
			return true
		}
	}
	return false
}

// shareOfCooldown takes a share of the spell's whole cooldown off what's left of it
// (ReduceShareOfFullCooldown).
func shareOfCooldown(sim *core.Simulation, spell *core.Spell, share float64) {
	if spell == nil {
		return
	}
	classkit.Sooner(sim, spell, time.Duration(share*float64(max(spell.CD.Duration, spell.SharedCD.Duration))))
}
