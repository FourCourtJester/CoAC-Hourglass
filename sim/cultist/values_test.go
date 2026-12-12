package cultist

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a level 60 Cultist of the spec with no talents, gear or sim: enough to read its spells.
func bare(spec int) *Cultist {
	webdata.Load()
	data, _ := coac.SimData()
	g := &generic.Generic{}
	g.Caster = coac.NewCaster(nil, &coac.Character{Class: data.Class(ClassCultist), SpecID: spec, Level: 60})
	return newCultist(g, spec)
}

// The spells' rolls at level 60, before spell power, attack power and the tuning auras, are those the
// server's conformance runs measured (apps/coa-gameplay-test/conformance/classes/cultist.json in the
// server's source).
func TestBaseDamageIsTheServers(t *testing.T) {
	c := bare(SpecCorruption)
	for _, want := range []struct {
		name      string
		id, i     int
		low, high float64
	}{
		{"Ancient Curse", 500712, 0, 977, 1036},
		{"Ancient Curse (delayed)", 354191, 0, 1974, 2042},
		{"Black Prayer", 806039, 0, 134.29, 140.22},
		{"Blade of the Empire", 502122, 0, 225, 260},
		{"Darkwither", 502220, 0, 205, 205},
		{"Despoiled Ground", 807632, 0, 19, 19},
		{"Eldritch Devastation", 803398, 0, 97, 103},
		{"Eldritch Force", 680576, 0, 631, 726},
		{"Eldritch Shock", 808045, 0, 609, 658},
		{"Gaze of C'Thun", 502141, 0, 243, 261},
		{"Horrorbolt", 502182, 0, 587, 657},
		{"Malevolence", 502241, 0, 302, 329},
		{"Obliteration Beam", 806897, 0, 713, 713},
		{"Presence of Yogg-Saron", 803083, 1, 121, 129},
		{"Psychic Suppression", 800432, 0, 188, 198},
		{"Tentacle of C'Thun", 804999, 0, 65, 65},
		{"Thoughtseize", 806596, 1, 117, 121},
		{"Twilight Shieldtoss", 572141, 0, 598, 695},
		{"Wrath of the Black Empire", 504904, 0, 818, 965},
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

// Every Cultist deals 12% more to creatures, and its spec's tuning aura on top.
func TestTuningAuras(t *testing.T) {
	for spec, want := range map[int]float64{SpecCorruption: 1.12 * 1.75, SpecGodblade: 1.12 * 1.40, SpecDreadnought: 1.12 * 1.11, SpecHeretic: 1.12} {
		if got := bare(spec).tuning(); math.Abs(got-want) > 1e-9 {
			t.Errorf("spec %d's tuning is %.4f, want %.4f", spec, got, want)
		}
	}
}

// The procs roll the chances the server's script reads.
func TestProcChances(t *testing.T) {
	c := bare(SpecCorruption)
	for id, want := range map[int]float64{
		whispersProc: 0.15, mindRotTalent: 0.25, wrathRevelation: 0.20, darkRevelation: 0.06, depthsOfMadness: 0.15,
		presenceCthun: 0.20, presenceYogg: 0.30, presenceYshaarj: 0.20, blackPrayer: 0.05, eldritchCommand: 0.30,
		shadowStrikes: 0.30, voidseeker: 0.10,
	} {
		if got := c.chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%s (%d) procs %.0f%% of the time, want %.0f%%", c.spells.Spell(id).SpellName, id, got*100, want*100)
		}
	}
}

// Every talent of the class tree and of each spec's has a status, by one of its ranks, so a build
// can't hold a talent nobody looked at; and every spell the tables name is a rank of a Cultist talent.
func TestEveryTalentHasAStatus(t *testing.T) {
	webdata.Load()
	data, _ := coac.SimData()
	cls := data.Class(ClassCultist)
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
				t.Errorf("spell %d isn't a Cultist talent's rank", id)
			}
		}
	}
}
