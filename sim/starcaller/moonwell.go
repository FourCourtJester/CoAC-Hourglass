package starcaller

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// registerMoonwell is Moonwell, which the character stands in: the mana that Spirit regenerates is doubled. With Cycle of
// the Moon it takes no time to cast in Full Moon, and is ready sooner from New Moon.
func (c *Starcaller) registerMoonwell(a *coac.Ability) *core.Spell {
	more := 1 + a.Value(2)/100
	well := c.buff("Moonwell", a.ID)
	well.ApplyOnGain(func(*core.Aura, *core.Simulation) { c.regenerate(more) })
	well.ApplyOnExpire(func(*core.Aura, *core.Simulation) { c.regenerate(1 / more) })

	config := c.utility(a)
	config.Cast.ModifyCast = func(_ *core.Simulation, _ *core.Spell, cast *core.Cast) {
		if up(c.fullMoon) {
			cast.CastTime = 0
		}
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		well.Activate(sim)
		if up(c.newMoon) {
			sooner := time.Duration(-c.value(newMoonHidden, 0)) * time.Millisecond
			cooldowns(sim, spell, func(left time.Duration) time.Duration { return left - sooner })
		}
	}
	return c.g.RegisterSpell(config)
}

// regenerate multiplies the mana that Spirit regenerates.
func (c *Starcaller) regenerate(by float64) {
	c.g.PseudoStats.SpiritRegenMultiplier *= by
	c.g.UpdateManaRegenRates()
}
