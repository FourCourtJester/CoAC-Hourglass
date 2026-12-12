package stormbringer_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/stormbringer"
)

const (
	brine, torrential, stormflow, drown = 807111, 503359, 572866, 572764
	orbHit, sphereHit, conductionHit    = 801868, 706433, 567560
)

// flows has a Maelstrom with the talents weave Brine, Torrential Wrath and Stormflow for five minutes.
func flows(t *testing.T, talents ...int) classtest.Fight {
	t.Helper()
	return plays(t, stormbringer.SpecMaelstrom, classtest.Only(append(talents, 567555)...),
		with(torrential, 60), with(stormflow, 20), classtest.Line{ID: charge, Stacked: static, Below: 20}, classtest.Cast(brine), classtest.Cast(discharge))
}

func TestMaelstromFights(t *testing.T) {
	for name, take := range map[string]classtest.Take{"every talent": classtest.Every, "the other choices": class.Others(t, stormbringer.SpecMaelstrom)} {
		f := classtest.Run(t, class.Build(t, stormbringer.SpecMaelstrom, take), 100)
		for what, id := range map[string]int32{"Orb Shock": orbHit, "Power Sphere": sphereHit} {
			if f.Damage[id] <= 0 {
				t.Errorf("with %s, %s deals no damage", name, what)
			}
		}
	}
}

// A Thunder Orb shocks at once and eight times more, and comes from 60% of Conduction's hits.
func TestThunderOrb(t *testing.T) {
	f := flows(t, 707542)
	if shocks := f.Casts[orbHit] / (f.Landed(conductionHit) * 0.6); !classtest.Near(shocks, 9, 0.12) {
		t.Errorf("%.1f shocks an orb, want about 9", shocks)
	}
	if flows(t).Casts[orbHit] > 0 {
		t.Error("orbs without Binder of Storms")
	}
}

// There's one Power Sphere at a time: 3 sec of flight, then a quarter of the hits send another.
func TestPowerSphere(t *testing.T) {
	f := flows(t, 706434)
	if f.Casts[sphereHit] < 10 || f.Casts[sphereHit] > 100 {
		t.Errorf("%.0f Power Spheres in five minutes, want 10 to 100", f.Casts[sphereHit])
	}
}

// Unstable has Stormflow tick more often while it lasts: with every talent, so that there are crits to bring it.
func TestUnstable(t *testing.T) {
	ticks := func(take classtest.Take) (float64, float64) {
		f := plays(t, stormbringer.SpecMaelstrom, take, classtest.Cast(stormflow), classtest.Cast(discharge), classtest.Cast(brine))
		return f.Landed(stormflow) / f.Casts[stormflow], f.Uptime[707222]
	}
	with, up := ticks(classtest.Every)
	without, _ := ticks(classtest.But(705723))
	if up <= 0 || with <= without*1.02 {
		t.Errorf("%.2f ticks a Stormflow with Unstable up %.0f sec, %.2f without", with, up, without)
	}
}

// The water elementals have Drown ready sooner.
func TestWaterElementals(t *testing.T) {
	drowns := func(talents ...int) float64 {
		return plays(t, stormbringer.SpecMaelstrom, classtest.Only(append(talents, 806407, 567555)...), classtest.Cast(drown), with(torrential, 40), classtest.Cast(brine)).Casts[drown]
	}
	if more, without := drowns(524954, 573436), drowns(); more <= without {
		t.Errorf("Drown is cast %.2f times with the elementals, %.2f without", more, without)
	}
}

// The class tree for Maelstrom: Storm Ascendance's Static and damage, Thunder King's fists and Raging Storm, and what
// Torrential Wrath gets from Storm Chaser and Predictable Weather.
func TestMaelstromClassTree(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(ascendance), classtest.Cast(thunderKing), with(torrential, 40), classtest.Cast(brine), classtest.Cast(discharge)}
	with := func(talents ...int) classtest.Fight {
		return plays(t, stormbringer.SpecMaelstrom, classtest.Only(talents...), lines...)
	}
	plain := with()
	if f := with(ascendance); !classtest.Near(f.Uptime[ascendance], 15*f.Casts[ascendance], 0.05) || f.Casts[torrential] <= plain.Casts[torrential] {
		t.Errorf("Storm Ascendance up %.0f sec for %.1f casts, with %.1f Torrential Wraths and %.1f without", f.Uptime[ascendance], f.Casts[ascendance], f.Casts[torrential], plain.Casts[torrential])
	}
	if f := with(thunderKing); f.Damage[800020] <= 0 || f.Uptime[ragingStorm] <= 0 {
		t.Error("Thunder King brings no Thunder Fist or Raging Storm")
	}
	if f := with(807233); f.Casts[torrential]+f.Casts[brine] <= plain.Casts[torrential]+plain.Casts[brine] {
		t.Errorf("%.1f casts with Predictable Weather, %.1f without", f.Casts[torrential]+f.Casts[brine], plain.Casts[torrential]+plain.Casts[brine])
	}
}
