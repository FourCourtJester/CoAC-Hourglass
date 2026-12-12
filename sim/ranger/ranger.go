// Package ranger is the Ranger's code on the generic player (coac/generic): the class tree, which its
// specs share, and the specs. The data plays the spells it can alone; this plays the rest, as the
// server's scripts do (AscensionRanger*.cpp and the Ranger's part of AscensionClassMechanics.cpp; see
// each spec's notes in docs, archery-notes.md first).
package ranger

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The Ranger's class and its specs, by ID.
const (
	ClassRanger    = 21
	SpecArchery    = 28
	SpecFarstrider = 29
	SpecBrigand    = 30

	familyRanger = 27
)

func RegisterAll() {
	for _, spec := range []int{SpecArchery, SpecFarstrider, SpecBrigand} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newRanger(g, spec) })
	}
}

// Ranger is a Ranger of any spec. Everything is gated on the talents and spells the character has, so
// the specs share one type: a spec's own spells are nil for the others.
type Ranger struct {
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
	// Every damage over time spell, to start each fight with none ticking.
	periodics []*periodic

	weapons
	advantage
	elusion
	coatings
	quivers
	dots
	archery
	brigand
	farstrider
}

// newRanger puts what the generic player doesn't read onto the character, before its stats are worked out.
func newRanger(g *generic.Generic, spec int) *Ranger {
	_, spells := coac.SimData()
	r := &Ranger{
		g: g, spec: spec, spells: spells,
		known: map[int]bool{}, values: map[[2]int]float64{}, chances: map[int]float64{}, casts: map[int]*core.Spell{},
	}
	for _, id := range g.Coac.LearnedSpells(spells) {
		r.known[id] = true
	}
	for _, id := range g.Coac.TalentSpells() {
		r.known[id] = true
	}
	r.weapons = weaponsOf(coac.WieldedIn(g.Coac.Gear))
	r.focus()
	r.brigandPassives()
	return r
}

// focus sets the character's most Focus and how fast it comes back: a talent adds to the first, and
// others are a percent of the second (MOD_POWER_REGEN_PERCENT).
func (r *Ranger) focus() {
	pace := r.g.EnergyTickMultiplier
	most := 100.0
	if r.has(enduranceTraining) {
		most += r.value(enduranceTraining, 0)
	}
	r.maxFocus = most
	r.g.EnableEnergyBar(most)
	if id := r.rank(banditry2, banditry1); id != 0 {
		pace *= 1 + r.value(id, 1)/100
	}
	if id := r.rank(cunning2, cunning1); id != 0 {
		pace *= 1 + r.value(id, 0)/100
	}
	r.g.EnergyTickMultiplier = pace
}

// weapons are what the spells and talents ask of the weapons in hand.
type weapons struct {
	dagger, polearm, offHand bool
}

// Weapon subclasses, as the items have them.
const (
	subclassPolearm = 6
	subclassDagger  = 15
)

func weaponsOf(w coac.Wielded) weapons {
	is := func(item *coac.ItemData, subclass int) bool {
		return item != nil && item.Class == 2 && item.Subclass == subclass
	}
	return weapons{
		dagger:  is(w.MainHand, subclassDagger) || is(w.OffHand, subclassDagger),
		polearm: is(w.MainHand, subclassPolearm),
		offHand: w.OffHand != nil && w.OffHand.Class == 2,
	}
}

// has says whether the character has the spell or talent, by any of its ranks.
func (r *Ranger) has(id int) bool {
	if r.known[id] || r.g.Coac.Learned(id) {
		return true
	}
	for _, rank := range r.spells.Chain(id) {
		if r.known[rank] {
			return true
		}
	}
	return false
}

// rank is the talent rank the character has of those given, 0 for none.
func (r *Ranger) rank(ids ...int) int {
	for _, id := range ids {
		if r.known[id] {
			return id
		}
	}
	return 0
}

// ability is the spell as the character casts it.
func (r *Ranger) ability(id int) *coac.Ability {
	a := r.g.AbilityOf(r.spells.Spell(id))
	if a.SpellFamilyName == familyRanger {
		a.Tooltip = nil
	}
	return a
}

// value is the value of the spell's effect i, with the character's modifiers.
func (r *Ranger) value(id, i int) float64 {
	key := [2]int{id, i}
	v, ok := r.values[key]
	if !ok {
		v = r.ability(id).Value(i)
		r.values[key] = v
	}
	return v
}

// duration is the spell's duration, with the character's modifiers.
func (r *Ranger) duration(id int) time.Duration { return length(r.ability(id)) }

// length is the spell's duration, with its modifiers, or forever for a spell that stays up.
func length(a *coac.Ability) time.Duration {
	if a.DurationMs() < 0 {
		return core.NeverExpires
	}
	return time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond
}

// chance is the talent's proc chance, 0 to 1, with the character's modifiers: its spell_proc row's, or
// the spell's own where the row has none.
func (r *Ranger) chance(id int) float64 {
	chance, ok := r.chances[id]
	if !ok {
		a := r.ability(id)
		base := float64(a.ProcChance)
		if row := r.spells.Proc(id); row != nil && row.Chance > 0 {
			base = float64(row.Chance)
		}
		chance = a.Mods.Apply(coac.SpellModChanceOfSuccess, base) / 100
		r.chances[id] = chance
	}
	return chance
}

// Initialize registers the auras the Ranger's spells read, the spells, then what its hits do.
func (r *Ranger) Initialize(_ *generic.Generic) {
	r.registerAdvantage()
	r.registerElusion()
	r.registerDots()
	r.registerQuivers()
	r.registerArchery()
	r.registerBrigand()
	r.registerFarstrider()
	r.registerAbilities()
	r.registerCoatings()
	r.registerEvents()
}

func (r *Ranger) Reset(sim *core.Simulation) {
	for _, p := range r.periodics {
		p.reset()
	}
	r.resetElusion(sim)
	r.resetQuivers(sim)
	r.resetArchery()
	r.resetFarstrider()
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = func() map[int]coac.TalentStatus {
	out := map[int]coac.TalentStatus{}
	for spec, table := range specCoverage {
		out[spec] = generic.SpecStatus(spec, withClassTree(table))
	}
	return out
}()

func (r *Ranger) TalentStatus(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[r.spec](t, spell)
}

// buildEach registers each spell the character can cast that has a builder, by its first rank.
func (r *Ranger) buildEach(builders map[int]func(*coac.Ability) *core.Spell) {
	for _, id := range r.g.Coac.LearnedSpells(r.spells) {
		first := r.spells.FirstRank(id)
		if build := builders[first]; build != nil {
			r.casts[first] = build(r.ability(id))
		}
	}
}

// enemies are the spell's target and up to max-1 others (every other for 0).
func (r *Ranger) enemies(target *core.Unit, max int) []*core.Unit {
	out := []*core.Unit{target}
	for _, u := range r.g.Env.Encounter.TargetUnits {
		if max > 0 && len(out) >= max {
			break
		}
		if u != target {
			out = append(out, u)
		}
	}
	return out
}
