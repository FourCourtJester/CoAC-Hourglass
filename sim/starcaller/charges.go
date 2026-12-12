package starcaller

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// charges are a spell's charges, which come back one at a time. Its cooldown is until the next one
// when there are none.
type charges struct {
	spell    *core.Spell
	max      int
	recharge time.Duration

	left int
	// When the next charge comes back, and the action that brings it, nil with every charge there.
	at   time.Duration
	next *core.PendingAction
}

func (ch *charges) reset() { ch.left, ch.next = ch.max, nil }

// use takes a charge for the cast being made.
func (ch *charges) use(sim *core.Simulation) {
	if ch.left == ch.max {
		ch.start(sim)
	}
	ch.left--
	if ch.left > 0 {
		ch.spell.CD.Set(sim.CurrentTime)
	} else {
		ch.spell.CD.Set(ch.at)
	}
}

// start has the next charge come back.
func (ch *charges) start(sim *core.Simulation) {
	ch.at = sim.CurrentTime + ch.recharge
	ch.next = scheduled(sim, ch.recharge, func(sim *core.Simulation) {
		ch.left++
		ch.next = nil
		if ch.left < ch.max {
			ch.start(sim)
		}
	})
}

// restore gives a charge back at once (Player::RestoreSpellCharge). The one that was coming keeps
// coming, unless they're all back.
func (ch *charges) restore(sim *core.Simulation) {
	if ch.spell == nil || ch.left >= ch.max {
		return
	}
	ch.left++
	ch.spell.CD.Set(sim.CurrentTime)
	if ch.left == ch.max && ch.next != nil {
		ch.next.Cancel(sim)
		ch.next = nil
	}
}
