// Package templar is the Templar's code on the generic player (coac/generic): the class tree, which its
// specs share, and the specs. The data plays the spells it can alone; this plays the rest, as the
// server's scripts do (AscensionTemplar*.cpp; see each spec's notes in docs, crusader-notes.md first).
package templar

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Templar's class and its specs, by ID.
const (
	ClassTemplar   = 19
	SpecOathkeeper = 22
	SpecZealot     = 23
	SpecCrusader   = 24

	familyTemplar = 25
)

func RegisterAll() {
	for _, spec := range []int{SpecOathkeeper, SpecZealot, SpecCrusader} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newTemplar(g, spec) })
	}
}

// Templar is a Templar of any spec. Everything is gated on the talents and spells the character has, so
// the specs share one type: a spec's own spells are nil for the others.
type Templar struct {
	g      *generic.Generic
	spec   int
	spells *coac.SpellData
	// The spells the character can cast and its talents' spells, by ID.
	known map[int]bool
	// What value and chance worked out, which a fight asks for at every hit.
	values  map[[2]int]float64
	chances map[int]float64
	// The spells the character casts, by their first rank.
	casts map[int]*core.Spell
	// The data behind each of the class's sim spells, for what a hit of it brings.
	data map[*core.Spell]*coac.Ability
	// The sim spells the character casts itself, rather than another spell.
	byHand map[*core.Spell]bool
	// Every damage over time spell, to start each fight with none ticking.
	periodics []*periodic
	// Every Energy the talents give, as one line of the results.
	energy *core.ResourceMetrics

	oaths
	class
	crusader
	zealot
	oathkeeper
}

// newTemplar puts what the generic player doesn't read onto the character, before its stats are worked
// out.
func newTemplar(g *generic.Generic, spec int) *Templar {
	_, spells := coac.SimData()
	t := &Templar{
		g: g, spec: spec, spells: spells,
		known: map[int]bool{}, values: map[[2]int]float64{}, chances: map[int]float64{},
		casts: map[int]*core.Spell{}, data: map[*core.Spell]*coac.Ability{}, byHand: map[*core.Spell]bool{},
	}
	for _, id := range g.Coac.LearnedSpells(spells) {
		t.known[id] = true
	}
	for _, id := range g.Coac.TalentSpells() {
		t.known[id] = true
	}
	t.energyBar()
	if t.has(devotion) {
		// Devotion of Khaz'goroth's haste is an aura the server keeps on the whole raid (567572).
		g.PseudoStats.MeleeSpeedMultiplier *= 1 + t.value(devotionHaste, 0)/100
	}
	if t.has(lightsChosen) {
		g.AddStatDependency(stats.Intellect, stats.SpellPenetration, t.value(lightsChosen, 2)/100)
	}
	if id := t.rank(aggramarsRage2, aggramarsRage1); id != 0 {
		// The character sheet counts Aggramar's Rage for every attack. The server has it for Holy ones alone,
		// auto attacks and Physical spells left out, so hitSpell adds it there.
		g.AddStats(critChance(-t.value(id, 0)))
	}
	return t
}

// energyBar sets the character's most Energy (Sturdy) and how fast it comes back (Spiritual).
func (t *Templar) energyBar() {
	pace, most := t.g.EnergyTickMultiplier, 100.0
	if id := t.rank(sturdy2, sturdy1); id != 0 {
		most *= 1 + t.value(id, 1)/100
	}
	t.g.EnableEnergyBar(most)
	if t.has(spiritual) {
		pace *= 1 + t.value(spiritual, 0)/100
	}
	t.g.EnergyTickMultiplier = pace
}

// has says whether the character has the spell or talent, by any of its ranks.
func (t *Templar) has(id int) bool {
	if t.known[id] || t.g.Coac.Learned(id) {
		return true
	}
	for _, rank := range t.spells.Chain(id) {
		if t.known[rank] {
			return true
		}
	}
	return false
}

// rank is the talent rank the character has of those given, 0 for none.
func (t *Templar) rank(ids ...int) int {
	for _, id := range ids {
		if t.known[id] {
			return id
		}
	}
	return 0
}

// ability is the spell as the character casts it.
func (t *Templar) ability(id int) *coac.Ability {
	a := t.g.AbilityOf(t.spells.Spell(id))
	if a.SpellFamilyName == familyTemplar {
		// The tooltips' coefficients are all in the server's scripts (TemplarCoefficients).
		a.Tooltip = nil
	}
	return a
}

// first is the first rank of the ability's spell.
func (t *Templar) first(a *coac.Ability) int { return t.spells.FirstRank(a.ID) }

// value is the value of the spell's effect i, with the character's modifiers.
func (t *Templar) value(id, i int) float64 {
	key := [2]int{id, i}
	v, ok := t.values[key]
	if !ok {
		v = t.ability(id).Value(i)
		t.values[key] = v
	}
	return v
}

// whole is the value as the server keeps it on an aura: a whole number, its fraction dropped.
func (t *Templar) whole(id, i int) float64 { return math.Trunc(t.value(id, i) + 1e-6) }

// duration is the spell's duration, with the character's modifiers.
func (t *Templar) duration(id int) time.Duration { return length(t.ability(id)) }

// length is the spell's duration, with its modifiers, or forever for a spell that stays up.
func length(a *coac.Ability) time.Duration {
	if a.DurationMs() < 0 {
		return core.NeverExpires
	}
	return time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond
}

// chance is the talent's proc chance, 0 to 1, with the character's modifiers: its spell_proc row's, or
// the spell's own where the row has none.
func (t *Templar) chance(id int) float64 {
	chance, ok := t.chances[id]
	if !ok {
		a := t.ability(id)
		base := float64(a.ProcChance)
		if row := t.spells.Proc(id); row != nil && row.Chance > 0 {
			base = row.Chance
		}
		chance = a.Mods.Apply(coac.SpellModChanceOfSuccess, base) / 100
		t.chances[id] = chance
	}
	return chance
}

// rolls rolls the talent's chance, for a character that has it.
func (t *Templar) rolls(sim *core.Simulation, id int) bool {
	return t.has(id) && sim.Proc(t.chance(id), t.spells.Spell(id).SpellName)
}

// Initialize registers the auras the Templar's spells read, the spells, then what its hits do.
func (t *Templar) Initialize(_ *generic.Generic) {
	t.energy = t.g.NewEnergyMetrics(core.ActionID{SpellID: oathChain})
	t.registerOaths()
	t.registerClass()
	t.registerCrusader()
	t.registerZealot()
	t.registerOathkeeper()
	t.registerAbilities()
	t.registerEvents()
}

func (t *Templar) Reset(_ *core.Simulation) {
	for _, p := range t.periodics {
		p.reset()
	}
	t.resetClass()
	t.resetCrusader()
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = func() map[int]coac.TalentStatus {
	out := map[int]coac.TalentStatus{}
	for spec, table := range specCoverage {
		out[spec] = generic.SpecStatus(spec, withClassTree(table))
	}
	return out
}()

func (t *Templar) TalentStatus(talent *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[t.spec](talent, spell)
}

// registerAbilities registers each spell the character can cast that has a builder, by its first rank.
func (t *Templar) registerAbilities() {
	builders := t.builders()
	for _, id := range t.g.Coac.LearnedSpells(t.spells) {
		first := t.spells.FirstRank(id)
		if build := builders[first]; build != nil {
			t.casts[first] = build(t.ability(id))
		}
	}
}

// enemies are the spell's target and up to most-1 others (every other for 0).
func (t *Templar) enemies(target *core.Unit, most int) []*core.Unit {
	out := []*core.Unit{target}
	for _, u := range t.g.Env.Encounter.TargetUnits {
		if most > 0 && len(out) >= most {
			break
		}
		if u != target {
			out = append(out, u)
		}
	}
	return out
}
