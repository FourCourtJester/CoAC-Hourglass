package classkit

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
)

// A spell of two schools takes what raises either, once: the sim counts what raises the one it files the spell under.
func TestSpellsOfTwoSchools(t *testing.T) {
	times := func(mask int, by float64) schoolRaise { return schoolRaise{mask, func() float64 { return by }} }
	k := &Kit{raises: []schoolRaise{times(Holy, 1.2), times(Fire, 1.1), times(Holy|Fire, 1.3), times(Shadow, 2)}}
	for mask, want := range map[int]float64{Holy: 1, Fire: 1, Holy | Fire: 1.2, Physical | Holy: 1.2 * 1.3, Fire | Shadow: 2} {
		if got := k.otherSchool(&coac.Ability{Spell: &coac.Spell{SchoolMask: mask}}); got != want {
			t.Errorf("a spell of schools %d takes %g more, want %g", mask, got, want)
		}
	}
}
