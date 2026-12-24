package stormbringer_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core/proto"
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

// There's one Power Sphere at a time: 3 sec of flight, then a quarter of the casts that hit send another.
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
	if f := with(thunderKing); f.Damage[800020] <= 0 || f.Uptime[ragingStorm] <= 0 || f.Uptime[ragingStorm] > f.Uptime[thunderKing] {
		t.Error("Thunder King brings no Thunder Fist or Raging Storm, or Raging Storm outlasts it")
	}
	if f := with(807233); f.Casts[torrential]+f.Casts[brine] <= plain.Casts[torrential]+plain.Casts[brine] {
		t.Errorf("%.1f casts with Predictable Weather, %.1f without", f.Casts[torrential]+f.Casts[brine], plain.Casts[torrential]+plain.Casts[brine])
	}
}

// A Torrential Wrath or Deluge hit takes Conductive's damage stacks off after its Conduction, and leaves
// Conductive itself (spell_proc 567559, since live-2026-12-17).
func TestConductiveConsumed(t *testing.T) {
	f := flows(t)
	if f.Uptime[567559] < 285 || f.Uptime[567573] > f.Uptime[567559]-20 {
		t.Errorf("Conductive is up %.0f sec of 300, its stacks %.0f", f.Uptime[567559], f.Uptime[567573])
	}
	if f.Casts[567560] < 0.8*f.Landed(torrential) {
		t.Errorf("%.1f Conductions for %.1f Torrential Wraths", f.Casts[567560], f.Landed(torrential))
	}
}

// Thunder King has Torrential Wrath, Call Lightning and Aeroblast strike two more enemies.
func TestThunderKingSpreads(t *testing.T) {
	for _, c := range []struct {
		name  string
		spec  int
		spell int32
		needs []int
	}{
		{"Torrential Wrath", stormbringer.SpecMaelstrom, torrential, nil},
		{"Call Lightning", stormbringer.SpecLightning, callLightning, nil},
		{"Aeroblast", stormbringer.SpecWind, aeroblast, nil},
	} {
		more := func(enemies int) float64 {
			player := classtest.Priority(class.Build(t, c.spec, classtest.Only(append(c.needs, thunderKing)...)), classtest.Cast(thunderKing), with(c.spell, 40), classtest.Cast(brine), classtest.Cast(shock), classtest.Cast(discharge))
			f := classtest.RunOn(t, player, iterations, classtest.Enemies(enemies, proto.MobType_MobTypeUndead))
			if f.Casts[c.spell] == 0 {
				t.Fatalf("%s isn't cast", c.name)
			}
			return f.Landed(c.spell) / f.Casts[c.spell]
		}
		if one, three, five := more(1), more(3), more(5); three <= one*1.05 || !classtest.Near(three, five, 0.05) {
			t.Errorf("%s lands %.2f times a cast on one enemy, %.2f on three and %.2f on five", c.name, one, three, five)
		}
	}
}
