// Package runemaster is the Runemaster's code on the generic player (coac/generic): the class tree and the Weapon
// Engravings, which its specs share, and the specs. The data plays the spells it can alone; this plays the rest, as
// the server's scripts do (AscensionRunemaster*.cpp; see each spec's notes in docs, engravement-notes.md first).
package runemaster

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The Runemaster's class and its specs, by ID.
const (
	ClassRunemaster = 32
	SpecEngravement = 61
	SpecGlyphic     = 62
	SpecRiftblade   = 63

	familyRunemaster = 38
)

func RegisterAll() {
	for _, spec := range []int{SpecEngravement, SpecGlyphic, SpecRiftblade} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newRunemaster(g, spec) })
	}
}

// Runemaster is a Runemaster of any spec. Everything is gated on the talents and spells the character has, so the
// specs share one type: a spec's own spells are nil for the others.
type Runemaster struct {
	*classkit.Kit
	mana *core.ResourceMetrics
	// schools are the masks of what each copy deals.
	schools map[*core.Spell]int

	class
	engravings
	glyphic
	engravement
	riftblade
}

// newRunemaster puts what the generic player doesn't read onto the character, before its stats are worked out.
func newRunemaster(g *generic.Generic, spec int) *Runemaster {
	p := &Runemaster{Kit: classkit.New(g, spec, familyRunemaster)}
	// What the class is worked out from doesn't have the shares yet, so they're set last.
	p.Coefficients = p.coefficients()
	p.OwnChances = true
	p.MoreDamage, p.MoreCrit, p.MoreCritDamage = p.moreDamage, p.moreCrit, p.moreCritDamage
	p.CostShare, p.Modify, p.Gate = p.costShare, p.modify, p.gate
	p.AfterCast = p.afterCast

	return p
}

// Initialize registers the auras the Runemaster's spells read, the spells, then what its hits do.
func (p *Runemaster) Initialize(_ *generic.Generic) {
	p.mana = p.G.NewManaMetrics(core.ActionID{SpellID: glyphMana})
	p.schools = map[*core.Spell]int{}
	p.registerEngravings()
	p.registerClass()
	p.registerGlyphic()
	p.registerEngravement()
	p.registerRiftblade()
	p.RegisterAbilities(p.builders())
	p.registerEvents()
}

func (p *Runemaster) Reset(sim *core.Simulation) {
	p.Kit.Reset()
	p.engrave(sim)
	p.shroud.Begin(sim)
	p.walksWind(sim)
	p.startsLeylines(sim)
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = classkit.Statuses(classTreeCoverage, specCoverage)

func (p *Runemaster) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[p.Spec](talent, spell)
}

// is says whether the ability is any rank of one of the spells.
func (p *Runemaster) is(a *coac.Ability, roots ...int) bool {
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

// known is the rank the character has of the spell, or its first for a spell it hasn't.
func (p *Runemaster) known(root int) int {
	for _, id := range p.G.Coac.LearnedSpells(p.Spells) {
		if p.Spells.FirstRank(id) == root {
			return id
		}
	}
	return root
}

// copies deals a share of a hit again, which nothing changes. What gathers damage counts it too, a Palm Sigil takes it
// as it does any direct hit of a spell, and it rolls the engravings, but for Air's own and Genesis's.
func (p *Runemaster) copies(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) {
	if dealt := classkit.CopyHit(sim, spell, target, p.resolved(target, amount)); dealt > 0 {
		p.gathers(target, dealt)
		p.takes(sim, target, dealt, p.schools[spell])
		if spell != p.airs && spell != p.genesisCopy {
			p.rolls(sim, damageEvent{target: target, dealt: dealt})
		}
	}
}

// resolved is a copy's amount before PvE Power. The server's copies inherit PvE Power with the damage they copy
// (AscensionInheritsPowerScaling) rather than have it again.
func (p *Runemaster) resolved(target *core.Unit, amount float64) float64 {
	return amount / core.PvePowerDamageMultiplier(&p.G.Unit, target)
}

// copyOf registers one of the server's copies for copies to deal.
func (p *Runemaster) copyOf(id int) *core.Spell {
	spell := p.Copy(id)
	p.schools[spell] = p.Spells.Spell(id).SchoolMask
	return spell
}

// restore gives the character mana.
func (p *Runemaster) restore(sim *core.Simulation, amount float64) {
	if p.G.HasManaBar() && amount > 0 {
		p.G.AddMana(sim, amount, p.mana)
	}
}

// sooner takes time off the cooldown of one of the character's spells.
func (p *Runemaster) sooner(sim *core.Simulation, id int, by time.Duration) {
	classkit.Sooner(sim, p.Casts[id], by)
}

// pct is the value of the spell's effect i, a percent, as a multiplier.
func (p *Runemaster) pct(id, i int) float64 { return 1 + p.Value(id, i)/100 }

// one and all are how many enemies a strike reaches.
func one() int { return 1 }
func all() int { return 0 }

// levelShare is what the server's scripts scale a few spells' damage by at level 60, as the client does.
const levelShare = 0.0267291844060354 + 0.0048541098014737*60 + 0.0001859597762293*60*60
