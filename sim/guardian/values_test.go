package guardian

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// What the spells deal is what the server's conformance runs measured
// (apps/coa-gameplay-test/conformance/classes/guardian.json in the server's source).

func near(got, want float64) bool { return math.Abs(got-want) < 1e-3 }

// A point of attack power adds 2.4/14 of a one-hander's normalized damage, times the spell's percent.
func TestWeaponStrikesAreTheServers(t *testing.T) {
	webdata.Load()
	k := classkit.Bare(ClassGuardian, SpecGladiator, familyGuardian)
	for _, want := range []struct {
		name  string
		id    int
		slope float64
	}{
		{"Centurion Strike", 802738, 0.4714286}, {"Reprisal", 802744, 0.2314286}, {"Broad Sweep", 504182, 0.216},
		{"Press the Attack", pressHit, 0.1285714},
	} {
		a := k.Ability(want.id)
		if !classkit.Normalized(a) {
			t.Errorf("%s isn't normalized", want.name)
		}
		if got := classkit.WeaponHit(a, 2.4/14, 0, false) - classkit.WeaponHit(a, 0, 0, false); !near(got, want.slope) {
			t.Errorf("%s: %.4f for a point of attack power, want %.4f", want.name, got, want.slope)
		}
	}
}

// Grand Entrance's three ticks are 609 with no attack power and 8,649 with 10,408.
func TestGrandEntranceTicks(t *testing.T) {
	webdata.Load()
	a := classkit.Bare(ClassGuardian, SpecGladiator, familyGuardian).Ability(landing)
	share := a.Bonus.APDotBonus
	for power, want := range map[float64]float64{0: 609, 10408: 8649} {
		if got := 3 * (a.Value(2) + math.Floor(power*share)); got != want {
			t.Errorf("%.0f with %.0f attack power, want %.0f", got, power, want)
		}
	}
}

// The talents change the spells as measured.
func TestTalentsAreTheServers(t *testing.T) {
	webdata.Load()
	for _, want := range []struct {
		name         string
		spec, talent int
		got          func(k *classkit.Kit) float64
		want         float64
	}{
		{"Legion Commander's crit chance", SpecInspiration, 704535, func(k *classkit.Kit) float64 { return k.Value(harrowingTaste, 2) }, 100},
		{"Legion Commander's damage", SpecInspiration, 704535, func(k *classkit.Kit) float64 { return k.Value(harrowingTaste, 1) }, 150},
		{"Harrowing Melody's damage", SpecInspiration, 0, func(k *classkit.Kit) float64 { return k.Value(harrowingTaste, 1) }, 50},
		{"Echoes of War with War Drums", SpecInspiration, warDrums, func(k *classkit.Kit) float64 { return k.Value(echoUp, 0) }, 20},
		{"Echoes of War", SpecInspiration, 0, func(k *classkit.Kit) float64 { return k.Value(echoUp, 0) }, 15},
		{"Reprisal's Energy", SpecGladiator, 0, func(k *classkit.Kit) float64 { return k.Value(reprisalEnergy, 0) }, 20},
		{"Reprisal's Energy with Valiance", SpecGladiator, 705324, func(k *classkit.Kit) float64 { return k.Value(reprisalEnergy, 0) }, 40},
		{"Glory's Ram", SpecGladiator, 0, func(k *classkit.Kit) float64 { return k.Value(executioner, 0) }, 150},
		{"Valiant Knight's Pulverize", SpecVanguard, 0, func(k *classkit.Kit) float64 { return k.Value(valiantKnightUp, 1) }, 25},
		{"Valiant Effort's chance", SpecVanguard, 0, func(k *classkit.Kit) float64 { return 100 * k.Chance(valiantEffort) }, 25},
		{"Elegant Combat's chance", SpecInspiration, 0, func(k *classkit.Kit) float64 { return 100 * k.Chance(elegantCombat) }, 20},
		{"Valiant Warrior's chance", SpecVanguard, 0, func(k *classkit.Kit) float64 { return 100 * k.Chance(valiantWarrior) }, 50},
		{"Wreck Formation's chance", SpecVanguard, 0, func(k *classkit.Kit) float64 { return 100 * k.Chance(wreck) }, 50},
	} {
		if got := want.got(classkit.Bare(ClassGuardian, want.spec, familyGuardian, want.talent)); !near(got, want.want) {
			t.Errorf("%s: %g, want %g", want.name, got, want.want)
		}
	}
}
