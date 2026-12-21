package cultist_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/cultist"
)

func TestGodbladeDefaultRotation(t *testing.T) {
	bare := run(t, build(t, cultist.SpecGodblade, none), 20)
	first := run(t, build(t, cultist.SpecGodblade, every), 20)
	second := run(t, build(t, cultist.SpecGodblade, others(t, cultist.SpecGodblade)), 20)
	t.Logf("%.1f DPS with no talents, %.1f and %.1f with each side of the choices", bare.dps, first.dps, second.dps)
	if first.dps <= bare.dps || second.dps <= bare.dps {
		t.Error("talents didn't raise the damage")
	}
	for _, id := range []int32{502122, 806830, 578263, 502141, 804999} {
		if first.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
}

// Godblade's cooldowns and procs all take part when the rotation uses them.
func TestGodbladeSpells(t *testing.T) {
	player := priority(build(t, cultist.SpecGodblade, every), []int32{803339},
		681104, 805115, 560321, 572103, 806250, 806830, 578263, 502141, 502122, 572846, 802575)
	f := run(t, player, 20)
	t.Logf("%.1f DPS", f.dps)
	for _, id := range []int32{
		807083, // Rift's share of Hammer of Twilight
		707750, // Voidforged Edge
		806596, // Thoughtseize
		578263, // Netherstrike
	} {
		if f.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
	for _, id := range []int32{681104, 805115, 560322, 806250, 300277, 300274, 561288} {
		if f.uptime[id] <= 0 {
			t.Errorf("aura %d never came up", id)
		}
	}
	// Voidforged Edge deals 30% of each auto attack again. The copy keeps the swing's PvE Power
	// (AscensionInheritsPowerScaling): the test character's, to the cap, doesn't scale it a second time.
	want := 0.3
	if share := f.damage[707750] / f.damage[0]; math.Abs(share-want) > 0.01 {
		t.Errorf("Voidforged Edge dealt %.1f%% of the auto attacks' damage, want %.1f%%", share*100, want*100)
	}
}

// Blade of the Empire has 3 charges and gets one back every 6 sec: a fight has those and one more
// for each 6 sec, however often the rotation asks.
func TestBladeOfTheEmpireCharges(t *testing.T) {
	player := priority(build(t, cultist.SpecGodblade, none), nil, 502122)
	f := run(t, player, 5)
	if most := 3 + 300.0/6 + 1; f.casts[502122] > most || f.casts[502122] < 3 {
		t.Errorf("%.1f casts, want 3 to %.0f", f.casts[502122], most)
	}
}

// Netherstrike needs a target below 35% health without Voidseeker.
func TestNetherstrikeNeedsALowTarget(t *testing.T) {
	low := run(t, priority(build(t, cultist.SpecGodblade, but(560320)), nil, 578263), 5)
	seeking := run(t, priority(build(t, cultist.SpecGodblade, every), nil, 578263), 5)
	if low.casts[578263] <= 0 || seeking.casts[578263] <= low.casts[578263] {
		t.Errorf("%.1f casts without Voidseeker, %.1f with it", low.casts[578263], seeking.casts[578263])
	}
}

func TestGodbladeTalentsRaiseDamage(t *testing.T) {
	for name, id := range map[string]int{
		"Book of N'Zoth": 806768, "God Blade": 680377, "Hand of N'Zoth": 704869, "Hysterical Momentum": 300275,
		"Nutcase": 805117, "Rift": 806250, "Touch of the Void": 680508, "Voidborne": 681104, "Voidforged Edge": 704871,
		"Warrior of the Old Gods": 802047,
	} {
		gain := talentGain(t, cultist.SpecGodblade, id, []int32{803339},
			681104, 806250, 806830, 578263, 502141, 502122, 802575)
		t.Logf("%s: %+.1f%%", name, gain*100)
		if gain <= 0 {
			t.Errorf("%s made the damage %.1f%% lower", name, -gain*100)
		}
	}
}

// Voidborne's damage and crit are there only while it's up, not for knowing it.
func TestVoidborneOnlyWhileUp(t *testing.T) {
	if gain := talentGain(t, cultist.SpecGodblade, 681104, nil, 806830, 502141, 502122); math.Abs(gain) > 1e-9 {
		t.Errorf("Voidborne uncast changed the damage by %.1f%%", gain*100)
	}
}

// Rift's copy of a Hammer of Twilight hits its target and up to 8 enemies in front, and a Hammer
// that misses keeps Rift for the next: each Rift is used once, on 9 of 12 enemies.
func TestRiftCleaves(t *testing.T) {
	player := func() *proto.Player {
		return priority(build(t, cultist.SpecGodblade, every), []int32{803339}, 806250, 806830, 502122)
	}
	one := runOn(t, player(), 20, enemies(1))
	twelve := runOn(t, player(), 20, enemies(12))
	t.Logf("%.2f copies a Rift on one enemy, %.2f on twelve", one.casts[807083]/one.casts[806250], twelve.casts[807083]/twelve.casts[806250])
	if per := one.casts[807083] / one.casts[806250]; per < 0.97 || one.misses[806830] <= 0 {
		t.Errorf("%.2f copies a Rift on one enemy with %.2f Hammers missed, want 1 and some", per, one.misses[806830])
	}
	if per := twelve.casts[807083] / twelve.casts[806250]; per < 8.5 || per > 9 {
		t.Errorf("%.2f copies a Rift on twelve enemies, want 9", per)
	}
}
