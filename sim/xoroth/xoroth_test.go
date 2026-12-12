package xoroth_test

import (
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/xoroth"
)

// class is a Knight of Xoroth in leather, with a two-handed sword, or a mace and a shield for Defiance. Each has the Mark
// its spec wants.
var class = classtest.Class{
	ID: xoroth.ClassKnightOfXoroth,
	Gear: map[int]string{
		xoroth.SpecWar:      classtest.Leather + classtest.TwoHander,
		xoroth.SpecHellfire: classtest.Leather + classtest.TwoHander,
		xoroth.SpecDefiance: classtest.Leather + "22384.1389227.0",
	},
	Buffs: "_706589s-1",
}
