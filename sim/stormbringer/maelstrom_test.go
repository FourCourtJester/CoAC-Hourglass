package stormbringer_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/coactest"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/stormbringer"
)

// maelstrom is a Maelstrom with every talent of both trees at its top rank (the first of each
// choice pair), in the test character's gear.
func maelstrom(t *testing.T) *proto.Player {
	sim.RegisterAll()
	webdata.Load()
	data, _ := coac.SimData()
	cls := data.Class(16)
	classTree, specTree := coac.Trees(cls, stormbringer.SpecMaelstrom)
	partners := coac.ChoicePairs(specTree)
	taken := map[int]bool{}
	var parts []string
	for _, tree := range [][]*coac.TalentInfo{classTree, specTree} {
		for _, ti := range tree {
			if p := partners[ti.ID]; p != nil && taken[p.ID] {
				continue
			}
			taken[ti.ID] = true
			parts = append(parts, fmt.Sprintf("%d-%d", ti.ID, len(ti.Ranks)))
		}
	}
	link := coactest.EkawaLink(t)
	link = regexp.MustCompile(`([?&]t=)[^&]*`).ReplaceAllString(link, "${1}"+strings.Join(parts, "_"))
	link = regexp.MustCompile(`([?&]s=)\d+`).ReplaceAllString(link, fmt.Sprintf("${1}%d", stormbringer.SpecMaelstrom))
	link = regexp.MustCompile(`([?&]c=)[^&]*`).ReplaceAllString(link, "${1}"+cls.Name)
	player := &proto.Player{
		Name:  "Maelstrom",
		Class: proto.Class_ClassCoac,
		Spec:  &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{}}},
		Coac:  &proto.CoacPlayer{Link: link},
	}
	stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(player, nil, nil, nil)})
	if stats.ErrorResult != "" {
		t.Fatal(stats.ErrorResult)
	}
	player.Rotation = stats.RaidStats.Parties[0].Players[0].CoacDefaultRotation
	return player
}

type fight struct {
	dps    float64
	casts  map[int32]float64
	damage map[int32]float64
	uptime map[int32]float64
}

func run(t *testing.T, player *proto.Player) fight {
	const iterations = 10
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	m := result.RaidMetrics.Parties[0].Players[0]
	f := fight{dps: m.Dps.Avg, casts: map[int32]float64{}, damage: map[int32]float64{}, uptime: map[int32]float64{}}
	for _, a := range m.Actions {
		for _, tg := range a.Targets {
			f.casts[a.Id.GetSpellId()] += float64(tg.Casts) / iterations
			f.damage[a.Id.GetSpellId()] += tg.Damage / iterations
		}
	}
	for _, a := range m.Auras {
		f.uptime[a.Id.GetSpellId()] += a.UptimeSecondsAvg
	}
	return f
}

// The server's rotation: Stormflow channels, Brine and Torrential Wrath deal damage through it,
// Torrential Wrath spends Conductive on Conduction and grants Kinetic Energy, and Windride (which
// only summons a party member) is never cast.
func TestMaelstromDefaultRotation(t *testing.T) {
	f := run(t, maelstrom(t))
	t.Logf("%.1f DPS", f.dps)
	for _, id := range []int32{807111, 572866, 503359, 567560} {
		if f.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
	if f.casts[804724] != 0 {
		t.Errorf("Windride cast %.1f times", f.casts[804724])
	}
	if f.uptime[806410] <= 0 {
		t.Error("no Kinetic Energy")
	}
}

// The cooldowns the server's rotation never reaches deal damage when a player moves them up:
// Stormfury's strikes, Drown's blast, Eye of the Storm and Deluge.
func TestMaelstromCooldowns(t *testing.T) {
	player := maelstrom(t)
	var first []*proto.APLListItem
	for _, id := range []int32{532751, 801859, 807585, 572764, 807716} {
		first = append(first, &proto.APLListItem{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{
			CastSpell: &proto.APLActionCastSpell{SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}}},
		}}})
	}
	pl := player.Rotation.PriorityList
	player.Rotation.PriorityList = append(append(pl[:1:1], first...), pl[1:]...)
	f := run(t, player)
	t.Logf("%.1f DPS", f.dps)
	for _, id := range []int32{532753, 806408, 807585, 807716} {
		if f.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
	if f.casts[801859] <= 0 {
		t.Error("Stormcloud never cast")
	}
}
