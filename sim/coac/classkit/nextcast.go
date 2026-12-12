package classkit

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Buffs that the next cast of some spell uses up. One that comes again while that cast is being made stays for the
// cast after it, as the server's scripts have it: they note which buffs are there as the cast begins, and take off
// those that are still the same once it's done.
type nextCast struct {
	// came is how many times each buff has come, and seen how many it had as the cast being made began.
	came, seen map[*core.Aura]int
}

// Give gives the character a buff that the next cast of some spell uses up (UseUp), one stack more if it's up.
func (k *Kit) Give(sim *core.Simulation, aura *core.Aura) {
	if aura == nil {
		return
	}
	Stack(sim, aura)
	k.next.came[aura]++
}

// Begin starts a cast of the character's: it notes the buffs that are there, then runs BeforeCast. The casts of Fire,
// Turned and Use do it by themselves.
func (k *Kit) Begin(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	for aura, times := range k.next.came {
		k.next.seen[aura] = times
	}
	if k.BeforeCast != nil {
		k.BeforeCast(sim, target, a)
	}
}

// UseUp has the cast that's done use the buff up, unless it came again during the cast. It says whether it did.
func (k *Kit) UseUp(sim *core.Simulation, aura *core.Aura) bool {
	if !k.Seen(aura) {
		return false
	}
	aura.Deactivate(sim)
	return true
}

// Seen says whether the buff that's up was there as the cast being made began.
func (k *Kit) Seen(aura *core.Aura) bool { return Up(aura) && k.next.came[aura] == k.next.seen[aura] }

func (n *nextCast) reset() {
	clear(n.came)
	clear(n.seen)
}
