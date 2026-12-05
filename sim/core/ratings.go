package core

// Combat rating conversions at level 60, the same for every CoAC class. From the client's rating
// tables, as the Masterwork Gear Planner extracts them (each class's `ratings`); see
// docs/combat-rules.md.

// Rating per point of expertise. Each point of expertise lowers dodge and parry by 0.25%.
const ExpertisePerQuarterPercentReduction = 2.5

// Spell and ranged haste rating per 1% haste.
const HasteRatingPerHastePercent = 10.0

// Melee haste rating per 1% haste: 30% better than spell and ranged haste, for every CoAC class.
const MeleeHasteRatingPerHastePercent = HasteRatingPerHastePercent / 1.3

const CritRatingPerCritChance = 14.0
const MeleeHitRatingPerHitChance = 10.0
const SpellHitRatingPerHitChance = 8.0
const DefenseRatingPerDefense = 1.5
const DodgeRatingPerDodgeChance = 13.8
const ParryRatingPerParryChance = 13.8
const BlockRatingPerBlockChance = 5.0
const ResilienceRatingPerCritReductionChance = 85.0

// Armor penetration rating per 1% of the boss's armor ignored.
const ArmorPenPerPercentArmor = 3.8182
