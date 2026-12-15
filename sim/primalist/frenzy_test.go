package primalist

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// With Spiritual Frenzy up, each of the beast's swings that deals damage strikes (707370) the enemy it
// swung at and the nearest others, 3 in all: as often on each of the first three enemies, never on a
// fourth or fifth.
func TestSpiritualFrenzyStrikes(t *testing.T) {
	player := specPlayer(t, WildwalkerSpecID, func(p *proto.Player) {
		p.Spec = &proto.Player_Wildwalker{Wildwalker: &proto.Wildwalker{Options: &proto.Wildwalker_Options{}}}
	}, true)
	g := built(t, player)
	if !g.Coac.Learned(SpiritualFrenzyID) || g.PrimalShred == nil {
		t.Fatal("the Wildwalker has no Spiritual Frenzy or Primal Shred")
	}
	player.Rotation = first(g, g.PrimalShred)
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 60
	encounter.Targets = nil
	for i := 0; i < 5; i++ {
		encounter.Targets = append(encounter.Targets, dynamicDummy())
	}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: 5, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	var strikes []int32
	for _, pet := range result.RaidMetrics.Parties[0].Players[0].Pets {
		for _, a := range pet.Actions {
			if a.Id.GetSpellId() != SpiritualFrenzyHit {
				continue
			}
			for _, tm := range a.Targets {
				strikes = append(strikes, tm.Casts)
			}
		}
	}
	t.Logf("strikes on each enemy: %v", strikes)
	if len(strikes) < 5 || strikes[0] == 0 {
		t.Fatalf("Spiritual Frenzy strikes %v, want some on each of the first three enemies", strikes)
	}
	if strikes[1] != strikes[0] || strikes[2] != strikes[0] || strikes[3] != 0 || strikes[4] != 0 {
		t.Errorf("Spiritual Frenzy strikes %v, want as many on each of the first three enemies and none on the rest", strikes)
	}
}
