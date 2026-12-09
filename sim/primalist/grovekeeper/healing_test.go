package grovekeeper

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The healing talents do nothing at the Effective healing setting's default, 0, and come up when
// it's turned up.
func TestEffectiveHealing(t *testing.T) {
	const iterations = 10
	run := func(share float64) (float64, map[int32]float64, *Grovekeeper) {
		player := ekawaAddon(t)
		player.Spec = &proto.Player_Grovekeeper{Grovekeeper: &proto.Grovekeeper{
			Options: &proto.Grovekeeper_Options{EffectiveHealing: share},
		}}
		env, _, _ := core.NewEnvironment(core.SinglePlayerRaidProto(player, nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
		g := env.Raid.Parties[0].Players[0].(*Grovekeeper)
		encounter := core.MakeSingleTargetEncounter(0)
		encounter.Duration = 120
		result := core.RunRaidSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
			Encounter:  encounter,
			SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
		})
		if result.ErrorResult != "" {
			t.Fatal(result.ErrorResult)
		}
		metrics := result.RaidMetrics.Parties[0].Players[0]
		procs := map[int32]float64{}
		for _, a := range metrics.Auras {
			procs[a.Id.GetSpellId()] = a.ProcsAvg
		}
		return metrics.Dps.Avg, procs, g
	}

	buffs := map[int]int32{
		BattleweaverID: BattleweaverBuffID, InfusionOfNeptulonID: InfusionOfNeptulonBuffID,
		VitalitySurgeID: VitalitySurgeBuffID, InfusedWithPowerID: InfusedWithPowerBuffID,
	}

	off, offProcs, g := run(0)
	if g.healed != nil {
		t.Error("at 0% effective healing, the healing talents are built")
	}
	for _, buff := range buffs {
		if offProcs[buff] > 0 {
			t.Errorf("at 0%% effective healing, aura %d came up", buff)
		}
	}

	on, onProcs, g := run(100)
	learned := 0
	for talent, buff := range buffs {
		if !g.Coac.Learned(talent) {
			continue
		}
		learned++
		if onProcs[buff] <= 0 {
			t.Errorf("at 100%% effective healing, talent %d's aura %d never came up", talent, buff)
		}
	}
	if learned == 0 {
		t.Fatal("the test character has none of the healing talents")
	}
	if on <= off {
		t.Errorf("%.1f DPS at 100%% effective healing, no more than %.1f at 0%%", on, off)
	}
	t.Logf("%d healing talents; %.1f DPS at 0%%, %.1f at 100%%; procs %v", learned, off, on, onProcs)
}
