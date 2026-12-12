package chronomancer

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a level 60 Chronomancer of the spec with no talents, gear or sim: enough to read its spells.
func bare(spec int) *Chronomancer {
	webdata.Load()
	data, _ := coac.SimData()
	g := &generic.Generic{}
	g.Caster = coac.NewCaster(nil, &coac.Character{Class: data.Class(ClassChronomancer), SpecID: spec, Level: 60})
	return newChronomancer(g, spec)
}

// The spells' rolls at level 60, before spell power, attack power and the tuning auras, are those the
// server's conformance runs measured (apps/coa-gameplay-test/conformance/classes/cultist.json in the
// server's source).
func TestBaseDamageIsTheServers(t *testing.T) {
	c := bare(SpecInfinite)
	for _, want := range []struct {
		name      string
		id, i     int
		low, high float64
	}{
		{"Anomaly Spike", anomalySpike, 0, 158.98, 158.98},
		{"Arc Collision", arcCollision, 0, 138, 138},
		{"Chromatic Shard", 567544, 0, 1312, 1399},
		{"Decomposition", 802597, 0, 212, 212},
		{"Discordance", 582760, 0, 391, 416},
		{"Epoch", 504575, 0, 798, 841},
		{"Gravity Bomb", gravityBombHit, 0, 979, 979},
		{"Infinite Keeper", infiniteKeeperVortex, 0, 141, 141},
		{"Melt Reality", 572835, 0, 779, 779},
		{"Rippling Oblivion", ripplingPulse, 0, 156, 156},
		{"Shatter Echo", 572417, 0, 230, 230},
		{"Timerend", 572578, 0, 131, 131},
		{"Unmake", 574345, 0, 79, 85},
		{"Wand of Time", 520707, 1, 121, 140},
	} {
		a := c.ability(c.spells.Spell(want.id))
		e := a.Effect(want.i)
		lo, hi := e.Range()
		low := a.ModValue(want.i, a.RollAt(e, 60, float64(lo)))
		high := a.ModValue(want.i, a.RollAt(e, 60, float64(hi)))
		if math.Abs(low-want.low) > 0.01 || math.Abs(high-want.high) > 0.01 {
			t.Errorf("%s (%d) rolls %.2f to %.2f, want %.2f to %.2f", want.name, want.id, low, high, want.low, want.high)
		}
	}
}

// Artificer's tuning aura is the only one of the Chronomancer's that changes its damage.
func TestTuningAuras(t *testing.T) {
	for spec, want := range map[int]float64{SpecInfinite: 1, SpecArtificer: 1.21, SpecTime: 1} {
		if got := bare(spec).tuning(); math.Abs(got-want) > 1e-9 {
			t.Errorf("spec %d's tuning is %.4f, want %.4f", spec, got, want)
		}
	}
}

// The procs roll the chances the server's spell_proc rows give, as its conformance runs measured them.
func TestProcChances(t *testing.T) {
	c := bare(SpecInfinite)
	for id, want := range map[int]float64{
		anomalySpikes1: 0.08, anomalySpikes2: 0.15, hourglassOfEternity: 0.05, nullOrbsTalent: 0.20,
		pureChaos: 0.10, aeonRend: 0.25, hasten: 0.25, elderWandTalent: 0.30, convergence: 0.40,
		wandMastery: 0.25, resonance: 0.35, reverseEngineer: 0.15, wondersOfTime: 0.10,
	} {
		if got := c.chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%s (%d) procs %.0f%% of the time, want %.0f%%", c.spells.Spell(id).SpellName, id, got*100, want*100)
		}
	}
}

// Every talent of the class tree and of each spec's has a status, by one of its ranks, so a build
// can't hold a talent nobody looked at; and every spell the tables name is a rank of a Chronomancer talent.
func TestEveryTalentHasAStatus(t *testing.T) {
	webdata.Load()
	data, _ := coac.SimData()
	cls := data.Class(ClassChronomancer)
	ranks := map[int]bool{}
	for _, tl := range cls.Talents {
		for _, r := range tl.Ranks {
			ranks[r.Spell] = true
		}
	}
	for spec, own := range specCoverage {
		table := withClassTree(own)
		classTree, specTree := coac.Trees(cls, spec)
		if len(specTree) == 0 {
			t.Fatalf("spec %d has no tree", spec)
		}
		for _, tl := range append(append([]*coac.TalentInfo(nil), classTree...), specTree...) {
			found := false
			for _, r := range tl.Ranks {
				_, ok := table[r.Spell]
				found = found || ok
			}
			if !found {
				t.Errorf("spec %d: talent %d (%s) has no status", spec, tl.Ranks[0].Spell, tl.Name)
			}
		}
		for id := range table {
			if !ranks[id] {
				t.Errorf("spell %d isn't a Chronomancer talent's rank", id)
			}
		}
	}
}
