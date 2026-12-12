package felsworn_test

import (
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/felsworn"
)

// class is a Slayer with two swords, an Infernal in cloth with a caster's weapon, and a Tyrant with a two-handed
// sword in each hand. Each has Demonfire Pact and Illidari Intuition.
var class = classtest.Class{
	ID: felsworn.ClassFelsworn,
	Gear: map[int]string{
		felsworn.SpecSlayer:   classtest.Leather + "220623.220623.0",
		felsworn.SpecInfernal: classtest.Cloth + classtest.Wand,
		felsworn.SpecTyrant:   classtest.Leather + "221173.100297.0",
	},
	Buffs: "_800031s-1_800212s-1",
}
