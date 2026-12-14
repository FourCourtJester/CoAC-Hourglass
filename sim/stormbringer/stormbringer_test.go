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

// The fight starts in the Pressure switched on in the planner, which stays: the rotation casts one only while none
// is up.
func TestStartsInTheLinksPressure(t *testing.T) {
	const atmospheric, barometric = 803565, 803563
	in := func(buff string) classtest.Fight {
		c := class
		c.Buffs += buff
		return classtest.Run(t, c.Build(t, stormbringer.SpecLightning, classtest.Every), 5)
	}
	if f := in("_803563s-1"); f.Uptime[barometric] < 299 || f.Uptime[atmospheric] != 0 {
		t.Errorf("in Barometric Pressure, it's up %.0f sec and Atmospheric %.0f", f.Uptime[barometric], f.Uptime[atmospheric])
	}
	if f := in("_803565s-1"); f.Uptime[atmospheric] < 299 || f.Casts[atmospheric] != 0 {
		t.Errorf("in Atmospheric Pressure, it's up %.0f sec, cast %.1f times", f.Uptime[atmospheric], f.Casts[atmospheric])
	}
	if f := in(""); f.Casts[atmospheric] != 1 || f.Uptime[barometric] != 0 {
		t.Errorf("in none, Atmospheric is cast %.1f times, up %.0f, and Barometric up %.0f sec", f.Casts[atmospheric], f.Uptime[atmospheric], f.Uptime[barometric])
	}
}
