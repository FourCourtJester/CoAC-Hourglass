package necromancer_test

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
	"github.com/wowsims/wotlk/sim/necromancer"
)

// rime is a Rime Necromancer with every talent of both trees at its top rank (the first of each
// choice pair), in the test character's gear.
func rime(t *testing.T) *proto.Player { return necro(t, "Rime", necromancer.SpecRime) }

// necro is a Necromancer of the spec with every talent of both trees at its top rank (the first of
// each choice pair), in the test character's gear.
func necro(t *testing.T, name string, specID int) *proto.Player {
	sim.RegisterAll()
	webdata.Load()
	data, _ := coac.SimData()
	cls := data.Class(23)
	classTree, specTree := coac.Trees(cls, specID)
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
	link = regexp.MustCompile(`([?&]s=)\d+`).ReplaceAllString(link, fmt.Sprintf("${1}%d", specID))
	link = regexp.MustCompile(`([?&]c=)[^&]*`).ReplaceAllString(link, "${1}"+cls.Name)
	player := &proto.Player{
		Name:  name,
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
	// pets is the minions' damage, by spell (0 for auto attacks).
	pets map[int32]float64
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
	f := fight{dps: m.Dps.Avg, casts: map[int32]float64{}, damage: map[int32]float64{}, uptime: map[int32]float64{}, pets: map[int32]float64{}}
	for _, a := range m.Actions {
		for _, tg := range a.Targets {
			f.casts[a.Id.GetSpellId()] += float64(tg.Casts) / iterations
			f.damage[a.Id.GetSpellId()] += tg.Damage / iterations
		}
	}
	for _, p := range m.Pets {
		for _, a := range p.Actions {
			for _, tg := range a.Targets {
				f.pets[a.Id.GetSpellId()] += tg.Damage / iterations
			}
		}
	}
	for _, a := range m.Auras {
		f.uptime[a.Id.GetSpellId()] += a.UptimeSecondsAvg
	}
	return f
}

// The server's rotation: Ice Barrage freezes its target, Glacial Impact lands on the Frozen
// target, Lichfrost fills, and Soulfreeze procs from Frost damage to the Frozen target.
func TestRimeDefaultRotation(t *testing.T) {
	f := run(t, rime(t))
	t.Logf("%.1f DPS", f.dps)
	// Ice Barrage's ticks, Glacial Impact, Lichfrost, Soulfreeze's ticks.
	for _, id := range []int32{803779, 707402, 501978, 801728} {
		if f.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
}

// Harvest Plague, which the server's rotation doesn't reach, deals damage when a player moves it
// up.
func TestRimeHarvestPlague(t *testing.T) {
	player := rime(t)
	hp := &proto.APLListItem{Action: &proto.APLAction{Action: &proto.APLAction_CastSpell{
		CastSpell: &proto.APLActionCastSpell{SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: 583256}}},
	}}}
	pl := player.Rotation.PriorityList
	player.Rotation.PriorityList = append(append(pl[:1:1], hp), pl[1:]...)
	f := run(t, player)
	t.Logf("%.1f DPS", f.dps)
	if f.damage[583256] <= 0 {
		t.Error("Harvest Plague dealt no damage")
	}
}
