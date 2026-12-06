package grovekeeper

import (
	"math"
	"slices"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/coactest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
	"github.com/wowsims/wotlk/sim/primalist"
)

func init() {
	RegisterGrovekeeper()
}

// Ekawa built in the sim has the stats of the character sheet Masterwork's rules give
// (coac.ComputeSheet). The server truncates each primary stat and the sim doesn't, so what
// depends on them can be a little higher in the sim.
func TestEkawaMatchesTheSheet(t *testing.T) {
	imported, data, spells := coactest.Ekawa(t)
	coac.UseData(data, spells)
	c, err := data.PlayerCharacter(imported.Player, spells)
	if err != nil {
		t.Fatal(err)
	}
	sheet := c.Sheet

	player := &proto.Player{
		Name:  "Primal Ekawa",
		Race:  proto.Race_RaceDraenei,
		Class: proto.Class_ClassPrimalist,
		Spec:  &proto.Player_Grovekeeper{Grovekeeper: &proto.Grovekeeper{Options: &proto.Grovekeeper_Options{}}},
		Coac:  imported.Player,
	}
	env, raidStats, _ := core.NewEnvironment(core.SinglePlayerRaidProto(player, nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
	agent := env.Raid.Parties[0].Players[0]
	unit := agent.GetCharacter()
	final := stats.FromFloatArray(raidStats.Parties[0].Players[0].FinalStats.Stats)
	pseudo := raidStats.Parties[0].Players[0].FinalStats.PseudoStats

	if got := agent.(*Grovekeeper).Unmodeled; len(got) != 0 {
		t.Errorf("effects the sim left out: %v", got)
	}
	// Crusader and the Shadowhide Claw's use are played; the neck's slow and Crusader's QA aura aren't.
	var left []int
	for _, gs := range agent.(*Grovekeeper).UnmodeledGear {
		left = append(left, gs.Spell)
	}
	if !slices.Equal(left, []int{312827, 968895}) {
		t.Errorf("gear spells left out: %v", left)
	}

	melee := func(rating, per float64) float64 { return rating / per }
	checks := []struct {
		name      string
		sim, want float64
		// How far above the sheet the sim may be, from the primary stats' fractions.
		slack float64
	}{
		{"Strength", final[stats.Strength], sheet.Primary.Strength, 1},
		{"Agility", final[stats.Agility], sheet.Primary.Agility, 1},
		{"Stamina", final[stats.Stamina], sheet.Primary.Stamina, 1},
		{"Intellect", final[stats.Intellect], sheet.Primary.Intellect, 1},
		{"Spirit", final[stats.Spirit], sheet.Primary.Spirit, 1},
		{"Health", final[stats.Health], sheet.Health, 11},
		{"Mana", final[stats.Mana], sheet.Mana, 15},
		{"Armor", final[stats.Armor], sheet.Armor, 2},
		{"Fire resistance", final[stats.FireResistance], sheet.Resistances["fire"], 0},
		{"Attack power", final[stats.AttackPower], sheet.AttackPower, 2},
		{"Ranged attack power", final[stats.RangedAttackPower], sheet.RangedAttackPower, 1},
		{"Spell power", final[stats.SpellPower], sheet.SpellPower, 0},
		{"Melee crit %", melee(final[stats.MeleeCrit], core.CritRatingPerCritChance), sheet.MeleeCrit, 0.06},
		{"Spell crit %", melee(final[stats.SpellCrit], core.CritRatingPerCritChance), sheet.SpellCrit, 0.02},
		{"Melee hit %", melee(final[stats.MeleeHit], core.MeleeHitRatingPerHitChance), sheet.MeleeHit, 0},
		{"Spell hit %", melee(final[stats.SpellHit], core.SpellHitRatingPerHitChance), sheet.SpellHit, 0},
		{"Melee haste %", ((1+final[stats.MeleeHaste]/core.MeleeHasteRatingPerHastePercent/100)*unit.PseudoStats.MeleeSpeedMultiplier - 1) * 100, sheet.MeleeHaste, 0},
		{"Spell haste %", ((1+final[stats.SpellHaste]/core.HasteRatingPerHastePercent/100)*unit.PseudoStats.CastSpeedMultiplier - 1) * 100, sheet.SpellHaste, 0},
		{"Expertise", math.Floor(final[stats.Expertise] / core.ExpertisePerQuarterPercentReduction), sheet.Expertise, 0},
		{"Armor penetration %", final[stats.ArmorPenetration] / core.ArmorPenPerPercentArmor, sheet.ArmorPenetration, 0},
		{"PvE Power", unit.PvePower(), sheet.PvePower, 0},
		{"Mana per 5", unit.ManaRegenPerSecondWhileNotCasting() * 5, sheet.ManaRegen, 0.2},
		{"Main hand DPS", pseudo[proto.PseudoStat_PseudoStatMainHandDps], sheet.MainHandDPS, 0},
		{"Off hand DPS", pseudo[proto.PseudoStat_PseudoStatOffHandDps], sheet.OffHandDPS, 0},
	}
	for _, c := range checks {
		t.Logf("%-20s sim %9.3f  sheet %9.3f", c.name, c.sim, c.want)
		// 1e-4: the sheet reads melee haste rating as 7.6923 a percent, the core as 10/1.3.
		if c.sim < c.want-1e-4 || c.sim > c.want+c.slack+1e-4 {
			t.Errorf("%s: sim %v, sheet %v", c.name, c.sim, c.want)
		}
	}

	if !unit.HasManaBar() || !unit.HasRageBar() {
		t.Error("a Grovekeeper has mana and Rage both")
	}
	if !unit.AutoAttacks.IsDualWielding {
		t.Error("Ekawa dual wields")
	}
	if p := agent.(*Grovekeeper).Primalist; p.Coac.Class.ID != primalist.ClassID {
		t.Errorf("class %d", p.Coac.Class.ID)
	}
}

// Ekawa fights a training dummy with auto attacks alone: both hands swing, and the swings make Rage.
func TestEkawaAutoAttacks(t *testing.T) {
	imported, data, spells := coactest.Ekawa(t)
	coac.UseData(data, spells)
	player := &proto.Player{
		Name:  "Primal Ekawa",
		Race:  proto.Race_RaceDraenei,
		Class: proto.Class_ClassPrimalist,
		Spec:  &proto.Player_Grovekeeper{Grovekeeper: &proto.Grovekeeper{Options: &proto.Grovekeeper_Options{}}},
		Coac:  imported.Player,
		// No actions: auto attacks only.
		Rotation: &proto.APLRotation{},
	}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 20, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	metrics := result.RaidMetrics.Parties[0].Players[0]
	rage := 0.0
	for _, r := range metrics.Resources {
		if r.Type == proto.ResourceType_ResourceTypeRage {
			rage += r.Gain
		}
	}
	t.Logf("%.1f DPS, %.1f Rage a fight", metrics.Dps.Avg, rage/20)
	holyStrength := 0.0
	for _, a := range metrics.Auras {
		if a.Id.GetSpellId() == 20007 {
			holyStrength = a.UptimeSecondsAvg
		}
	}
	// One proc a minute on the main hand, 15 sec each: at most a quarter of the fight, less the
	// swings that miss and the procs that refresh a buff already up.
	t.Logf("Holy Strength up %.0f sec a fight", holyStrength)
	if holyStrength <= 0 {
		t.Error("Crusader never procced")
	}
	if metrics.Dps.Avg <= 0 || rage <= 0 {
		t.Errorf("DPS %v, Rage %v", metrics.Dps.Avg, rage)
	}
}

// Class buffs switched on in the link are up from the start: their stats are the sheet's, and Boon
// of the Hawk's cost cut (MOD_POWER_COST_SCHOOL_PCT, 10%, 12% with Natural Leader at rank 2) adds to
// Environmentalist's 5%, as the server sums the auras. Its spell haste multiplies the rest, as
// SPELL_HASTE does in game, where the sheet (as Masterwork's) adds the percentages up.
func TestEkawaClassBuffs(t *testing.T) {
	imported, data, spells := coactest.Ekawa(t)
	coac.UseData(data, spells)
	plain, err := data.PlayerCharacter(imported.Player, spells)
	if err != nil {
		t.Fatal(err)
	}
	imported.Player.ClassBuffs = []int32{800197, 500943, 570752}
	c, err := data.PlayerCharacter(imported.Player, spells)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.ClassBuffs) != 3 {
		t.Fatalf("class buffs %v, want Primal Instinct, Boon of the Hawk and Earthen Endurance", c.ClassBuffs)
	}
	player := &proto.Player{
		Name:  "Primal Ekawa",
		Race:  proto.Race_RaceDraenei,
		Class: proto.Class_ClassPrimalist,
		Spec:  &proto.Player_Grovekeeper{Grovekeeper: &proto.Grovekeeper{Options: &proto.Grovekeeper_Options{}}},
		Coac:  imported.Player,
	}
	env, raidStats, _ := core.NewEnvironment(core.SinglePlayerRaidProto(player, nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
	g := env.Raid.Parties[0].Players[0].(*Grovekeeper)
	final := stats.FromFloatArray(raidStats.Parties[0].Players[0].FinalStats.Stats)
	if got := g.Unmodeled; len(got) != 0 {
		t.Errorf("effects the sim left out: %v", got)
	}
	sheet := c.Sheet
	for _, ch := range []struct {
		name      string
		sim, want float64
		slack     float64
	}{
		{"Strength", final[stats.Strength], sheet.Primary.Strength, 1},
		{"Armor", final[stats.Armor], sheet.Armor, 2},
		{"Attack power", final[stats.AttackPower], sheet.AttackPower, 2},
		{"Nature resistance", final[stats.NatureResistance], sheet.Resistances["nature"], 0},
		{"Spell haste %", ((1+final[stats.SpellHaste]/core.HasteRatingPerHastePercent/100)*g.PseudoStats.CastSpeedMultiplier - 1) * 100, ((1+plain.Sheet.SpellHaste/100)*1.14 - 1) * 100, 0},
	} {
		t.Logf("%-20s sim %9.3f  sheet %9.3f", ch.name, ch.sim, ch.want)
		if ch.sim < ch.want-1e-4 || ch.sim > ch.want+ch.slack+1e-4 {
			t.Errorf("%s: sim %v, sheet %v", ch.name, ch.sim, ch.want)
		}
	}
	// Primal Instinct's 278 and Earthen Endurance's Strength, over the 817 without them.
	if final[stats.AttackPower] < 817+278 {
		t.Errorf("attack power %v, want Primal Instinct's 278 on 817 and more", final[stats.AttackPower])
	}
	// 35 Rage (Hand of a God) less 5% and 12%: 29.05, in tenths.
	if got := g.SeismicWave.DefaultCast.Cost; math.Abs(got-29) > 1e-9 {
		t.Errorf("Seismic Wave costs %v Rage, want 29", got)
	}
}
