package coac_test

import (
	"sort"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// Every use on gear in the web data, played by one bare character: no item is coded by hand, so the
// test needs no character that wears it. Each use the sim plays must be cast by the rotation's
// Autocast Other Cooldowns, and a damage use must deal damage.

// useAgent is a character with no gear but the uses it's given.
type useAgent struct {
	core.Character
	gear []coac.GearSpell
	uses []coac.GearUse
}

func (a *useAgent) GetCharacter() *core.Character     { return &a.Character }
func (a *useAgent) AddPartyBuffs(_ *proto.PartyBuffs) {}
func (a *useAgent) ApplyTalents()                     {}
func (a *useAgent) Reset(_ *core.Simulation)          {}
func (a *useAgent) ExecuteCustomRotation(_ *core.Simulation) {
}
func (a *useAgent) NewAPLValue(_ *core.APLRotation, _ *proto.APLValue) core.APLValue {
	return nil
}
func (a *useAgent) NewAPLAction(_ *core.APLRotation, _ *proto.APLAction) core.APLActionImpl {
	return nil
}
func (a *useAgent) Initialize() {
	_, spells := coac.SimData()
	a.uses, _ = coac.ApplyGearUses(&a.Character, a.gear, spells)
}

// The gear the next sim's agent gets, and the agent it made.
var (
	nextGear  []coac.GearSpell
	lastAgent *useAgent
)

func init() {
	// A spec no package of this test registers.
	core.RegisterAgentFactory(proto.Player_Rogue{}, proto.Spec_SpecRogue,
		func(character *core.Character, _ *proto.Player) core.Agent {
			lastAgent = &useAgent{Character: *character, gear: nextGear}
			return lastAgent
		},
		func(player *proto.Player, spec interface{}) { player.Spec = spec.(*proto.Player_Rogue) })
}

// gearUses are the use spells on the web data's items, one gear spell each.
func gearUses() []coac.GearSpell {
	data, _ := coac.SimData()
	seen := map[int]bool{}
	var out []coac.GearSpell
	for _, item := range data.Items {
		for _, s := range item.Spells {
			if s.Trigger == coac.ItemSpellOnUse && !seen[s.ID] {
				seen[s.ID] = true
				out = append(out, coac.GearSpell{Source: item.Name, Spell: s.ID, Trigger: s.Trigger, Slot: "trinket1"})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Spell < out[j].Spell })
	return out
}

// playUses runs a 6 min fight with the gear's uses and gives back the uses, and each action's casts
// and damage.
func playUses(t *testing.T, gear []coac.GearSpell) ([]coac.GearUse, map[core.ActionID]*proto.ActionMetrics) {
	t.Helper()
	nextGear = gear
	player := &proto.Player{
		Name:  "uses",
		Race:  proto.Race_RaceHuman,
		Class: proto.Class_ClassRogue,
		Spec:  &proto.Player_Rogue{Rogue: &proto.Rogue{}},
		Rotation: &proto.APLRotation{Type: proto.APLRotation_TypeAPL, PriorityList: []*proto.APLListItem{
			{Action: &proto.APLAction{Action: &proto.APLAction_AutocastOtherCooldowns{
				AutocastOtherCooldowns: &proto.APLActionAutocastOtherCooldowns{}}}},
		}},
	}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 360
	// A level 60 dummy, as in the dummy fight: a damage use cast 3 times rarely misses them all.
	encounter.Targets[0].Level = 60
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	metrics := map[core.ActionID]*proto.ActionMetrics{}
	for _, a := range result.RaidMetrics.Parties[0].Players[0].Actions {
		metrics[core.ProtoToActionID(a.Id)] = a
	}
	return lastAgent.uses, metrics
}

func TestEveryGearUse(t *testing.T) {
	webdata.Load()
	_, spells := coac.SimData()
	all := gearUses()
	if len(all) < 200 {
		t.Fatalf("%d use spells in the web data, want over 200", len(all))
	}

	kinds := map[string]int{}
	assumed := 0
	// A character has at most 100 cooldown timers: a few dozen uses a fight.
	for start := 0; start < len(all); start += 30 {
		chunk := all[start:min(start+30, len(all))]
		uses, metrics := playUses(t, chunk)
		for _, use := range uses {
			kinds[use.Kind]++
			if use.Assumed {
				assumed++
			}
			casts := int32(0)
			if m := metrics[use.Spell.ActionID]; m != nil {
				for _, target := range m.Targets {
					casts += target.Casts
				}
			}
			damage := 0.0
			for _, strike := range use.Strikes {
				if m := metrics[strike.ActionID]; m != nil {
					for _, target := range m.Targets {
						damage += target.Damage
					}
				}
			}
			name := spells.Spell(use.GearSpell.Spell).SpellName
			if casts == 0 {
				t.Errorf("%s (%d), a %s use: never cast", name, use.GearSpell.Spell, use.Kind)
			}
			if (use.Kind == "damage" || use.Kind == "periodic") && damage <= 0 {
				t.Errorf("%s (%d), a %s use: no damage", name, use.GearSpell.Spell, use.Kind)
			}
		}
	}
	played := kinds["stats"] + kinds["damage"] + kinds["proc"] + kinds["periodic"]
	t.Logf("%d use spells: %d played (%d stat buffs, %d damage, %d proc auras, %d periodic auras), %d with an assumed cooldown",
		len(all), played, kinds["stats"], kinds["damage"], kinds["proc"], kinds["periodic"], assumed)
	if kinds["stats"] < 40 || kinds["damage"] < 20 || kinds["proc"] < 3 || kinds["periodic"] < 8 {
		t.Errorf("played %v, want at least 40 stat buffs, 20 damage, 3 proc auras and 8 periodic auras", kinds)
	}
}

// Shadowhide Infusion is read as a proc aura from its spell_proc row: abilities of every damage
// class that land and deal damage, at 100%, not auto attacks, ticks or triggered spells.
func TestShadowhideProcRule(t *testing.T) {
	webdata.Load()
	_, spells := coac.SimData()
	rule := coac.NewProcRule(spells.Spell(312915), spells)
	want := uint32(coac.ProcFlagDoneSpellMeleeDmgClass | coac.ProcFlagDoneSpellRangedDmgClass |
		coac.ProcFlagDoneSpellNoneDmgClassNeg | coac.ProcFlagDoneSpellMagicDmgClassNeg)
	if rule.Flags != want || rule.Chance != 1 || rule.SpellTypeMask != coac.ProcSpellTypeDamage {
		t.Errorf("Shadowhide Infusion's rule: flags %d, chance %.2f, type %d; want %d, 1, 1",
			rule.Flags, rule.Chance, rule.SpellTypeMask, want)
	}
}
