// Package classtest has a class's tests build characters of its specs, give them rotations and read what they
// do in a fight.
package classtest

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/coactest"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	googleproto "google.golang.org/protobuf/proto"
)

// Class is the class under test.
type Class struct {
	ID int
	// Gear is what each spec wears, as a link has it: the 17 slots, an item ID each.
	Gear map[int]string
	// Buffs are the buffs the class keeps on itself, switched on in the planner, as a link has them
	// ("_572629s-1").
	Buffs string
	// Picks are the free picks every build of a spec has, by the spell of each: the server gives a few specs a
	// choice of two at some levels, outside the trees.
	Picks map[int][]int
}

// Level 60 armor and jewelry, from dungeons and crafting, in a link's slot order. A weapon, an off hand and a
// ranged weapon come after: "221173.0.0".
const (
	// Leather is for Agility and attack power, and Cloth for Intellect and spell power.
	Leather = "1414552.1414522.226652.1414523.123071.1556902.282552.279483.249663.1154785.21201.248466.34423.18473."
	Cloth   = "1156261.1414514.1156264.1414519.1156275.21186.249268.1556392.128241.1519909.1540585.1414517.18470.100690."
)

// Weapons to go with them.
const (
	// TwoHander is a 3.5 sec two-handed sword, Maces two 2.7 sec maces, Thrown an axe to throw, and Wand a
	// caster's mace, off hand and wand.
	TwoHander = "221173.0.0"
	Maces     = "22384.22384.0"
	Wand      = "220611.1389901.221363"
)

// Take says whether a build has a talent.
type Take func(*coac.TalentInfo) bool

// Every is every talent, and None no talent. A spec still has its own passives.
func Every(*coac.TalentInfo) bool { return true }
func None(*coac.TalentInfo) bool  { return false }

// But is every talent except those whose first rank is one of the spells.
func But(spells ...int) Take {
	return func(t *coac.TalentInfo) bool {
		for _, id := range spells {
			if t.Ranks[0].Spell == id {
				return false
			}
		}
		return true
	}
}

// Only is no talent but those whose first rank is one of the spells.
func Only(spells ...int) Take {
	without := But(spells...)
	return func(t *coac.TalentInfo) bool { return !without(t) }
}

// Others is every talent, with the other one of each choice than Every takes.
func (c Class) Others(t *testing.T, spec int) Take {
	first := map[int]bool{}
	for _, pair := range c.Choices(t, spec) {
		first[pair[0].ID] = true
	}
	return func(tl *coac.TalentInfo) bool { return !first[tl.ID] }
}

// Choices are the spec's choices of two talents, in its trees.
func (c Class) Choices(t *testing.T, spec int) [][2]*coac.TalentInfo {
	t.Helper()
	webdata.Load()
	data, _ := coac.SimData()
	classTree, specTree := coac.Trees(data.Class(c.ID), spec)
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

// Build is a character of the spec in its gear. Of each talent of its trees, take says whether it's learned, at
// its top rank; of a choice pair, the first one take wants. It has the server's default rotation.
func (c Class) Build(t *testing.T, spec int, take Take) *proto.Player {
	t.Helper()
	sim.RegisterAll()
	webdata.Load()
	data, _ := coac.SimData()
	cls := data.Class(c.ID)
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
	for _, ti := range cls.Talents {
		if ti.ChoiceGroup != 0 && ti.Spec == spec && slices.Contains(c.Picks[spec], ti.Ranks[0].Spell) {
			parts = append(parts, fmt.Sprintf("%d-%d", ti.ID, len(ti.Ranks)))
		}
	}
	link := coactest.EkawaLink(t)
	for part, to := range map[string]string{
		`([?&]t=)[^&]*`: strings.Join(parts, "_") + c.Buffs, `([?&]s=)\d+`: fmt.Sprint(spec),
		`([?&]c=)[^&]*`: cls.Name, `([?&]g=)[^&]*`: c.Gear[spec],
	} {
		link = regexp.MustCompile(part).ReplaceAllString(link, "${1}"+to)
	}
	player := &proto.Player{
		Name:  cls.Name,
		Class: proto.Class_ClassCoac,
		Spec:  &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{}}},
		Coac:  &proto.CoacPlayer{Link: link},
	}
	player.Rotation = sheet(t, player).CoacDefaultRotation
	return player
}

// Planned switches class buffs on in the player's link, by their first ranks, as the planner does.
func Planned(player *proto.Player, buffs ...int32) *proto.Player {
	on := ""
	for _, id := range buffs {
		on += fmt.Sprintf("_%ds-1", id)
	}
	player.Coac.Link = regexp.MustCompile(`[?&]t=[^&]*`).ReplaceAllString(player.Coac.Link, "${0}"+on)
	return player
}

// Picking is the class with other free picks for the spec.
func (c Class) Picking(spec int, spells ...int) Class {
	c.Picks = map[int][]int{spec: spells}
	return c
}

// Wearing is Build in other gear than the spec's.
func (c Class) Wearing(t *testing.T, spec int, take Take, gear string) *proto.Player {
	t.Helper()
	c.Gear = map[int]string{spec: gear}
	return c.Build(t, spec, take)
}

func sheet(t *testing.T, player *proto.Player) *proto.PlayerStats {
	t.Helper()
	result := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(player, nil, nil, nil)})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	return result.RaidStats.Parties[0].Players[0]
}

// Stat is one of the player's stats on its character sheet.
func Stat(t *testing.T, player *proto.Player, stat proto.Stat) float64 {
	t.Helper()
	return sheet(t, player).FinalStats.Stats[stat]
}

// Line is when a rotation's line casts its spell, besides whenever it can.
type Line struct {
	ID int32
	// Only when the spell's debuff isn't on the target.
	Missing bool
	// Only while the character has the aura, or doesn't, or while the target has the character's debuff.
	Aura, Without, Debuff int32
	// Only while the target hasn't this debuff of the character's, for one that deals no damage itself (Missing).
	Unmarked int32
	// Only with at least this many stacks of Stacked, or fewer than Below, on the character.
	Stacked        int32
	AtLeast, Below int
	// Only while the spell's debuff is stacked fewer times than this on the target.
	DebuffBelow int
}

// Cast is a line that casts the spell whenever it can.
func Cast(id int32) Line { return Line{ID: id} }

func spellID(id int32) *proto.ActionID {
	return &proto.ActionID{RawId: &proto.ActionID_SpellId{SpellId: id}}
}

func dotUp(id int32) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_DotIsActive{DotIsActive: &proto.APLValueDotIsActive{SpellId: spellID(id)}}}
}

func auraUp(id int32) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_AuraIsActive{AuraIsActive: &proto.APLValueAuraIsActive{AuraId: spellID(id)}}}
}

func marked(id int32) *proto.APLValue {
	up := &proto.APLValueAuraIsActive{AuraId: spellID(id), SourceUnit: &proto.UnitReference{Type: proto.UnitReference_CurrentTarget}}
	return &proto.APLValue{Value: &proto.APLValue_AuraIsActive{AuraIsActive: up}}
}

func not(v *proto.APLValue) *proto.APLValue {
	return &proto.APLValue{Value: &proto.APLValue_Not{Not: &proto.APLValueNot{Val: v}}}
}

// stacks compares how many stacks of the aura the character has, or its target.
func stacks(id int32, onTarget bool, op proto.APLValueCompare_ComparisonOperator, to int) *proto.APLValue {
	of := &proto.APLValueAuraNumStacks{AuraId: spellID(id)}
	if onTarget {
		of.SourceUnit = &proto.UnitReference{Type: proto.UnitReference_CurrentTarget}
	}
	return &proto.APLValue{Value: &proto.APLValue_Cmp{Cmp: &proto.APLValueCompare{
		Op:  op,
		Lhs: &proto.APLValue{Value: &proto.APLValue_AuraNumStacks{AuraNumStacks: of}},
		Rhs: &proto.APLValue{Value: &proto.APLValue_Const{Const: &proto.APLValueConst{Val: fmt.Sprint(to)}}},
	}}}
}

func (l Line) item() *proto.APLListItem {
	var all []*proto.APLValue
	if l.Missing {
		all = append(all, not(dotUp(l.ID)))
	}
	if l.Aura != 0 {
		all = append(all, auraUp(l.Aura))
	}
	if l.Without != 0 {
		all = append(all, not(auraUp(l.Without)))
	}
	if l.Debuff != 0 {
		all = append(all, dotUp(l.Debuff))
	}
	if l.Unmarked != 0 {
		all = append(all, not(marked(l.Unmarked)))
	}
	if l.AtLeast != 0 {
		all = append(all, stacks(l.Stacked, false, proto.APLValueCompare_OpGe, l.AtLeast))
	}
	if l.Below != 0 {
		all = append(all, stacks(l.Stacked, false, proto.APLValueCompare_OpLt, l.Below))
	}
	if l.DebuffBelow != 0 {
		all = append(all, stacks(l.ID, true, proto.APLValueCompare_OpLt, l.DebuffBelow))
	}
	action := &proto.APLAction{Action: &proto.APLAction_CastSpell{CastSpell: &proto.APLActionCastSpell{SpellId: spellID(l.ID)}}}
	if len(all) == 1 {
		action.Condition = all[0]
	} else if len(all) > 1 {
		action.Condition = &proto.APLValue{Value: &proto.APLValue_And{And: &proto.APLValueAnd{Vals: all}}}
	}
	return &proto.APLListItem{Action: action}
}

// Priority has the player cast the first of the lines it can, over and over.
func Priority(player *proto.Player, lines ...Line) *proto.Player {
	rotation := &proto.APLRotation{Type: proto.APLRotation_TypeAPL}
	for _, l := range lines {
		rotation.PriorityList = append(rotation.PriorityList, l.item())
	}
	player.Rotation = rotation
	return player
}

// Fight is what a player did in a fight, on average: its damage a second, and for each spell by its ID how many
// casts, hits, crits, misses and glances it had and the damage it dealt. Uptime is how many seconds each aura on
// the player lasted.
type Fight struct {
	DPS                                         float64
	Casts, Hits, Crits, Misses, Glances, Damage map[int32]float64
	Uptime                                      map[int32]float64
}

// Landed is how many times the spell hit, crits and all.
func (f Fight) Landed(id int32) float64 { return f.Hits[id] + f.Crits[id] + f.Glances[id] }

// Each is what a cast of the spell deals.
func (f Fight) Each(id int32) float64 { return f.Damage[id] / f.Casts[id] }

// Stealthed has the character begin the fight in its class's stealth, as the player's setting does, or not.
func Stealthed(player *proto.Player, starts bool) *proto.Player {
	player.Spec = &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{StartInStealth: &starts}}}
	return player
}

// Run has the player fight one target, the default raid boss, for five minutes.
func Run(t *testing.T, player *proto.Player, iterations int32) Fight {
	t.Helper()
	return RunOn(t, player, iterations, core.MakeSingleTargetEncounter(0))
}

// Enemies are n default raid bosses, of the creature type.
func Enemies(n int, mob proto.MobType) *proto.Encounter {
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Targets = nil
	for i := 0; i < n; i++ {
		target := googleproto.Clone(core.NewDefaultTarget()).(*proto.Target)
		target.MobType = mob
		encounter.Targets = append(encounter.Targets, target)
	}
	return encounter
}

// RunOn has the player fight the encounter.
func RunOn(t *testing.T, player *proto.Player, iterations int32, encounter *proto.Encounter) Fight {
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
	f := Fight{
		DPS: m.Dps.Avg, Casts: map[int32]float64{}, Hits: map[int32]float64{}, Crits: map[int32]float64{},
		Misses: map[int32]float64{}, Glances: map[int32]float64{}, Damage: map[int32]float64{}, Uptime: map[int32]float64{},
	}
	n := float64(iterations)
	for _, a := range m.Actions {
		id := a.Id.GetSpellId()
		for _, tg := range a.Targets {
			f.Casts[id] += float64(tg.Casts) / n
			f.Hits[id] += float64(tg.Hits) / n
			f.Crits[id] += float64(tg.Crits) / n
			f.Misses[id] += float64(tg.Misses) / n
			f.Glances[id] += float64(tg.Glances) / n
			f.Damage[id] += tg.Damage / n
		}
	}
	for _, a := range m.Auras {
		f.Uptime[a.Id.GetSpellId()] += a.UptimeSecondsAvg
	}
	return f
}

// Near says whether got is within a share of want.
func Near(got, want, share float64) bool { return math.Abs(got-want) <= math.Abs(want)*share }

// EverySpecFights has each of the specs fight with every talent, with each of its choices and with none, against
// one enemy and four, undead, so a crash or a spell that deals nonsense shows.
func (c Class) EverySpecFights(t *testing.T) {
	t.Helper()
	for spec := range c.Gear {
		for name, take := range map[string]Take{"every talent": Every, "the other choices": c.Others(t, spec), "no talent": None} {
			for _, n := range []int{1, 4} {
				f := RunOn(t, c.Build(t, spec, take), 3, Enemies(n, proto.MobType_MobTypeUndead))
				if !(f.DPS >= 0) || math.IsInf(f.DPS, 0) {
					t.Errorf("spec %d with %s deals %v a second to %d enemies", spec, name, f.DPS, n)
				}
				for id, dealt := range f.Damage {
					if dealt < 0 || math.IsNaN(dealt) || math.IsInf(dealt, 0) {
						t.Errorf("spec %d with %s: spell %d deals %v to %d enemies", spec, name, id, dealt, n)
					}
				}
			}
		}
	}
}

// EveryTalentHasAStatus checks that the specs' code says how it plays each of their talents, unless the
// data says all there is to it.
func (c Class) EveryTalentHasAStatus(t *testing.T) {
	t.Helper()
	for spec := range c.Gear {
		// Only a learned talent has a status, and of a choice only one is learned.
		for _, take := range []Take{Every, c.Others(t, spec)} {
			for _, tree := range sheet(t, c.Build(t, spec, take)).CoacTalents {
				for _, talent := range tree.Talents {
					unknown := talent.Status == proto.CoacTalentStatus_CoacTalentUnknown || strings.HasPrefix(talent.Note, "needs code")
					if talent.Rank > 0 && unknown {
						t.Errorf("spec %d: %s (%d) has no status", spec, talent.Name, talent.Spell)
					}
				}
			}
		}
	}
}
