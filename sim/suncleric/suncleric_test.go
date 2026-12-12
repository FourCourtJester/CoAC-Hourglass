package suncleric_test

import (
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/suncleric"
)

// class is a Sun Cleric: in cloth to cast and heal, in leather with two two-handers for Valkyrie, and with a shield for
// Seraphim.
var class = classtest.Class{
	ID: suncleric.ClassSunCleric,
	Gear: map[int]string{
		suncleric.SpecPiety:     classtest.Cloth + classtest.Wand,
		suncleric.SpecValkyrie:  classtest.Leather + "221173.100297.0",
		suncleric.SpecSeraphim:  classtest.Leather + "22384.1389227.0",
		suncleric.SpecBlessings: classtest.Cloth + "22384.1389227.0",
	},
	Buffs: "_572384s-1_572552s-1",
}
