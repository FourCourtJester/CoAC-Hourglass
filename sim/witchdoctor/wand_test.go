package witchdoctor_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/witchdoctor"
)

// Shadowhunter's Auto Shot shoots a bow, and not a wand.
func TestAutoShotNeedsABow(t *testing.T) {
	bow := class
	wand := class
	wand.Gear = map[int]string{witchdoctor.SpecShadowhunting: classtest.Leather + "220672.0.221363"}
	shots := func(c classtest.Class) (n int32) {
		player := classtest.Priority(c.Build(t, witchdoctor.SpecShadowhunting, classtest.Every))
		r := core.RunRaidSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
		})
		if r.ErrorResult != "" {
			t.Fatal(r.ErrorResult)
		}
		for _, a := range r.RaidMetrics.Parties[0].Players[0].Actions {
			if a.Id.GetOtherId() == proto.OtherAction_OtherActionShoot {
				for _, on := range a.Targets {
					n += on.Casts
				}
			}
		}
		return n
	}
	if withBow, withWand := shots(bow), shots(wand); withBow == 0 || withWand != 0 {
		t.Errorf("%d shots with a bow and %d with a wand, want some and none", withBow, withWand)
	}
}
