package ranger_test

import (
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/ranger"
)

const (
	falconstrike     = 806443
	perseverance     = 800088
	falconsCall      = 804715
	bird             = 804715
	woodlandArrow    = 806448
	emeraldArrow     = 806924
	flare            = 801935
	brand            = 560805
	falconRush       = 800295
	dragonhawkTamer  = 573056
	dragonhawkStrike = 705895
)

// Every fifth Quick Shot has the next be Falconstrike, for 30 Focus, which brings a War Falcon.
func TestFalconstrikeFollowsFiveQuickShots(t *testing.T) {
	f := run(t, priority(build(t, ranger.SpecFarstrider, only(573060)), nil, line{id: quickShot}), 20)
	if got := (f.casts[quickShot]) / f.casts[falconstrike]; got < 5 || got > 6.5 {
		t.Errorf("a Falconstrike for every %.1f casts of Quick Shot's button, want 5 or 6", got)
	}
	if f.casts[bird] < f.casts[falconstrike] {
		t.Errorf("%.1f strikes of War Falcons for %.1f Falconstrikes", f.casts[bird], f.casts[falconstrike])
	}
}

// A Horn readies Falconstrike and gives 3 Focus a second, so there are more of both.
func TestHornsFeedTheRotation(t *testing.T) {
	plain := run(t, priority(build(t, ranger.SpecFarstrider, only(573060)), nil, line{id: quickShot}), 20)
	horn := run(t, priority(build(t, ranger.SpecFarstrider, only(573060)), nil, line{id: perseverance}, line{id: quickShot}), 20)
	if horn.casts[perseverance] < 4 || horn.casts[falconstrike] < plain.casts[falconstrike]+3 {
		t.Errorf("%.1f Falconstrikes with %.1f Horns, %.1f with none", horn.casts[falconstrike], horn.casts[perseverance], plain.casts[falconstrike])
	}
	if total, without := horn.casts[quickShot]+horn.casts[falconstrike], plain.casts[quickShot]+plain.casts[falconstrike]; total < 1.1*without {
		t.Errorf("%.0f shots with the Horns' Focus, %.0f without", total, without)
	}
}

// Woodland Arrow brings the Horns back sooner.
func TestWoodlandArrowShortensHorns(t *testing.T) {
	lines := []line{{id: perseverance}, full(woodlandArrow, "5"), {id: quickShot}}
	with := run(t, priority(build(t, ranger.SpecFarstrider, only(806368)), nil, lines...), 10)
	without := run(t, priority(build(t, ranger.SpecFarstrider, none), nil, lines...), 10)
	if with.casts[woodlandArrow] < 5 || with.casts[perseverance] < without.casts[perseverance]+2 {
		t.Errorf("%.1f Horns with Woodland Arrow, %.1f without", with.casts[perseverance], without.casts[perseverance])
	}
}

// The flare of an Emerald Arrow cast with five Advantage burns five times.
func TestEmeraldArrowsFlare(t *testing.T) {
	f := run(t, priority(build(t, ranger.SpecFarstrider, only(804712)), nil, full(emeraldArrow, "5"), line{id: quickShot}), 20)
	landed := f.hits[emeraldArrow] + f.crits[emeraldArrow]
	if got := f.casts[flare] / landed; !near(got, 5, 0.1) {
		t.Errorf("%.2f burns for each flare, want 5", got)
	}
}

// Falcon's Call brings a War Falcon for each enemy, which fight beside the Ranger.
func TestFalconsCall(t *testing.T) {
	call := func(n int) float64 {
		return runOn(t, priority(build(t, ranger.SpecFarstrider, only(falconsCall)), nil, line{id: falconsCall}), 10, enemies(n, proto.MobType_MobTypeHumanoid)).casts[bird]
	}
	if one, four := call(1), call(4); one <= 0 || four < 3*one {
		t.Errorf("%.0f strikes against one enemy, %.0f against four", one, four)
	}
}

// Three Dream Flowers make the next Falconstrike free, so there's Focus for more shots.
func TestHighlander(t *testing.T) {
	shots := func(take int) float64 {
		f := run(t, priority(build(t, ranger.SpecFarstrider, but(take)), nil, line{id: quickShot}), 20)
		return f.casts[quickShot] + f.casts[falconstrike]
	}
	if with, without := shots(0), shots(707534); with <= without {
		t.Errorf("%.1f shots with Highlander, %.1f without", with, without)
	}
}

// Windrunner's Reach is for the undead, beasts and dragonkin.
func TestWindrunnersReach(t *testing.T) {
	crits := func(mob proto.MobType) float64 {
		f := runOn(t, priority(build(t, ranger.SpecFarstrider, only(573043)), nil, line{id: quickShot}), 100, enemies(1, mob))
		return f.crits[quickShot] / (f.hits[quickShot] + f.crits[quickShot])
	}
	if got := crits(proto.MobType_MobTypeUndead) - crits(proto.MobType_MobTypeHumanoid); got < 0.02 || got > 0.06 {
		t.Errorf("%.1f%% more crits on the undead, want 4%%", 100*got)
	}
}

// Thalassian Brand ticks once every 3 of its 15 sec.
func TestThalassianBrand(t *testing.T) {
	f := run(t, priority(build(t, ranger.SpecFarstrider, only(brand)), nil, line{id: brand}), 10)
	if got := (f.hits[brand] + f.crits[brand]) / f.casts[brand]; got < 4 || got > 6.1 {
		t.Errorf("%.1f ticks from each brand, want 5", got)
	}
}

// A War Falcon strikes with its own attack power and a share of the Ranger's, so it hits harder in
// better gear, and dives on every enemy with Falcon Rush when it comes.
func TestWarFalconsTakeTheRangersPower(t *testing.T) {
	falcons := func(player *proto.Player) fight {
		return run(t, priority(player, nil, line{id: quickShot}), 20)
	}
	geared := falcons(build(t, ranger.SpecFarstrider, only(573060)))
	naked := falcons(bare(build(t, ranger.SpecFarstrider, only(573060))))
	each := func(f fight) float64 { return f.damage[bird] / (f.hits[bird] + f.crits[bird]) }
	if got := each(geared) / each(naked); got < 1.15 {
		t.Errorf("a War Falcon's strike deals %.2f times as much in gear as without", got)
	}
	if geared.casts[falconRush] < 0.9*geared.casts[falconstrike] {
		t.Errorf("%.1f Falcon Rushes for %.1f Falconstrikes", geared.casts[falconRush], geared.casts[falconstrike])
	}
}

// A Dragonhawk from a Horn strikes with Dragonhawk Strike and gives the Ranger Focus each second.
func TestDragonhawk(t *testing.T) {
	f := run(t, priority(build(t, ranger.SpecFarstrider, only(dragonhawkTamer)), nil, line{id: perseverance}, line{id: quickShot}), 20)
	if f.casts[perseverance] < 4 || f.casts[dragonhawkStrike] < f.casts[perseverance] {
		t.Errorf("%.1f Dragonhawk Strikes for %.1f Horns", f.casts[dragonhawkStrike], f.casts[perseverance])
	}
}

// bare has the player wear nothing but its weapons.
func bare(player *proto.Player) *proto.Player {
	player.Coac.Link = strings.Replace(player.Coac.Link, leather, strings.Repeat(".", strings.Count(leather, ".")), 1)
	return player
}
