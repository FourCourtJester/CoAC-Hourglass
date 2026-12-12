package necromancer

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// Every talent of each played spec's tree has a status, by one of its ranks, so a build can't hold
// a talent nobody looked at; and every spell a table names is a rank of a Necromancer talent.
func TestEverySpecTalentHasAStatus(t *testing.T) {
	webdata.Load()
	t.Run("Rime", func(t *testing.T) { checkCoverages(t, SpecRime, talentCoverages) })
	t.Run("Animation", func(t *testing.T) { checkCoverages(t, SpecAnimation, animationCoverages) })
	t.Run("Death", func(t *testing.T) { checkCoverages(t, SpecDeath, deathCoverages) })
}

func checkCoverages(t *testing.T, specID int, table map[int]generic.TalentCoverage) {
	data, spells := coac.SimData()
	cls := data.Class(23)
	_, spec := coac.Trees(cls, specID)
	if len(spec) == 0 {
		t.Fatal("no spec tree")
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
			if _, ok := table[r.Spell]; ok {
				found = true
			}
		}
		if !found {
			t.Errorf("talent %d (%s) has no status", tl.Ranks[0].Spell, spells.Spell(tl.Ranks[0].Spell).SpellName)
		}
	}
	for id := range table {
		if !ranks[id] {
			t.Errorf("spell %d isn't a Necromancer talent's rank", id)
		}
	}
}
