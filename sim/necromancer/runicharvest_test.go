package necromancer_test

import (
	"math"
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

const (
	runicHarvest    = 562213
	corpseExplosion = 533239
)

// runicPower is how often a fight's spell changed the Necromancer's Runic Power, and by how much, what was over the
// maximum too. The Necromancer is of Animation, with no talents, in a fight of 5 min.
func runicPower(t *testing.T, spell int32, lines ...Line) (events, gain float64) {
	t.Helper()
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(Priority(class.Build(t, animation, None), lines...), nil, nil, nil),
		Encounter:  Enemies(1, proto.MobType_MobTypeUndead),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	for _, r := range result.RaidMetrics.Parties[0].Players[0].Resources {
		if r.Type == proto.ResourceType_ResourceTypeRunicPower && r.Id.GetSpellId() == spell {
			events, gain = events+float64(r.Events), gain+r.Gain
		}
	}
	return events, gain
}

// Each second Runic Harvest takes 80 mana from every Raised minion and gives half of it as tenths of Runic Power, until
// their mana runs out: 30 a level and 5 for each point of Intellect, and 22 more every 2 sec.
func TestRunicHarvest(t *testing.T) {
	const warriors, seconds = 5, 300
	events, gain := runicPower(t, runicHarvest, Cast(runicHarvest), Cast(raiseWarrior))
	if events == 0 || gain > 4*events {
		t.Fatalf("%.0f Runic Power in %.0f times, want up to 4 each", gain, events)
	}
	sheet := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(class.Build(t, animation, None), nil, nil, nil)})
	intellect := sheet.RaidStats.Parties[0].Players[0].FinalStats.Stats[stats.Intellect]
	mana := warriors * (30*60 + 5*intellect + 22*seconds/2)
	near(t, "the Runic Power of the minions' mana", gain, mana/20, 0.07)
	if events, _ := runicPower(t, runicHarvest, Cast(runicHarvest)); events != 0 {
		t.Errorf("Runic Harvest gave Runic Power %.0f times with no Raised minion", events)
	}
}

// Corpse Explosion costs its 40 Runic Power with no corpse to explode too, as on the server.
func TestCorpseExplosionCostsRunicPower(t *testing.T) {
	lines := []Line{Cast(corpseExplosion), Cast(runicHarvest), Cast(raiseWarrior)}
	events, gain := runicPower(t, corpseExplosion, lines...)
	if events == 0 || math.Abs(gain+40*events) > 0.01 {
		t.Errorf("Corpse Explosion spent %.4g Runic Power in %.0f casts, want 40 each", -gain, events)
	}
}
