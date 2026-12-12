package webdata_test

import (
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// A healer's rules heal an ally below some health. Nobody in the sim is hurt, so its default rotation
// leaves those out, rather than have it heal once the boss is that low. A damage spell's rule still
// reads the boss.
func TestHealRulesNeverReadTheBoss(t *testing.T) {
	sim.RegisterAll()
	webdata.Load()
	data, spells := coac.SimData()
	race := data.Characters.Races[0].ID
	for _, want := range []struct {
		class, spec int
		spell       string
		cast        bool
	}{
		{22, 31, "Epoch", false},          // Time Chronomancer
		{22, 31, "Fabric of Time", false}, //
		{25, 40, "Gaze of C'Thun", true},  // Heretic Cultist, which heals by dealing damage
	} {
		player := &proto.Player{
			Class: proto.Class_ClassCoac,
			Spec:  &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{}}},
			Coac:  &proto.CoacPlayer{ClassId: int32(want.class), SpecId: int32(want.spec), RaceId: int32(race)},
		}
		stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(player, nil, nil, nil)})
		if stats.ErrorResult != "" {
			t.Fatal(stats.ErrorResult)
		}
		found := false
		for _, item := range stats.RaidStats.Parties[0].Players[0].CoacDefaultRotation.PriorityList {
			s := spells.Spell(int(item.GetAction().GetCastSpell().GetSpellId().GetSpellId()))
			health := item.GetAction().GetCondition().String()
			found = found || s != nil && s.SpellName == want.spell && strings.Contains(health, "current_health_percent")
		}
		if found != want.cast {
			t.Errorf("spec %d: %s waits for the boss's health: %v, want %v", want.spec, want.spell, found, want.cast)
		}
	}
}
