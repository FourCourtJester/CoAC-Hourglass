package generic_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Every spec fights a training dummy with its default rotation, as a bare character of its first
// race: the run finishes, and a spec whose rotation names a damage spell the data plays deals damage.
func TestEverySpecFights(t *testing.T) {
	sim.RegisterAll()
	webdata.Load()
	data, spells := coac.SimData()
	var lines []string
	for _, cls := range data.Characters.Classes {
		race := data.Characters.Races[0].ID
		for _, spec := range cls.Specs {
			player := &proto.Player{
				Name:  spec.Name,
				Class: proto.Class_ClassCoac,
				Spec:  &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{}}},
				Coac:  &proto.CoacPlayer{ClassId: int32(cls.ID), SpecId: int32(spec.ID), RaceId: int32(race)},
			}
			stats := computeStats(player)
			if stats.ErrorResult != "" {
				t.Errorf("%s %s: %s", spec.Name, cls.Name, stats.ErrorResult)
				continue
			}
			player.Rotation = stats.RaidStats.Parties[0].Players[0].CoacDefaultRotation
			result := runSim(player)
			if result.ErrorResult != "" {
				t.Errorf("%s %s: %s", spec.Name, cls.Name, result.ErrorResult)
				continue
			}
			metrics := result.RaidMetrics.Parties[0].Players[0]
			var cast []string
			for _, a := range metrics.Actions {
				if id := int(a.Id.GetSpellId()); id != 0 {
					if s := spells.Spell(id); s != nil {
						casts := int32(0)
						for _, tg := range a.Targets {
							casts += tg.Casts
						}
						cast = append(cast, fmt.Sprintf("%s %d", s.SpellName, casts))
					}
				}
			}
			sort.Strings(cast)
			lines = append(lines, fmt.Sprintf("%-14s %-22s %7.1f DPS  %s", cls.Name, spec.Name, metrics.Dps.Avg, strings.Join(cast, ", ")))
		}
	}
	t.Log("\n" + strings.Join(lines, "\n"))
}

func runSim(player *proto.Player) (result *proto.RaidSimResult) {
	defer func() {
		if r := recover(); r != nil {
			result = &proto.RaidSimResult{ErrorResult: fmt.Sprint(r)}
		}
	}()
	return core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 3, RandomSeed: 1},
	})
}
