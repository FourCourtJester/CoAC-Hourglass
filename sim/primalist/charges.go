package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// spellCharges are the charges of a spell that come back one at a time. The spell's cooldown timer stands for them: ready
// while one is left, else when the next is back.
type spellCharges struct {
	spell      *core.Spell
	most, left int
	every      time.Duration
	// rechargeAt is when the charge that's coming back is back, while one is.
	rechargeAt time.Duration
	pending    *core.PendingAction
}

// newCharges are the most charges of a spell that takes every to get one back, and puts their timer on the spell's config.
// The caller gives them the spell once it's registered.
func (p *Primalist) newCharges(config *core.SpellConfig, most int, every time.Duration) *spellCharges {
	c := &spellCharges{most: most, every: every}
	config.Cast.CD = core.Cooldown{Timer: p.NewTimer(), Duration: every}
	p.RegisterResetEffect(func(*core.Simulation) { c.left, c.pending = c.most, nil })
	return c
}

// recharge has the next charge come back after the time one takes.
func (c *spellCharges) recharge(sim *core.Simulation) {
	c.rechargeAt = sim.CurrentTime + c.every
	c.pending = core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: c.rechargeAt, OnAction: func(sim *core.Simulation) {
		c.left++
		c.pending = nil
		if c.left < c.most {
			c.recharge(sim)
		}
	}})
}

// spend is a cast's charge.
func (c *spellCharges) spend(sim *core.Simulation) {
	if c.left == c.most {
		c.recharge(sim)
	}
	c.left--
	if c.left > 0 {
		c.spell.CD.Set(sim.CurrentTime)
	} else {
		c.spell.CD.Set(c.rechargeAt)
	}
}

// restore gives a charge back at once. The one recharging keeps recharging, unless the charges are full again.
func (c *spellCharges) restore(sim *core.Simulation) {
	if c.left >= c.most {
		return
	}
	c.left++
	c.spell.CD.Set(sim.CurrentTime)
	if c.left == c.most && c.pending != nil {
		c.pending.Cancel(sim)
		c.pending = nil
	}
}
