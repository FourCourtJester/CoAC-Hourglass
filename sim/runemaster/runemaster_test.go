package runemaster_test

import (
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/runemaster"
)

// class is a Runemaster in cloth with a staff for Glyphic, and in leather with two one-handed weapons for the others.
var class = classtest.Class{
	ID: runemaster.ClassRunemaster,
	// Runic Tattoos: Water, whose mana every spec needs, and Etching of the Leylines.
	Buffs: "_801107s-1_561236s-1",
	Gear: map[int]string{
		runemaster.SpecGlyphic:     classtest.Cloth + "220672.0.0",
		runemaster.SpecEngravement: classtest.Leather + "100980.100981.0",
		runemaster.SpecRiftblade:   classtest.Leather + "220672.0.0",
	},
}
