package coac

import "slices"

// Spell modifiers: the ADD_FLAT_MODIFIER (107) and ADD_PCT_MODIFIER (108) auras of a character's
// passive spells, which change the spells of a class (damage, cooldowns, costs, effect values), as
// the server applies them (Player::ApplySpellMod, SpellInfo::IsAffectedBySpellMod).

// Spell attributes the modifiers read (SharedDefines.h).
const (
	SpellAttr0Passive               = 0x00000040
	SpellAttr3IgnoreCasterModifiers = 0x20000000
)

// SpellMod is one modifier: Op (SpellMod*) of the spells of Family whose family flags share a bit
// with Mask, by Value (flat) or Value percent (Pct).
type SpellMod struct {
	// The passive spell the modifier is an effect of.
	Spell  int
	Op     int
	Pct    bool
	Value  float64
	Family int
	Mask   [3]uint32
	// For a modifier with no class mask, the spells its SpellAffect.dbc rows name, every rank of a
	// chain; nil for a modifier with a mask.
	Affected []int
}

// SpellMods are the modifiers of the passive spells among ids (a character's talent spells, say),
// at level. A modifier with no class mask changes the spells its SpellAffect.dbc rows name
// (spellAffects); one with no rows changes nothing the data says, and is returned in unknown, not
// mods: the server routes some of those (the Reach talents) in its own code. Spells not in the
// data are skipped.
func (d *SpellData) SpellMods(ids []int, level int) (mods, unknown []SpellMod) {
	return d.spellMods(ids, level, true)
}

// BuffMods are the modifiers of spells the character gains for a while (a talent's buff, say), as
// SpellMods reads them, passive or not.
func (d *SpellData) BuffMods(ids []int, level int) (mods, unknown []SpellMod) {
	return d.spellMods(ids, level, false)
}

func (d *SpellData) spellMods(ids []int, level int, passiveOnly bool) (mods, unknown []SpellMod) {
	for _, id := range ids {
		s := d.Spell(id)
		if s == nil || passiveOnly && s.Attributes&SpellAttr0Passive == 0 {
			continue
		}
		for _, e := range s.Effects() {
			if e.Type != EffectApplyAura || (e.Aura != AuraAddFlatModifier && e.Aura != AuraAddPctModifier) {
				continue
			}
			m := SpellMod{
				Spell: id, Op: e.Misc, Pct: e.Aura == AuraAddPctModifier,
				Value: s.ValueAt(e, level), Family: s.SpellFamilyName, Mask: e.ClassMask,
			}
			if m.Mask == [3]uint32{} {
				if m.Affected = d.affectedBy(id); m.Affected == nil {
					unknown = append(unknown, m)
					continue
				}
			}
			mods = append(mods, m)
		}
	}
	return mods, unknown
}

// affectedBy are the spells the modifier's SpellAffect.dbc rows name, as SpellInfo::IsAffectedBySpellMod
// reads them: a row's spell, or, for a negative one, every spell whose first rank is -affected.
func (d *SpellData) affectedBy(modifier int) []int {
	var out []int
	for _, a := range d.affects[modifier] {
		switch chain, ok := d.chains[-a]; {
		case a > 0:
			out = append(out, a)
		case ok:
			out = append(out, chain...)
		default:
			out = append(out, -a)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// SpellMods are a set of modifiers.
type SpellMods []SpellMod

// For are the modifiers that change the spell: none for a spell that ignores caster modifiers,
// but for its duration.
func (ms SpellMods) For(s *Spell) SpellMods {
	var out SpellMods
	for _, m := range ms {
		if m.Op != SpellModDuration && s.AttributesEx3&SpellAttr3IgnoreCasterModifiers != 0 {
			continue
		}
		if m.Affected != nil && slices.Contains(m.Affected, s.ID) || m.Affected == nil && s.Affects(m.Family, m.Mask) {
			out = append(out, m)
		}
	}
	return out
}

// Flat is the sum of the flat modifiers of op.
func (ms SpellMods) Flat(op int) float64 {
	total := 0.0
	for _, m := range ms {
		if m.Op == op && !m.Pct {
			total += m.Value
		}
	}
	return total
}

// Multiplier is what the percent modifiers of op multiply by: each one's 1+Value/100 multiplied
// together for damage and periodic damage (DAMAGE, DOT, DAMAGE_VS_PLAYERS, DAMAGE_VS_CREATURES),
// 1 plus their sum for the rest.
func (ms SpellMods) Multiplier(op int) float64 {
	mul := 1.0
	for _, m := range ms {
		// A positive percent crit chance modifier adds points (Apply).
		if m.Op != op || !m.Pct || (op == SpellModCriticalChance && m.Value > 0) {
			continue
		}
		switch op {
		case SpellModDamage, SpellModDot, SpellModDamageVsPlayers, SpellModDamageVsCreatures:
			mul *= 1 + m.Value/100
		default:
			mul += m.Value / 100
		}
	}
	return mul
}

// Apply is base with the modifiers of op applied, as Player::ApplySpellMod: base × multiplier +
// flat, or (base + flat) × multiplier (at least 0) for cast time and duration. Percent modifiers
// leave a base of 0 alone. A positive percent CRITICAL_CHANCE modifier adds its value as points, as
// the flat one does.
func (ms SpellMods) Apply(op int, base float64) float64 {
	flat, mul := ms.Flat(op), ms.Multiplier(op)
	if op == SpellModCriticalChance {
		for _, m := range ms {
			if m.Op == op && m.Pct && m.Value > 0 {
				flat += m.Value
			}
		}
	}
	if base == 0 {
		mul = 1
	}
	if op == SpellModCastingTime || op == SpellModDuration {
		return max(0, (base+flat)*mul)
	}
	return base*mul + flat
}
