package guardian_test

import (
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/guardian"
)

// class is a Guardian in Assault Formation with a one-handed sword and a shield.
// Inspiration has both Banners, Dissonance and Inspiring Presence.
var class = classtest.Class{
	ID: guardian.ClassGuardian,
	Gear: map[int]string{
		guardian.SpecGladiator:   classtest.Leather + shielded,
		guardian.SpecInspiration: classtest.Leather + shielded,
		guardian.SpecVanguard:    classtest.Leather + shielded,
	},
	Buffs: "_803417s-1",
	Picks: map[int][]int{guardian.SpecInspiration: {500261, 500259, 505202, 705352}},
}

// shielded is a 2.7 sec sword and a shield.
const shielded = "220623.1389227.0"
