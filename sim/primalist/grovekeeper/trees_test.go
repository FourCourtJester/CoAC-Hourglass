package grovekeeper

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Ekawa's stats carry her three trees for the Talents tab: every talent of each, her ranks, and how
// the sim plays each one she has.
func TestTalentTrees(t *testing.T) {
	result := core.ComputeStats(&proto.ComputeStatsRequest{
		Raid: core.SinglePlayerRaidProto(ekawa(t, nil), nil, nil, nil),
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	trees := result.RaidStats.Parties[0].Players[0].CoacTalents
	kinds := map[string]*proto.CoacTalentTree{}
	for _, tree := range trees {
		kinds[tree.Kind] = tree
	}
	if kinds["class"] == nil || kinds["class"].Name != "Primalist" || kinds["spec"] == nil || kinds["spec"].Name != "Grovekeeper" {
		t.Fatalf("trees %v, want Primalist's and Grovekeeper's", names(trees))
	}
	learned, unplaced := 0, 0
	for _, tree := range trees {
		for _, talent := range tree.Talents {
			if talent.Spell == 0 || talent.MaxRank == 0 {
				t.Errorf("%s: %s has no spell or ranks", tree.Name, talent.Name)
			}
			if !talent.Placed && tree.Kind != "track" {
				unplaced++
			}
			if talent.Rank == 0 {
				if talent.Status != proto.CoacTalentStatus_CoacTalentUnknown {
					t.Errorf("%s isn't learned, but has status %v", talent.Name, talent.Status)
				}
				continue
			}
			learned++
			if talent.Status == proto.CoacTalentStatus_CoacTalentUnknown || talent.Note == "" {
				t.Errorf("%s (rank %d, spell %d) has no status or note", talent.Name, talent.Rank, talent.Spell)
			}
		}
	}
	if unplaced > 0 {
		t.Errorf("%d talents of the trees aren't placed", unplaced)
	}
	// She has Primal Convergence, played as an ability, its note without its name.
	found := false
	for _, talent := range append(kinds["class"].Talents, kinds["spec"].Talents...) {
		if talent.Name == "Primal Convergence" {
			found = true
			if talent.Text == "" {
				t.Error("Primal Convergence has no text")
			}
			if talent.Rank != 1 || talent.Status != proto.CoacTalentStatus_CoacTalentModeled || talent.Note[0] == 'P' {
				t.Errorf("Primal Convergence %+v", talent)
			}
		}
	}
	if !found {
		t.Error("no Primal Convergence in her trees")
	}
	if learned < 20 {
		t.Errorf("%d talents learned, want her build's", learned)
	}
}

func names(trees []*proto.CoacTalentTree) []string {
	var out []string
	for _, tree := range trees {
		out = append(out, tree.Kind+":"+tree.Name)
	}
	return out
}
