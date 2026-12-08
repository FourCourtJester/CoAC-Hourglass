package core

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core/stats"
)

// The numbers in docs/combat-rules.md, worked out from the CoAC server's rules.

const classicTolerance = 1e-9

func expectNear(t *testing.T, what string, got float64, want float64) {
	t.Helper()
	if math.Abs(got-want) > classicTolerance {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func TestClassicMeleeMissAgainstRaidBoss(t *testing.T) {
	// Level 60 character (300 skill) against a level 63 boss (315 defense).
	expectNear(t, "miss, no hit", ClassicMeleeMissChance(300, 63, 0, false), 8)
	// The first 1% of hit does nothing with a gap over 10: 9% to cap.
	expectNear(t, "miss, 1% hit", ClassicMeleeMissChance(300, 63, 1, false), 8)
	expectNear(t, "miss, 8% hit", ClassicMeleeMissChance(300, 63, 8, false), 1)
	expectNear(t, "miss, 9% hit", ClassicMeleeMissChance(300, 63, 9, false), 0)
	// Dual wield auto attacks: +19%, so 28% to cap.
	expectNear(t, "dual wield miss, no hit", ClassicMeleeMissChance(300, 63, 0, true), 27)
	expectNear(t, "dual wield miss, 28% hit", ClassicMeleeMissChance(300, 63, 28, true), 0)
	// 305 skill: a gap of 10, 0.1% per point, no hit ignored.
	expectNear(t, "miss at 305 skill", ClassicMeleeMissChance(305, 63, 0, false), 6)
	expectNear(t, "miss at 305 skill, 1% hit", ClassicMeleeMissChance(305, 63, 1, false), 5)
	// Never above 60% or below 0.
	expectNear(t, "miss floor", ClassicMeleeMissChance(300, 63, 50, false), 0)
}

func TestClassicAvoidanceAgainstRaidBoss(t *testing.T) {
	maxSkill := MaxSkillForLevel(60)
	defense := MaxSkillForLevel(63)
	expectNear(t, "dodge at 300", classicCreatureAvoidanceChance(classicDodge, 5, 300, maxSkill, defense, 63), 6.5)
	expectNear(t, "dodge at 305", classicCreatureAvoidanceChance(classicDodge, 5, 305, maxSkill, defense, 63), 6)
	// Expertise first: 4% of it leaves 1%, then the gap.
	expectNear(t, "dodge, 4% expertise", classicCreatureAvoidanceChance(classicDodge, 1, 300, maxSkill, defense, 63), 2.5)
	// Once expertise takes dodge to 0, the gap adds nothing.
	expectNear(t, "dodge, 5% expertise", classicCreatureAvoidanceChance(classicDodge, 0, 300, maxSkill, defense, 63), 0)
	// Parry: 0.6% per point of capped gap over 10, so skill past 300 doesn't help.
	expectNear(t, "parry at 300", classicCreatureAvoidanceChance(classicParry, 5, 300, maxSkill, defense, 63), 14)
	expectNear(t, "parry at 305", classicCreatureAvoidanceChance(classicParry, 5, 305, maxSkill, defense, 63), 14)
	// Block is capped at 5%.
	expectNear(t, "block at 300", classicCreatureAvoidanceChance(classicBlock, 5, 300, maxSkill, defense, 63), 5)
}

func TestClassicGlancingAndCrit(t *testing.T) {
	maxSkill := MaxSkillForLevel(60)
	defense := MaxSkillForLevel(63)
	expectNear(t, "glancing at 300", ClassicGlancingChance(defense, 300, maxSkill), 40)
	expectNear(t, "glancing at 305", ClassicGlancingChance(defense, 305, maxSkill), 40)

	low, high := ClassicGlancingDamageRange(defense, 300, false)
	expectNear(t, "glancing low at 300", low, 0.55)
	expectNear(t, "glancing high at 300", high, 0.75)
	low, high = ClassicGlancingDamageRange(defense, 305, false)
	expectNear(t, "glancing low at 305", low, 0.8)
	expectNear(t, "glancing high at 305", high, 0.9)
	low, high = ClassicGlancingDamageRange(defense, 300, true)
	expectNear(t, "caster glancing low at 300", low, 0.01)
	expectNear(t, "caster glancing high at 300", high, 0.45)

	expectNear(t, "crit at 300", ClassicCritModifier(300, maxSkill, defense), -3)
	expectNear(t, "crit at 310", ClassicCritModifier(310, maxSkill, defense), -3)
	expectNear(t, "crit at 320", ClassicCritModifier(320, maxSkill, defense), 0.2)
}

func TestClassicSpellsArmorAndResistance(t *testing.T) {
	expectNear(t, "spell miss at +3", ClassicSpellMissChance(60, 63), 17)
	expectNear(t, "spell miss at +2", ClassicSpellMissChance(60, 62), 6)

	expectNear(t, "armor constant at 60", ClassicArmorConstant(60), 5500)
	expectNear(t, "armor constant at 63", ClassicArmorConstant(63), 5755)

	expectNear(t, "boss resist", MonsterAverageResist(0, 63, 0), 0.126)
	expectNear(t, "boss resist, 20 penetration", MonsterAverageResist(0, 63, 20), 0.086)
	expectNear(t, "boss resist, 100 penetration", MonsterAverageResist(0, 63, 100), 0)
	expectNear(t, "boss resist, 75% cap", MonsterAverageResist(1000, 63, 0), 0.75)
}

func TestPvePower(t *testing.T) {
	player := &Unit{Type: PlayerUnit, Level: 60}
	pet := &Unit{Type: PetUnit, Level: 60, pvePowerOwner: player}
	boss := &Unit{Type: EnemyUnit, Level: 63}

	player.stats[stats.PvePower] = 200
	expectNear(t, "damage at 200", PvePowerDamageMultiplier(player, boss), 1.1)
	expectNear(t, "pet damage at the owner's 200", PvePowerDamageMultiplier(pet, boss), 1.1)
	expectNear(t, "damage taken at 200", PvePowerDamageMultiplier(boss, player), 0.9)
	expectNear(t, "healing at 200", PvePowerHealingMultiplier(player), 1.04)

	player.stats[stats.PvePower] = 700
	expectNear(t, "damage at the cap", PvePowerDamageMultiplier(player, boss), 1.2475)
	expectNear(t, "healing at the cap", PvePowerHealingMultiplier(player), 1.099)

	player.Level = 59
	expectNear(t, "no PvE Power below 60", PvePowerDamageMultiplier(player, boss), 1)
}

func TestClassicAttackTable(t *testing.T) {
	player := &Unit{Type: PlayerUnit, Level: 60}
	boss := &Unit{Type: EnemyUnit, Level: 63}
	table := NewAttackTable(player, boss)
	if !table.Classic {
		t.Fatalf("a level 60 player against a level 63 boss should use the classic rules")
	}
	expectNear(t, "defense", table.DefenderDefense, 315)
	expectNear(t, "spell miss", table.BaseSpellMissChance, 0.17)
	expectNear(t, "spell crit suppression", table.SpellCritSuppression, 0)

	if NewAttackTable(&Unit{Type: PlayerUnit, Level: 80}, &Unit{Type: EnemyUnit, Level: 83}).Classic {
		t.Errorf("level 80 against 83 should keep the WotLK rules")
	}
	if NewAttackTable(boss, player).Classic {
		t.Errorf("a creature attacking a player isn't modeled with the classic rules yet")
	}
}

func TestClassicAttackTableForSpells(t *testing.T) {
	player := &Unit{Type: PlayerUnit, Level: 60}
	boss := &Unit{Type: EnemyUnit, Level: 63}
	table := NewAttackTable(player, boss)
	mainHand := &Spell{Unit: player, ProcMask: ProcMaskMeleeMHAuto}
	offHand := &Spell{Unit: player, ProcMask: ProcMaskMeleeOHAuto}

	expectNear(t, "miss", table.MeleeMissChance(mainHand, false), 0.08)
	expectNear(t, "dual wield miss", table.MeleeMissChance(mainHand, true), 0.27)
	expectNear(t, "dodge", table.DodgeChance(mainHand), 0.065)
	expectNear(t, "parry", table.ParryChance(mainHand), 0.14)
	expectNear(t, "block", table.BlockChance(mainHand), 0.05)
	expectNear(t, "glancing", table.GlanceChance(mainHand), 0.40)
	expectNear(t, "crit", table.CritModifier(mainHand), -0.03)

	// Weapon skill counts per hand: +5 in the off hand only.
	player.PseudoStats.BonusOHWeaponSkill = 5
	expectNear(t, "main hand miss", table.MeleeMissChance(mainHand, false), 0.08)
	expectNear(t, "off hand miss", table.MeleeMissChance(offHand, false), 0.06)
	expectNear(t, "off hand dodge", table.DodgeChance(offHand), 0.06)
	low, high := table.GlanceDamageRange(offHand)
	expectNear(t, "off hand glancing low", low, 0.8)
	expectNear(t, "off hand glancing high", high, 0.9)
}

func TestClassicArmor(t *testing.T) {
	player := &Unit{Type: PlayerUnit, Level: 60}
	boss := &Unit{Type: EnemyUnit, Level: 63}
	boss.PseudoStats.ArmorMultiplier = 1
	boss.stats[stats.Armor] = DefaultRaidBossArmor
	table := NewAttackTable(player, boss)
	spell := &Spell{Unit: player, ProcMask: ProcMaskMeleeMHAuto}

	// 4,641 / (4,641 + 5,500) of the damage is stopped.
	expectNear(t, "armor reduction", 1-table.GetArmorDamageModifier(spell), 4641.0/10141.0)

	// 50% armor penetration ignores half of at most (4,641 + 5,755) / 3 = 3,465 armor.
	player.stats[stats.ArmorPenetration] = 50 * ArmorPenPerPercentArmor
	effective := 4641.0 - 0.5*(4641.0+5755.0)/3
	expectNear(t, "armor reduction, 50% penetration", 1-table.GetArmorDamageModifier(spell), effective/(effective+5500))
}

func TestSwingRage(t *testing.T) {
	expectNear(t, "rage conversion at 60", math.Round(RageConversion(60)*1000)/1000, 230.6)
	// A 1.4 speed main hand: 4 for speed (1.4 × 3.5 = 4.9, whole points), 200 damage gives 6.5.
	expectNear(t, "main hand hit", SwingRage(200, 1.4, false, false), 5.2)
	expectNear(t, "main hand crit", SwingRage(400, 1.4, false, true), 10.5)
	expectNear(t, "off hand hit", SwingRage(200, 1.4, true, false), 4.2)
	// A weak swing is capped at twice the damage's rage.
	expectNear(t, "weak swing", SwingRage(10, 3.0, false, false), 0.6)
}

// A mixed school takes its lowest school's resistance, so a debuff on Frost and Nature lowers
// Froststorm's as well (Unit::GetEffectiveResistChance).
func TestMonsterResistMixedSchool(t *testing.T) {
	player := &Unit{Type: PlayerUnit, Level: 60}
	boss := &Unit{Type: EnemyUnit, Level: 63}
	froststorm := SpellSchoolFrost | SpellSchoolNature

	expectNear(t, "froststorm, no debuff", boss.averageResist(froststorm, player), 0.126)
	boss.stats[stats.NatureResistance] = -20
	expectNear(t, "froststorm, nature lowered", boss.averageResist(froststorm, player), 0.086)
	boss.stats[stats.FrostResistance] = -74
	boss.stats[stats.NatureResistance] = -74
	expectNear(t, "froststorm, both lowered past the level's", boss.averageResist(froststorm, player), 0)
	boss.stats[stats.FireResistance] = 50
	expectNear(t, "fire, raised", boss.averageResist(SpellSchoolFire, player), 0.226)
	expectNear(t, "holy has none of its own", boss.averageResist(SpellSchoolHoly, player), 0.126)
}
