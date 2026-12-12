package stormbringer_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/stormbringer"
)

// class is a Stormbringer in cloth with a caster's mace, off hand and wand.
var class = classtest.Class{
	ID: stormbringer.ClassStormbringer,
	// Shocking Aegis and Call of the Storm, which the character keeps on itself.
	Buffs: "_680316s-1_578311s-1",
	Gear: map[int]string{
		stormbringer.SpecLightning: classtest.Cloth + classtest.Wand,
		stormbringer.SpecWind:      classtest.Cloth + classtest.Wand,
		stormbringer.SpecMaelstrom: classtest.Cloth + classtest.Wand,
	},
}

func TestEverySpecFights(t *testing.T) { class.EverySpecFights(t) }

func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }

// Hydro Powered raises the damage of Maelstrom's crits, and Stormflow waits for the Static it needs.
func TestMaelstromsCritsAndStatic(t *testing.T) {
	const stormflow, hydroPowered = 572866, 300616
	c := class
	c.Gear = map[int]string{stormbringer.SpecMaelstrom: classtest.Cloth + classtest.Wand}
	plain := classtest.Run(t, c.Build(t, stormbringer.SpecMaelstrom, classtest.But(hydroPowered)), 60)
	harder := classtest.Run(t, c.Build(t, stormbringer.SpecMaelstrom, classtest.Every), 60)
	if more := harder.DPS / plain.DPS; more < 1.005 || more > 1.10 {
		t.Errorf("Hydro Powered deals %.3f times as much, want a little more", more)
	}
	if f := classtest.Run(t, classtest.Priority(c.Build(t, stormbringer.SpecMaelstrom, classtest.Every), classtest.Cast(stormflow)), 10); f.Casts[stormflow] > 0 {
		t.Errorf("%.1f Stormflows with no Static", f.Casts[stormflow])
	}
}
