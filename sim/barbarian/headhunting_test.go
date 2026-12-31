package barbarian_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/barbarian"
	"github.com/wowsims/wotlk/sim/core/proto"
)

const (
	berserkerAxe   = 503413
	axeHit         = 806960
	gutspiller     = 806887
	gutsSpilled    = 520577
	toTheBone      = 560880
	impalingSpear  = 503092
	shattered      = 255846
	spearShards    = 782801
	barbedSpear    = 560558
	puncture       = 804143
	rapidHit       = 807236
	wantAxe        = 804341
	berserkerThrow = 520518
)

// Berserker Axe throws two axes, for an Enraged Barbarian, and has three charges that come back every 8 sec.
// You Want Axe? gives them all back with each Spear, and is an enrage until three more are thrown.
func TestBerserkerAxe(t *testing.T) {
	lines := []line{{id: onslaught}, {id: headhuntersSpear}, {id: berserkerAxe}}
	charges := run(t, priority(build(t, barbarian.SpecHeadhunting, only(804138, 804137)), nil, lines...), 10)
	if !near(charges.casts[axeHit], 2*charges.casts[berserkerAxe], 0.01) {
		t.Errorf("%.1f axes for %.1f casts", charges.casts[axeHit], charges.casts[berserkerAxe])
	}
	// Five Onslaughts of 10 sec: three charges and one that comes back in each.
	if charges.casts[berserkerAxe] < 14 || charges.casts[berserkerAxe] > 25.5 {
		t.Errorf("%.1f casts in five Onslaughts, want 20", charges.casts[berserkerAxe])
	}
	more := run(t, priority(build(t, barbarian.SpecHeadhunting, only(804138, 804137, 560564)), nil, lines...), 10)
	if more.casts[berserkerAxe] < 1.4*charges.casts[berserkerAxe] || more.uptime[wantAxe] <= 0 {
		t.Errorf("%.1f casts with You Want Axe?, up for %.0f s", more.casts[berserkerAxe], more.uptime[wantAxe])
	}
}

// Break, which To The Bone has Gutspiller stack, and Berserker Axe each take up to a fifth of the target's armor, and
// only the stronger counts: with Break at its five, a throw deals no more with the axes than without (live-2026-12-31).
func TestOneArmorDebuffCounts(t *testing.T) {
	throw := func(bone int, lines ...line) float64 {
		lines = append([]line{{id: onslaught}, {id: gutspiller, missing: true}, {id: headhuntersSpear}}, lines...)
		f := run(t, priority(build(t, barbarian.SpecHeadhunting, only(804138, 804137, 560564, 805832, bone)), nil, lines...), 200)
		return f.damage[auto] / f.casts[auto]
	}
	axe := line{id: berserkerAxe}
	if more := throw(0, axe) / throw(0); more < 1.02 {
		t.Errorf("a throw deals %.3f times as much with Berserker Axe", more)
	}
	if more := throw(toTheBone) / throw(0); more < 1.03 {
		t.Errorf("a throw deals %.3f times as much with Break", more)
	}
	if more := throw(toTheBone, axe) / throw(toTheBone); !near(more, 1, 0.01) {
		t.Errorf("a throw deals %.3f times as much with Berserker Axe on top of Break", more)
	}
}

// Gutspiller ticks six times in 12 sec and spills guts twice.
func TestGutspiller(t *testing.T) {
	f := run(t, priority(build(t, barbarian.SpecHeadhunting, only(805832)), nil, line{id: gutspiller, missing: true}), 20)
	if got := f.casts[gutsSpilled] / f.casts[gutspiller]; !near(got, 2, 0.06) {
		t.Errorf("%.2f Guts Spilled for each Gutspiller, want 2", got)
	}
}

// Axe Twirling has it bleed two more enemies, and Time To Kill! one more again.
func TestAxeTwirling(t *testing.T) {
	const twirling, timeToKill = 800401, 926591
	for want, take := range map[float64][]int{2: {805832}, 6: {805832, twirling}, 8: {805832, twirling, timeToKill}} {
		f := runOn(t, priority(build(t, barbarian.SpecHeadhunting, only(take...)), nil, line{id: gutspiller, missing: true}), 20, enemies(5, proto.MobType_MobTypeGiant))
		if got := f.casts[gutsSpilled] / f.casts[gutspiller]; !near(got, want, 0.12) {
			t.Errorf("%.2f Guts Spilled for each Gutspiller with %v, want %.0f", got, take, want)
		}
	}
}

// Impaling Spear hits its line, a tenth less for each enemy before, and shatters. Spear Shards bleeds for all
// the shattering deals.
func TestImpalingSpear(t *testing.T) {
	p := func() *proto.Player {
		return priority(build(t, barbarian.SpecHeadhunting, only(500984, 805893)), nil, line{id: impalingSpear})
	}
	one, three := run(t, p(), 60), runOn(t, p(), 60, enemies(3, proto.MobType_MobTypeGiant))
	per := func(f fight) float64 { return f.damage[impalingSpear] / f.casts[shattered] }
	if got := per(three) / per(one); !near(got, 2.7, 0.15) {
		t.Errorf("three enemies take %.2f times as much as one, want 1 + 0.9 + 0.8", got)
	}
	// PvE Power raises the bleed once more, and the fight ends with some left.
	if share := one.damage[spearShards] / one.damage[shattered]; share < 0.95 || share > 1.3 {
		t.Errorf("Spear Shards deals %.0f%% of the shattering, want all of it and PvE Power's", 100*share)
	}
}

// Throw Weapon readies the Spears now and then, and becomes Rapid Throw, which throws three times.
func TestThrowWeapon(t *testing.T) {
	const gurubashi = 705198
	lines := []line{{id: barbedSpear}, {id: throwWeapon}}
	f := run(t, priority(build(t, barbarian.SpecHeadhunting, only(560881, gurubashi)), nil, lines...), 40)
	throws := f.hits[throwWeapon] + f.crits[throwWeapon] + f.misses[throwWeapon]
	if got := f.casts[rapidHit] / throws; got < 0.5 || got > 1.0 {
		t.Errorf("%.2f rapid throws for each Throw Weapon, want three quarters", got)
	}
	// Javelin Toss in its place is a Spear, so its crits bleed too.
	const senjins, punctures = 707661, 805997
	plain := run(t, priority(build(t, barbarian.SpecHeadhunting, only(punctures)), nil, line{id: throwWeapon}), 20)
	javelin := run(t, priority(build(t, barbarian.SpecHeadhunting, only(punctures, senjins)), nil, line{id: throwWeapon}), 20)
	if plain.casts[puncture] != 0 || javelin.casts[puncture] < 5 {
		t.Errorf("%.1f Puncture Wounds from Throw Weapon and %.1f from Javelin Toss", plain.casts[puncture], javelin.casts[puncture])
	}
}

// Berserker comes from a ranged crit while Enraged, and brings Berserker Throws, likelier as it goes on.
func TestBerserker(t *testing.T) {
	const talent = 561397
	f := run(t, priority(build(t, barbarian.SpecHeadhunting, only(804138, 560564, 804137, talent)), nil, line{id: onslaught}, line{id: headhuntersSpear}, line{id: berserkerAxe}), 20)
	if share := f.casts[berserkerThrow] / (f.casts[axeHit] + f.casts[headhuntersSpear]); share < 0.05 || share > 0.62 {
		t.Errorf("%.2f Berserker Throws for each throw, want some, and 0.6 at most", share)
	}
}
