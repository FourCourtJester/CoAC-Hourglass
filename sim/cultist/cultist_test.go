package cultist_test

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
	"github.com/wowsims/wotlk/sim/cultist"
	googleproto "google.golang.org/protobuf/proto"
)

// build is a Cultist of the spec in the test character's gear. Of each talent of its trees, take
// says whether it's learned, at its top rank; of a choice pair, the first one take wants.
func build(t *testing.T, spec int, take func(*coac.TalentInfo) bool) *proto.Player {
	sim.RegisterAll()
	webdata.Load()
	data, _ := coac.SimData()
	cls := data.Class(cultist.ClassCultist)
	classTree, specTree := coac.Trees(cls, spec)
	taken := map[int]bool{}
	var parts []string
	for _, tree := range [][]*coac.TalentInfo{classTree, specTree} {
		partners := coac.ChoicePairs(tree)
		for _, ti := range tree {
			if p := partners[ti.ID]; !take(ti) || p != nil && taken[p.ID] {
				continue
			}
			taken[ti.ID] = true
			parts = append(parts, fmt.Sprintf("%d-%d", ti.ID, len(ti.Ranks)))
		}
	}
	link := coactest.EkawaLink(t)
	link = regexp.MustCompile(`([?&]t=)[^&]*`).ReplaceAllString(link, "${1}"+strings.Join(parts, "_"))
	link = regexp.MustCompile(`([?&]s=)\d+`).ReplaceAllString(link, fmt.Sprintf("${1}%d", spec))
	link = regexp.MustCompile(`([?&]c=)[^&]*`).ReplaceAllString(link, "${1}"+cls.Name)
	if spec == cultist.SpecDreadnought {
		link = withShield(link)
	}
	player := &proto.Player{
		Name:  "Cultist",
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

// shieldID is the Aegis of Stormwind, a plain shield.
const shieldID = "1203"

// withShield is the link with the shield in place of the off-hand weapon:
// Twilight Shieldtoss needs one.
func withShield(link string) string {
	const offHand = 15
	gear := regexp.MustCompile(`([?&]g=)([^&]*)`)
	slots := strings.Split(gear.FindStringSubmatch(link)[2], ".")
	slots[offHand] = shieldID
	return gear.ReplaceAllString(link, "${1}"+strings.Join(slots, "."))
}

func every(*coac.TalentInfo) bool { return true }
func none(*coac.TalentInfo) bool  { return false }

// but is every talent except those whose first rank is one of the spells.
func but(spells ...int) func(*coac.TalentInfo) bool {
	return func(t *coac.TalentInfo) bool {
		for _, id := range spells {
			if t.Ranks[0].Spell == id {
				return false
			}
		}
		return true
	}
}

// cast is a rotation's line that casts the spell whenever it can, as a player would: Darkwither only when
// it has run out, Sanity Tap only below half mana and Satiate below 40%.
func cast(id int32) *proto.APLListItem {
	spell := &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}}
	action := &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: spell}}}
	switch id {
	case 502220:
		up := &proto.APLValue{Value: &proto.APLValue_DotIsActive{DotIsActive: &proto.APLValueDotIsActive{SpellId: spell}}}
		action.Condition = &proto.APLValue{Value: &proto.APLValue_Not{Not: &proto.APLValueNot{Val: up}}}
	case 802575:
		action.Condition = manaBelow("50%")
	case 804275:
		action.Condition = manaBelow("40%")
	}
	return &proto.APLListItem{Action: action}
}

func manaBelow(share string) *proto.APLValue {
	mana := &proto.APLValue{Value: &proto.APLValue_CurrentManaPercent{CurrentManaPercent: &proto.APLValueCurrentManaPercent{}}}
	most := &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: share}}}
	return &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{Op: proto.APLValueCompare_OpLt, Lhs: mana, Rhs: most}}}
}

// priority has the player cast the spells in order, with those in before cast before the pull.
func priority(player *proto.Player, before []int32, ids ...int32) *proto.Player {
	rotation := &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
	for i, id := range before {
		rotation.PrepullActions = append(rotation.PrepullActions, &proto.APLPrepullAction{
			Action:    cast(id).Action,
			DoAtValue: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: fmt.Sprintf("-%ds", 3*(len(before)-i))}}},
		})
	}
	for _, id := range ids {
		rotation.PriorityList = append(rotation.PriorityList, cast(id))
	}
	player.Rotation = rotation
	return player
}

type fight struct {
	dps                         float64
	casts, hits, damage, uptime map[int32]float64
	crits, misses               map[int32]float64
}

func run(t *testing.T, player *proto.Player, iterations int32) fight {
	t.Helper()
	return runOn(t, player, iterations, enemies(1))
}

// enemies are n default raid bosses.
func enemies(n int) *proto.Encounter {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Targets = nil
	for i := 0; i < n; i++ {
		encounter.Targets = append(encounter.Targets, googleproto.Clone(core.NewDefaultTarget()).(*proto.Target))
	}
	return encounter
}

func runOn(t *testing.T, player *proto.Player, iterations int32, encounter *proto.Encounter) fight {
	t.Helper()
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	m := result.RaidMetrics.Parties[0].Players[0]
	f := fight{dps: m.Dps.Avg, casts: map[int32]float64{}, hits: map[int32]float64{}, damage: map[int32]float64{},
		uptime: map[int32]float64{}, crits: map[int32]float64{}, misses: map[int32]float64{}}
	n := float64(iterations)
	for _, a := range m.Actions {
		id := a.Id.GetSpellId()
		for _, tg := range a.Targets {
			f.casts[id] += float64(tg.Casts) / n
			f.hits[id] += float64(tg.Hits) / n
			f.crits[id] += float64(tg.Crits) / n
			f.misses[id] += float64(tg.Misses) / n
			f.damage[id] += tg.Damage / n
		}
	}
	for _, a := range m.Auras {
		f.uptime[a.Id.GetSpellId()] += a.UptimeSecondsAvg
	}
	return f
}

// choices are the spec's choices of two talents, in its trees.
func choices(t *testing.T, spec int) [][2]*coac.TalentInfo {
	webdata.Load()
	data, _ := coac.SimData()
	classTree, specTree := coac.Trees(data.Class(cultist.ClassCultist), spec)
	var out [][2]*coac.TalentInfo
	for _, tree := range [][]*coac.TalentInfo{classTree, specTree} {
		seen := map[int]bool{}
		pairs := coac.ChoicePairs(tree)
		for _, tl := range tree {
			if p := pairs[tl.ID]; p != nil && !seen[tl.ID] {
				seen[p.ID] = true
				out = append(out, [2]*coac.TalentInfo{tl, p})
			}
		}
	}
	return out
}

// withBuff is the player with the class buff switched on, as a link has it.
func withBuff(player *proto.Player, id int) *proto.Player {
	t := regexp.MustCompile(`([?&]t=[^&]*)`)
	player.Coac.Link = t.ReplaceAllString(player.Coac.Link, fmt.Sprintf("${1}_%ds-1", id))
	return player
}

// The fight starts in the Presence switched on in the planner, and in none without one.
func TestStartsInTheLinksPresence(t *testing.T) {
	const yogg = 803082
	on := run(t, priority(withBuff(build(t, cultist.SpecCorruption, none), yogg), nil), 5)
	if on.uptime[yogg] < 170 {
		t.Errorf("Presence of Yogg-Saron is up %.0f sec", on.uptime[yogg])
	}
	if off := run(t, priority(build(t, cultist.SpecCorruption, none), nil), 5); off.uptime[yogg] != 0 {
		t.Errorf("Presence of Yogg-Saron is up %.0f sec with none switched on", off.uptime[yogg])
	}
}
