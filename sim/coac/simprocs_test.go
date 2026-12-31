package coac_test

import (
	"fmt"
	"math"
	"sort"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Witching Hourglass's proc buffs haste rating by its aura's value, as its tooltip gives it: 105 on
// the heroic, 86 at 60 on the normal, whose value grows with level.
func TestWitchingHourglassProc(t *testing.T) {
	webdata.Load()
	_, spells := coac.SimData()
	for _, c := range []struct {
		spell int
		want  float64
	}{{5011143, 105}, {5011142, 86}} {
		buff, got, ok := coac.EquipProcBuff(spells.Spell(c.spell), spells, 60)
		if !ok {
			t.Fatalf("%d: not played", c.spell)
		}
		if buff.ID != 5011141 {
			t.Errorf("%d: buff %d, want 5011141", c.spell, buff.ID)
		}
		want := stats.Stats{stats.MeleeHaste: c.want, stats.SpellHaste: c.want}
		if !got.Equals(want) {
			t.Errorf("%d: %v, want %v", c.spell, got.FlatString(), want.FlatString())
		}
		rule := coac.NewProcRule(spells.Spell(c.spell), spells)
		if rule.Cooldown.Seconds() != 45 || rule.Chance != 1 {
			t.Errorf("%d: cooldown %v and chance %v, want 45s and 1", c.spell, rule.Cooldown, rule.Chance)
		}
	}
}

// How many equip spells on the web data's items the sim plays as a proc's stat buff.
func TestEquipProcsPlayed(t *testing.T) {
	webdata.Load()
	data, spells := coac.SimData()
	seen := map[int]bool{}
	played := 0
	for _, item := range data.Items {
		for _, s := range item.Spells {
			if s.Trigger != coac.ItemSpellOnEquip || seen[s.ID] {
				continue
			}
			seen[s.ID] = true
			if sp := spells.Spell(s.ID); sp != nil {
				if _, _, ok := coac.EquipProcBuff(sp, spells, 60); ok {
					played++
				}
			}
		}
	}
	t.Logf("%d equip procs played as stat buffs", played)
	if played < 2 {
		t.Errorf("%d equip procs played, want Witching Hourglass's two at least", played)
	}
}

// procAgent swings a main hand weapon and wears the gear spells it's given.
type procAgent struct {
	core.Character
	gear []coac.GearSpell
	left []coac.GearSpell
	// The most Agility the agent had, sampled each second.
	maxAgility float64
	// The spell it casts over and over (nextProcCast), and how many casts took each time.
	cast      *core.Spell
	castTimes map[time.Duration]int
}

func (a *procAgent) GetCharacter() *core.Character     { return &a.Character }
func (a *procAgent) AddPartyBuffs(_ *proto.PartyBuffs) {}
func (a *procAgent) ApplyTalents()                     {}
func (a *procAgent) Reset(sim *core.Simulation) {
	core.StartPeriodicAction(sim, core.PeriodicActionOptions{
		Period:   time.Second,
		OnAction: func(*core.Simulation) { a.maxAgility = max(a.maxAgility, a.GetStat(stats.Agility)) },
	})
	if a.cast == nil {
		return
	}
	core.StartPeriodicAction(sim, core.PeriodicActionOptions{
		Period: 100 * time.Millisecond,
		OnAction: func(sim *core.Simulation) {
			if a.cast.CanCast(sim, a.CurrentTarget) && a.cast.Cast(sim, a.CurrentTarget) {
				a.castTimes[a.cast.CurCast.CastTime]++
			}
		},
	})
}
func (a *procAgent) ExecuteCustomRotation(_ *core.Simulation) {
}
func (a *procAgent) NewAPLValue(_ *core.APLRotation, _ *proto.APLValue) core.APLValue {
	return nil
}
func (a *procAgent) NewAPLAction(_ *core.APLRotation, _ *proto.APLAction) core.APLActionImpl {
	return nil
}
func (a *procAgent) Initialize() {
	if nextProcCast != 0 {
		a.castTimes = map[time.Duration]int{}
		a.cast = a.RegisterSpell(core.SpellConfig{
			ActionID:    core.ActionID{SpellID: nextProcCast},
			SpellSchool: core.SpellSchoolFire,
			ProcMask:    core.ProcMaskSpellDamage,
			Cast:        core.CastConfig{DefaultCast: core.Cast{GCD: core.GCDDefault, CastTime: 2 * time.Second}},
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, 1, spell.OutcomeAlwaysHit)
			},
			DamageMultiplier: 1,
			CritMultiplier:   1,
			ThreatMultiplier: 1,
		})
	}
	_, spells := coac.SimData()
	a.left = coac.ApplyGearProcs(&a.Character, &coac.SimGear{Spells: a.gear}, spells)
}

var (
	nextProcGear  []coac.GearSpell
	lastProcAgent *procAgent
	// What playProcs' next agent holds: only the hands it takes matter.
	nextProcMainHand, nextProcOffHand core.Item
	// Whether it shoots instead, and the spell it casts, 0 for none.
	nextProcShoots bool
	nextProcCast   int32
)

func init() {
	// A spec no other package of this test registers.
	core.RegisterAgentFactory(proto.Player_Warrior{}, proto.Spec_SpecWarrior,
		func(character *core.Character, _ *proto.Player) core.Agent {
			lastProcAgent = &procAgent{Character: *character, gear: nextProcGear}
			// Some procs' damage is all spell power (Infernal Fang's strike).
			lastProcAgent.AddStat(stats.SpellPower, 100)
			*lastProcAgent.MainHand(), *lastProcAgent.OffHand() = nextProcMainHand, nextProcOffHand
			lastProcAgent.EnableAutoAttacks(lastProcAgent, core.AutoAttackOptions{
				MainHand: core.Weapon{BaseDamageMin: 100, BaseDamageMax: 150, SwingSpeed: 2.6,
					CritMultiplier: 2},
				Ranged: core.Weapon{BaseDamageMin: 100, BaseDamageMax: 150, SwingSpeed: 2.7,
					CritMultiplier: 2},
				AutoSwingMelee:  !nextProcShoots,
				AutoSwingRanged: nextProcShoots,
			})
			return lastProcAgent
		},
		func(player *proto.Player, spec interface{}) { player.Spec = spec.(*proto.Player_Warrior) })
}

// playProcs runs a fight of iterations × 6 min with the gear's procs and gives back the gear the
// sim left out, and each action's metrics.
func playProcs(t *testing.T, gear []coac.GearSpell, iterations int32) ([]coac.GearSpell, map[core.ActionID]*proto.ActionMetrics) {
	t.Helper()
	nextProcGear = gear
	player := &proto.Player{
		Name:     "procs",
		Race:     proto.Race_RaceHuman,
		Class:    proto.Class_ClassWarrior,
		Spec:     &proto.Player_Warrior{Warrior: &proto.Warrior{}},
		Rotation: &proto.APLRotation{Type: proto.APLRotation_TypeAPL},
	}
	encounter := core.MakeSingleTargetEncounter(0)
	encounter.Duration = 360
	encounter.Targets[0].Level = 60
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  encounter,
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	lastProcAuras = result.RaidMetrics.Parties[0].Players[0].Auras
	metrics := map[core.ActionID]*proto.ActionMetrics{}
	for _, a := range result.RaidMetrics.Parties[0].Players[0].Actions {
		metrics[core.ProtoToActionID(a.Id)] = a
	}
	return lastProcAgent.left, metrics
}

// lastProcAuras are playProcs' last run's aura metrics.
var lastProcAuras []*proto.AuraMetrics

// damageBySpell sums each spell's damage and landed hits over its actions' tags.
func damageBySpell(metrics map[core.ActionID]*proto.ActionMetrics) (map[int32]float64, map[int32]int32) {
	damage, landed := map[int32]float64{}, map[int32]int32{}
	for id, m := range metrics {
		for _, target := range m.Targets {
			damage[id.SpellID] += target.Damage
			landed[id.SpellID] += target.Hits + target.Crits
		}
	}
	return damage, landed
}

// gearProcs are the web data's chance on hit and equip spells, and its enchants' procs, worn in the
// main hand.
func gearProcs() []coac.GearSpell {
	data, spells := coac.SimData()
	seen := map[int]bool{}
	var out []coac.GearSpell
	for _, item := range data.Items {
		for _, s := range item.Spells {
			if seen[s.ID] || (s.Trigger != coac.ItemSpellChanceOnHit && s.Trigger != coac.ItemSpellOnEquip) {
				continue
			}
			seen[s.ID] = true
			if sp := spells.Spell(s.ID); s.Trigger == coac.ItemSpellOnEquip && (sp == nil || isStats(sp)) {
				continue
			}
			out = append(out, coac.GearSpell{Source: item.Name, Spell: s.ID, Trigger: s.Trigger, Slot: "mainHand",
				Proc: s.Proc})
		}
	}
	for _, e := range data.Enchants {
		for _, id := range e.Spells {
			if rate, ok := e.Procs[fmt.Sprint(id)]; ok && !seen[id] {
				seen[id] = true
				out = append(out, coac.GearSpell{Source: e.Name, Spell: id, Trigger: coac.EnchantSpell,
					Slot: "mainHand", Proc: &rate})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Spell < out[j].Spell })
	return out
}

func isStats(sp *coac.Spell) bool {
	_, ok := coac.EquipSpellStats(sp)
	return ok
}

// Every proc on the web data's gear, worn a few dozen at a time: the sim plays each kind it knows,
// and a damage proc deals damage.
func TestEveryGearProc(t *testing.T) {
	webdata.Load()
	_, spells := coac.SimData()
	all := gearProcs()
	if len(all) < 300 {
		t.Fatalf("%d procs in the web data, want over 300", len(all))
	}
	kinds := map[string]int{}
	quiet := 0
	unplayed := 0
	for start := 0; start < len(all); start += 40 {
		chunk := all[start:min(start+40, len(all))]
		left, metrics := playProcs(t, chunk, 1)
		damage, landed := damageBySpell(metrics)
		skipped := map[int]bool{}
		for _, gs := range left {
			skipped[gs.Spell] = true
		}
		unplayed += len(left)
		for _, gs := range chunk {
			if skipped[gs.Spell] {
				continue
			}
			for _, sp := range procSpells(gs, spells) {
				kind := coac.ProcKind(sp, spells, 60)
				if kind == "" {
					// A stun beside a strike: left out.
					continue
				}
				kinds[kind]++
				if kind != coac.ProcDamage {
					continue
				}
				// Rare procs may never fire in 6 min: what lands must deal damage.
				id := int32(sp.ID)
				if landed[id] > 0 && damage[id] <= 0 {
					t.Errorf("%s (%d): %d hits, no damage", sp.SpellName, sp.ID, landed[id])
				}
				// A chance on hit's is rolled on each main hand swing: it lands. An equip proc's may
				// wait on a spell, a ranged shot or a special attack, which this fight hasn't.
				if landed[id] == 0 && gs.Trigger != coac.ItemSpellOnEquip {
					quiet++
				}
			}
		}
	}
	t.Logf("%d procs: %v played, %d left out, %d chance on hit damage procs that never landed", len(all), kinds, unplayed, quiet)
	if kinds[coac.ProcDamage] < 200 || kinds[coac.ProcStats] < 50 || kinds[coac.ProcExtraAttacks] < 4 ||
		kinds[coac.ProcArmor] < 8 || kinds[coac.ProcAura]+kinds[coac.ProcPeriodic] < 5 {
		t.Errorf("played %v, want 200 damage, 50 stat buffs, 4 extra attacks, 8 armor debuffs and 5 auras at least", kinds)
	}
	if quiet > kinds[coac.ProcDamage]/10 {
		t.Errorf("%d of %d damage procs never landed", quiet, kinds[coac.ProcDamage])
	}
}

// procSpells are the spells a played proc casts: a chance on hit's own, an equip proc's triggers.
func procSpells(gs coac.GearSpell, spells *coac.SpellData) []*coac.Spell {
	sp := spells.Spell(gs.Spell)
	if gs.Trigger != coac.ItemSpellOnEquip {
		return []*coac.Spell{sp}
	}
	var out []*coac.Spell
	for _, e := range sp.Effects() {
		out = append(out, spells.Spell(e.Trigger))
	}
	return out
}

// Hand of Justice's extra attack swings the main hand again, and Annihilator's Puncture Armor lowers
// the target's armor: each adds white damage.
func TestExtraAttackAndArmorProcs(t *testing.T) {
	webdata.Load()
	data, _ := coac.SimData()
	white := func(gear []coac.GearSpell) float64 {
		_, metrics := playProcs(t, gear, 20)
		total := 0.0
		for id, m := range metrics {
			if id.OtherID == proto.OtherAction_OtherActionAttack {
				for _, target := range m.Targets {
					total += target.Damage
				}
			}
		}
		if total == 0 {
			t.Fatal("no white damage")
		}
		return total
	}
	itemSpell := func(item int) coac.GearSpell {
		it := data.Item(item)
		if it == nil || len(it.Spells) == 0 {
			t.Fatalf("item %d not in the web data", item)
		}
		s := it.Spells[0]
		return coac.GearSpell{Source: it.Name, Spell: s.ID, Trigger: s.Trigger, Slot: "mainHand", Proc: s.Proc}
	}
	base := white(nil)
	for _, c := range []struct {
		item int
		gain float64
	}{{11815, 1.01}, {12798, 1.02}} {
		gs := itemSpell(c.item)
		if left, _ := playProcs(t, []coac.GearSpell{gs}, 1); len(left) > 0 {
			t.Errorf("item %d's spell %d left out", c.item, gs.Spell)
			continue
		}
		got := white([]coac.GearSpell{gs})
		t.Logf("item %d: white damage %.0f, %.3f × without", c.item, got, got/base)
		if got < base*c.gain {
			t.Errorf("item %d: white damage %.0f, want %.0f × %.2f", c.item, got, base, c.gain)
		}
	}
}

// Molten Fang fires on every 10th swing that lands, and Infernal Fang's proc-percent aura strikes.
func TestFangProcs(t *testing.T) {
	webdata.Load()
	fang := func(spell int) coac.GearSpell {
		return coac.GearSpell{Source: "Fang", Spell: spell, Trigger: coac.ItemSpellOnEquip, Slot: "mainHand"}
	}
	casts := func(metrics map[core.ActionID]*proto.ActionMetrics, spell int32) (n int32) {
		for id, m := range metrics {
			if id.SpellID == spell {
				for _, target := range m.Targets {
					n += target.Casts
				}
			}
		}
		return n
	}

	left, metrics := playProcs(t, []coac.GearSpell{fang(985810)}, 1)
	if len(left) > 0 {
		t.Fatalf("Molten Fang left out: %v", left)
	}
	var swings int32
	for id, m := range metrics {
		if id.OtherID == proto.OtherAction_OtherActionAttack {
			for _, target := range m.Targets {
				swings += target.Hits + target.Crits + target.Glances + target.Blocks
			}
		}
	}
	if got := casts(metrics, 985811); swings < 20 || got != swings/10 {
		t.Errorf("Molten Fang fired %d times in %d landed swings, want %d", got, swings, swings/10)
	}

	left, metrics = playProcs(t, []coac.GearSpell{fang(201106)}, 10)
	if len(left) > 0 {
		t.Fatalf("Infernal Fang left out: %v", left)
	}
	if casts(metrics, 201107) == 0 {
		t.Error("Infernal Fang never struck")
	}
}

// Owlbeast Talon casts one of its five buffs at random. Its proc takes specials, so Molten Fang's
// strikes give it some.
func TestOwlbeastTalon(t *testing.T) {
	webdata.Load()
	gear := []coac.GearSpell{
		{Source: "Fang", Spell: 985810, Trigger: coac.ItemSpellOnEquip, Slot: "mainHand"},
		{Source: "Talon", Spell: 202152, Trigger: coac.ItemSpellOnEquip, Slot: "trinket1"},
	}
	if left, _ := playProcs(t, gear, 50); len(left) > 0 {
		t.Fatalf("left out: %v", left)
	}
	procs := map[int32]float64{}
	for _, a := range lastProcAuras {
		if id := core.ProtoToActionID(a.Id).SpellID; id >= 202153 && id <= 202157 {
			procs[id] += a.ProcsAvg
		}
	}
	if len(procs) != 5 {
		t.Errorf("Owlbeast Talon's buffs procced %v, want each of the five", procs)
	}
}

// The weapon enchants whose equip spell is a proc aura, and Brutal Crusader, whose buff casts its
// heal apart: each buffs its stat. Their procs take specials, so Molten Fang's strikes give them some.
func TestWeaponEnchantProcs(t *testing.T) {
	webdata.Load()
	data, spells := coac.SimData()
	fang := coac.GearSpell{Source: "Fang", Spell: 985810, Trigger: coac.ItemSpellOnEquip, Slot: "trinket1"}
	enchant := func(name string) *coac.EnchantData {
		for _, e := range data.Enchants {
			if e.Name == "Enchant Weapon - "+name {
				return e
			}
		}
		t.Fatalf("%s not in the web data", name)
		return nil
	}
	for _, c := range []struct {
		name string
		buff int
		want stats.Stats
		// The buffs up at once with the enchant on both weapons.
		both int
	}{
		{"Unstoppable Assault", 968734, stats.Stats{stats.ArmorPenetration: 30}, 1},
		{"Spellbinder's Rage", 968740, stats.Stats{stats.Intellect: 80}, 1},
		{"Ninja's Focus", 968746, stats.Stats{stats.Agility: 110}, 2},
		{"Grovewarden's Blessing", 968752, stats.Stats{stats.Spirit: 80}, 1},
		{"Arcane Artillery", 968760, stats.Stats{stats.SpellPower: 80}, 1},
		{"Brutal Crusader", 968767, stats.Stats{stats.Strength: 110}, 2},
		{"Strider", 20046, stats.Stats{stats.Agility: 100}, 2},
	} {
		buff, ok := coac.BuffStats(spells.Spell(c.buff), 60)
		if !ok {
			t.Errorf("%s: buff %d isn't stats", c.name, c.buff)
			continue
		}
		got, err := coac.ItemStats(buff.Stats, buff.Armor, buff.Resistances)
		if err != nil || !got.Equals(c.want) {
			t.Errorf("%s: %v (%v), want %v", c.name, got.FlatString(), err, c.want.FlatString())
		}

		e := enchant(c.name)
		worn := data.Gear([]coac.Equipped{
			{Slot: "mainHand", Item: &coac.ItemData{}, Enchant: e},
			{Slot: "offHand", Item: &coac.ItemData{}, Enchant: e},
		}, spells)
		left, _ := playProcs(t, append(worn.Spells, fang), 100)
		for _, gs := range left {
			// Brutal Crusader's second spell is an empty aura.
			if gs.Spell != 968895 {
				t.Errorf("%s: %d left out", c.name, gs.Spell)
			}
		}
		buffs, procs := 0, 0.0
		for _, a := range lastProcAuras {
			if core.ProtoToActionID(a.Id).SpellID == int32(c.buff) {
				buffs++
				procs += a.ProcsAvg
			}
		}
		t.Logf("%s: %d buffs, %.1f procs in 6 min", c.name, buffs, procs)
		if buffs != c.both || procs == 0 {
			t.Errorf("%s on both weapons: %d buffs and %.1f procs, want %d buffs that proc", c.name, buffs, procs, c.both)
		}
	}

	ninja := coac.NewProcRule(spells.Spell(968716), spells)
	if ninja.Cooldown.Seconds() != 35 || ninja.Chance != 0.25 {
		t.Errorf("Ninja's Focus: cooldown %v and chance %v, want 35s and 0.25", ninja.Cooldown, ninja.Chance)
	}
	if artillery := coac.NewProcRule(spells.Spell(968728), spells); artillery.Cooldown != 0 || artillery.Chance != 0.25 {
		t.Errorf("Arcane Artillery: cooldown %v and chance %v, want none and 0.25", artillery.Cooldown, artillery.Chance)
	}
}

// Since live-2026-12-22, Ninja's Focus is worth 35% more with a two-hander and an empty off hand.
func TestNinjasFocusTwoHander(t *testing.T) {
	webdata.Load()
	t.Cleanup(func() { nextProcMainHand, nextProcOffHand = core.Item{}, core.Item{} })
	gear := []coac.GearSpell{
		{Source: "Ninja's Focus", Spell: 968716, Trigger: coac.EnchantSpell, Slot: "mainHand"},
		{Source: "Fang", Spell: 985810, Trigger: coac.ItemSpellOnEquip, Slot: "trinket1"},
	}
	twoHander := core.Item{ID: 1, HandType: proto.HandType_HandTypeTwoHand}
	agility := func(mainHand, offHand core.Item, gear []coac.GearSpell) float64 {
		nextProcMainHand, nextProcOffHand = mainHand, offHand
		playProcs(t, gear, 5)
		return lastProcAgent.maxAgility
	}
	base := agility(core.Item{}, core.Item{}, nil)
	for _, c := range []struct {
		name              string
		mainHand, offHand core.Item
		want              float64
	}{
		{"one-hander", core.Item{ID: 1, HandType: proto.HandType_HandTypeOneHand}, core.Item{}, 110},
		{"two-hander", twoHander, core.Item{}, 148},
		{"two two-handers", twoHander, twoHander, 110},
	} {
		if got := agility(c.mainHand, c.offHand, gear) - base; math.Abs(got-c.want) > 0.01 {
			t.Errorf("%s: %.1f Agility, want %v", c.name, got, c.want)
		}
	}
}

// Since live-2026-12-24, Spellbinder's Rage, Grovewarden's Blessing and Arcane Artillery share a 19 sec cooldown: over
// 360 sec they proc 19 times at most, on one weapon or two, alike or not.
func TestHighRiskEnchantsShareACooldown(t *testing.T) {
	webdata.Load()
	const rage, blessing, artillery = 968713, 968719, 968728
	// Molten Fang's strike on every attack, for the enchants to roll on.
	strike := coac.GearSpell{Source: "Strike", Spell: 985811, Trigger: coac.EnchantSpell, Slot: "trinket1", Proc: &coac.ProcRate{Chance: 100}}
	for _, worn := range [][]int{{rage}, {blessing}, {artillery}, {artillery, artillery}, {rage, artillery}, {blessing, rage}} {
		gear := []coac.GearSpell{strike}
		for i, spell := range worn {
			gear = append(gear, coac.GearSpell{Source: "Enchant", Spell: spell, Trigger: coac.EnchantSpell, Slot: []string{"mainHand", "offHand"}[i]})
		}
		if left, _ := playProcs(t, gear, 100); len(left) > 0 {
			t.Fatalf("%v: left out %v", worn, left)
		}
		procs := map[int32]float64{}
		total := 0.0
		for _, a := range lastProcAuras {
			if id := core.ProtoToActionID(a.Id).SpellID; id == 968740 || id == 968752 || id == 968760 {
				procs[id] += a.ProcsAvg
				total += a.ProcsAvg
			}
		}
		t.Logf("%v: %.1f procs, %v", worn, total, procs)
		if total < 8 || total > 19 {
			t.Errorf("%v: %.1f procs in 6 min, want 8 to 19", worn, total)
		}
		if len(worn) == 2 && worn[0] != worn[1] && len(procs) != 2 {
			t.Errorf("%v: only %v procced", worn, procs)
		}
	}
}

// Leyline Conduit gives 110 spell power 9% of the time, with no cooldown, off harmful spells but not off what they
// trigger. Everdark is a weapon's chance on hit for 40 Shadow damage, with no rate of its own.
func TestLeylineConduitAndEverdark(t *testing.T) {
	webdata.Load()
	data, spells := coac.SimData()
	rule := coac.NewProcRule(spells.Spell(355105), spells)
	if rule.Chance != 0.09 || rule.Cooldown != 0 || rule.Attributes&coac.ProcAttrTriggeredCanProc != 0 {
		t.Errorf("Leyline Conduit: chance %v, cooldown %v and attributes %#x, want 0.09, none and no triggered spells",
			rule.Chance, rule.Cooldown, rule.Attributes)
	}
	if buff, ok := coac.BuffStats(spells.Spell(355106), 60); !ok || buff.Stats["spellPower"] != 110 {
		t.Errorf("Leyline Conduit gives %v, want 110 spell power", buff.Stats)
	}

	for _, e := range data.Enchants {
		if e.ID != 355055 {
			continue
		}
		worn := data.Gear([]coac.Equipped{{Slot: "mainHand", Item: &coac.ItemData{}, Enchant: e}}, spells)
		left, metrics := playProcs(t, worn.Spells, 100)
		damage, landed := damageBySpell(metrics)
		if len(left) != 0 || landed[355056] == 0 {
			t.Fatalf("Everdark: %d procs, %v left out", landed[355056], left)
		}
		t.Logf("Everdark: %.1f a proc, %.1f procs in 6 min", damage[355056]/float64(landed[355056]), float64(landed[355056])/100)
		return
	}
	t.Error("Everdark not in the web data")
}
