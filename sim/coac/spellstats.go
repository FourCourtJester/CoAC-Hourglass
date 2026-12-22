package coac

// What an always-on equip spell (a set bonus, an item's "Increased Armor 200") adds, in Masterwork's
// item stat keys. It mirrors Masterwork's effectToStats (scripts/extract/talents.ts) for the auras
// gear uses, without the conditions a talent can carry.

// The magic schools' bits in a school mask: holy to arcane.
const magicSchools = 126

// The resistance each school bit is: armor is the physical school's.
var schoolResistances = [...]struct {
	bit int
	key string
}{{2, "holy"}, {4, "fire"}, {8, "nature"}, {16, "frost"}, {32, "shadow"}, {64, "arcane"}}

// CombatRating bits (SharedDefines.h) and the item stat each is: a whole group (hit) when the mask
// has every form of it. Masterwork's RATING_BITS.
var ratingBits = []struct {
	bits []int
	key  string
}{
	{[]int{5, 6, 7}, "hitRating"},
	{[]int{8, 9, 10}, "critRating"},
	{[]int{17, 18, 19}, "hasteRating"},
	{[]int{1}, "defenseRating"},
	{[]int{2}, "dodgeRating"},
	{[]int{3}, "parryRating"},
	{[]int{4}, "blockRating"},
	{[]int{5}, "hitMeleeRating"},
	{[]int{6}, "hitRangedRating"},
	{[]int{7}, "hitSpellRating"},
	{[]int{8}, "critMeleeRating"},
	{[]int{9}, "critRangedRating"},
	{[]int{10}, "critSpellRating"},
	{[]int{14}, "resilienceRating"},
	{[]int{17}, "hasteMeleeRating"},
	{[]int{18}, "hasteRangedRating"},
	{[]int{19}, "hasteSpellRating"},
	{[]int{23}, "expertiseRating"},
	{[]int{24}, "armorPenetrationRating"},
}

// RatingStats are the item stats a MOD_RATING mask covers.
func RatingStats(mask int) []string {
	has := func(bit int) bool { return mask&(1<<bit) != 0 }
	covered := map[int]bool{}
	var out []string
	for _, r := range ratingBits {
		all, fresh := true, false
		for _, b := range r.bits {
			all = all && has(b)
			fresh = fresh || !covered[b]
		}
		if all && fresh {
			out = append(out, r.key)
			for _, b := range r.bits {
				covered[b] = true
			}
		}
	}
	return out
}

// Ascension's own auras for flat attack power and spell power (AscensionSpellAuraDefines).
const (
	auraAscensionModAttackPowerFlat = 344
	auraAscensionModSpellPowerFlat  = 345
)

// SpellStats is what an equip spell adds.
type SpellStats struct {
	Stats       map[string]float64
	Armor       float64
	Resistances map[string]float64
}

// EquipSpellStats reads an always-on spell as stats. ok is false when any of its effects is
// something else (a proc, damage to one school, a dummy for a script): the sim plays such a spell
// instead, whole.
func EquipSpellStats(sp *Spell) (out SpellStats, ok bool) {
	return spellStats(sp, 0, false)
}

// BuffStats reads a buff a proc casts (Crusader's Holy Strength) as stats, its values at level. A
// heal alongside it is left out. ok is false when the buff does anything but stats.
func BuffStats(sp *Spell, level int) (out SpellStats, ok bool) {
	return spellStats(sp, level, true)
}

// buffHeals are the heals a buff casts with a spell of their own: Brutal Crusader's.
var buffHeals = map[int]bool{968769: true}

// spellStats reads the spell's auras as stats: at level when it's over 0, else as Masterwork reads
// them (no level). skipHeals leaves out heal effects.
func spellStats(sp *Spell, level int, skipHeals bool) (out SpellStats, ok bool) {
	out = SpellStats{Stats: map[string]float64{}, Resistances: map[string]float64{}}
	var effects []SpellEffect
	for _, e := range sp.Effects() {
		if skipHeals && (e.Type == EffectHeal || e.Type == EffectTriggerSpell && buffHeals[e.Trigger]) {
			continue
		}
		effects = append(effects, e)
	}
	if len(effects) == 0 {
		return out, false
	}
	for _, e := range effects {
		if e.Type != EffectApplyAura || !addEffectStats(sp, e, level, &out) {
			return out, false
		}
	}
	return out, true
}

// addEffectStats adds an aura effect's stats to out, its value at level (over 0), else with no
// level; false when the aura is anything but stats.
func addEffectStats(sp *Spell, e SpellEffect, level int, out *SpellStats) bool {
	v := float64(e.Value())
	if level > 0 {
		v = sp.ValueAt(e, level)
	}
	switch e.Aura {
	case AuraModStat:
		if e.Misc < 0 {
			for _, k := range PrimaryStatKeys {
				out.Stats[k] += v
			}
		} else if e.Misc < len(PrimaryStatKeys) {
			out.Stats[PrimaryStatKeys[e.Misc]] += v
		} else {
			return false
		}
	case AuraModRating:
		keys := RatingStats(e.Misc)
		if len(keys) == 0 {
			return false
		}
		for _, k := range keys {
			out.Stats[k] += v
		}
	case AuraModAttackPower, auraAscensionModAttackPowerFlat:
		out.Stats["attackPower"] += v
	case AuraModRangedAttackPower:
		out.Stats["rangedAttackPower"] += v
	case AuraModResistance:
		if e.Misc&1 != 0 {
			out.Armor += v
		}
		for _, s := range schoolResistances {
			if e.Misc&s.bit != 0 {
				out.Resistances[s.key] += v
			}
		}
	case AuraModDamageDone:
		// Spell power when it covers every school of magic; one school's is the sim's to play.
		if e.Misc&magicSchools != magicSchools {
			return false
		}
		out.Stats["spellPower"] += v
	case auraAscensionModSpellPowerFlat:
		// Mask 0 covers every school; one school's is the sim's to play (SchoolPower).
		if e.Misc != 0 && e.Misc&magicSchools != magicSchools {
			return false
		}
		out.Stats["spellPower"] += v
	case AuraModHealingDone:
		out.Stats["spellHealing"] += v
	case AuraModPowerRegen:
		if e.Misc != 0 {
			return false
		}
		out.Stats["manaRegen"] += v
	case AuraModIncreaseHealth:
		out.Stats["health"] += v
	case AuraModIncreaseEnergy:
		if e.Misc != 0 {
			return false
		}
		out.Stats["mana"] += v
	case AuraModShieldBlockvalue:
		out.Stats["blockValue"] += v
	case AuraModTargetResistance:
		if e.Misc&magicSchools == 0 || v >= 0 {
			return false
		}
		out.Stats["spellPenetration"] += -v
	default:
		return false
	}
	return true
}
