package webdata_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
)

// damageDone is what the talent alone, learned and not cast, multiplies the character's damage by.
func damageDone(t *testing.T, classID, spell int) float64 {
	t.Helper()
	webdata.Load()
	data, _ := coac.SimData()
	cls := data.Class(classID)
	c := &coac.Character{Class: cls, Level: data.Characters.Level}
	for _, tl := range cls.Talents {
		if len(tl.Ranks) > 0 && tl.Ranks[0].Spell == spell {
			c.Talents = append(c.Talents, coac.LearnedTalent{Talent: tl, Rank: len(tl.Ranks)})
		}
	}
	if len(c.Talents) == 0 {
		t.Fatalf("no talent %d in class %d", spell, classID)
	}
	char := &core.Character{}
	char.PseudoStats.DamageDealtMultiplier = 1
	caster := coac.NewCaster(char, c)
	caster.ApplyDamageAuras()
	return char.PseudoStats.DamageDealtMultiplier
}

// A talent that teaches a spell gives the spell's damage done only while it's up, so knowing it
// changes nothing; a passive talent's counts all fight, and so does one it gives its whole raid.
func TestDamageAurasArePassiveTalents(t *testing.T) {
	for _, want := range []struct {
		name         string
		class, spell int
		mult         float64
	}{
		{"Savage Frenzy (cast)", 31, 806549, 1},
		{"Voidborne (cast)", 25, 681104, 1},
		{"Corruptor's Gaze (a marker for its script)", 25, 802048, 1},
		{"Touch of the Void (passive)", 25, 680508, 1.03},
		{"Infinite Horizon (the raid's)", 22, 560528, 1.03},
	} {
		if got := damageDone(t, want.class, want.spell); math.Abs(got-want.mult) > 1e-9 {
			t.Errorf("%s multiplies damage by %.2f, want %.2f", want.name, got, want.mult)
		}
	}
}

// A cut to every spell's cost counts all fight from a passive talent, and not from one that teaches the
// spell it comes with: Skirmish cuts costs only while it's up.
func TestCostCutsArePassiveTalents(t *testing.T) {
	webdata.Load()
	data, _ := coac.SimData()
	cut := func(classID, spell int) float64 {
		c := &coac.Character{Class: data.Class(classID), Level: data.Characters.Level}
		for _, tl := range c.Class.Talents {
			if len(tl.Ranks) > 0 && tl.Ranks[0].Spell == spell {
				c.Talents = append(c.Talents, coac.LearnedTalent{Talent: tl, Rank: len(tl.Ranks)})
			}
		}
		if len(c.Talents) == 0 {
			t.Fatalf("no talent %d in class %d", spell, classID)
		}
		caster := coac.NewCaster(&core.Character{}, c)
		return caster.CostMultiplier(1)
	}
	if got := cut(21, 802039); got != 1 {
		t.Errorf("knowing Skirmish leaves %.2f of a spell's cost, want all of it", got)
	}
	if got := cut(19, 300929); math.Abs(got-0.95) > 1e-9 {
		t.Errorf("Serendipity leaves %.2f of a spell's cost, want 0.95", got)
	}
}
