package primalist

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
	b, err := os.ReadFile("../coac/testdata/ekawa_addon.link")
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

// Every rank of every talent a Grovekeeper can take, in the class tree, the spec tree and the
// track, has a status, so a build other than the test characters' can't hold a talent nobody
// looked at.
func TestEveryTreeTalentHasAStatus(t *testing.T) {
	imported, data, spells := coactest.Ekawa(t)
	coac.UseData(data, spells)
	c, err := data.PlayerCharacter(imported.Player, spells)
	if err != nil {
		t.Fatal(err)
	}
	classTree, specTree := coac.Trees(c.Class, c.SpecID)
	var track []*coac.TalentInfo
	for _, tier := range coac.TrackTiers(c.Class, c.SpecID) {
		track = append(track, tier.Options...)
	}
	for name, tree := range map[string][]*coac.TalentInfo{"class tree": classTree, "spec tree": specTree, "track": track} {
		for _, ti := range tree {
			for i, r := range ti.Ranks {
				if _, ok := talentCoverages[r.Spell]; !ok {
					t.Errorf("%s: %s rank %d (spell %d) has no status", name, ti.Name, i+1, r.Spell)
				}
			}
		}
	}
}

// Every talent of the built specs' trees has a status too.
func TestEverySpecTreeTalentHasAStatus(t *testing.T) {
	_, data, spells := coactest.Ekawa(t)
	coac.UseData(data, spells)
	cls := data.Class(ClassID)
	for _, specID := range []int{WildwalkerSpecID, MountainKingSpecID, GeomancySpecID} {
		_, tree := coac.Trees(cls, specID)
		for _, ti := range tree {
			for i, r := range ti.Ranks {
				if _, ok := talentCoverages[r.Spell]; !ok {
					t.Errorf("spec %d: %s rank %d (spell %d) has no status", specID, ti.Name, i+1, r.Spell)
				}
			}
		}
	}
}
