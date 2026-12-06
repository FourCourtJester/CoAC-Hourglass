package webdata_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/coactest"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The web sim reads a Masterwork link with only the data it carries, and gets the same Ekawa as the
// tests' fixtures do.
func TestLinkOnly(t *testing.T) {
	sim.RegisterAll()
	webdata.Load()
	data, _ := coac.SimData()
	fixtures, _ := coactest.EkawaData(t)
	if data.DataVersion != fixtures.DataVersion {
		t.Fatalf("the web data is %s, the fixtures %s: run tools/coac_webdata.py on the same Masterwork", data.DataVersion, fixtures.DataVersion)
	}

	player := &proto.Player{
		Name:  "Primal Ekawa",
		Race:  proto.Race_RaceDraenei,
		Class: proto.Class_ClassPrimalist,
		Spec:  &proto.Player_Grovekeeper{Grovekeeper: &proto.Grovekeeper{Options: &proto.Grovekeeper_Options{}}},
		Coac:  &proto.CoacPlayer{Link: coactest.EkawaLink(t)},
	}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 50, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	dps := result.RaidMetrics.Dps.Avg
	t.Logf("%.0f DPS", dps)
	if dps < 700 || dps > 1100 {
		t.Errorf("%.0f DPS: the default rotation does about 870", dps)
	}

	stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(player, nil, nil, nil)})
	if stats.ErrorResult != "" {
		t.Fatal(stats.ErrorResult)
	}
}
