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
	godKingsMight  = 573065
	crushingBlow   = 800478
	ancestor       = 804834
	ancestralWhirl = 804756
	combatStrike   = 801783
	ramhornRage    = 805804
	iceColdBubbles = 705161
)

// Frozen Tankard deals 35% of the character's attack power besides its roll of 379 to 385.
func TestFrozenTankard(t *testing.T) {
	const frozenTankard = 807809
	f := run(t, priority(build(t, barbarian.SpecAncestry, only(805815)), nil, line{id: frozenTankard}), 20)
	if hit := f.damage[frozenTankard] / (f.hits[frozenTankard] + 2*f.crits[frozenTankard]); hit < 1.5*385 {
		t.Errorf("Frozen Tankard deals %.0f a hit, want its roll and 35%% of attack power", hit)
	}
}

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

// The Honored Ancestor swings every 2 sec, as much quicker as the character's melee haste makes it, and
// quicker again with Ancestral Fury, a raid aura that it has as well as the character. It uses Crushing
// Blow every 4 sec. Ale of The God-King strengthens ten of its hits, swings and Crushing Blows alike, or
// twenty with Rage of the North.
func TestTheHonoredAncestor(t *testing.T) {
	const call, fury, rage = 804729, 804731, 705221
	swings := func(take ...int) fight {
		return run(t, priority(build(t, barbarian.SpecAncestry, only(take...)), nil, line{id: ale}), 20)
	}
	f, hasted := swings(call), swings(call, fury)
	if got := (hasted.casts[ancestor] - 1) / (f.casts[ancestor] - 1); !near(got, 1.21, 0.01) {
		t.Errorf("Ancestral Fury makes it swing %.3f times as often, want 1.1 twice over", got)
	}
	if !near(f.casts[crushingBlow], 76, 0.02) {
		t.Errorf("%.1f Crushing Blows, want one every 4 s", f.casts[crushingBlow])
	}
	// Ten strengthened hits, and with Rage of the North as many as land in the 20 sec, about 17 hits but for
	// misses.
	for _, c := range []struct {
		take     []int
		low, top float64
	}{{[]int{call, fury, 805780}, 7.5, 10.1}, {[]int{call, fury, 805780, rage}, 13, 17.5}} {
		f := swings(c.take...)
		if per := f.casts[godKingsMight] / f.casts[ale]; per < c.low || per > c.top {
			t.Errorf("%.1f strengthened hits for each Ale, want %.1f to %.1f", per, c.low, c.top)
		}
	}
	if f := swings(805780); f.casts[ale] != 0 {
		t.Errorf("%.1f Ales with nobody to drink them", f.casts[ale])
	}
}

// The Honored Ancestor has the character's attack power and Agility besides a creature's: its swings land
// for hundreds, as on Ascension (570 a swing, 898 a Crushing Blow and 593 an Ancestral Whirl in ADR 0028).
func TestTheAncestorScales(t *testing.T) {
	f := run(t, priority(build(t, barbarian.SpecAncestry, only(804729)), nil, line{id: whirl}), 20)
	per := func(id int32) float64 { return f.damage[id] / (f.casts[id] - f.misses[id]) }
	if swing := per(ancestor); swing < 200 {
		t.Errorf("a swing deals %.0f, want the character's attack power in it", swing)
	}
	if got := per(crushingBlow) / per(ancestor); !near(got, 898.0/570, 0.06) {
		t.Errorf("a Crushing Blow deals %.2f swings, want %.2f", got, 898.0/570)
	}
	if !near(f.casts[ancestralWhirl], f.casts[whirl], 0.01) {
		t.Errorf("%.1f Ancestral Whirls for %.1f Barbaric Whirls", f.casts[ancestralWhirl], f.casts[whirl])
	}
	// Its 15 points and a swing of the Ancestor's weapon.
	if got := per(ancestralWhirl) / per(ancestor); !near(got, 593.0/570, 0.03) {
		t.Errorf("an Ancestral Whirl deals %.2f swings, want %.2f", got, 593.0/570)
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
