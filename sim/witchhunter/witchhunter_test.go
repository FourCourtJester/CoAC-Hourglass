package witchhunter_test

import (
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/witchhunter"
)

// class is a Witch Hunter in leather: with a crossbow for the specs that fight from afar, two one-handed swords for
// Inquisition and a two-handed one for Black Knight. Each has Dark Aura and an Edict.
var class = classtest.Class{
	ID: witchhunter.ClassWitchHunter,
	Gear: map[int]string{
		witchhunter.SpecBoltslinger: classtest.Leather + "220672.0.100298",
		witchhunter.SpecHoundmaster: classtest.Leather + "220672.0.100298",
		witchhunter.SpecInquisition: classtest.Leather + "100980.100981.0",
		witchhunter.SpecBlackKnight: classtest.Leather + classtest.TwoHander,
	},
	Buffs: "_706741s-1_680535s-1",
}
