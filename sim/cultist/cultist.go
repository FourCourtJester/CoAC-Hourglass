// Package cultist is the Cultist's code on the generic player (coac/generic): the class tree and
// Insanity, which its specs share, and the specs: Corruption, Godblade, Dreadnought and Heretic. The
// data plays the spells it can alone; this plays the rest, as the server's scripts do
// (AscensionCultist*.cpp; see each spec's notes in docs, corruption-notes.md first).
package cultist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Cultist's class and the specs played here, by ID.
const (
	ClassCultist    = 25
	SpecHeretic     = 40
	SpecCorruption  = 41
	SpecGodblade    = 42
	SpecDreadnought = 96

	familyCultist = 31
)

func RegisterAll() {
	for _, spec := range []int{SpecCorruption, SpecGodblade, SpecDreadnought, SpecHeretic} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec {
			c := newCultist(g, spec)
			if spec == SpecHeretic {
				c.swingWeapons()
			}
			return c
		})
	}
}

// Cultist is a Cultist of any spec. Everything is gated on the talents and spells the character has,
// so the specs share one type: a spec's own spells are nil for the others.
type Cultist struct {
	g      *generic.Generic
	spec   int
	spells *coac.SpellData
	// The spells the character can cast and its talents' spells, by ID.
	known map[int]bool
	// What value and chance worked out, which a fight asks for at every hit.
	values  map[[2]int]float64
	chances map[int]float64
	// Every spell the character has registered, for the auras that change them all.
	registered []*core.Spell

	insanity
	abilities
	summons
	procs
	godblade
	dreadnought
	heretic
}

// newCultist puts the passives the generic player doesn't read onto the character, before its stats
// are worked out.
func newCultist(g *generic.Generic, spec int) *Cultist {
	_, spells := coac.SimData()
	c := &Cultist{g: g, spec: spec, spells: spells, known: map[int]bool{}, values: map[[2]int]float64{}, chances: map[int]float64{}}
	for _, id := range g.Coac.LearnedSpells(spells) {
		c.known[id] = true
	}
	for _, id := range g.Coac.TalentSpells() {
		c.known[id] = true
	}

	g.PseudoStats.DamageDealtMultiplier *= c.tuning()
	if c.has(voidStrength) {
		// MOD_SPELL_DAMAGE_OF_STAT_PERCENT of Strength, for Shadow alone: every spell it has is Shadow.
		g.AddStatDependency(stats.Strength, stats.SpellPower, c.value(voidStrength, 2)/100)
	}
	if c.has(eyeOfNzoth) {
		// Its crit chance is the tentacles' alone (ASCENSION_APPLY_AURA_TO_SUMMONS), but the character
		// data counts it as the player's. Take it back off; the tentacles add it themselves.
		crit := c.value(eyeOfNzoth, 0) * core.CritRatingPerCritChance
		g.AddStats(stats.Stats{stats.MeleeCrit: -crit, stats.SpellCrit: -crit})
	}
	c.dreadnoughtPassives()
	c.hereticPassives()
	return c
}

// The class's and each spec's tuning auras (AscensionClassTuningData.h), which every character of
// level 10 and over carries.
const classTuning = 887013

var specTuning = map[int]int{SpecGodblade: 887062, SpecCorruption: 887063, SpecDreadnought: 887064, SpecHeretic: 887065}

// tuning is what the tuning auras multiply the damage done to creatures by
// (ASCENSION_MOD_PVE_DAMAGE_DONE_PCT, Unit::GetAscensionNormalTuningDamageMultiplier).
func (c *Cultist) tuning() float64 {
	mult := 1.0
	for _, id := range []int{classTuning, specTuning[c.spec]} {
		if s := c.spells.Spell(id); s != nil {
			mult *= 1 + s.ValueAt(s.Effects()[0], c.g.Coac.Level)/100
		}
	}
	return mult
}

// has says whether the character has the spell or talent, by any of its ranks.
func (c *Cultist) has(id int) bool {
	if c.known[id] {
		return true
	}
	if c.g.Coac.Learned(id) {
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
func (c *Cultist) rank(ids ...int) int {
	for _, id := range ids {
		if c.known[id] {
			return id
		}
	}
	return 0
}

// value is the value of the spell's effect i, with the character's modifiers.
func (c *Cultist) value(id, i int) float64 {
	key := [2]int{id, i}
	v, ok := c.values[key]
	if !ok {
		v = c.ability(c.spells.Spell(id)).Value(i)
		c.values[key] = v
	}
	return v
}

// duration is the spell's duration, with the character's modifiers.
func (c *Cultist) duration(id int) time.Duration {
	a := c.ability(c.spells.Spell(id))
	return time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond
}

// chance is the spell's proc chance, 0 to 1, with the character's modifiers: the spell's own, which
// the server's script rolls (AscensionCultist::Chance) in place of its spell_proc row's.
func (c *Cultist) chance(id int) float64 {
	chance, ok := c.chances[id]
	if ok {
		return chance
	}
	a := c.ability(c.spells.Spell(id))
	chance = a.Mods.Apply(coac.SpellModChanceOfSuccess, float64(a.ProcChance)) / 100
	c.chances[id] = chance
	return chance
}

// Initialize registers the Cultist's spells, then the auras they read, then what its hits do.
func (c *Cultist) Initialize(g *generic.Generic) {
	g.OnSpellRegistered(func(spell *core.Spell) { c.registered = append(c.registered, spell) })
	c.registerInsanity()
	c.registerProcAuras()
	c.registerSummons()
	c.registerAbilities()
	c.registerGodblade()
	c.registerDreadnought()
	c.registerHeretic()
	c.registerDeepSecrets()
	c.registerEvents()
}

func (c *Cultist) Reset(_ *core.Simulation) {
	c.inEvent = false
	c.resetSummons()
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = func() map[int]coac.TalentStatus {
	out := map[int]coac.TalentStatus{}
	for spec, table := range specCoverage {
		out[spec] = generic.SpecStatus(spec, withClassTree(table))
	}
	return out
}()

func (c *Cultist) TalentStatus(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[c.spec](t, spell)
}

// buildEach registers each spell the character can cast that has a builder, by its first rank.
func (c *Cultist) buildEach(builders map[int]func(*coac.Ability)) {
	for _, id := range c.g.Coac.LearnedSpells(c.spells) {
		if build := builders[c.spells.FirstRank(id)]; build != nil {
			build(c.ability(c.spells.Spell(id)))
		}
	}
}

// enemies are the spell's target and up to max-1 others (every other for 0).
func (c *Cultist) enemies(target *core.Unit, max int) []*core.Unit {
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
