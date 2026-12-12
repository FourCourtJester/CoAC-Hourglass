package starcaller

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a level 60 Starcaller of the spec with no talents, gear or sim: enough to read its spells.
func bare(spec int) *Starcaller {
	webdata.Load()
	data, spells := coac.SimData()
	g := &generic.Generic{}
	g.Caster = coac.NewCaster(nil, &coac.Character{Class: data.Class(ClassStarcaller), SpecID: spec, Level: 60})
	return &Starcaller{
		g: g, spec: spec, spells: spells,
		known: map[int]bool{}, values: map[[2]int]float64{}, chances: map[int]float64{},
	}
}

// The spells' rolls at level 60, before the caster's stats, are those the server's conformance runs
// measured (apps/coa-gameplay-test/conformance/classes/starcaller*.json in the server's source).
func TestBaseDamageIsTheServers(t *testing.T) {
	c := bare(SpecSentinel)
	for _, want := range []struct {
		name      string
		id, i     int
		low, high float64
	}{
		{"Scattered Star", scatteredStar, 0, 73, 74},
		{"Starfire Shot", starfireFlat, 0, 128, 128},
		{"Huntress Shot", 680589, 0, 2, 2},
		{"Trueshot", 562322, 1, 97, 97},
		{"Moon Arrow", 803925, 0, 202, 202},
		{"Fan of Knives", 681545, 0, 90, 94},
		{"Astral Blade", astralBlade, 0, 474, 475},
		{"Umbral Blade", 681565, 0, 503, 526},
		{"Starsweep", 806811, 0, 228, 231},
		{"Bonds of Justice", bondsOfJusticeHit, 0, 440, 440},
		{"Starfire Shot's burn", loshoBurn, 0, 120, 120},
		{"Aspect of the Stars", aspectStars, 1, 31, 31},
		{"Celestial Strike's mana", celestialStrikeMana, 1, 79, 79},
		{"Aspect of the Moonwell's damage", aspectMoonwell, 0, 100, 100},
		{"Aspect of the Moonwell's mana", aspectMoonwell, 1, 100, 100},
	} {
		a := c.ability(c.spells.Spell(want.id))
		e := a.Effect(want.i)
		lo, hi := e.Range()
		low, high := a.RollAt(e, a.Level, float64(lo)), a.RollAt(e, a.Level, float64(hi))
		if math.Abs(low-want.low) > 0.5 || math.Abs(high-want.high) > 0.5 {
			t.Errorf("%s: %.2f to %.2f, want %.2f to %.2f", want.name, low, high, want.low, want.high)
		}
	}
}

// Each spell the character casts finds the terms of its line: a rank that isn't in the data's chain
// would lose them.
func TestEveryRankHasItsTerms(t *testing.T) {
	c := bare(SpecSentinel)
	for _, id := range []int{680589, 803925, 804469, 562322, 302569, 681545, 806811, 802473, 502339, astralBlade, 574165} {
		found := false
		for i := 0; i < 3; i++ {
			_, ok := c.termsOf(id, i)
			found = found || ok
		}
		if !found {
			t.Errorf("%d has no terms", id)
		}
	}
}

// The procs' chances are those the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	c := bare(SpecSentinel)
	for id, want := range map[int]float64{
		starfirePower: 0.20, unleashedWisps: 0.30, huntersSight: 0.05, sentinelsFocus: 0.50, starGuidedArrows: 0.25,
		aspectHuntress: 0.35, aspectStars: 0.25, aspectWarden: 0.10, aspectCosmos: 0.40,
		stellarAmplify: 0.15, infusedBlades: 0.30, shadowsongs: 0.40, bladeOfTheMoon: 0.15,
		newMoon: 0.25, blessedByTheStars: 0.15,
	} {
		if got := c.chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
}
