package primalist

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Ekawa's proc talents, over her default rotation on the dummy.
func TestEkawaTalents(t *testing.T) {
	const (
		iterations = 20
		duration   = 180.0
	)
	g := ekawaAgent(t)
	for _, id := range []int{StonefacedID, ShamanTrainingID, NaturesFuryID, PrimalStrikesID, EarthsGuidanceID,
		EarthmothersPrecID, HammerOfLifeID, PowerHammerID} {
		if !g.Coac.Learned(id) {
			t.Fatalf("Ekawa doesn't have talent %d", id)
		}
	}
	// Power Hammer: 10% more Rage from damage dealt, and no more with Ekawa's one-handed weapons.
	if got := g.rageFromDamageDealt(); math.Abs(got-1.1) > 1e-9 {
		t.Errorf("Power Hammer's Rage multiplier %v, want 1.1", got)
	}

	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = duration
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(ekawa(t, nil), nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	metrics := result.RaidMetrics.Parties[0].Players[0]
	actions := tallies(t, metrics, iterations)

	// Nature's Fury: a fifth of the auto attacks that land, glancing blows included.
	white, strike := actions[0], actions[NaturesFuryStrikeID]
	if strike == nil || strike.damage <= 0 {
		t.Fatal("Nature's Fury never struck")
	}
	landed := 0.0
	for _, a := range metrics.Actions {
		if a.Id.GetOtherId() == proto.OtherAction_OtherActionAttack {
			for _, tm := range a.Targets {
				landed += float64(tm.Hits+tm.Crits+tm.Glances+tm.Blocks) / iterations
			}
		}
	}
	if r := strike.casts / landed; r < 0.17 || r > 0.23 {
		t.Errorf("Nature's Fury struck on %.3f of the landed auto attacks, want 0.2", r)
	}

	// Hammer of Life: 30% of the melee damage again, less what misses and what its 100 ms cooldown
	// skips: Wildclaw's off hand, which lands with the main hand, and the hits that land with
	// another. Nature's Fury's strike doesn't count. The server scales every spell's damage to a
	// creature by PvE Power, the Hammer's too, though the damage it takes a share of is already
	// scaled.
	pve := core.PvePowerDamageMultiplier(&g.Unit, g.CurrentTarget)
	melee := white.damage + actions[g.Wildclaw.ActionID.SpellID].damage
	if r := actions[HammerOfLifeDamageID].damage / melee / pve; r < 0.2 || r > 0.3 {
		t.Errorf("Hammer of Life dealt %.3f of the melee damage before PvE Power, want a little under 0.3", r)
	}

	// Primal Strikes: 3 Rage a crit.
	rage := 0.0
	for _, r := range metrics.Resources {
		if r.Type == proto.ResourceType_ResourceTypeRage && r.Id.GetSpellId() == PrimalStrikeRageID {
			rage += r.Gain / iterations
		}
	}
	if rage <= 0 {
		t.Error("Primal Strikes gave no Rage")
	}

	procs := map[int32]float64{}
	for _, a := range metrics.Auras {
		procs[a.Id.GetSpellId()] = a.ProcsAvg
	}
	for _, a := range result.EncounterMetrics.Targets[0].Auras {
		procs[a.Id.GetSpellId()] = a.ProcsAvg
	}
	t.Logf("%.1f DPS, Primal Strikes %.0f Rage, procs %v", metrics.Dps.Avg, rage, procs)
	for _, id := range []int32{EarthsRageID, BioerosionID, EarthmothersPrecAura} {
		if procs[id] <= 0 {
			t.Errorf("aura %d never came up", id)
		}
	}
}
