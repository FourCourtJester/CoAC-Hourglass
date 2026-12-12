package barbarian

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a level 60 Barbarian of the spec with no talents, gear or sim: enough to read its spells.
func bare(spec int) *Barbarian {
	webdata.Load()
	data, spells := coac.SimData()
	g := &generic.Generic{}
	g.Caster = coac.NewCaster(nil, &coac.Character{Class: data.Class(ClassBarbarian), SpecID: spec, Level: 60})
	return &Barbarian{
		g: g, spec: spec, spells: spells,
		known: map[int]bool{}, values: map[[2]int]float64{}, chances: map[int]float64{},
	}
}

// The spells' rolls and shares of attack power at level 60 are those the server's conformance runs
// measured (apps/coa-gameplay-test/conformance/classes/barbarian.json in the server's source).
func TestBaseDamageIsTheServers(t *testing.T) {
	b := bare(SpecBrutality)
	for _, want := range []struct {
		name      string
		id, i     int
		low, high float64
		share     float64
	}{
		{"Ancestral Strike", 802450, 0, 291, 291, 0.4},
		{"Smash", 501034, 0, 232, 232, 0},
		{"Smash's weapon", 501034, 2, 165, 165, 0},
		{"Smash's off hand", 578284, 0, 232, 232, 0},
		{"Barbaric Whirl's weapon", 500453, 0, 135, 135, 0},
		{"Barbaric Whirl", 500453, 1, 53, 53, 0},
		{"Whirling Advance", 504916, 0, 71, 84, 0.15},
		{"Headbutt", 520711, 1, 200, 233, 0.375},
		{"Throw Weapon", 572614, 0, 161, 161, 0},
		{"Throw Weapon's weapon", 572614, 1, 125, 125, 0},
		{"Headhunter's Spear", 503406, 0, 286, 286, 0},
		{"Barbed Spear", 560558, 0, 271, 271, 0},
		{"Keg Smash", 572331, 0, 269, 320, 0.15},
		{"Breath of The North", 802391, 0, 256, 313, 0.2},
		{"Hodir's Wrath", 800152, 1, 1497, 1694, 1.2},
		{"Ancestral Combat's weapon", ancestralCombatHit, 0, 100, 100, 0},
		{"Maximum Carnage", carnageHit, 0, 150, 154, 0.3},
	} {
		a := b.ability(want.id)
		e := a.Effect(want.i)
		lo, hi := e.Range()
		low, high := a.RollAt(e, a.Level, float64(lo)), a.RollAt(e, a.Level, float64(hi))
		if math.Abs(low-want.low) > 1 || math.Abs(high-want.high) > 1 {
			t.Errorf("%s: %.2f to %.2f, want %.2f to %.2f", want.name, low, high, want.low, want.high)
		}
		if _, share := a.Coefficients(want.i, false); want.share > 0 && math.Abs(share-want.share) > 1e-6 {
			t.Errorf("%s: %.4f of attack power, want %.4f", want.name, share, want.share)
		}
	}
}

// A weapon strike's damage is what the server's runs read for its formula: a 3.6 sec axe of 90.86 to 127.3
// with 379 attack power, or a thrown dagger of 33 to 63 with 183 ranged, on a target with 528 armor, the
// class's 6% tuning included. For the spells that deal flat damage besides, it says which comes first.
func TestWeaponStrikesAreTheServers(t *testing.T) {
	b := bare(SpecBrutality)
	axe, dagger := (90.86+127.3)/2+379.0/14*3.3, (33.0+63)/2+183.0/14*2.8
	cleaver := ((17.325+28.875)/2 + 379.0/14*2.4) / 2
	const kept = 5500.0 / (5500 + 528) * 1.06
	for _, want := range []struct {
		name       string
		id         int
		roll, hand float64
		is         float64
	}{
		{"Smash", 501034, axe, 1, 541.01},
		{"Smash's off hand", 578284, cleaver, 0.5, 182.46},
		{"Barbaric Whirl", 500453, axe, 1, 310.32},
		{"Throw Weapon", 572614, dagger, 1, 257.99},
		{"Barbed Spear", 560558, dagger, 1, 393.01},
		{"Headhunter's Spear", 503406, dagger, 1, 391.16},
		{"Berserker Throw", berserkerThrow, dagger, 1, 62.21},
	} {
		// The server drops the fractions on the way.
		if got := weaponHit(b.ability(want.id), want.roll, 0, want.hand) * kept; math.Abs(got-want.is) > 1 {
			t.Errorf("%s deals %.1f, want %.1f", want.name, got, want.is)
		}
	}
}

// The procs' chances are those the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	b := bare(SpecAncestry)
	for id, want := range map[int]float64{
		ancestralCombat: 0.25, drinkingFrenzy: 0.15, sustainingSwings: 0.08, legacyOfTheAmani: 0.25,
		crusherReset1: 0.10, crusherReset2: 0.20, gurubashiTechnique: 0.25,
	} {
		if got := b.chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
}
