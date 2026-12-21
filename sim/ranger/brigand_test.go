package ranger_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/ranger"
)

const (
	assault      = 503103
	suckerPunch  = 681235
	dirtyBlades  = 680276
	dirtyHit     = 520571
	quills       = 561186
	skewer       = 800093
	vipersBite   = 803104
	vipersStrike = 803105
	vipersVenom  = 803106
	offHandWild  = 560962
	outmaneuver  = 557325
	decoyStrike  = 557328
	hookshot     = 802397
	hooked       = 803852
	ravage       = 803864
)

// A polearm leaves no off hand to strike with, and Skewer needs one.
func TestBrigandsWeapons(t *testing.T) {
	lines := []line{{id: skewer}, {id: wildStrike}}
	pole := run(t, priority(build(t, ranger.SpecBrigand, every), nil, lines...), 10)
	knives := run(t, priority(armed(build(t, ranger.SpecBrigand, every), daggers), nil, lines...), 10)
	if pole.casts[skewer] < 1 || pole.casts[offHandWild] != 0 {
		t.Errorf("with a polearm, %.1f Skewers and %.1f off hand strikes", pole.casts[skewer], pole.casts[offHandWild])
	}
	if knives.casts[skewer] != 0 || knives.casts[offHandWild] < 50 {
		t.Errorf("with daggers, %.1f Skewers and %.1f off hand strikes", knives.casts[skewer], knives.casts[offHandWild])
	}
}

// Wild Strike's off hand strike gets the rank's flat bonus too, halved with the weapon
// (live-2026-12-20): without it the off hand dealt a sixth of the main hand.
func TestWildStrikesOffHandBonus(t *testing.T) {
	f := run(t, priority(armed(build(t, ranger.SpecBrigand, none), daggers), nil, line{id: wildStrike}), 20)
	main, off := f.damage[wildStrike]/f.hits[wildStrike], f.damage[offHandWild]/f.hits[offHandWild]
	if off < 0.35*main || off > 0.55*main {
		t.Errorf("off hand %.0f a hit against %.0f in the main hand, want 35-55%%", off, main)
	}
}

// Dirty Blades deals 70% of each auto attack again, and Stonemason's Secret keeps it up longer.
func TestDirtyBlades(t *testing.T) {
	lines := []line{{id: dirtyBlades, aura: advantage, stacks: "5"}, {id: wildStrike}}
	f := run(t, priority(build(t, ranger.SpecBrigand, only(dirtyBlades)), nil, lines...), 40)
	if f.uptime[dirtyBlades] < 100 || f.casts[dirtyHit] < 20 {
		t.Fatalf("Dirty Blades is up for %.0f s and hits %.0f times", f.uptime[dirtyBlades], f.casts[dirtyHit])
	}
	// One Dirty Blades, then every Advantage to Skullpiercer.
	kept := func(stonemasons bool) float64 {
		take := but()
		if !stonemasons {
			take = but(524654)
		}
		return run(t, priority(build(t, ranger.SpecBrigand, take), nil,
			line{id: dirtyBlades, aura: advantage, stacks: "5", without: dirtyBlades}, full(skullpiercer, "5"), line{id: wildStrike}), 20).uptime[dirtyBlades]
	}
	if with, without := kept(true), kept(false); with < without+10 {
		t.Errorf("Dirty Blades is up for %.0f s with Stonemason's Secret, %.0f s without", with, without)
	}
}

// Every second crit of Skullpiercer has Assault's button cast Sucker Punch, long before the target is
// low enough for Assault.
func TestDirtyFighter(t *testing.T) {
	lines := []line{{id: assault}, full(skullpiercer, "3"), {id: wildStrike}}
	f := run(t, priority(build(t, ranger.SpecBrigand, every), nil, lines...), 20)
	if f.casts[suckerPunch] < 2 {
		t.Errorf("%.1f Sucker Punches", f.casts[suckerPunch])
	}
	if f := run(t, priority(build(t, ranger.SpecBrigand, but(806978)), nil, lines...), 5); f.casts[suckerPunch] != 0 {
		t.Errorf("%.1f Sucker Punches without Dirty Fighter", f.casts[suckerPunch])
	}
}

// Viper's Bite strikes four times, with another strike for each that hits a bleeding target.
func TestVipersBite(t *testing.T) {
	f := run(t, priority(build(t, ranger.SpecBrigand, others(t, ranger.SpecBrigand)), nil,
		line{id: ravage, missing: true}, line{id: vipersBite, debuff: ravage}, line{id: wildStrike}), 20)
	if got := f.casts[vipersStrike] / f.hits[vipersBite]; !near(got, 4, 0.05) {
		t.Errorf("%.2f strikes for each Viper's Bite, want 4", got)
	}
	if got := f.casts[vipersVenom] / (f.hits[vipersStrike] + f.crits[vipersStrike]); got < 0.9 {
		t.Errorf("%.2f more strikes for each on a bleeding target", got)
	}
}

// Outmaneuver readies Decoy Strike, and Hookshot on a bleeding target Hooked: one for one.
func TestSpellsWithASecondPress(t *testing.T) {
	f := run(t, priority(build(t, ranger.SpecBrigand, every), nil, line{id: decoyStrike, debuff: 0}, line{id: hooked}, line{id: ravage, missing: true},
		line{id: hookshot, debuff: ravage}, line{id: outmaneuver}, line{id: wildStrike}), 20)
	if f.casts[outmaneuver] < 4 || !near(f.casts[decoyStrike], f.casts[outmaneuver], 0.15) {
		t.Errorf("%.1f Decoy Strikes for %.1f Outmaneuvers", f.casts[decoyStrike], f.casts[outmaneuver])
	}
	if f.casts[hookshot] < 3 || f.casts[hooked] < 0.6*f.casts[hookshot] || f.casts[hooked] > f.casts[hookshot] {
		t.Errorf("%.1f Hooked for %.1f Hookshots", f.casts[hooked], f.casts[hookshot])
	}
}

// Quills has what ticks on its target last longer, and tears it open.
func TestBarbedQuills(t *testing.T) {
	const barbed = 801472
	lines := []line{full(quills, "1"), {id: wildStrike}}
	with := run(t, priority(build(t, ranger.SpecBrigand, others(t, ranger.SpecBrigand)), nil, lines...), 10)
	if with.casts[quills] < 10 || with.casts[barbed] < with.casts[quills] {
		t.Errorf("%.1f bleeds for %.1f Quills", with.casts[barbed], with.casts[quills])
	}
}
