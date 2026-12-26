package generic_test

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// A wand's item, and a caster that can shoot it: Cultist's Corruption.
const (
	wandItem                     = 221363
	classCultist, specCorruption = 25, 41
)

// wands says whether the player has a wand to shoot, and gives the times of its shots and of every cast by
// hand in a fight with that rotation.
func wands(t *testing.T, player *proto.Player, use bool, rotation *proto.APLRotation) (has bool, shots, cast []float64) {
	t.Helper()
	player.GetCoacGeneric().Options.UseWand = use
	computed := computeStats(player)
	if computed.ErrorResult != "" {
		t.Fatal(computed.ErrorResult)
	}
	sheet := computed.RaidStats.Parties[0].Players[0]
	if rotation == nil {
		rotation = sheet.CoacDefaultRotation
	}
	player.Rotation = rotation
	r := core.RunRaidSim(&proto.RaidSimRequest{Raid: core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1, Debug: true, DebugFirstIteration: true}})
	if r.ErrorResult != "" {
		t.Fatal(r.ErrorResult)
	}
	line := regexp.MustCompile(`^\[(-?[\d.]+)\].* Casting \{(\w+): (\d+)`)
	for _, l := range strings.Split(r.Logs, "\n") {
		m := line.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		at, _ := strconv.ParseFloat(m[1], 64)
		if id, _ := strconv.Atoi(m[3]); m[2] == "OtherID" && id == int(proto.OtherAction_OtherActionShoot) {
			shots = append(shots, at)
		} else if m[2] == "SpellID" {
			cast = append(cast, at)
		}
	}
	return sheet.CoacWand, shots, cast
}

// A wand shoots only when the player has it do so, and a bow whether or not.
func TestAWandWaitsToBeAskedFor(t *testing.T) {
	idle := &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{{Hide: true}}}
	for _, c := range []struct {
		name              string
		class, spec       int
		item              int32
		use, wand, shoots bool
	}{
		{"a wand, off", classCultist, specCorruption, wandItem, false, true, false},
		{"a wand, on", classCultist, specCorruption, wandItem, true, true, true},
		{"no wand, on", classCultist, specCorruption, 0, true, false, false},
		{"a bow, off", classRanger, specArchery, bow, false, false, true},
	} {
		has, shots, _ := wands(t, bare(c.class, c.spec, nil, c.item), c.use, idle)
		if has != c.wand || (len(shots) > 0) != c.shoots {
			t.Errorf("%s: a wand %v and %d shots, want %v and shots %v", c.name, has, len(shots), c.wand, c.shoots)
		}
		if c.name == "a wand, on" && shots[0] < 0.5 {
			t.Errorf("the first shot came at %.2f, want at least 0.5 sec after pressing", shots[0])
		}
	}
}

// Any cast stops the wand, which shoots again at least 0.5 sec after the next moment with nothing to cast; one that
// restarts swing timers has it wait its whole 1.9 sec.
func TestCastsStopTheWand(t *testing.T) {
	const gaze, corruptMind = 502141, 560109 // An instant with a 1 sec global cooldown, and a 1.5 sec cast
	only := func(id int32) *proto.APLRotation {
		return &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{{Action: &proto.APLAction{
			Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{
				SpellId: &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}}}}}}}}
	}
	for _, c := range []struct {
		name  string
		spell int32
		wait  float64
	}{{"Gaze of C'Thun", gaze, 1 + 0.5}, {"Corrupt Mind", corruptMind, 1.5 + 1.9}} {
		_, shots, cast := wands(t, bare(classCultist, specCorruption, nil, wandItem), true, only(c.spell))
		if len(cast) < 3 || len(shots) == 0 {
			t.Fatalf("%s: %d casts and %d shots", c.name, len(cast), len(shots))
		}
		for _, at := range cast {
			for _, shot := range shots {
				if shot > at && shot < at+c.wait-0.011 {
					t.Errorf("%s at %.2f, and a shot at %.2f: want none for %.1f sec", c.name, at, shot, c.wait)
				}
			}
		}
		if shots[0] > cast[0]+c.wait+0.06 {
			t.Errorf("%s at %.2f, and the first shot at %.2f: want it %.1f sec later", c.name, cast[0], shots[0], c.wait)
		}
	}
}
