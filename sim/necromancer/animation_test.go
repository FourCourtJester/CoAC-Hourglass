package necromancer_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/necromancer"
)

// The server's rotation raises minions, and they deal damage: the Skeletal Archers' arrows, the
// Plaguefather's Zombie Plague and the Frost Wyrm's breath, beside the minions' swings.
func TestAnimationDefaultRotation(t *testing.T) {
	f := run(t, necro(t, "Animation", necromancer.SpecAnimation))
	t.Logf("%.1f DPS", f.dps)
	// Animate: Skeletal Archer, Animate: Plaguefather.
	for _, id := range []int32{805040, 805048} {
		if f.casts[id] <= 0 {
			t.Errorf("spell %d wasn't cast", id)
		}
	}
	// Skeletal Arrow, Zombie Plague, Frost Wyrm Breath, and auto attacks.
	for _, id := range []int32{800609, 504022, 807339, 0} {
		if f.pets[id] <= 0 {
			t.Errorf("the minions' %d dealt no damage", id)
		}
	}
}
