package reaper_test

import (
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/reaper"
)

// class is a Reaper in leather: with a two-handed sword for Harvest and Domination, and a one-handed sword and a dagger
// for Soul. Each has Rite of Power.
var class = classtest.Class{
	ID: reaper.ClassReaper,
	Gear: map[int]string{
		reaper.SpecHarvest:    classtest.Leather + classtest.TwoHander,
		reaper.SpecSoul:       classtest.Leather + "100980.247436.0",
		reaper.SpecDomination: classtest.Leather + classtest.TwoHander,
	},
	Buffs: "_578126s-1",
}
