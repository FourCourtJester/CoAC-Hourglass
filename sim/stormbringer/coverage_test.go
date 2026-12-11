package stormbringer

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// Every talent of Maelstrom's spec tree has a status, by one of its ranks, so a build can't hold a
// talent nobody looked at; and every spell the table names is a rank of a Stormbringer talent.
func TestEverySpecTalentHasAStatus(t *testing.T) {
	webdata.Load()
	data, spells := coac.SimData()
	cls := data.Class(16)
	_, spec := coac.Trees(cls, SpecMaelstrom)
	if len(spec) == 0 {
		t.Fatal("no Maelstrom spec tree")
	}
	ranks := map[int]bool{}
	for _, tl := range cls.Talents {
		for _, r := range tl.Ranks {
			ranks[r.Spell] = true
		}
	}
	for _, tl := range spec {
		found := false
		for _, r := range tl.Ranks {
			if _, ok := talentCoverages[r.Spell]; ok {
				found = true
			}
		}
		if !found {
			t.Errorf("talent %d (%s) has no status", tl.Ranks[0].Spell, spells.Spell(tl.Ranks[0].Spell).SpellName)
		}
	}
	for id := range talentCoverages {
		if !ranks[id] {
			t.Errorf("spell %d isn't a Stormbringer talent's rank", id)
		}
	}
}
