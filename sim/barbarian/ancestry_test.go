package barbarian_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/barbarian"
)

const (
	kegSmash       = 572331
	breath         = 802391
	frostbite      = 300870
	ale            = 573064
	mightOfTheGod  = 805785
	ancestor       = 804834
	ancestralWhirl = 804756
	combatStrike   = 801783
	ramhornRage    = 805804
	iceColdBubbles = 705161
)

// A Keg Smash empties the Tankard, which takes a tenth off its cooldown for each Fill Level, and only then
// is there a Breath of The North.
func TestTheTankard(t *testing.T) {
	f := run(t, priority(build(t, barbarian.SpecAncestry, only(800838)), nil, line{id: kegSmash}, line{id: breath}), 10)
	// Ten seconds less a tenth for each Fill Level, one every 2 sec, meet at 5 to 7.
	if f.casts[kegSmash] < 40 || f.casts[kegSmash] > 62 {
		t.Errorf("%.1f Keg Smashes, want one every 5 to 7 s", f.casts[kegSmash])
	}
	if f.casts[breath] < 20 {
		t.Errorf("%.1f Breaths", f.casts[breath])
	}
	if f := run(t, priority(build(t, barbarian.SpecAncestry, only(800838)), nil, line{id: breath}), 5); f.casts[breath] != 0 {
		t.Errorf("%.1f Breaths with the Tankard never emptied", f.casts[breath])
	}
}

// Frostbite deals 30% of Breath of The North again.
func TestFrostbite(t *testing.T) {
	f := run(t, priority(build(t, barbarian.SpecAncestry, only(800838, 705158)), nil, line{id: kegSmash}, line{id: breath}), 40)
	// PvE Power raises it once more, by a quarter.
	if share := f.damage[frostbite] / f.damage[breath]; share < 0.28 || share > 0.40 {
		t.Errorf("Frostbite deals %.0f%% of the breath, want 30%% and PvE Power's", 100*share)
	}
}

// The Honored Ancestor swings every 2 sec, quicker with Ancestral Fury, and Ale of The God-King strengthens
// ten of its hits, or twenty with Rage of the North.
func TestTheHonoredAncestor(t *testing.T) {
	const call, fury, rage = 804729, 804731, 705221
	swings := func(take ...int) fight {
		return run(t, priority(build(t, barbarian.SpecAncestry, only(take...)), nil, line{id: ale}), 20)
	}
	if f := swings(call); !near(f.casts[ancestor], 151, 0.02) {
		t.Errorf("%.1f swings, want 151", f.casts[ancestor])
	}
	if f := swings(call, fury); !near(f.casts[ancestor], 166, 0.02) {
		t.Errorf("%.1f swings with Ancestral Fury, want 166", f.casts[ancestor])
	}
	for _, take := range [][]int{{call, fury, 805780}, {call, fury, 805780, rage}} {
		f := swings(take...)
		// 20 sec of 11 swings, some of which miss, and then the Tankard has to fill.
		if per := f.casts[mightOfTheGod] / f.casts[ale]; per < 7.5 || per > 10.1 {
			t.Errorf("%.1f strengthened hits for each Ale, want 8 to 10", per)
		}
	}
	if f := swings(805780); f.casts[ale] != 0 {
		t.Errorf("%.1f Ales with nobody to drink them", f.casts[ale])
	}
}

// The Ancestor whirls as the character does.
func TestTheAncestorMimics(t *testing.T) {
	f := run(t, priority(build(t, barbarian.SpecAncestry, only(804729)), nil, line{id: whirl}), 10)
	if !near(f.casts[ancestralWhirl], f.casts[whirl], 0.01) {
		t.Errorf("%.1f Ancestral Whirls for %.1f Barbaric Whirls", f.casts[ancestralWhirl], f.casts[whirl])
	}
	// Its 15 points and a swing of the Ancestor's weapon, about 90 before the boss's armor.
	if per := f.damage[ancestralWhirl] / (f.casts[ancestralWhirl] - f.misses[ancestralWhirl]); per < 45 || per > 70 {
		t.Errorf("an Ancestral Whirl deals %.0f, want about 56 through the armor", per)
	}
}

// Ancestral Combat comes from a quarter of direct Physical hits, and half of them under Unbridled Rage with
// Unified Rage.
func TestAncestralCombat(t *testing.T) {
	const talent, unified = 801782, 705212
	f := run(t, priority(armed(build(t, barbarian.SpecAncestry, only(talent)), heavy), nil, line{id: unbridledRage}), 100)
	landed := f.casts[auto] - f.misses[auto]
	if share := f.casts[combatStrike] / landed; share < 0.20 || share > 0.30 {
		t.Errorf("%.0f%% of the hits bring one, want 25%%", 100*share)
	}
	more := run(t, priority(armed(build(t, barbarian.SpecAncestry, only(talent, unified)), heavy), nil, line{id: unbridledRage}), 100)
	if more.casts[combatStrike] < 1.12*f.casts[combatStrike] {
		t.Errorf("%.1f with Unified Rage, %.1f without", more.casts[combatStrike], f.casts[combatStrike])
	}
}

// Ice Cold Bubbles raises Frost damage by 4% for each Fill Level.
func TestIceColdBubbles(t *testing.T) {
	per := func(take ...int) float64 {
		f := run(t, priority(armed(build(t, barbarian.SpecAncestry, only(append(take, 801782)...)), heavy), nil, line{id: unbridledRage}), 100)
		return f.damage[combatStrike] / f.casts[combatStrike]
	}
	// Nothing empties the Tankard, so it's full but for nothing: 40% more.
	if got := per(iceColdBubbles) / per(); !near(got, 1.4, 0.05) {
		t.Errorf("a full Tankard makes Frost hit %.2f times as hard, want 1.4", got)
	}
}

// Ramhorn Rage lasts 3 sec, and as long as 15 while auto attacks keep it up.
func TestRamhornRage(t *testing.T) {
	f := run(t, priority(build(t, barbarian.SpecAncestry, only(805804, 803798)), nil, line{id: ramhornRage}), 10)
	if got := f.uptime[ramhornRage] / f.casts[ramhornRage]; got < 3 || got > 15.1 {
		t.Errorf("Ramhorn Rage is up for %.1f s, want 3 to 15", got)
	}
}
