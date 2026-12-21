package starcaller

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
)

// Of is the Starcaller that plays a sim's first player.
func Of(sim *core.Simulation) *Starcaller {
	return sim.Raid.Parties[0].Players[0].(*generic.Generic).Spec.(*Starcaller)
}

// Target is the player's target.
func (c *Starcaller) Target() *core.Unit { return c.g.CurrentTarget }

// WardensBladeAt has what a cast of Warden's Blade adds to its strike happen at the target at.
func (c *Starcaller) WardensBladeAt(sim *core.Simulation, at time.Duration) {
	core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: at, OnAction: func(sim *core.Simulation) {
		c.castWardensBlade(sim, c.Target())
	}})
}

// ConsumingOneStar puts a star on the target, and has its stars consumed.
func (c *Starcaller) ConsumingOneStar(sim *core.Simulation) {
	aura := c.starred.Get(c.Target())
	aura.Activate(sim)
	aura.SetStacks(sim, 1)
	c.consume(sim, c.Target())
}

// BarrageBurns has Starfire Barrage strike the target under Lunar Eclipse until one lands, and says
// whether the target burns.
func (c *Starcaller) BarrageBurns(sim *core.Simulation) bool {
	for i := 0; i < 20 && !c.burning(c.Target()); i++ {
		c.eclipse.Activate(sim)
		c.barrage.Cast(sim, c.Target())
	}
	return c.burning(c.Target())
}

// ExplosionProcs has Huntress Shot strike the target with Arrows In The Night up until its explosion
// strikes too, and says whether the explosion's hit procs what the Starcaller's hits proc.
func (c *Starcaller) ExplosionProcs(sim *core.Simulation, huntress *core.Spell) bool {
	struck, procs := false, false
	apply := c.arrowHit.ApplyEffects
	c.arrowHit.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		struck, procs = true, !c.nested
		apply(sim, target, spell)
	}
	for i := 0; i < 20 && !struck; i++ {
		c.arrows.Activate(sim)
		huntress.SkipCastAndApplyEffects(sim, c.Target())
	}
	return procs
}

// MandateBlade has a crit bring Shadowsong's Mandate's Warden's Blade, sure to, and says how many blades
// it brought and whether theirs procs what the Starcaller's hits proc.
func (c *Starcaller) MandateBlade(sim *core.Simulation) (blades int, procs bool) {
	c.chances[shadowsongs] = 1
	procs = true
	apply := c.freeBlade.ApplyEffects
	c.freeBlade.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		blades++
		procs = procs && !c.nested
		apply(sim, target, spell)
	}
	c.mandate.Activate(sim)
	for i := 0; i < 20; i++ {
		c.nest(func() { c.wardenProcs(sim, dealtHit{spell: c.freeBlade, target: c.Target(), crit: true}) })
	}
	return blades, procs
}
