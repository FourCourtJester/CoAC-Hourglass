package classkit

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// Sooner takes time off what's left of the spell's cooldowns. Nothing for the nil spell of a character that
// doesn't have it.
func Sooner(sim *core.Simulation, spell *core.Spell, by time.Duration) {
	if by < 0 {
		panic("coac: a cooldown cut can't make it longer")
	}
	if spell == nil {
		return
	}
	for _, cd := range []core.Cooldown{spell.CD, spell.SharedCD} {
		if cd.Timer != nil && !cd.IsReady(sim) {
			cd.Set(sim.CurrentTime + max(0, cd.ReadyAt()-sim.CurrentTime-by))
		}
	}
}

// Ready ends the spell's cooldowns.
func Ready(sim *core.Simulation, spell *core.Spell) { Sooner(sim, spell, math.MaxInt64/4) }

// ReadyAt is when the spell's cooldowns are over.
func ReadyAt(spell *core.Spell) time.Duration {
	at := time.Duration(0)
	for _, cd := range []core.Cooldown{spell.CD, spell.SharedCD} {
		if cd.Timer != nil {
			at = max(at, cd.ReadyAt())
		}
	}
	return at
}

// CooldownLeft is how long the spell's cooldowns still have to run, 0 once they're over.
func CooldownLeft(sim *core.Simulation, spell *core.Spell) time.Duration {
	return max(0, ReadyAt(spell)-sim.CurrentTime)
}

// After is the action of a thing that happens once, d from now.
func After(sim *core.Simulation, d time.Duration, do func(*core.Simulation)) *core.PendingAction {
	return core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: sim.CurrentTime + d, Priority: core.ActionPriorityDOT, OnAction: do})
}

// Every does a thing so many times, d apart, the first of them at once if now.
func Every(sim *core.Simulation, d time.Duration, times int, now bool, do func(*core.Simulation)) *core.PendingAction {
	return core.StartPeriodicAction(sim, core.PeriodicActionOptions{
		Period: d, NumTicks: times, TickImmediately: now, Priority: core.ActionPriorityDOT, OnAction: do,
	})
}

// Charges are a spell's charges, which come back one at a time. Its cooldown is until the next one when there
// are none.
type Charges struct {
	Spell    *core.Spell
	Max      int
	Recharge time.Duration

	left int
	// When the next charge comes back, and the action that brings it, nil with every charge there.
	at   time.Duration
	next *core.PendingAction
}

// NewCharges are so many charges of a spell, whose Spell is given once it's registered. The spell needs a
// cooldown of its own for them to hold (ChargedCooldown).
func (k *Kit) NewCharges(most int, recharge time.Duration) *Charges {
	ch := &Charges{Max: most, Recharge: recharge}
	k.OnReset(func() { ch.left, ch.next = ch.Max, nil })
	return ch
}

// Cooldown is the cooldown of a spell with the charges, for its config.
func (ch *Charges) Cooldown(k *Kit) core.Cooldown {
	return core.Cooldown{Timer: k.G.NewTimer(), Duration: ch.Recharge}
}

// Left is how many charges there are.
func (ch *Charges) Left() int { return ch.left }

// Use takes a charge for the cast being made.
func (ch *Charges) Use(sim *core.Simulation) {
	if ch.left == ch.Max {
		ch.start(sim, ch.Recharge)
	}
	ch.left--
	if ch.left > 0 {
		ch.Spell.CD.Set(sim.CurrentTime)
	} else {
		ch.Spell.CD.Set(ch.at)
	}
}

// start has the next charge come back.
func (ch *Charges) start(sim *core.Simulation, in time.Duration) {
	ch.at = sim.CurrentTime + in
	ch.next = After(sim, in, ch.back)
}

// back is a charge coming back.
func (ch *Charges) back(sim *core.Simulation) {
	ch.left++
	ch.next = nil
	ch.Spell.CD.Set(sim.CurrentTime)
	if ch.left < ch.Max {
		ch.start(sim, ch.Recharge)
	}
}

// Give gives a charge back (Player::RestoreSpellCharge).
func (ch *Charges) Give(sim *core.Simulation) {
	if ch.Spell == nil || ch.left == ch.Max {
		return
	}
	ch.left++
	ch.Spell.CD.Set(sim.CurrentTime)
	if ch.left == ch.Max && ch.next != nil {
		ch.next.Cancel(sim)
		ch.next = nil
	}
}

// Fill gives every charge back at once (Player::RestoreSpellChargeCategory).
func (ch *Charges) Fill(sim *core.Simulation) {
	for ch.Spell != nil && ch.left < ch.Max {
		ch.Give(sim)
	}
}

// Sooner takes time off the next charge's coming back.
func (ch *Charges) Sooner(sim *core.Simulation, by time.Duration) {
	if ch.next == nil {
		return
	}
	ch.next.Cancel(sim)
	ch.start(sim, max(0, ch.at-sim.CurrentTime-by))
	if ch.left == 0 {
		ch.Spell.CD.Set(ch.at)
	}
}
