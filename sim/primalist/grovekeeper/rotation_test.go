package grovekeeper

import (
	"os"
	"slices"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"google.golang.org/protobuf/encoding/protojson"
	googleproto "google.golang.org/protobuf/proto"
)

func ekawaAgent(t *testing.T) *Grovekeeper {
	t.Helper()
	env, _, _ := core.NewEnvironment(core.SinglePlayerRaidProto(ekawa(t, nil), nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
	return env.Raid.Parties[0].Players[0].(*Grovekeeper)
}

func castIDs(r *proto.APLRotation) []int32 {
	var out []int32
	for _, item := range r.PriorityList {
		out = append(out, item.GetAction().GetCastSpell().GetSpellId().GetSpellId()) // 0 for Autocast Other Cooldowns.
	}
	return out
}

// The rotations are spec 58's rules in order, at Ekawa's ranks.
func TestEkawaRotationOrder(t *testing.T) {
	g := ekawaAgent(t)
	// The gear's uses (Autocast Other Cooldowns), Therazane's Rage, Grove Guardian, Barrage on Aftershock, Wave, Crash, Wildclaw, Earthquake,
	// Ancient of War, Sacred Grove, Spike, Barrage, Primal Rush, Protective Roar, then Stoneshard.
	want := []int32{0, 503736, 503721, 502776, 572878, 503264, 520566, 520745, 504222, 800180, 582532, 502776, 502724, 802782, 681536}
	if got := castIDs(g.DefaultRotation()); !slices.Equal(got, want) {
		t.Errorf("default rotation %v, want %v", got, want)
	}
	if c := g.DefaultRotation().PriorityList[3].Action.Condition.GetAuraIsActive(); c.GetAuraId().GetSpellId() != AftershockID {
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

// The site's "Server order" preset (web/src/spec/grovekeeper) is the default rotation of her addon build, which has every
// talent the sim plays.
func TestDefaultPresetIsDefaultRotation(t *testing.T) {
	b, err := os.ReadFile("../../../web/src/spec/grovekeeper/default.apl.json")
	if err != nil {
		t.Fatal(err)
	}
	preset := &proto.APLRotation{}
	if err := protojson.Unmarshal(b, preset); err != nil {
		t.Fatal(err)
	}
	env, _, _ := core.NewEnvironment(core.SinglePlayerRaidProto(ekawaAddon(t), nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
	g := env.Raid.Parties[0].Players[0].(*Grovekeeper)
	want := g.DefaultRotation()
	if got := castIDs(preset); !slices.Equal(got, castIDs(want)) {
		t.Errorf("the preset casts %v, want %v", got, castIDs(want))
	}
	for i, item := range want.PriorityList {
		if i < len(preset.PriorityList) && !googleproto.Equal(item, preset.PriorityList[i]) {
			t.Errorf("rule %d is %v, want %v", i+1, preset.PriorityList[i], item)
		}
	}
}
