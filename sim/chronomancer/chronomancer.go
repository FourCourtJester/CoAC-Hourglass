// Package chronomancer is the Chronomancer's code on the generic player (coac/generic): the class
// tree, which its specs share, and the specs. The data plays the spells it can alone; this plays the
// rest, as the server's scripts do (AscensionChronomancer*.cpp; see each spec's notes in docs,
// infinite-notes.md first).
package chronomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The Chronomancer's class and the specs played here, by ID.
const (
	ClassChronomancer = 22
	SpecInfinite      = 32
	SpecArtificer     = 33
	SpecTime          = 31

	familyChronomancer = 28
)

func RegisterAll() {
	for _, spec := range []int{SpecInfinite, SpecArtificer, SpecTime} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newChronomancer(g, spec) })
	}
}

// Chronomancer is a Chronomancer of any spec. Everything is gated on the talents and spells the
// character has, so the specs share one type: a spec's own spells are nil for the others.
type Chronomancer struct {
	g      *generic.Generic
	spec   int
	spells *coac.SpellData
	// The spells the character can cast and its talents' spells, by ID.
	known map[int]bool
	// What value and chance worked out, which a fight asks for at every hit.
	values  map[[2]int]float64
	chances map[int]float64
	// Every damage over time spell, to start each fight with none ticking.
	periodics []*periodic

	abilities
	procs
	infinite
	artificer
	timeSpec
}

// newChronomancer puts the passives the generic player doesn't read onto the character, before its
// stats are worked out.
func newChronomancer(g *generic.Generic, spec int) *Chronomancer {
	_, spells := coac.SimData()
	c := &Chronomancer{g: g, spec: spec, spells: spells, known: map[int]bool{}, values: map[[2]int]float64{}, chances: map[int]float64{}}
	for _, id := range g.Coac.LearnedSpells(spells) {
		c.known[id] = true
	}
	for _, id := range g.Coac.TalentSpells() {
		c.known[id] = true
	}
	g.PseudoStats.DamageDealtMultiplier *= c.tuning()
	// The generic player has a caster shoot its wand all fight, but any cast stops that
	// (Spell::SetCurrentCastedSpell), and the Chronomancer is always casting. Its spells still strike
	// with its weapons.
	g.EnableAutoAttacks(g, core.AutoAttackOptions{
		MainHand: g.WeaponFromMainHand(g.DefaultMeleeCritMultiplier()),
		Ranged:   g.WeaponFromRanged(g.DefaultMeleeCritMultiplier()),
	})
	return c
}

// The class's and each spec's tuning auras (AscensionClassTuningData.h), which every character of
// level 10 and over carries.
const classTuning = 887010

var specTuning = map[int]int{SpecInfinite: 887053, SpecArtificer: 887055, SpecTime: 887054}

// tuning is what the tuning auras multiply the damage done to creatures by
// (ASCENSION_MOD_PVE_DAMAGE_DONE_PCT, Unit::GetAscensionNormalTuningDamageMultiplier).
func (c *Chronomancer) tuning() float64 {
	mult := 1.0
	for _, id := range []int{classTuning, specTuning[c.spec]} {
		if s := c.spells.Spell(id); s != nil {
			mult *= 1 + s.ValueAt(s.Effects()[0], c.g.Coac.Level)/100
		}
	}
	return mult
}

// has says whether the character has the spell or talent, by any of its ranks.
func (c *Chronomancer) has(id int) bool {
	if c.known[id] || c.g.Coac.Learned(id) {
		return true
	}
	for _, rank := range c.spells.Chain(id) {
		if c.known[rank] {
			return true
		}
	}
	return false
}

// rank is the talent rank the character has of those given, 0 for none.
func (c *Chronomancer) rank(ids ...int) int {
	for _, id := range ids {
		if c.known[id] {
			return id
		}
	}
	return 0
}

// value is the value of the spell's effect i, with the character's modifiers.
func (c *Chronomancer) value(id, i int) float64 {
	key := [2]int{id, i}
	v, ok := c.values[key]
	if !ok {
		v = c.ability(c.spells.Spell(id)).Value(i)
		c.values[key] = v
	}
	return v
}

// duration is the spell's duration, with the character's modifiers.
func (c *Chronomancer) duration(id int) time.Duration {
	return length(c.ability(c.spells.Spell(id)))
}

// length is the spell's duration, with its modifiers.
func length(a *coac.Ability) time.Duration {
	return time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond
}

// chance is the talent's proc chance, 0 to 1, with the character's modifiers: its spell_proc row's,
// or the spell's own where the row has none.
func (c *Chronomancer) chance(id int) float64 {
	chance, ok := c.chances[id]
	if ok {
		return chance
	}
	a := c.ability(c.spells.Spell(id))
	base := float64(a.ProcChance)
	if row := c.spells.Proc(id); row != nil && row.Chance > 0 {
		base = float64(row.Chance)
	}
	chance = a.Mods.Apply(coac.SpellModChanceOfSuccess, base) / 100
	c.chances[id] = chance
	return chance
}

// Initialize registers the auras the Chronomancer's spells read, the spells, then what its hits do.
func (c *Chronomancer) Initialize(_ *generic.Generic) {
	c.registerProcs()
	c.registerInfinite()
	c.registerArtificer()
	c.registerTime()
	c.registerAbilities()
	c.registerEvents()
	c.registerLocks()
}

func (c *Chronomancer) Reset(_ *core.Simulation) {
	for _, p := range c.periodics {
		p.reset()
	}
	c.resetProcs()
	c.resetInfinite()
	c.resetArtificer()
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = func() map[int]coac.TalentStatus {
	out := map[int]coac.TalentStatus{}
	for spec, table := range specCoverage {
		out[spec] = generic.SpecStatus(spec, withClassTree(table))
	}
	return out
}()

func (c *Chronomancer) TalentStatus(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[c.spec](t, spell)
}

// buildEach registers each spell the character can cast that has a builder, by its first rank.
func (c *Chronomancer) buildEach(builders map[int]func(*coac.Ability)) {
	for _, id := range c.g.Coac.LearnedSpells(c.spells) {
		if build := builders[c.spells.FirstRank(id)]; build != nil {
			build(c.ability(c.spells.Spell(id)))
		}
	}
}

// enemies are the spell's target and up to max-1 others (every other for 0).
func (c *Chronomancer) enemies(target *core.Unit, max int) []*core.Unit {
	out := []*core.Unit{target}
	for _, u := range c.g.Env.Encounter.TargetUnits {
		if max > 0 && len(out) >= max {
			break
		}
		if u != target {
			out = append(out, u)
		}
	}
	return out
}
