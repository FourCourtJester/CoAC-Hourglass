package coac_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Witching Hourglass's proc buffs haste rating by its aura's value, as its tooltip gives it: 105 on
// the heroic, 86 at 60 on the normal, whose value grows with level.
func TestWitchingHourglassProc(t *testing.T) {
	webdata.Load()
	_, spells := coac.SimData()
	for _, c := range []struct {
		spell int
		want  float64
	}{{5011143, 105}, {5011142, 86}} {
		buff, got, ok := coac.EquipProcBuff(spells.Spell(c.spell), spells, 60)
		if !ok {
			t.Fatalf("%d: not played", c.spell)
		}
		if buff.ID != 5011141 {
			t.Errorf("%d: buff %d, want 5011141", c.spell, buff.ID)
		}
		want := stats.Stats{stats.MeleeHaste: c.want, stats.SpellHaste: c.want}
		if !got.Equals(want) {
			t.Errorf("%d: %v, want %v", c.spell, got.FlatString(), want.FlatString())
		}
		rule := coac.NewProcRule(spells.Spell(c.spell), spells)
		if rule.Cooldown.Seconds() != 45 || rule.Chance != 1 {
			t.Errorf("%d: cooldown %v and chance %v, want 45s and 1", c.spell, rule.Cooldown, rule.Chance)
		}
	}
}

// How many equip spells on the web data's items the sim plays as a proc's stat buff.
func TestEquipProcsPlayed(t *testing.T) {
	webdata.Load()
	data, spells := coac.SimData()
	seen := map[int]bool{}
	played := 0
	for _, item := range data.Items {
		for _, s := range item.Spells {
			if s.Trigger != coac.ItemSpellOnEquip || seen[s.ID] {
				continue
			}
			seen[s.ID] = true
			if sp := spells.Spell(s.ID); sp != nil {
				if _, _, ok := coac.EquipProcBuff(sp, spells, 60); ok {
					played++
				}
			}
		}
	}
	t.Logf("%d equip procs played as stat buffs", played)
	if played < 2 {
		t.Errorf("%d equip procs played, want Witching Hourglass's two at least", played)
	}
}
