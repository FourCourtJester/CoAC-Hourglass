package coac

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// Spell power for some schools of magic only: Necromancer's Touch's Shadow spell power, a libram's
// Holy. The server adds MOD_DAMAGE_DONE and Ascension's MOD_SPELL_POWER_FLAT to a spell whose school
// the aura's school mask covers (Unit::SpellBaseDamageBonusDone; a flat aura of mask 0 covers every
// school). One that covers every school of magic is the character's spell power (spellStats); the
// sim plays the rest on each of the character's spells of those schools.

// SchoolPower is the spell power the spell gives the character's spells of some schools of magic, a
// stack of it at level: ok is false unless every effect is such an aura on the caster, of one mask.
func SchoolPower(sp *Spell, level int) (school core.SpellSchool, power float64, ok bool) {
	mask := 0
	for _, e := range sp.Effects() {
		if e.Type != EffectApplyAura || !onCaster(sp, e.Index) {
			return 0, 0, false
		}
		switch {
		case e.Aura == auraAscensionModSpellPowerFlat && e.Misc != 0:
		case e.Aura == AuraModDamageDone && sp.EquippedItemClass == -1:
		default:
			return 0, 0, false
		}
		if e.Misc&magicSchools == 0 || e.Misc&magicSchools == magicSchools || (mask != 0 && e.Misc != mask) {
			return 0, 0, false
		}
		mask = e.Misc
		power += sp.ValueAt(e, level)
	}
	if mask == 0 || power <= 0 {
		return 0, 0, false
	}
	return SimSchool(mask & magicSchools), power, true
}

// SchoolPowerAura is the spell's buff on the character, for a while: each stack adds its spell
// power to the character's spells of its schools. Activate it, then add a stack.
func SchoolPowerAura(character *core.Character, sp *Spell, label string, actionID core.ActionID, duration time.Duration) *core.Aura {
	school, power, _ := SchoolPower(sp, int(character.Level))
	return character.RegisterAura(core.Aura{
		Label:     label,
		ActionID:  actionID,
		Duration:  duration,
		MaxStacks: int32(max(sp.StackAmount, 1)),
		OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
			for _, spell := range character.GetSpellsMatchingSchool(school) {
				spell.BonusSpellPower += power * float64(newStacks-oldStacks)
			}
		},
	})
}

// equipSchoolPower plays an always-on equip spell of school spell power (Kazkaz's Ceremonial Mask):
// every spell of its schools the character has starts with it.
func (b *procBuilder) equipSchoolPower(gs GearSpell) bool {
	sp := b.spells.Spell(gs.Spell)
	if gs.Trigger != ItemSpellOnEquip || sp == nil || sp.DurationMs() > 0 {
		return false
	}
	school, power, ok := SchoolPower(sp, int(b.character.Level))
	if !ok {
		return false
	}
	b.character.OnSpellRegistered(func(spell *core.Spell) {
		if spell.SpellSchool.Matches(school) {
			spell.BonusSpellPower += power
		}
	})
	return true
}
