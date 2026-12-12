package felsworn

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// The spells' average damage at level 60 is what the server's conformance runs measured
// (apps/coa-gameplay-test/conformance/classes/felsworn.json in the server's source), with no more than their usual
// stats and with a lot of one.
func TestDamageIsTheServers(t *testing.T) {
	webdata.Load()
	k := classkit.Bare(ClassFelsworn, SpecInfernal, familyFelsworn)
	shares := coefficients()
	// The runs' character has 311 attack power, and Inner Demon's 10% where it's up.
	const usual, demon = 311, 1.1
	for _, want := range []struct {
		name     string
		id, i    int
		ap, sp   float64
		mult     float64
		measured float64
	}{
		{"Ruin", 501298, 0, 0, 0, 1, 2240},
		{"Ruin", 501298, 0, 0, 10000, 1, 15440},
		{"a tick of Bane of Chaos", lastChaos, 0, 0, 0, 1, 2285.5 / 7},
		{"a burst of Bane of Chaos", chaosHit, 0, 0, 0, demon, 599.6},
		{"a burst of Bane of Chaos", chaosHit, 0, 0, 10000, demon, 5879.6},
		{"Felwrath", 520693, 0, 0, 0, 1, 1291},
		{"Felwrath", 520693, 0, 0, 10000, 1, 5291},
		{"Infernal", infernal, 1, 0, 0, 1, 190},
		{"Infernal", infernal, 1, 0, 10000, 1, 10690},
		{"Sargeras Embrace", sargeras, 1, 0, 0, 1, 704},
		{"Sargeras Embrace", sargeras, 1, 0, 10000, 1, 9204},
		{"a pulse of Immolation Aura", 572617, 0, usual, 0, 1, 265.5},
		{"a pulse of Immolation Aura", 572617, 0, usual, 20000, 1, 6265.5},
		{"a pulse of Immolation Aura", 572617, 0, usual + 20000, 0, 1, 4865.5},
		{"Tyrant's Gaze", tyrantsGaze, 0, usual, 0, 1, 453},
		{"Tyrant's Gaze", tyrantsGaze, 0, usual + 20000, 0, 1, 7453},
	} {
		a := k.Ability(want.id)
		share, ok := shares[classkit.Effect{Spell: want.id, Index: want.i}]
		if !ok {
			share = shares[classkit.Effect{Spell: k.First(a), Index: want.i}]
		}
		got := want.mult * (average(a, want.i) + share.AP*want.ap + share.SP*want.sp)
		if math.Abs(got-want.measured) > 1 {
			t.Errorf("%s with %.0f attack and %.0f spell power: %.1f, want %.1f", want.name, want.ap, want.sp, got, want.measured)
		}
	}
	// Felwrath's burn is shared among its ticks.
	a, share := k.Ability(felwrathBurn), shares[classkit.Effect{Spell: felwrathBurn}]
	for power, measured := range map[float64]float64{0: 118.8, 10000: 1218.8} {
		if got := demon * felwrathTicks * (a.Value(0)/felwrathTicks + share.SP*power); math.Abs(got-measured) > 0.1 {
			t.Errorf("Felwrath burns for %.1f with %.0f spell power, want %.1f", got, power, measured)
		}
	}
}

// average is the middle of the roll of the ability's effect i.
func average(a *coac.Ability, i int) float64 {
	e := a.Effect(i)
	low, high := e.Range()
	return a.ModValue(i, a.RollAt(e, a.Level, float64(low+high)/2))
}

// The procs' chances are those the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	webdata.Load()
	k := classkit.Bare(ClassFelsworn, SpecSlayer, familyFelsworn)
	k.OwnChances = true
	for id, want := range map[int]float64{
		legionfall: 0.15, thousandCuts: 0.30, chaoticTalent: 0.08, malice: 0.60, felforged: 0.15, illidariMagi: 0.20,
		summoner: 0.05,
	} {
		if got := k.Chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: %g, want %g", k.Spells.Spell(id).SpellName, got, want)
		}
	}
}
