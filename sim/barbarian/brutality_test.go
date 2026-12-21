package barbarian_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/barbarian"
	"github.com/wowsims/wotlk/sim/core/proto"
)

const (
	crush        = 501009
	decapitate   = 573228
	headlopped   = 783054
	brutalSwing  = 501001
	stormOfSteel = 800637
	stormStrike  = 800628
	carnageHit   = 560932
)

// Decapitate waits until the target is below 35% health, and takes half of the Energy that's left.
func TestDecapitate(t *testing.T) {
	f := run(t, priority(build(t, barbarian.SpecBrutality, only(804414)), nil, line{id: decapitate}), 20)
	// 105 sec of the fight at 10 Energy a second, at 45 and half the rest each, after 200 saved up.
	if f.casts[decapitate] < 12 || f.casts[decapitate] > 30 {
		t.Errorf("%.1f Decapitates in the last 105 s", f.casts[decapitate])
	}
}

// Each Energy Decapitate takes deals 2.5% more against a creature: at 155 Energy it takes 55, more than twice
// what it deals when cast as soon as it can be.
func TestDecapitateEnergy(t *testing.T) {
	perHit := func(energy string) float64 {
		f := run(t, priority(build(t, barbarian.SpecBrutality, only(804414)), nil, line{id: decapitate, energy: energy}), 20)
		return f.damage[decapitate] / (f.hits[decapitate] + 2*f.crits[decapitate])
	}
	if ratio := perHit("155") / perHit(""); ratio < 1.9 || ratio > 2.5 {
		t.Errorf("Decapitate deals %.2f times as much with 55 Energy to take, want about 2.2", ratio)
	}
}

// Headlopper's bleed deals 30% of Decapitate's crits.
func TestHeadlopper(t *testing.T) {
	f := run(t, priority(build(t, barbarian.SpecBrutality, only(804414, 300499)), nil, line{id: decapitate}), 100)
	crits := f.damage[decapitate] * 2 * f.crits[decapitate] / (2*f.crits[decapitate] + f.hits[decapitate])
	// PvE Power raises the bleed once more, by a quarter, and the fight ends with some left to bleed.
	if share := f.damage[headlopped] / crits; share < 0.28 || share > 0.40 {
		t.Errorf("Headlopper deals %.0f%% of Decapitate's crits, want 30%% and PvE Power's", 100*share)
	}
}

// Brutal Swing takes the place of a swing, and costs no GCD. Rancor brings two more swings for each enemy
// it hits.
func TestBrutalSwing(t *testing.T) {
	const rancor = 704876
	swing := func(n int, take ...int) fight {
		return runOn(t, priority(build(t, barbarian.SpecBrutality, only(append(take, 500913)...)), nil, line{id: brutalSwing}), 20, enemies(n, proto.MobType_MobTypeHumanoid))
	}
	swings := swing(1).casts[auto] + swing(1).casts[brutalSwing]
	plain := run(t, priority(build(t, barbarian.SpecBrutality, none), nil, line{id: unbridledRage}), 20)
	if !near(swings, plain.casts[auto], 0.03) {
		t.Errorf("%.0f swings and Brutal Swings, %.0f swings without", swings, plain.casts[auto])
	}
	one, three := swing(1, rancor), swing(5, rancor)
	extra := func(f fight) float64 { return (f.casts[auto] + f.casts[brutalSwing] - swings) / f.casts[brutalSwing] }
	if extra(one) < 1.6 || extra(one) > 2.1 {
		t.Errorf("Rancor brings %.2f swings for each Brutal Swing, want 2 for each that hits", extra(one))
	}
	if three.casts[auto] < 1.8*one.casts[auto] {
		t.Errorf("%.0f swings with three enemies to hit, %.0f with one", three.casts[auto], one.casts[auto])
	}
}

// Storm of Steel strikes seven times, or twelve with Steel Fury.
func TestStormOfSteel(t *testing.T) {
	for want, take := range map[float64][]int{7: {800637}, 12: {800637, 704240}} {
		f := run(t, priority(build(t, barbarian.SpecBrutality, only(take...)), nil, line{id: stormOfSteel}), 10)
		// The last one is cast as the fight ends, and strikes once.
		if got := (f.casts[stormStrike] - 1) / (f.casts[stormOfSteel] - 1); !near(got, want, 0.02) {
			t.Errorf("%.2f strikes from each Storm of Steel, want %.0f", got, want)
		}
	}
}

// Maximum Carnage hits every second for 7 sec, and Utter Devastation adds another and has every Crush crit.
func TestMaximumCarnage(t *testing.T) {
	const utter = 560910
	lines := []line{{id: unbridledRage}, {id: crush}}
	plain := run(t, priority(build(t, barbarian.SpecBrutality, only(561359, 500915)), nil, lines...), 10)
	// The last one is cast as the fight ends.
	if got := plain.casts[carnageHit] / (plain.casts[unbridledRage] - 1); !near(got, 7, 0.02) {
		t.Errorf("%.2f hits for each Unbridled Rage, want 7", got)
	}
	// An instant Crush every 25 sec, when Unbridled Rage is ready every 30: those together always crit.
	sure := run(t, priority(build(t, barbarian.SpecBrutality, only(561359, 500915, utter, 807183)), nil, line{id: unbridledRage}, line{id: crush, aura: unbridledRage}), 40)
	if share := sure.crits[crush] / (sure.crits[crush] + sure.hits[crush]); share < 0.95 {
		t.Errorf("%.0f%% of Crushes under Utter Devastation crit", 100*share)
	}
}

// Power Swings takes 5 sec off Crush.
func TestPowerSwings(t *testing.T) {
	per := func(take ...int) float64 {
		return run(t, priority(build(t, barbarian.SpecBrutality, only(append(take, 500915)...)), nil, line{id: crush}), 5).casts[crush]
	}
	if with, without := per(707762), per(); with < without+2 {
		t.Errorf("%.1f Crushes with Power Swings, %.1f without", with, without)
	}
}
