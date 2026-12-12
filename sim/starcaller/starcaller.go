// Package starcaller is the Starcaller's code on the generic player (coac/generic): the class tree,
// which its specs share, and the specs. The data plays the spells it can alone; this plays the rest,
// as the server's scripts do (AscensionStarcaller*.cpp; see each spec's notes in docs,
// sentinel-notes.md first).
package starcaller

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The Starcaller's class and its specs, by ID.
const (
	ClassStarcaller = 26
	SpecSentinel    = 44
	SpecWarden      = 45
	SpecMoonGuard   = 100
	SpecMoonPriest  = 43

	familyStarcaller = 32
)

func RegisterAll() {
	for _, spec := range []int{SpecSentinel, SpecWarden, SpecMoonGuard, SpecMoonPriest} {
		spec := spec
		generic.RegisterSpec(spec, func(g *generic.Generic) generic.Spec { return newStarcaller(g, spec) })
	}
}

// Starcaller is a Starcaller of any spec. Everything is gated on the talents and spells the
// character has, so the specs share one type: a spec's own spells are nil for the others.
type Starcaller struct {
	g      *generic.Generic
	spec   int
	spells *coac.SpellData
	// The spells the character can cast and its talents' spells, by ID.
	known map[int]bool
	// What value and chance worked out, which a fight asks for at every hit.
	values  map[[2]int]float64
	chances map[int]float64
	// The spells the character casts, by their first rank, for what shortens their cooldowns.
	casts map[int]*core.Spell
	// Every damage over time spell, to start each fight with none ticking.
	periodics []*periodic
	// nested is the server's State.event: what a hit or a proc casts on the spot procs nothing more.
	nested bool

	abilities
	stars
	aspects
	phases
	sentinel
	warden
	moonGuard
	moonPriest
}

// newStarcaller puts the passives the generic player doesn't read onto the character, before its
// stats are worked out.
func newStarcaller(g *generic.Generic, spec int) *Starcaller {
	_, spells := coac.SimData()
	c := &Starcaller{
		g: g, spec: spec, spells: spells,
		known: map[int]bool{}, values: map[[2]int]float64{}, chances: map[int]float64{}, casts: map[int]*core.Spell{},
	}
	for _, id := range g.Coac.LearnedSpells(spells) {
		c.known[id] = true
	}
	for _, id := range g.Coac.TalentSpells() {
		c.known[id] = true
	}
	g.PseudoStats.DamageDealtMultiplier *= c.tuning()
	if !c.shoots() {
		c.swingWeapons()
	}
	c.attackSpeed()
	c.sentinelPassives()
	c.wardenPassives()
	c.moonGuardPassives()
	return c
}

// shoots says whether the spec stands back and fires its bow, rather than swings its weapons: those
// whose rotation has Auto Shot.
func (c *Starcaller) shoots() bool { return c.spec == SpecSentinel || c.spec == SpecMoonPriest }

// swingWeapons has Warden and Moon Guard fight with their weapons. Their main stat is Intellect,
// which the generic player reads as a spec that stands back.
func (c *Starcaller) swingWeapons() {
	c.g.EnableAutoAttacks(c.g, core.AutoAttackOptions{
		MainHand:       c.g.WeaponFromMainHand(c.g.DefaultMeleeCritMultiplier()),
		OffHand:        c.g.WeaponFromOffHand(c.g.DefaultMeleeCritMultiplier()),
		AutoSwingMelee: true,
	})
}

// attackSpeed counts the passives' attack speed that the character sheet doesn't: what speeds both melee
// and ranged attacks (MOD_MELEE_RANGED_HASTE) is melee haste alone to it, and it has no attack speed
// (MOD_ATTACKSPEED, Vengeful Inspiration's).
func (c *Starcaller) attackSpeed() {
	speeds := &c.g.PseudoStats
	for _, id := range c.g.Coac.TalentSpells() {
		s := c.spells.Spell(id)
		if s == nil || s.DurationMs() >= 0 {
			continue
		}
		for _, e := range s.Effects() {
			mult := 1 + float64(e.Value())/100
			switch e.Aura {
			case coac.AuraModMeleeRangedHaste:
				speeds.RangedSpeedMultiplier *= mult
			case coac.AuraModAttackspeed:
				speeds.MeleeSpeedMultiplier *= mult
			}
		}
	}
}

// The class's and each spec's tuning auras (AscensionClassTuningData.h), which every character of
// level 10 and over carries.
const classTuning = 887014

var specTuning = map[int]int{SpecMoonGuard: 887066, SpecSentinel: 887067, SpecMoonPriest: 887068, SpecWarden: 887069}

// tuning is what the tuning auras multiply the damage done to creatures by
// (ASCENSION_MOD_PVE_DAMAGE_DONE_PCT, Unit::GetAscensionNormalTuningDamageMultiplier).
func (c *Starcaller) tuning() float64 {
	mult := 1.0
	for _, id := range []int{classTuning, specTuning[c.spec]} {
		if s := c.spells.Spell(id); s != nil {
			mult *= 1 + s.ValueAt(s.Effects()[0], c.g.Coac.Level)/100
		}
	}
	return mult
}

// has says whether the character has the spell or talent, by any of its ranks.
func (c *Starcaller) has(id int) bool {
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
func (c *Starcaller) rank(ids ...int) int {
	for _, id := range ids {
		if c.known[id] {
			return id
		}
	}
	return 0
}

// value is the value of the spell's effect i, with the character's modifiers.
func (c *Starcaller) value(id, i int) float64 {
	key := [2]int{id, i}
	v, ok := c.values[key]
	if !ok {
		v = c.ability(c.spells.Spell(id)).Value(i)
		c.values[key] = v
	}
	return v
}

// duration is the spell's duration, with the character's modifiers.
func (c *Starcaller) duration(id int) time.Duration { return length(c.ability(c.spells.Spell(id))) }

// length is the spell's duration, with its modifiers, or forever for a spell that stays up.
func length(a *coac.Ability) time.Duration {
	if a.DurationMs() < 0 {
		return core.NeverExpires
	}
	return time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond
}

// chance is the spell's own proc chance, 0 to 1, with the character's modifiers, which is the one the
// server's scripts roll (Chance in AscensionStarcaller.cpp).
func (c *Starcaller) chance(id int) float64 {
	chance, ok := c.chances[id]
	if !ok {
		a := c.ability(c.spells.Spell(id))
		chance = a.Mods.Apply(coac.SpellModChanceOfSuccess, float64(a.ProcChance)) / 100
		c.chances[id] = chance
	}
	return chance
}

// Initialize registers the auras the Starcaller's spells read, the spells, then what its hits do.
func (c *Starcaller) Initialize(_ *generic.Generic) {
	c.registerStars()
	c.registerAspects()
	c.registerPhases()
	c.registerSentinel()
	c.registerWarden()
	c.registerMoonGuard()
	c.registerMoonPriest()
	c.registerAbilities()
	c.registerEvents()
}

func (c *Starcaller) Reset(sim *core.Simulation) {
	c.nested = false
	for _, p := range c.periodics {
		p.reset()
	}
	c.resetStars()
	c.resetAspects(sim)
	c.resetPhases(sim)
	c.resetSentinel()
	c.resetWarden()
}

// talentStatuses are how the sim plays each spec's talents.
var talentStatuses = func() map[int]coac.TalentStatus {
	out := map[int]coac.TalentStatus{}
	for spec, table := range specCoverage {
		out[spec] = generic.SpecStatus(spec, withClassTree(table))
	}
	return out
}()

func (c *Starcaller) TalentStatus(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return talentStatuses[c.spec](t, spell)
}

// buildEach registers each spell the character can cast that has a builder, by its first rank.
func (c *Starcaller) buildEach(builders map[int]func(*coac.Ability) *core.Spell) {
	for _, id := range c.g.Coac.LearnedSpells(c.spells) {
		first := c.spells.FirstRank(id)
		if build := builders[first]; build != nil {
			c.casts[first] = build(c.ability(c.spells.Spell(id)))
		}
	}
}

// enemies are the spell's target and up to max-1 others (every other for 0).
func (c *Starcaller) enemies(target *core.Unit, max int) []*core.Unit {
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
