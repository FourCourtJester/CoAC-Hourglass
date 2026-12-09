package core

import "math"

// The vanilla 1.12 combat rules the CoAC server uses when a character at level 60 or below fights a
// creature at level 63 or below (ClassicPlus.CombatRules). A port of the server's
// src/server/game/Entities/Unit/ClassicPlusCombat.h and the parts of Unit.cpp that use it; see
// docs/combat-rules.md. Chances here are percentages, as on the server.

const (
	ClassicMaxPlayerLevel   = 60
	ClassicMaxCreatureLevel = 63

	classicCreatureBaseAvoidance = 5.0 // Dodge and parry of any creature, before the skill gap.
	classicCreatureBaseMiss      = 5.0 // Unit::GetUnitMissChance for a creature.
	classicCreatureBaseBlock     = 5.0 // Unit::GetUnitBlockChance for a creature.
	classicMaxCreatureBlock      = 5.0
	classicMaxGlancingChance     = 40.0
	classicDualWieldMissPenalty  = 19.0
)

// Whether a fight between these levels uses the classic rules (ClassicPlusCombat::IsClassicContext).
func IsClassicCombat(playerLevel int32, creatureLevel int32) bool {
	return playerLevel <= ClassicMaxPlayerLevel && creatureLevel <= ClassicMaxCreatureLevel
}

// MaxSkillForLevel is the most weapon or defense skill a unit of this level has (5 per level).
func MaxSkillForLevel(level int32) float64 {
	return 5 * float64(level)
}

func classicLowLevelAvoidanceFactor(creatureLevel int32) float64 {
	if creatureLevel < 10 {
		return float64(creatureLevel) / 10
	}
	return 1
}

// classicCreatureMissChance is the chance to miss a creature before hit (CreatureMissChance):
// defenseGap is the creature's maximum skill less the attacker's weapon skill.
func classicCreatureMissChance(baseMissChance float64, defenseGap float64, creatureLevel int32) float64 {
	perPoint := 0.1
	if defenseGap > 10 {
		perPoint = 0.2
	}
	return (baseMissChance + defenseGap*perPoint) * classicLowLevelAvoidanceFactor(creatureLevel)
}

// classicIgnoredHitChance is how much of the attacker's hit chance does nothing (IgnoredHitChance):
// the first 1% when the defense gap is over 10.
func classicIgnoredHitChance(hitChance float64, defenseGap float64) float64 {
	if defenseGap > 10 && hitChance > 0 {
		return min(hitChance, 1)
	}
	return 0
}

// ClassicMeleeMissChance is the chance to miss a creature with a melee or ranged attack
// (Unit::MeleeSpellMissChance): hitChance is the attacker's hit, in percent.
func ClassicMeleeMissChance(weaponSkill float64, creatureLevel int32, hitChance float64, dualWieldPenalty bool) float64 {
	gap := MaxSkillForLevel(creatureLevel) - weaponSkill
	miss := classicCreatureBaseMiss
	if dualWieldPenalty {
		miss += classicDualWieldMissPenalty
	}
	miss = classicCreatureMissChance(miss, gap, creatureLevel)
	miss -= hitChance
	miss += classicIgnoredHitChance(hitChance, gap)
	return min(max(miss, 0), 60)
}

type classicAvoidance int

const (
	classicDodge classicAvoidance = iota
	classicParry
	classicBlock
)

// classicCreatureAvoidanceChance adds the weapon skill gap to a creature's dodge, parry or block
// (CreatureAvoidanceChance). chance is already lowered by expertise; the server applies the gap only
// while it is above 0.
func classicCreatureAvoidanceChance(avoidance classicAvoidance, chance float64, weaponSkill float64,
	attackerMaxSkill float64, creatureMaxSkill float64, creatureLevel int32) float64 {
	if chance <= 0 {
		return 0
	}
	skillDiff := weaponSkill - creatureMaxSkill
	cappedSkillDiff := min(weaponSkill, attackerMaxSkill) - creatureMaxSkill
	switch avoidance {
	case classicDodge:
		chance -= 0.1 * skillDiff
	case classicParry:
		if cappedSkillDiff < -10 {
			chance -= 0.6 * cappedSkillDiff
		} else {
			chance -= 0.2 * cappedSkillDiff
		}
	case classicBlock:
		chance = min(chance-0.1*skillDiff, classicMaxCreatureBlock)
	}
	return max(0, chance*classicLowLevelAvoidanceFactor(creatureLevel))
}

// ClassicCritModifier is what the creature's defense adds to the attacker's melee or ranged crit
// chance, in percent (CreatureVictimCritModifier): -3% for a level 60 character against a level 63
// boss, whatever the weapon skill up to 315.
func ClassicCritModifier(weaponSkill float64, attackerMaxSkill float64, creatureDefense float64) float64 {
	skillDiff := weaponSkill - creatureDefense
	if skillDiff > 0 {
		return skillDiff * 0.04
	}
	return (min(weaponSkill, attackerMaxSkill) - creatureDefense) * 0.2
}

// ClassicGlancingChance is the chance of a glancing blow on a creature, in percent (GlancingChance).
func ClassicGlancingChance(creatureDefense float64, weaponSkill float64, attackerMaxSkill float64) float64 {
	skill := min(weaponSkill, attackerMaxSkill)
	return min(max(10+2*(creatureDefense-skill), 0), classicMaxGlancingChance)
}

// ClassicGlancingDamageRange is the range a glancing blow's damage is multiplied by, picked
// uniformly on the server (GlancingDamageRange). The weapon skill here is not capped. Casters
// (Priest, Mage and Warlock, by legacy class) have a lower range.
func ClassicGlancingDamageRange(creatureDefense float64, weaponSkill float64, caster bool) (low float64, high float64) {
	gap := creatureDefense - weaponSkill
	low = 1.3 - 0.05*gap
	high = 1.2 - 0.03*gap
	lowCap := 0.91
	if caster {
		low -= 0.7
		high -= 0.3
		lowCap = 0.6
	}
	return min(max(low, 0.01), lowCap), min(max(high, 0.2), 0.99)
}

// ClassicArmorConstant is the armor constant for a unit of this level (ArmorConstant): damage
// reduction is armor / (armor + the attacker's constant).
func ClassicArmorConstant(level int32) float64 {
	return 85*float64(level) + 400
}

// ClassicSpellMissChance is the chance for a spell to miss a creature before spell hit
// (Unit::MagicSpellHitResult, with Rate.MissChanceMultiplier.TargetCreature = 11): 17% against a
// creature 3 levels higher.
func ClassicSpellMissChance(casterLevel int32, creatureLevel int32) float64 {
	levelDiff := float64(creatureLevel - casterLevel)
	var hitChance float64
	if levelDiff < 3 {
		hitChance = 96 - levelDiff
	} else {
		hitChance = 94 - (levelDiff-2)*11
	}
	return math.Max(0, 100-hitChance)
}

// CoAC's flat magic resistance for creatures (CoA.MonsterResistance): each level adds 1 resistance
// to every magic school, and every 5 resistance resists 1% of damage on average, up to 75%.
const (
	MonsterResistancePerLevel       = 1.0
	MonsterResistancePerPercent     = 5.0
	MonsterResistanceMaxReductionPc = 75.0
)

// MonsterAverageResist is a creature's average resist of a magic school, as a fraction
// (Unit::GetEffectiveResistChance with CoA.MonsterResistance enabled).
func MonsterAverageResist(creatureResistance float64, creatureLevel int32, spellPenetration float64) float64 {
	resistance := max(creatureResistance+float64(creatureLevel)*MonsterResistancePerLevel-spellPenetration, 0)
	return min(resistance/MonsterResistancePerPercent, MonsterResistanceMaxReductionPc) / 100
}
