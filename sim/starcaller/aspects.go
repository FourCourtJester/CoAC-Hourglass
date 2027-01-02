package starcaller

import (
	"math"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The Aspects: one is up at a time, until another takes its place. Aspect of the Stars, Warden,
// Huntress and Cosmos proc from attacks (Aspect in AscensionStarcaller.cpp), Moonwell and Goddess
// change what a consumed star gives (stars.go).
type aspects struct {
	// The Aspects the character has, by their first rank, and the one it starts a fight in.
	aspect   map[int]*core.Aura
	starts   int
	flare    *core.Spell
	echo     map[int]*core.Spell
	starfall *core.Aura
}

// The Aspects' first ranks, in the order the server looks for one that procs, then those that don't.
var aspectRanks = []int{aspectWarden, aspectHuntress, aspectCosmos, aspectStarsRank1, aspectMoonwell, aspectGoddess}

// startingAspects are the Aspects each spec fights in, the first that it has: the one its own talents
// are about, else Aspect of the Stars. An Aspect switched on in the planner comes before them.
var startingAspects = map[int][]int{
	SpecSentinel:   {aspectHuntress, aspectStarsRank1},
	SpecWarden:     {aspectWarden, aspectStarsRank1},
	SpecMoonGuard:  {aspectStarsRank1},
	SpecMoonPriest: {aspectMoonwell, aspectStarsRank1},
}

func (c *Starcaller) registerAspects() {
	c.aspect = map[int]*core.Aura{}
	c.echo = map[int]*core.Spell{}
	for _, id := range c.g.Coac.LearnedSpells(c.spells) {
		first := c.spells.FirstRank(id)
		for _, aspect := range aspectRanks {
			if first == aspect {
				c.registerAspect(c.ability(c.spells.Spell(id)), first)
			}
		}
	}
	var starts []int
	for _, b := range c.g.Coac.ClassBuffs {
		starts = append(starts, c.spells.FirstRank(b.ID))
	}
	for _, id := range append(starts, startingAspects[c.spec]...) {
		if c.aspect[id] != nil {
			c.starts = id
			break
		}
	}
	if c.aspect[aspectStarsRank1] != nil {
		a := c.ability(c.spells.Spell(starFlare))
		config := triggered(c.hitSpell(a, a))
		// The Aspect's own value is the flare's, as its base (Copy), before the flare's stat terms.
		base := c.value(aspectStars, 1)
		n := 1
		if c.has(willOfElune) {
			n += 2
		}
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			for _, t := range c.enemies(target, n) {
				landed, _, _ := hit(sim, spell, a, t, a.ModValue(0, base+c.statTerms(spell, a, 0)), 1)
				if landed && c.starfall != nil {
					stack(sim, c.starfall)
				}
			}
		}
		c.flare = c.g.RegisterSpell(config)
		if c.has(continualStarfall) {
			c.starfall = c.hasteStacks("Continual Starfall", starfallHaste, c.value(starfallHaste, 0))
		}
	}
	if c.aspect[aspectWarden] != nil {
		c.echo[aspectWarden] = c.copySpell(wardenEcho)
		// A swing isn't raised by Astral Blade's debuff, but its copies are.
		c.echo[aspectWarden].Flags &^= core.SpellFlagIgnoreTargetModifiers
	}
}

// registerAspect is one of the Aspects, which ends the one that was up.
func (c *Starcaller) registerAspect(a *coac.Ability, first int) {
	aura := c.g.RegisterAura(core.Aura{Label: a.SpellName, ActionID: a.ActionID(), Duration: core.NeverExpires})
	if first == aspectHuntress && c.has(huntersSight) {
		aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, hitChance(huntressHit)) })
		aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, hitChance(-huntressHit)) })
	}
	if first == aspectGoddess {
		// Its spells and abilities can't miss.
		aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, hitChance(neverMiss)) })
		aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, hitChance(-neverMiss)) })
	}
	c.aspect[first] = aura
	config := c.utility(a)
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return !aura.IsActive() }
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.takeAspect(sim, first) }
	c.g.RegisterSpell(config)
}

// huntressHit is the hit chance Hunter's Sight gives under Aspect of the Huntress, in percent (Coalesce
// Mana 561096, whose amounts the server sets).
const huntressHit = 3.0

// neverMiss is more hit chance than any target takes away, in percent.
const neverMiss = 100.0

func (c *Starcaller) takeAspect(sim *core.Simulation, first int) {
	for _, id := range aspectRanks {
		if id != first && up(c.aspect[id]) {
			c.aspect[id].Deactivate(sim)
		}
	}
	c.aspect[first].Activate(sim)
}

func (c *Starcaller) resetAspects(sim *core.Simulation) {
	if c.starts != 0 {
		c.takeAspect(sim, c.starts)
	}
}

func (c *Starcaller) aspectUp(first int) bool { return up(c.aspect[first]) }

// aspectShare is the share of an attack that the Aspect's copy is, 0 to 1: its first value, which the
// server takes as a whole percent (Amount).
func (c *Starcaller) aspectShare(first int) float64 {
	return math.Floor(max(0, c.value(first, 0))) / 100
}

// procAspect is the Aspect that's up on a hit of the character's: its auto attacks, and for Aspect of
// the Cosmos any melee or ranged attack.
func (c *Starcaller) procAspect(sim *core.Simulation, target *core.Unit, amount float64, auto bool) {
	switch {
	case auto && c.aspectUp(aspectWarden):
		if !sim.Proc(c.chance(aspectWarden)+c.scatteringChance(), "Aspect of the Warden") {
			return
		}
		c.addStars(sim, target, 1)
		// Each strike is the Aspect's share of the attack, which Aspect Mastery and Moonblessed Aspects
		// raise, and Moontouched Weapons adds to it after.
		amount *= c.aspectShare(aspectWarden)
		if c.has(moontouchedWeapons) {
			amount += c.g.MaxMana() / 100
		}
		for i := 0; i < 3; i++ {
			c.copyStrike(sim, c.echo[aspectWarden], target, amount)
		}
	case auto && c.aspectUp(aspectHuntress):
		// The Huntress's copy (805357) drains the target's mana and deals no damage.
		if sim.Proc(c.chance(aspectHuntress), "Aspect of the Huntress") {
			c.addStars(sim, target, 1)
		}
	case c.aspectUp(aspectCosmos):
		if sim.Proc(c.chance(aspectCosmos), "Aspect of the Cosmos") {
			c.addStars(sim, target, 1)
		}
	case auto && c.aspectUp(aspectStarsRank1):
		if sim.Proc(c.chance(aspectStars), "Aspect of the Stars") {
			c.addStars(sim, target, 1)
			c.flare.Cast(sim, target)
		}
	}
}
