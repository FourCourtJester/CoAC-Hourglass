package templar_test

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
	"github.com/wowsims/wotlk/sim/templar"
	googleproto "google.golang.org/protobuf/proto"
)

// build is a Templar of the spec in the spec's gear, or in what armed has it hold instead. Of each talent of its trees, take
// says whether it's learned, at its top rank; of a choice pair, the first one take wants.
func build(t *testing.T, spec int, take func(*coac.TalentInfo) bool) *proto.Player {
	sim.RegisterAll()
	webdata.Load()
	data, _ := coac.SimData()
	cls := data.Class(templar.ClassTemplar)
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
	link = regexp.MustCompile(`([?&]g=)[^&]*`).ReplaceAllString(link, "${1}"+leather+weapons[spec])
	player := &proto.Player{
		Name:  "Templar",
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

// leather is a level 60 Templar's armor and jewelry, from dungeons and crafting, in the link's slot order,
// and weapons what each spec holds after it: two one-handers for a Zealot, whose off hand strikes with
// Zealotry, and a two-hander for the others.
const leather = "1414552.1414522.226652.1414523.123071.1556902.282552.279483.249663.1154785." +
	"21201.248466.34423.18473."

var weapons = map[int]string{
	templar.SpecCrusader:   heavy,
	templar.SpecZealot:     blades,
	templar.SpecOathkeeper: heavy,
}

const (
	heavy  = "221173.0.0"
	blades = "22384.22384.0"
)

// armed has the player hold other weapons.
func armed(player *proto.Player, with string) *proto.Player {
	player.Coac.Link = strings.NewReplacer(heavy, with, blades, with).Replace(player.Coac.Link)
	return player
}

// classBuffs are the buffs a Templar keeps on itself, as a link switches them on: Gift of Fervor and Gift of
// Zeal.
const classBuffs = "_572629s-1_706634s-1"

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

// only is no talent but those whose first rank is one of the spells.
func only(spells ...int) func(*coac.TalentInfo) bool {
	without := but(spells...)
	return func(t *coac.TalentInfo) bool { return !without(t) }
}

// line is when a rotation's line casts its spell, besides whenever it can.
type line struct {
	id int32
	// Only when the spell's debuff isn't on the target.
	missing bool
	// Only while the character has the aura, or the target has the character's debuff.
	aura, debuff int32
	// Only while the character doesn't have this aura, besides the rest.
	without int32
	// Only with this many stacks of the aura.
	stacks string
	// Only with this many stacks at least of aura2, or below belowAura; and while the spell's debuff is stacked
	// below this many times.
	aura2               int32
	n, below, belowAura string
}

func spellID(id int32) *proto.ActionID {
	return &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}}
}

func dotUp(id int32) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_DotIsActive{DotIsActive: &proto.APLValueDotIsActive{SpellId: spellID(id)}}}
}

func auraUp(id int32) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_AuraIsActive{AuraIsActive: &proto.APLValueAuraIsActive{AuraId: spellID(id)}}}
}

func compare(v *proto.APLValue, op proto.APLValueCompare_ComparisonOperator, to string) *proto.APLValue {
	most := &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: to}}}
	return &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{Op: op, Lhs: v, Rhs: most}}}
}

// stacksOf is how many stacks of the aura the character has, or its target.
func stacksOf(id int32, target bool) *proto.APLValue {
	of := &proto.APLValueAuraNumStacks{AuraId: spellID(id)}
	if target {
		of.SourceUnit = &proto.UnitReference{Type: proto.UnitReference_CurrentTarget}
	}
	return &proto.APLValue{Value: &proto.APLValue_AuraNumStacks{AuraNumStacks: of}}
}

func (l line) item() *proto.APLListItem {
	action := &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: spellID(l.id)}}}
	switch {
	case l.missing:
		action.Condition = &proto.APLValue{Value: &proto.APLValue_Not{Not: &proto.APLValueNot{Val: dotUp(l.id)}}}
	case l.stacks != "":
		action.Condition = compare(&proto.APLValue{Value: &proto.APLValue_AuraNumStacks{AuraNumStacks: &proto.APLValueAuraNumStacks{AuraId: spellID(l.aura)}}},
			proto.APLValueCompare_OpGe, l.stacks)
	case l.aura != 0:
		action.Condition = auraUp(l.aura)
	case l.debuff != 0:
		action.Condition = dotUp(l.debuff)
	}
	if l.without != 0 {
		gone := &proto.APLValue{Value: &proto.APLValue_Not{Not: &proto.APLValueNot{Val: auraUp(l.without)}}}
		if action.Condition == nil {
			action.Condition = gone
		} else {
			action.Condition = &proto.APLValue{Value: &proto.APLValue_And{And: &proto.APLValueAnd{Vals: []*proto.APLValue{gone, action.Condition}}}}
		}
	}
	and := func(v *proto.APLValue) {
		if action.Condition != nil {
			v = &proto.APLValue{Value: &proto.APLValue_And{And: &proto.APLValueAnd{Vals: []*proto.APLValue{v, action.Condition}}}}
		}
		action.Condition = v
	}
	if l.n != "" {
		and(compare(stacksOf(l.aura2, false), proto.APLValueCompare_OpGe, l.n))
	}
	if l.belowAura != "" {
		and(compare(stacksOf(l.aura2, false), proto.APLValueCompare_OpLt, l.belowAura))
	}
	if l.below != "" {
		and(compare(stacksOf(l.id, true), proto.APLValueCompare_OpLt, l.below))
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
	crits, misses, glances      map[int32]float64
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
		uptime: map[int32]float64{}, crits: map[int32]float64{}, misses: map[int32]float64{}, glances: map[int32]float64{}}
	n := float64(iterations)
	for _, a := range m.Actions {
		id := a.Id.GetSpellId()
		for _, tg := range a.Targets {
			f.casts[id] += float64(tg.Casts) / n
			f.hits[id] += float64(tg.Hits) / n
			f.crits[id] += float64(tg.Crits) / n
			f.misses[id] += float64(tg.Misses) / n
			f.glances[id] += float64(tg.Glances) / n
			f.damage[id] += tg.Damage / n
		}
	}
	for _, a := range m.Auras {
		f.uptime[a.Id.GetSpellId()] += a.UptimeSecondsAvg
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
	classTree, specTree := coac.Trees(data.Class(templar.ClassTemplar), spec)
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
