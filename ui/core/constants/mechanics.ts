// CoAC's level cap; see docs/combat-rules.md for the level 60 rules and rating conversions.
export const CHARACTER_LEVEL = 60;
export const MAX_TALENT_POINTS = CHARACTER_LEVEL - 9;
export const BOSS_LEVEL = CHARACTER_LEVEL + 3;

export const EXPERTISE_PER_QUARTER_PERCENT_REDUCTION = 2.5;
export const MELEE_CRIT_RATING_PER_CRIT_CHANCE = 14;
export const MELEE_HIT_RATING_PER_HIT_CHANCE = 10;
export const ARMOR_PEN_PER_PERCENT_ARMOR = 3.8182;

export const SPELL_CRIT_RATING_PER_CRIT_CHANCE = 14;
export const SPELL_HIT_RATING_PER_HIT_CHANCE = 8;

export const HASTE_RATING_PER_HASTE_PERCENT = 10;

// Melee haste rating is 30% better than spell haste rating. In CoAC every class gets this; the stock
// classes that use HASTE_RATING_PER_HASTE_PERCENT for melee haven't been updated.
export const SPECIAL_MELEE_HASTE_RATING_PER_HASTE_PERCENT = 10 / 1.3;

export const DEFENSE_RATING_PER_DEFENSE = 1.5;
export const MISS_DODGE_PARRY_BLOCK_CRIT_CHANCE_PER_DEFENSE = 0.04;
export const BLOCK_RATING_PER_BLOCK_CHANCE = 5;
export const DODGE_RATING_PER_DODGE_CHANCE = 13.8;
export const PARRY_RATING_PER_PARRY_CHANCE = 13.8;
export const RESILIENCE_RATING_PER_CRIT_REDUCTION_CHANCE = 85;
export const RESILIENCE_RATING_PER_CRIT_DAMAGE_REDUCTION_PERCENT = 85 / 2.2;
