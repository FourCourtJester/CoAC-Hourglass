package chronomancer_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/chronomancer"
	"github.com/wowsims/wotlk/sim/coac/classtest"
)

// The server's rules for Time heal an ally that's hurt, and deal damage when none is.
func TestTimeDefaultRotation(t *testing.T) {
	bare := run(t, build(t, chronomancer.SpecTime, none), 20)
	first := run(t, build(t, chronomancer.SpecTime, every), 20)
	second := run(t, build(t, chronomancer.SpecTime, others(t, chronomancer.SpecTime)), 20)
	t.Logf("%.1f DPS with no talents, %.1f and %.1f with each side of the choices", bare.dps, first.dps, second.dps)
	if first.dps <= bare.dps || second.dps <= bare.dps {
		t.Error("talents didn't raise the damage")
	}
	for _, id := range []int32{574345, 520707, 802597, 582760} {
		if first.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
	if first.casts[504575] != 0 {
		t.Errorf("Epoch cast %.1f times with nobody hurt", first.casts[504575])
	}
	if first.casts[572635] > 1 {
		t.Errorf("Accelerate cast %.1f times in five minutes", first.casts[572635])
	}
}

// Epoch deals damage, and Ripple pulses, only with Aeon of Oblivion up.
func TestAeonOfOblivion(t *testing.T) {
	rotation := []line{{id: 806296}, {id: 504575}}
	without := run(t, priority(build(t, chronomancer.SpecTime, every), []int32{806290}, rotation...), 20)
	if without.dps != 0 || without.casts[504575] <= 0 {
		t.Errorf("%.1f DPS from %.1f Epochs with Aeon of Renewal", without.dps, without.casts[504575])
	}
	with := run(t, priority(build(t, chronomancer.SpecTime, every), []int32{806293}, rotation...), 50)
	if with.damage[583921] <= 0 || with.damage[560387] <= 0 {
		t.Fatalf("Epoch dealt %.0f and Ripple %.0f with Aeon of Oblivion", with.damage[583921], with.damage[560387])
	}
	if math.Abs(with.casts[583921]-with.casts[504575]) > 0.1 {
		t.Errorf("%.1f Epochs struck %.1f times", with.casts[504575], with.casts[583921])
	}
	if per := with.casts[560387] / with.casts[806296]; per < 9 || per > 10 {
		t.Errorf("a Ripple pulses %.1f times, want 10", per)
	}
}

// Each talent that only damage can show raises it, for a Time that fights with its heals.
func TestTimeTalents(t *testing.T) {
	rotation := []line{{id: 801304}, {id: 803897, mana: "20%"}, {id: 806296}, {id: 504575}}
	player := func(without ...int) float64 {
		return run(t, priority(build(t, chronomancer.SpecTime, but(without...)), []int32{806293}, rotation...), 300).dps
	}
	all := player()
	for id, name := range map[int]string{
		560383: "Sands of Life", 706779: "Time Wizard", 706102: "Carbon Dating", 706131: "Timeless", 806302: "Shimmering Shard",
		807036: "Ideal Time",
	} {
		if without := player(id); without >= all {
			t.Errorf("%s: %.1f DPS with it, %.1f without", name, all, without)
		}
	}
}

// Aeon of Oblivion takes a quarter off Epoch's mana, so there are more of them.
func TestOblivionChangesEpoch(t *testing.T) {
	epochs := func(aeon int32) float64 {
		f := run(t, priority(build(t, chronomancer.SpecTime, but(807036, 706096)), []int32{aeon}, line{id: 504575}), 300)
		return f.casts[504575]
	}
	if with, without := epochs(806293), epochs(806290); with < without*1.1 {
		t.Errorf("%.1f Epochs with Aeon of Oblivion, %.1f with Aeon of Renewal: its mana isn't cheaper", with, without)
	}
}

// The fight starts in the Aeon the planner has switched on, as if it was cast before the pull.
func TestPlannedAeon(t *testing.T) {
	fightIn := func(planned int32, before ...int32) fight {
		player := priority(build(t, chronomancer.SpecTime, but(807036, 706096)), before, line{id: 504575})
		if planned != 0 {
			classtest.Planned(player, planned)
		}
		return run(t, player, 300)
	}
	if none := fightIn(0); none.damage[583921] != 0 {
		t.Errorf("Epoch dealt %.0f with no Aeon", none.damage[583921])
	}
	if renewal := fightIn(806290); renewal.damage[583921] != 0 {
		t.Errorf("Epoch dealt %.0f with Aeon of Renewal", renewal.damage[583921])
	}
	planned, cast := fightIn(806293), fightIn(0, 806293)
	if planned.damage[583921] <= 0 {
		t.Fatal("Epoch dealt nothing with Aeon of Oblivion switched on")
	}
	// Its cheaper mana lasts too: as many Epochs as when it's cast.
	if math.Abs(planned.casts[504575]/cast.casts[504575]-1) > 0.03 {
		t.Errorf("%.1f Epochs with Aeon of Oblivion switched on, %.1f with it cast", planned.casts[504575], cast.casts[504575])
	}
}
