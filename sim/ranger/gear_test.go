package ranger_test

import (
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/ranger"
)

// Blight Bomber's chance on hit calls two Plaguehounds for 15 sec, at most every 45 sec: they bite
// the target.
func TestBlightBomberPlaguehounds(t *testing.T) {
	player := armed(build(t, ranger.SpecArchery, every), "1388865.1414512.410158")
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 10, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	m := result.RaidMetrics.Parties[0].Players[0]
	hounds, damage := 0, 0.0
	for _, pet := range m.Pets {
		if pet.Name != "Plaguehound" {
			continue
		}
		hounds++
		damage += pet.Dps.Avg
	}
	if hounds != 2 {
		t.Fatalf("%d Plaguehounds, want 2", hounds)
	}
	if damage <= 0 {
		t.Errorf("the Plaguehounds deal no damage")
	}
	t.Logf("Plaguehounds %.1f DPS, the Ranger %.1f", damage, m.Dps.Avg)
}

// Scorching Lodepebble's use calls a Fire Elemental for 15 sec, every 2 min.
func TestScorchingLodepebble(t *testing.T) {
	player := build(t, ranger.SpecArchery, every)
	player.Coac.Link = strings.Replace(player.Coac.Link, ".21201.", ".1388953.", 1)
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 10, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	for _, pet := range result.RaidMetrics.Parties[0].Players[0].Pets {
		if pet.Name == "Fire Elemental" {
			t.Logf("Fire Elemental %.2f DPS", pet.Dps.Avg)
			if pet.Dps.Avg <= 0 {
				t.Error("the Fire Elemental deals no damage")
			}
			return
		}
	}
	t.Error("no Fire Elemental")
}
