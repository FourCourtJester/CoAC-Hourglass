package necromancer_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
)

// Staff of the Twisted Spirit's Necromancer's Touch stacks on the Death Necromancer's Shadow ticks, and
// Flesh to Worms ticks harder for it.
func TestStaffOfTheTwistedSpirit(t *testing.T) {
	const touch = 202083
	staff := Run(t, class.Wearing(t, death, Every, Cloth+"410028.0.221363"), 5)
	if staff.Uptime[touch] < 150 {
		t.Errorf("Necromancer's Touch up %.0f sec, want most of the fight", staff.Uptime[touch])
	}
	t.Logf("worms %.0f, %.1f DPS, Necromancer's Touch up %.0f sec", staff.Damage[worms], staff.DPS, staff.Uptime[touch])
}
