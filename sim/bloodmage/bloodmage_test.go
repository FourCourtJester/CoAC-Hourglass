package bloodmage_test

import (
	"github.com/wowsims/wotlk/sim/bloodmage"
	"github.com/wowsims/wotlk/sim/coac/classtest"
)

// class is a Bloodmage in cloth with a staff for the specs that cast, and in leather for the others: with a staff for
// Accursed and two one-handed swords for Eternal.
var class = classtest.Class{
	ID: bloodmage.ClassBloodmage,
	Gear: map[int]string{
		bloodmage.SpecSanguine:    classtest.Cloth + "220672.0.0",
		bloodmage.SpecFleshweaver: classtest.Cloth + "220672.0.0",
		bloodmage.SpecAccursed:    classtest.Leather + "220672.0.0",
		bloodmage.SpecEternal:     classtest.Leather + "100980.100981.0",
	},
	Picks: map[int][]int{bloodmage.SpecFleshweaver: {704632, 684331, 520314, 520493}},
}
