package coac

import "github.com/wowsims/wotlk/sim/core"

// MOD_DAMAGE_FROM_CASTER (271) has its target take more from the one who put it up, but only from the
// spells it affects (AuraEffect::IsAffectedOnSpell): those of its own SpellFamilyName. Without a class
// mask that's every spell of the class, and never an auto attack, an item's proc or a creature.

// The families of CoA's classes, Barbarian's to Runemaster's.
const firstClassFamily, lastClassFamily = 18, 38

// fromCaster is the flag of a class's own spells, which TakenFromCaster raises.
func fromCaster(s *Spell) core.SpellFlag {
	if s.SpellFamilyName < firstClassFamily || s.SpellFamilyName > lastClassFamily {
		return 0
	}
	return core.SpellFlagHauntSE
}

// TakenFromCaster multiplies what the target takes from the character's class spells by mult, until it's
// called with 1/mult.
func (c *Caster) TakenFromCaster(target *core.Unit, mult float64) {
	c.Char.AttackTables[target.UnitIndex].HauntSEDamageTakenMultiplier *= mult
}
