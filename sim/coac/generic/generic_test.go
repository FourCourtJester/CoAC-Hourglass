package generic_test

import (
	"fmt"
	"testing"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Every spec of every class loads as a generic player, a bare character of its first race: the
// site's page for it shows its stats and talents, and the server's rotation with the spells it has.
func TestEverySpec(t *testing.T) {
	sim.RegisterAll()
	webdata.Load()
	data, spells := coac.SimData()
	for _, cls := range data.Characters.Classes {
		race := data.Characters.Races[0].ID
		for _, spec := range cls.Specs {
			player := &proto.Player{
				Name:  spec.Name,
				Class: proto.Class_ClassCoac,
				Spec:  &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{}}},
				Coac:  &proto.CoacPlayer{ClassId: int32(cls.ID), SpecId: int32(spec.ID), RaceId: int32(race)},
			}
			result := computeStats(player)
			if result.ErrorResult != "" {
				t.Errorf("%s %s: %s", spec.Name, cls.Name, result.ErrorResult)
				continue
			}
			stats := result.RaidStats.Parties[0].Players[0]
			if len(stats.CoacTalents) == 0 {
				t.Errorf("%s %s: no talent trees", spec.Name, cls.Name)
			}
			castable := 0
			for _, s := range stats.Metadata.Spells {
				if s.IsCastable {
					castable++
				}
			}
			if castable == 0 {
				t.Errorf("%s %s: no spells to cast", spec.Name, cls.Name)
			}
			rotation := stats.CoacDefaultRotation
			if rotation == nil || len(rotation.PriorityList) < 2 && len(spells.RotationRules(spec.ID)) > 0 {
				t.Errorf("%s %s: the default rotation is %v", spec.Name, cls.Name, rotation)
			}
		}
	}
}

func computeStats(player *proto.Player) (result *proto.ComputeStatsResult) {
	defer func() {
		if r := recover(); r != nil {
			result = &proto.ComputeStatsResult{ErrorResult: fmt.Sprint(r)}
		}
	}()
	return core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(player, nil, nil, nil)})
}
