package grovekeeper

import (
	"os"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/coactest"
)

// Every talent in the test characters' links has a status in talentCoverages, and the log lists
// the ones the sim doesn't play yet.
func TestEveryTalentHasAStatus(t *testing.T) {
	imported, data, spells := coactest.Ekawa(t)
	coac.UseData(data, spells)
	saved, err := data.PlayerCharacter(imported.Player, spells)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("../../coac/testdata/ekawa_addon.link")
	if err != nil {
		t.Fatal(err)
	}
	addon, err := data.Character(coac.ParseLink(strings.TrimSpace(string(b))), spells)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for name, c := range map[string]*coac.Character{"the saved build": saved, "the addon export": addon} {
		for _, id := range c.TalentSpells() {
			if seen[id] {
				continue
			}
			seen[id] = true
			cov, ok := talentCoverages[id]
			if !ok {
				s := spells.Spell(id)
				t.Errorf("%s: talent spell %d (%s) has no status", name, id, s.SpellName)
				continue
			}
			if cov.status == talentNotYet {
				t.Logf("not played yet: %s", cov.note)
			}
		}
	}
}
