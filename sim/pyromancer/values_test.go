package pyromancer

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// The spells' damage at level 60 is what the server's conformance runs measured with no spell power and with a
// thousand (apps/coa-gameplay-test/conformance/classes/pyromancer.json in the server's source). The
// Pyromancer's damage is cut by a fifth there, as it is in the sim.
func TestDamageIsTheServers(t *testing.T) {
	webdata.Load()
	const tuning = 0.8
	k := classkit.Bare(ClassPyromancer, SpecDraconic, familyPyromancer)
	shares := coefficients()
	for _, want := range []struct {
		name        string
		id, i       int
		none, power float64
	}{
		{"a tick of Blaze", 572160, 0, 276.5, 511.5},
		{"Echo of Nozdormu", echo, 0, 1037, 1877},
		{"Destroyer's Maw", 502112, 0, 851, 0},
		{"a tick of Infernus", infernus, 0, 147, 307},
		{"a hit of the volcano", volcano, 0, 234.5, 322.5},
	} {
		a := k.Ability(want.id)
		base := a.ValueAt(a.Effect(want.i), a.Level)
		share := shares[classkit.Effect{Spell: k.First(a), Index: want.i}].SP
		if got := tuning * base; math.Abs(got-want.none) > 1 {
			t.Errorf("%s deals %.1f, want %.1f", want.name, got, want.none)
		}
		if got := tuning * (base + 1000*share); want.power > 0 && math.Abs(got-want.power) > 1.5 {
			t.Errorf("%s deals %.1f with 1000 spell power, want %.1f", want.name, got, want.power)
		}
	}
}

// The procs' chances are those the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	webdata.Load()
	k := classkit.Bare(ClassPyromancer, SpecIncineration, familyPyromancer)
	k.OwnChances = true
	for id, want := range map[int]float64{
		flamecastingTalent: 0.25, superheated: 0.10, deathwing: 0.30, draconicRage: 0.25, aspectOfTime: 0.33,
		eternity: 0.20, soulOfTheDragon: 0.15, wildMagic: 0.50, firelord: 0.05, wreath: 0.10, firedUp: 0.40,
	} {
		if got := k.Chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
	roasted := classkit.Bare(ClassPyromancer, SpecIncineration, familyPyromancer, 707482)
	if got := roasted.Chance(firedUp); math.Abs(got-0.70) > 1e-9 {
		t.Errorf("Fired Up! gives an Ember back %g of the time with Roasted Alive, want 0.7", got)
	}
}
