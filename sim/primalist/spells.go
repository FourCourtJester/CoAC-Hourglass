package primalist

import "github.com/wowsims/wotlk/sim/coac"

// The rules the CoAC server casts the Primalist's spells by, read from its source:
//
//   - The GCD is the spell's StartRecoveryTime with GLOBAL_COOLDOWN modifiers, kept between 1 and
//     1.5 sec, and hasted only when it's 1.5 sec on a spell of GCD category 133 that isn't a melee
//     or ranged attack (Spell::TriggerGlobalCooldown). The Primalist's GCDs are 1.25 sec: unhasted.
//   - A coefficient is the spell's spell_bonus_data row (else its first rank's): direct or dot
//     spell power, ap or ap_dot attack power. With no row it's the effect's EffectBonusMultiplier
//     of spell power, nothing for a spell of damage class none. BONUS_MULTIPLIER modifiers scale it.
//     The Primalist's Physical spells of the magic damage class use their Nature spell power,
//     which in the sim is spell power.
//   - Periodic damage doesn't crit.
//   - A periodic aura with SpellAttr5 START_PERIODIC_AT_APPLY (0x200) ticks when it's applied too:
//     duration/amplitude + 1 ticks.
//   - Spells of the magic damage class roll spell hit and crit, critting for 150% whatever their
//     school; armor counts against the Physical ones.

// SpellAttr5StartPeriodicAtApply: a periodic aura that ticks once at apply as well.
const SpellAttr5StartPeriodicAtApply = coac.SpellAttr5StartPeriodicAtApply

// Ability is one of the class's spells at the character's level (coac.Ability).
type Ability = coac.Ability
