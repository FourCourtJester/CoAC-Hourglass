package venomancer_test

import (
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/venomancer"
)

// class is a Venomancer in cloth with a dagger and a wand, or in leather with a two-handed sword for Fortitude. Each has
// the Pheromones its spec wants.
var class = classtest.Class{
	ID: venomancer.ClassVenomancer,
	Gear: map[int]string{
		venomancer.SpecRot:       classtest.Cloth + classtest.Wand,
		venomancer.SpecVizier:    classtest.Cloth + classtest.Wand,
		venomancer.SpecStalking:  classtest.Cloth + classtest.Wand,
		venomancer.SpecFortitude: classtest.Leather + classtest.TwoHander,
	},
	Buffs: "_707689s-1",
}
