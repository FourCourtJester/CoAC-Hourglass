package chronomancer_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/chronomancer"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/coactest"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	googleproto "google.golang.org/protobuf/proto"
)

// build is a Chronomancer of the spec in the test character's gear. Of each talent of its trees, take
// says whether it's learned, at its top rank; of a choice pair, the first one take wants.
func build(t *testing.T, spec int, take func(*coac.TalentInfo) bool) *proto.Player {
	sim.RegisterAll()
	webdata.Load()
	data, _ := coac.SimData()
	cls := data.Class(chronomancer.ClassChronomancer)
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
	link = regexp.MustCompile(`([?&]t=)[^&]*`).ReplaceAllString(link, "${1}"+strings.Join(parts, "_")+classBuffs)
	link = regexp.MustCompile(`([?&]s=)\d+`).ReplaceAllString(link, fmt.Sprintf("${1}%d", spec))
	link = regexp.MustCompile(`([?&]c=)[^&]*`).ReplaceAllString(link, "${1}"+cls.Name)
	link = regexp.MustCompile(`([?&]g=)[^&]*`).ReplaceAllString(link, "${1}"+casterGear)
	player := &proto.Player{
		Name:  "Chronomancer",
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

// casterGear is a level 60 caster's cloth with Spirit and spell power, from dungeons and crafting, in
// the link's slot order: the test character's own is a warrior's.
const casterGear = "1156261.1414514.1156264.1414519.1156275.21186.249268.1556392.128241.1519909." +
	"1540585.1414517.18470.100690.220611.1389901.221363"

// classBuffs are the buffs a Chronomancer keeps on itself, as a link switches them on: Chromie's
// Wisdom and Temporal Swiftness.
const classBuffs = "_801523s-1_680390s-1"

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

// line is when a rotation's line casts its spell, besides whenever it can.
type line struct {
	id int32
	// Only when the spell's debuff isn't on the target.
	missing bool
	// Only while the character has the aura, or the target has the character's debuff.
	aura, debuff int32
	// Only below this share of its mana.
	mana string
	// Only with this many stacks of the aura.
	stacks string
}

func spellID(id int32) *proto.ActionID {
	return &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}}
}

func dotUp(id int32) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_DotIsActive{DotIsActive: &proto.APLValueDotIsActive{SpellId: spellID(id)}}}
}

func compare(v *proto.APLValue, op proto.APLValueCompare_ComparisonOperator, to string) *proto.APLValue {
	most := &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: to}}}
	return &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{Op: op, Lhs: v, Rhs: most}}}
}

func (l line) item() *proto.APLListItem {
	action := &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: spellID(l.id)}}}
	switch {
	case l.missing:
		action.Condition = &proto.APLValue{Value: &proto.APLValue_Not{Not: &proto.APLValueNot{Val: dotUp(l.id)}}}
	case l.mana != "":
		action.Condition = compare(&proto.APLValue{Value: &proto.APLValue_CurrentManaPercent{CurrentManaPercent: &proto.APLValueCurrentManaPercent{}}},
			proto.APLValueCompare_OpLt, l.mana)
	case l.stacks != "":
		action.Condition = compare(&proto.APLValue{Value: &proto.APLValue_AuraNumStacks{AuraNumStacks: &proto.APLValueAuraNumStacks{AuraId: spellID(l.aura)}}},
			proto.APLValueCompare_OpGe, l.stacks)
	case l.aura != 0:
		action.Condition = &proto.APLValue{Value: &proto.APLValue_AuraIsActive{AuraIsActive: &proto.APLValueAuraIsActive{AuraId: spellID(l.aura)}}}
	case l.debuff != 0:
		action.Condition = dotUp(l.debuff)
	}
	return &proto.APLListItem{Action: action}
}

// priority has the player cast the spells in order, with those in before cast before the pull.
func priority(player *proto.Player, before []int32, lines ...line) *proto.Player {
	rotation := &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
	for i, id := range before {
		rotation.PrepullActions = append(rotation.PrepullActions, &proto.APLPrepullAction{
			Action:    line{id: id}.item().Action,
			DoAtValue: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: fmt.Sprintf("-%ds", 3*(len(before)-i))}}},
		})
	}
	for _, l := range lines {
		rotation.PriorityList = append(rotation.PriorityList, l.item())
	}
	player.Rotation = rotation
	return player
}

type fight struct {
	dps                         float64
	casts, hits, damage, uptime map[int32]float64
	crits, misses, procs        map[int32]float64
	// The target's auras.
	targetUptime map[int32]float64
}

// run has the player fight one target, the default raid boss, for five minutes.
func run(t *testing.T, player *proto.Player, iterations int32) fight {
	t.Helper()
	return runOn(t, player, iterations, core.MakeSingleTargetEncounter(0))
}

// enemies are n default raid bosses, of the creature type.
func enemies(n int, mob proto.MobType) *proto.Encounter {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Targets = nil
	for i := 0; i < n; i++ {
		target := googleproto.Clone(core.NewDefaultTarget()).(*proto.Target)
		target.MobType = mob
		encounter.Targets = append(encounter.Targets, target)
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
		uptime: map[int32]float64{}, crits: map[int32]float64{}, misses: map[int32]float64{}, procs: map[int32]float64{}, targetUptime: map[int32]float64{}}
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
		f.procs[a.Id.GetSpellId()] += a.ProcsAvg
	}
	for _, a := range result.EncounterMetrics.Targets[0].Auras {
		f.targetUptime[a.Id.GetSpellId()] += a.UptimeSecondsAvg
	}
	return f
}

// others is every talent, with the other one of each choice than every takes.
func others(t *testing.T, spec int) func(*coac.TalentInfo) bool {
	first := map[int]bool{}
	for _, pair := range choices(t, spec) {
		first[pair[0].ID] = true
	}
	return func(tl *coac.TalentInfo) bool { return !first[tl.ID] }
}

// choices are the spec's choices of two talents, in its trees.
func choices(t *testing.T, spec int) [][2]*coac.TalentInfo {
	webdata.Load()
	data, _ := coac.SimData()
	classTree, specTree := coac.Trees(data.Class(chronomancer.ClassChronomancer), spec)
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
