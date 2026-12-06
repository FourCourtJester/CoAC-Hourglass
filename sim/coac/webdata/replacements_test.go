package webdata_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// A Knight of Xoroth's Warbringer talent puts Warbringer in place of Flames of Xoroth, at the rank
// the character's level reaches (AscensionTalentReplacementData.h).
func TestCastReplacements(t *testing.T) {
	webdata.Load()
	data, spells := coac.SimData()
	cls := data.Class(17)
	if cls == nil {
		t.Fatal("no class 17 in the data")
	}
	var warbringer *coac.TalentInfo
	for _, t := range cls.Talents {
		if len(t.Ranks) > 0 && t.Ranks[0].Spell == 570727 {
			warbringer = t
		}
	}
	if warbringer == nil {
		t.Fatal("no Warbringer talent (570727) for class 17")
	}

	for _, tc := range []struct {
		level, want int
	}{{60, 802586}, {30, 802583}} {
		c := &coac.Character{Class: cls, SpecID: 18, Level: tc.level,
			Talents: []coac.LearnedTalent{{Talent: warbringer, Rank: 1}}}
		var got []int
		for original, to := range c.CastReplacements(spells, false) {
			if spells.FirstRank(original) == 801059 {
				got = append(got, to)
			}
		}
		if len(got) != 1 || got[0] != tc.want {
			t.Errorf("level %d: Flames of Xoroth becomes %v, want [%d]", tc.level, got, tc.want)
		}
	}

	c := &coac.Character{Class: cls, SpecID: 17, Level: 60, Talents: []coac.LearnedTalent{{Talent: warbringer, Rank: 1}}}
	if got := c.CastReplacements(spells, false); len(got) != 0 {
		t.Errorf("another spec: %v, want none", got)
	}
}

// spell_custom_attr can force a spell positive: Envenom deals damage, but the server's database marks
// its effects positive, so the server counts it as positive and `.rotation` doesn't cast it.
func TestCustomAttributes(t *testing.T) {
	webdata.Load()
	_, spells := coac.SimData()
	envenom := spells.Spell(57993)
	if envenom == nil {
		t.Fatal("no Envenom (57993) in the data")
	}
	if !spells.IsPositive(envenom) {
		t.Error("Envenom isn't positive; spell_custom_attr marks it so")
	}
	if spells.AssistCasts(envenom) {
		t.Error("the assist casts Envenom, a positive spell")
	}
}
