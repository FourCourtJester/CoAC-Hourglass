package coac

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
)

// MOD_DAMAGE_FROM_CASTER raises a class's own spells, and not an item's or a classic spell.
func TestFromCaster(t *testing.T) {
	for family, want := range map[int]core.SpellFlag{0: 0, 9: 0, 18: core.SpellFlagHauntSE, 32: core.SpellFlagHauntSE, 38: core.SpellFlagHauntSE} {
		if got := fromCaster(&Spell{SpellFamilyName: family}); got != want {
			t.Errorf("family %d: flag %d, want %d", family, got, want)
		}
	}
}
