package witchdoctor_test

import (
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/witchdoctor"
)

// class is a Witch Doctor in cloth, or in leather with a bow for Shadowhunting, with Power Wuju or Spirit Wuju.
var class = classtest.Class{
	ID: witchdoctor.ClassWitchDoctor,
	Gear: map[int]string{
		witchdoctor.SpecVoodoo:        classtest.Cloth + classtest.Wand,
		witchdoctor.SpecBrewing:       classtest.Cloth + classtest.Wand,
		witchdoctor.SpecShadowhunting: classtest.Leather + "220672.0.249148",
	},
	Buffs: "_707671s-1_560294s-1",
}
