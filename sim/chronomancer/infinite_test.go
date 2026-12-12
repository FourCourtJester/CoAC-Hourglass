package chronomancer_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/chronomancer"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// A better Infinite rotation than the server's rules: the cooldowns, and Chromatic Shard only once
// Anomaly Spikes have made it quick.
var infiniteRotation = []line{
	{id: 570067}, {id: 520043, debuff: 572835}, {id: 801304}, {id: 803897, mana: "20%"},
	{id: 567544, aura: 503829, stacks: "8"}, {id: 572835, missing: true}, {id: 572578}, {id: 802597, missing: true},
	{id: 582760, aura: 542728}, {id: 574345},
}

// The server's rotation plays with no talents, with one of each choice, and with every talent, and
// more talents deal more damage.
func TestInfiniteDefaultRotation(t *testing.T) {
	bare := run(t, build(t, chronomancer.SpecInfinite, none), 20)
	first := run(t, build(t, chronomancer.SpecInfinite, every), 20)
	second := run(t, build(t, chronomancer.SpecInfinite, others(t, chronomancer.SpecInfinite)), 20)
	t.Logf("%.1f DPS with no talents, %.1f and %.1f with each side of the choices", bare.dps, first.dps, second.dps)
	if first.dps <= bare.dps || second.dps <= bare.dps {
		t.Error("talents didn't raise the damage")
	}
	for _, id := range []int32{574345, 572835, 802597, 572578, 582760, 567544, 503826} {
		if first.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
}

// Every spell and proc of Infinite's shows up in a fight that casts them all.
func TestInfiniteSpells(t *testing.T) {
	rotation := append([]line{{id: 801281}}, infiniteRotation...)
	f := run(t, priority(build(t, chronomancer.SpecInfinite, others(t, chronomancer.SpecInfinite)), nil, rotation...), 50)
	t.Logf("%.1f DPS", f.dps)
	for _, id := range []int32{
		574345, 572835, 572578, 802597, 582760, 567544, // the spells
		801282, // Gravity Bomb's explosion
		503826, // Anomaly Spike
		801269, // Shifting Chaos
		806313, // Infinite Keeper
		803706, // Hasty Strike
	} {
		if f.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
	for _, id := range []int32{504726, 503829, 572723, 680947, 503903, 542728, 592010, 807571, 803897} {
		if f.uptime[id] <= 0 {
			t.Errorf("aura %d never came up", id)
		}
	}
}

// Each talent that only damage can show raises it.
func TestInfiniteTalents(t *testing.T) {
	player := func(without ...int) float64 {
		return run(t, priority(build(t, chronomancer.SpecInfinite, but(without...)), nil, infiniteRotation...), 300).dps
	}
	all := player()
	for id, name := range map[int]string{
		503825: "Anomaly Spikes", 503831: "Unearthed Power", 572357: "Time Means Nothing", 806337: "Hourglass of Eternity",
		706040: "Infinity Crash", 706059: "Shifting Chaos", 560528: "Infinite Horizon", 704489: "Erasion", 583248: "Aeon Rend",
		572722: "Null Orbs", 583245: "Chaotic Time", 806312: "Infinite Keeper", 560949: "Impeccable Timing",
		560948: "Ahead of the Game",
	} {
		if without := player(id); without >= all {
			t.Errorf("%s: %.1f DPS with it, %.1f without", name, all, without)
		}
	}
}

// Pure Chaos's Time Loop throws its shards only while Incarnation of Chaos is up, one at once and
// three more a second apart.
func TestTimeLoop(t *testing.T) {
	f := run(t, priority(build(t, chronomancer.SpecInfinite, but(807578, 583248)), nil, line{id: 570067}, line{id: 574345}), 200)
	if f.uptime[807571] <= 0 || f.uptime[807571] > f.uptime[570067]+3 {
		t.Fatalf("Time Loop is up %.1f sec, Incarnation of Chaos %.1f", f.uptime[807571], f.uptime[570067])
	}
	// Without Aeon Rend or a cast of its own, every shard is a loop's: more than one a second.
	if perSecond := f.casts[567544] / f.uptime[807571]; perSecond < 1 || perSecond > 1.7 {
		t.Errorf("%.2f shards for each second of Time Loop", perSecond)
	}
}

// On several enemies, Melt Reality copies a fifth of the periodic damage on its target to the others.
func TestMeltRealityReplicates(t *testing.T) {
	player := func() *proto.Player {
		return priority(build(t, chronomancer.SpecInfinite, but(806312, 706059, 503825)), nil, line{id: 572835, missing: true})
	}
	if one := run(t, player(), 20); one.damage[807570] != 0 {
		t.Errorf("Melt Reality copied %.0f damage with nobody near", one.damage[807570])
	}
	three := runOn(t, player(), 100, enemies(3, proto.MobType_MobTypeBeast))
	landed := three.hits[807570] / (three.hits[807570] + three.misses[807570])
	share := three.damage[807570] / three.damage[572835] / 2 / landed
	// PvE Power scales a copy again: 495 of it on this gear, 24.75%.
	if want := 0.2 * 1.2475; math.Abs(share-want) > 0.002 {
		t.Errorf("each enemy near takes %.4f of the periodic damage, want %.4f", share, want)
	}
}

// An enemy takes the ticks of one vortex at a time, so Infinite Keeper never ticks more than once a
// second on it.
func TestKeeperVortexesDontStack(t *testing.T) {
	f := run(t, priority(build(t, chronomancer.SpecInfinite, every), nil, line{id: 572578}, line{id: 574345}), 50)
	if f.hits[806313] <= 0 || f.hits[806313] > 300 || f.casts[806313]*6 <= f.hits[806313] {
		t.Errorf("%.1f vortexes ticked %.1f times", f.casts[806313], f.hits[806313])
	}
}
