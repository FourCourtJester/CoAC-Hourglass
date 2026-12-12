package starcaller

import (
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// What the Starcaller's damage procs (aura_ascension_starcaller_event). Each spec's own procs follow
// in its file.

// registerEvents has the character's damage proc what it procs.
func (c *Starcaller) registerEvents() {
	core.MakePermanent(c.g.RegisterAura(core.Aura{
		Label: "Starcaller",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			c.dealt(sim, spell, result, false)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			c.dealt(sim, spell, result, true)
		},
	}))
}

// dealtHit is damage the character dealt, as the procs read it.
type dealtHit struct {
	spell  *core.Spell
	target *core.Unit
	amount float64
	crit   bool
	// periodic is a tick; auto an auto attack; melee an attack with the main or off hand, auto or not.
	periodic, auto, melee bool
	// star is a consumed Scattered Star.
	star bool
}

// dealt is the event of damage the character deals. The server's copies of a hit don't come here, and
// nor does what a hit or a proc casts on the spot.
func (c *Starcaller) dealt(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, isPeriodic bool) {
	if result.Damage <= 0 || c.nested {
		return
	}
	// The procs read these after the result is given back.
	h := dealtHit{
		spell: spell, target: result.Target, amount: result.Damage, crit: result.DidCrit(), periodic: isPeriodic,
		auto:  spell.ProcMask.Matches(core.ProcMaskWhiteHit),
		melee: !isPeriodic && spell.ProcMask.Matches(core.ProcMaskMelee),
		star:  spell == c.star,
	}
	physical := h.melee || spell.ProcMask.Matches(core.ProcMaskRanged)
	c.nest(func() {
		if physical && !isPeriodic {
			c.procAspect(sim, h.target, h.amount, h.auto)
		}
		c.sentinelProcs(sim, h)
		c.wardenProcs(sim, h)
		c.moonGuardProcs(sim, h)
		c.moonPriestProcs(sim, h)
	})
}

// copyStrike deals a copy's damage by its attack's hit roll. PvE Power scales it again, as on the server.
func (c *Starcaller) copyStrike(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64) {
	outcome := spell.OutcomeMeleeSpecialHit
	if spell.ProcMask.Matches(core.ProcMaskRanged) {
		outcome = spell.OutcomeRangedHit
	}
	spell.SpellMetrics[target.UnitIndex].Casts++
	spell.CalcAndDealDamage(sim, target, amount, outcome)
}

// hitChance is pct more chance to hit with attacks and spells.
func hitChance(pct float64) stats.Stats {
	return stats.Stats{
		stats.MeleeHit: pct * core.MeleeHitRatingPerHitChance,
		stats.SpellHit: pct * core.SpellHitRatingPerHitChance,
	}
}

// hasteStacks is an aura of the spell's that speeds the character's attacks and casts by pct for each
// of its stacks.
func (c *Starcaller) hasteStacks(label string, id int, pct float64) *core.Aura {
	aura := c.buff(label, id)
	onStacks(aura, func(sim *core.Simulation, from, to int32) {
		by := (1 + pct/100*float64(to)) / (1 + pct/100*float64(from))
		c.g.MultiplyCastSpeed(by)
		c.g.MultiplyAttackSpeed(sim, by)
	})
	return aura
}

// onStacks has the aura do more as its stacks change.
func onStacks(aura *core.Aura, do func(sim *core.Simulation, from, to int32)) {
	before := aura.OnStacksChange
	aura.OnStacksChange = func(aura *core.Aura, sim *core.Simulation, from, to int32) {
		if before != nil {
			before(aura, sim, from, to)
		}
		do(sim, from, to)
	}
}
