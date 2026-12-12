package tinker_test

import (
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/tinker"
)

// class is a Tinker in leather with a gun, or in cloth for Invention. Each has a Power Module.
var class = classtest.Class{
	ID: tinker.ClassTinker,
	Gear: map[int]string{
		tinker.SpecDemolition: classtest.Leather + "220672.0.213949",
		tinker.SpecMechanics:  classtest.Leather + "220672.0.213949",
		tinker.SpecInvention:  classtest.Cloth + "220672.0.213949",
	},
	Buffs: "_706742s-1",
}
