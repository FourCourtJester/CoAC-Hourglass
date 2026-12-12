package pyromancer_test

import (
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/pyromancer"
)

// class is a Pyromancer in cloth, with Ashen Skin and Seal of Alysrazor on.
var class = classtest.Class{
	ID: pyromancer.ClassPyromancer,
	Gear: map[int]string{
		pyromancer.SpecIncineration: classtest.Cloth + classtest.Wand,
		pyromancer.SpecDraconic:     classtest.Cloth + classtest.Wand,
		pyromancer.SpecFlameweaving: classtest.Cloth + classtest.Wand,
	},
	Buffs: "_504720s-1_800196s-1",
}
