package grovekeeper

import (
	"slices"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

func ekawaAgent(t *testing.T) *Grovekeeper {
	t.Helper()
	env, _, _ := core.NewEnvironment(core.SinglePlayerRaidProto(ekawa(t, nil), nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
	return env.Raid.Parties[0].Players[0].(*Grovekeeper)
}

func castIDs(r *proto.APLRotation) []int32 {
	var out []int32
	for _, item := range r.PriorityList {
		out = append(out, item.Action.GetCastSpell().SpellId.GetSpellId())
	}
	return out
}

// The rotations are spec 58's rules in order, at Ekawa's ranks.
func TestEkawaRotationOrder(t *testing.T) {
	g := ekawaAgent(t)
	// Therazane's Rage, Barrage on Aftershock, Wave, Crash, Wildclaw, Earthquake, Spike, Barrage,
	// Primal Rush, then Stoneshard.
	want := []int32{503736, 502776, 572878, 503264, 520566, 520745, 582532, 502776, 502724, 681536}
	if got := castIDs(g.DefaultRotation()); !slices.Equal(got, want) {
		t.Errorf("default rotation %v, want %v", got, want)
	}
	if c := g.DefaultRotation().PriorityList[1].Action.Condition.GetAuraIsActive(); c.GetAuraId().GetSpellId() != AftershockID {
		t.Errorf("the first Geode Barrage waits on %v, want Aftershock", c)
	}
	want = []int32{502776, 503264, 520566, 582532, 502776, 681536}
	if got := castIDs(g.AssistRotation()); !slices.Equal(got, want) {
		t.Errorf("assist rotation %v, want %v", got, want)
	}
}

func simEkawa(t *testing.T, rotation *proto.APLRotation, iterations int32, duration float64) *proto.UnitMetrics {
	t.Helper()
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = duration
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(ekawa(t, rotation), nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	return result.RaidMetrics.Parties[0].Players[0]
}

// With no rotation given, Ekawa uses the default one, and casts each of its spells; the assist's casts
// none it leaves out.
func TestEkawaDefaultRotation(t *testing.T) {
	const (
		iterations = 20
		duration   = 180.0
	)
	g := ekawaAgent(t)
	assist := g.AssistRotation()
	for _, c := range []struct {
		name     string
		rotation *proto.APLRotation
		cast     []int32
		never    []int32
	}{
		// Primal Rush comes after Geode Barrage, which Nature's Fury's mana keeps castable.
		{"default", nil, []int32{503736, 572878, 520566, 520745, 502776}, nil},
		{"assist", assist, []int32{503264, 520566, 502776}, []int32{503736, 572878, 520745, 502724}},
	} {
		metrics := simEkawa(t, c.rotation, iterations, duration)
		t.Logf("%s: %.1f DPS", c.name, metrics.Dps.Avg)
		actions := tallies(t, metrics, iterations)
		for id, a := range actions {
			t.Logf("  %7d  %5.1f casts  %8.0f damage", id, a.casts, a.damage)
		}
		casts := map[int32]float64{}
		for _, a := range metrics.Actions {
			for _, tm := range a.Targets {
				casts[a.Id.GetSpellId()] += float64(tm.Casts) / iterations
			}
		}
		for _, id := range c.cast {
			if casts[id] <= 0 {
				t.Errorf("%s: %d never cast", c.name, id)
			}
		}
		for _, id := range c.never {
			if casts[id] > 0 {
				t.Errorf("%s: %d cast %.1f times", c.name, id, casts[id])
			}
		}
	}
}
