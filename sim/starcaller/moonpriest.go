package starcaller

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Moon Priest: the healer, for the damage it deals between heals. It shoots, and its Lunar spells spend
// Lunar Phases. The sim measures no healing, so what heals bring isn't counted.
type moonPriest struct {
	// Cycle of the Moon's two phases.
	fullMoon, newMoon *core.Aura
	waters            *core.Aura
	form              *core.Aura
	gazingReady       time.Duration
}

func (c *Starcaller) registerMoonPriest() {
	if c.has(cycleOfTheMoon) {
		c.fullMoon = c.critBuff("Full Moon", fullMoon, c.value(fullMoon, 1))
		c.newMoon = c.buff("New Moon", newMoon)
		c.g.RegisterResetEffect(func(sim *core.Simulation) {
			full := false
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:          c.fullMoon.Duration,
				TickImmediately: true,
				OnAction: func(sim *core.Simulation) {
					if full = !full; full {
						c.newMoon.Deactivate(sim)
						c.fullMoon.Activate(sim)
					} else {
						c.fullMoon.Deactivate(sim)
						c.newMoon.Activate(sim)
					}
				},
			})
		})
	}
	if c.has(rampagingWaters) {
		c.waters = c.g.RegisterAura(core.Aura{
			Label: "Rampaging Waters", ActionID: core.ActionID{SpellID: rampagingWatersBuff},
			Duration: c.duration(rampagingWatersBuff), MaxStacks: int32(c.spells.Spell(rampagingWatersBuff).StackAmount),
			OnStacksChange: func(_ *core.Aura, sim *core.Simulation, from, to int32) {
				c.g.AddStatsDynamic(sim, critChance(float64(to-from)))
			},
		})
	}
	if c.has(rapidCycle) && c.eclipse != nil {
		// Each Lunar Phase speeds the bow.
		each := c.value(rapidCycle, 0) / 100
		onStacks(c.g.Resource.Aura, func(sim *core.Simulation, from, to int32) {
			c.g.MultiplyRangedSpeed(sim, (1+each*float64(to))/(1+each*float64(from)))
		})
	}
	c.buildEach(map[int]func(*coac.Ability) *core.Spell{
		moonflow:      c.registerMoonflow,
		silverstream:  c.registerSilverstream,
		celestialForm: c.registerCelestialForm,
	})
	c.g.RegisterResetEffect(func(*core.Simulation) { c.gazingReady = 0 })
}

// critChance is pct more chance to crit with attacks and spells.
func critChance(pct float64) stats.Stats {
	return stats.Stats{
		stats.MeleeCrit: pct * core.CritRatingPerCritChance,
		stats.SpellCrit: pct * core.CritRatingPerCritChance,
	}
}

// critBuff is an aura on the character that gives it crit chance.
func (c *Starcaller) critBuff(label string, id int, pct float64) *core.Aura {
	aura := c.buff(label, id)
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, critChance(pct)) })
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { c.g.AddStatsDynamic(sim, critChance(-pct)) })
	return aura
}

// moonPriestProcs are what damage procs for Moon Priest.
func (c *Starcaller) moonPriestProcs(sim *core.Simulation, h dealtHit) {
	if h.crit && c.has(moonGazing) && c.eclipse != nil && sim.CurrentTime >= c.gazingReady {
		c.gazingReady = sim.CurrentTime + time.Second
		c.g.Resource.Add(sim, 1)
	}
	if up(c.newMoon) && sim.Proc(c.chance(newMoon), "New Moon") {
		c.addStars(sim, h.target, 1)
	}
	if c.has(blessedByTheStars) && !h.periodic && h.spell.ProcMask.Matches(core.ProcMaskRanged) && sim.Proc(c.chance(blessedByTheStars), "Blessed By The Stars") {
		c.addStars(sim, h.target, 1)
	}
	if h.star && c.waters != nil {
		stack(sim, c.waters)
	}
	if h.crit && !h.periodic && up(c.form) {
		for _, t := range c.enemies(h.target, celestialFormTargets) {
			c.addStars(sim, t, 1)
		}
	}
}

// celestialFormTargets is how many enemies a crit in Celestial Form puts a star on.
const celestialFormTargets = 5

// registerMoonflow is Moonflow, a heal. With Lunar Eclipse it has no cooldown and consumes the stars on
// every enemy.
func (c *Starcaller) registerMoonflow(a *coac.Ability) *core.Spell {
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if !c.useEclipse(sim) {
			return
		}
		resetCooldown(sim, spell)
		for _, t := range c.enemies(c.g.CurrentTarget, 0) {
			c.consume(sim, t)
		}
	}
	return c.g.RegisterSpell(config)
}

// registerSilverstream is Silverstream, a heal. Blessed By The Stars has it put a star on the enemies
// around who it heals.
func (c *Starcaller) registerSilverstream(a *coac.Ability) *core.Spell {
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		c.useEclipse(sim)
		if !c.has(blessedByTheStars) {
			return
		}
		for _, t := range c.enemies(c.g.CurrentTarget, celestialFormTargets) {
			c.addStars(sim, t, 1)
		}
	}
	return c.g.RegisterSpell(config)
}

// registerCelestialForm is Celestial Form.
func (c *Starcaller) registerCelestialForm(a *coac.Ability) *core.Spell {
	c.form = c.critBuff("Celestial Form", a.ID, a.Value(0))
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.form.Activate(sim) }
	return c.g.RegisterSpell(config)
}
