package coac

import (
	"fmt"
	"sort"
	"strings"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// What a point of each of Masterwork's item stats (StatKey in src/data/schema.ts) adds to the sim's
// stats. Ratings stay ratings: the sim turns them into percentages at level 60 (sim/core/ratings.go).
// A general rating (hit, crit, haste) counts for melee and spells both, as on the server.
var itemStatEffects = map[string][]stats.Stat{
	"strength":  {stats.Strength},
	"agility":   {stats.Agility},
	"stamina":   {stats.Stamina},
	"intellect": {stats.Intellect},
	"spirit":    {stats.Spirit},

	"attackPower":       {stats.AttackPower, stats.RangedAttackPower},
	"rangedAttackPower": {stats.RangedAttackPower},
	"spellPower":        {stats.SpellPower},
	// Spell damage only (not healing): the sim counts spell power for damage, so it's spell power.
	"spellDamage": {stats.SpellPower},

	"hitRating":        {stats.MeleeHit, stats.SpellHit},
	"hitMeleeRating":   {stats.MeleeHit},
	"hitSpellRating":   {stats.SpellHit},
	"critRating":       {stats.MeleeCrit, stats.SpellCrit},
	"critMeleeRating":  {stats.MeleeCrit},
	"critSpellRating":  {stats.SpellCrit},
	"hasteRating":      {stats.MeleeHaste, stats.SpellHaste},
	"hasteMeleeRating": {stats.MeleeHaste},
	"hasteSpellRating": {stats.SpellHaste},

	"expertiseRating":        {stats.Expertise},
	"armorPenetrationRating": {stats.ArmorPenetration},
	"spellPenetration":       {stats.SpellPenetration},
	"manaRegen":              {stats.MP5},
	"pvePower":               {stats.PvePower},

	"health":           {stats.Health},
	"mana":             {stats.Mana},
	"defenseRating":    {stats.Defense},
	"dodgeRating":      {stats.Dodge},
	"parryRating":      {stats.Parry},
	"blockRating":      {stats.Block},
	"blockValue":       {stats.BlockValue},
	"resilienceRating": {stats.Resilience},
}

// Item stats the sim leaves out, and why. Each is on few items or does nothing in a raid boss fight.
var itemStatsIgnored = map[string]string{
	"hitRangedRating":       "ranged only: the sim's ranged attacks use melee hit",
	"critRangedRating":      "ranged only: the sim's ranged attacks use melee crit",
	"hasteRangedRating":     "ranged only: the sim's ranged attacks use melee haste",
	"spellHealing":          "healing power: the sim scores damage (5 items)",
	"healthRegen":           "health regeneration: no incoming damage is modeled",
	"pvpPower":              "PvP Power: does nothing against creatures",
	"feralAttackPower":      "feral attack power: not on CoAC items",
	"hitTakenMeleeRating":   "avoidance: no incoming damage is modeled",
	"hitTakenRangedRating":  "avoidance: no incoming damage is modeled",
	"hitTakenSpellRating":   "avoidance: no incoming damage is modeled",
	"hitTakenRating":        "avoidance: no incoming damage is modeled",
	"critTakenMeleeRating":  "avoidance: no incoming damage is modeled",
	"critTakenRangedRating": "avoidance: no incoming damage is modeled",
	"critTakenSpellRating":  "avoidance: no incoming damage is modeled",
	"critTakenRating":       "avoidance: no incoming damage is modeled",
}

// Each resistance (Masterwork's Resistance) as a sim stat. Holy has none in the sim.
var resistanceStats = map[string]stats.Stat{
	"fire": stats.FireResistance, "nature": stats.NatureResistance, "frost": stats.FrostResistance,
	"shadow": stats.ShadowResistance, "arcane": stats.ArcaneResistance,
}

// ItemStats adds up an item's (or a roll's, or an enchant's) Masterwork stats as sim stats: its stats,
// its armor and its resistances. It errors on a stat it doesn't know, so a stat Masterwork adds isn't
// lost without anyone noticing.
func ItemStats(itemStats map[string]float64, armor float64, resistances map[string]float64) (stats.Stats, error) {
	var out stats.Stats
	for key, value := range itemStats {
		targets, ok := itemStatEffects[key]
		if !ok {
			if _, ignored := itemStatsIgnored[key]; ignored {
				continue
			}
			return out, fmt.Errorf("unknown item stat %q", key)
		}
		for _, s := range targets {
			out[s] += value
		}
	}
	out[stats.Armor] += armor
	for school, value := range resistances {
		if s, ok := resistanceStats[school]; ok {
			out[s] += value
		} else if school != "holy" {
			return out, fmt.Errorf("unknown resistance %q", school)
		}
	}
	return out, nil
}

// WeightLine is one of Masterwork's weights: its stat ID, its code in a link, and the item stats it
// scores (each point of any of them by the same weight, Masterwork's itemScore). The sim measures it
// with a point of Measure.
type WeightLine struct {
	Stat      string
	Code      string
	ItemStats []string
	// The item stat whose point the sim adds to measure the weight: the general rating where the
	// line has several, the form on nearly every item.
	Measure string
}

// WeightLines are Masterwork's weights (src/planner/statLines.ts), with their codes in a link's w
// (WEIGHT_CODES), in Masterwork's order. A code never changes. Weapon DPS, armor and resistances
// aren't item stats; Masterwork reads them from the item's damage, armor and resistances.
//
// Weapon DPS has a weight for each weapon slot: the main hand's (a two-hander's too), the off hand's
// and the ranged weapon's, since a point of DPS is worth more on the hand that swings it more or
// that the class's strikes use. weaponDps, one weight for any weapon, is Masterwork's older line:
// the sim doesn't measure it.
var WeightLines = []WeightLine{
	{"strength", "str", []string{"strength"}, "strength"},
	{"agility", "agi", []string{"agility"}, "agility"},
	{"stamina", "sta", []string{"stamina"}, "stamina"},
	{"intellect", "int", []string{"intellect"}, "intellect"},
	{"spirit", "spi", []string{"spirit"}, "spirit"},
	{"weaponDps", "dps", nil, ""},
	{"mainHandDps", "mhd", nil, ""},
	{"offHandDps", "ohd", nil, ""},
	{"rangedDps", "rgd", nil, ""},
	{"attackPower", "ap", []string{"attackPower"}, "attackPower"},
	{"rangedAttackPower", "rap", []string{"rangedAttackPower"}, "rangedAttackPower"},
	{"expertise", "exp", []string{"expertiseRating"}, "expertiseRating"},
	{"armorPenetration", "arp", []string{"armorPenetrationRating"}, "armorPenetrationRating"},
	{"spellPower", "sp", []string{"spellPower", "spellDamage"}, "spellPower"},
	{"spellPenetration", "spp", []string{"spellPenetration"}, "spellPenetration"},
	{"hit", "hit", []string{"hitRating", "hitMeleeRating", "hitRangedRating", "hitSpellRating"}, "hitRating"},
	{"crit", "crit", []string{"critRating", "critMeleeRating", "critRangedRating", "critSpellRating"}, "critRating"},
	{"haste", "has", []string{"hasteRating", "hasteMeleeRating", "hasteRangedRating", "hasteSpellRating"}, "hasteRating"},
	{"pvePower", "pve", []string{"pvePower"}, "pvePower"},
	{"pvpPower", "pvp", []string{"pvpPower"}, "pvpPower"},
	{"resilience", "res", []string{"resilienceRating"}, "resilienceRating"},
	{"health", "hp", []string{"health"}, "health"},
	{"mana", "mp", []string{"mana"}, "mana"},
	{"armor", "arm", nil, ""},
	{"healthRegen", "hpr", []string{"healthRegen"}, "healthRegen"},
	{"manaRegen", "mpr", []string{"manaRegen"}, "manaRegen"},
	{"defense", "def", []string{"defenseRating"}, "defenseRating"},
	{"dodge", "dod", []string{"dodgeRating"}, "dodgeRating"},
	{"parry", "par", []string{"parryRating"}, "parryRating"},
	{"block", "blk", []string{"blockRating"}, "blockRating"},
	{"blockValue", "bv", []string{"blockValue"}, "blockValue"},
	{"holyResistance", "rho", nil, ""},
	{"fireResistance", "rfi", nil, ""},
	{"natureResistance", "rna", nil, ""},
	{"frostResistance", "rfr", nil, ""},
	{"shadowResistance", "rsh", nil, ""},
	{"arcaneResistance", "rar", nil, ""},
}

// weaponSlots are the weapon DPS weights by slot, as the sim's bonus weapon DPS for that slot.
var weaponSlots = map[string]proto.PseudoStat{
	"mainHandDps": proto.PseudoStat_PseudoStatMainHandDps,
	"offHandDps":  proto.PseudoStat_PseudoStatOffHandDps,
	"rangedDps":   proto.PseudoStat_PseudoStatRangedDps,
}

// WeaponSlot is the bonus weapon DPS that measures a weapon slot's weight: a point of it is a point
// of the slot's weapon's DPS. ok is false for any other weight.
func (w WeightLine) WeaponSlot() (slot proto.PseudoStat, ok bool) {
	slot, ok = weaponSlots[w.Stat]
	return
}

// Delta is what a point of the weight's Measure stat adds to the sim's stats: what the sim adds to
// measure the weight. Armor and resistances aren't item stats, so they have their own. Weapon DPS
// isn't a stat: Measured is false for it, and a slot's weight is measured with WeaponSlot.
func (w WeightLine) Delta() (delta stats.Stats, measured bool) {
	switch w.Stat {
	case "armor":
		delta[stats.Armor] = 1
		return delta, true
	case "weaponDps":
		return delta, false
	}
	if _, ok := w.WeaponSlot(); ok {
		return delta, false
	}
	if school, ok := strings.CutSuffix(w.Stat, "Resistance"); ok {
		if s, ok := resistanceStats[school]; ok {
			delta[s] = 1
			return delta, true
		}
		return delta, false
	}
	if w.Measure == "" {
		return delta, false
	}
	delta, err := ItemStats(map[string]float64{w.Measure: 1}, 0, nil)
	return delta, err == nil && delta != stats.Stats{}
}

// KnownItemStats are every Masterwork item stat the import reads or leaves out on purpose, sorted.
func KnownItemStats() []string {
	var out []string
	for k := range itemStatEffects {
		out = append(out, k)
	}
	for k := range itemStatsIgnored {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
