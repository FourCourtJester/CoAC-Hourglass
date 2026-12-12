package classkit

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
)

// A caster strikes with the weapon it holds, though it swings none.
func TestHeldWeapon(t *testing.T) {
	inHand := func(float64) core.Weapon { return core.Weapon{BaseDamageMin: 50, SwingSpeed: 2} }
	if got := held(&core.Weapon{}, inHand).BaseDamageMin; got != 50 {
		t.Errorf("strikes for %g with a weapon it only holds, want 50", got)
	}
	if got := held(&core.Weapon{BaseDamageMin: 80, SwingSpeed: 3}, inHand).BaseDamageMin; got != 80 {
		t.Errorf("strikes for %g with the weapon it swings, want 80", got)
	}
}
