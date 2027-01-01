package coac

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The character sheet: base stats, race, gear, talents and racials, then what each stat converts
// to, worked out as Masterwork's statTotals (src/planner/totals.ts) does, which follows the server
// (StatSystem.cpp). Hourglass adds what Masterwork's totals leave out: set bonuses and equip spells
// that are only stats, and hit, haste, expertise and armor penetration as percentages. Dodge, parry
// and block are left out: a raid boss sim doesn't take hits.

// SourcedEffect is a talent's or racial's effect, with where it's from.
type SourcedEffect struct {
	TalentEffect
	// "Talents", or "<name> (racial)".
	Source string
	// The spell that gives it, 0 for an item's.
	Spell int
}

// TalentEffects are the effects of the character's talents that count on the character sheet
// (Masterwork's talentEffects, with no conditional switched on and no debuff kept up): always on,
// not in a form, not a cast buff or a proc's.
func TalentEffects(cls *ClassInfo, specID int, ranks map[int]int) []SourcedEffect {
	return talentEffects(cls, specID, ranks, counted)
}

// talentEffects are the effects of the character's talents that want takes.
func talentEffects(cls *ClassInfo, specID int, ranks map[int]int, want func(TalentEffect) bool) []SourcedEffect {
	var out []SourcedEffect
	for _, lt := range ActiveTalents(cls, specID, ranks) {
		if lt.Rank < 1 || lt.Rank > len(lt.Talent.Ranks) {
			continue
		}
		for _, e := range lt.Talent.Ranks[lt.Rank-1].Effects {
			if want(e) {
				out = append(out, SourcedEffect{e, "Talents", lt.Talent.Ranks[lt.Rank-1].Spell})
			}
		}
	}
	return out
}

// RacialEffects are the effects of the race's passives the class has.
func RacialEffects(race *RaceInfo, classID int) []SourcedEffect {
	var out []SourcedEffect
	for _, t := range race.ClassTraits(classID) {
		for _, e := range t.Effects {
			if counted(e) {
				out = append(out, SourcedEffect{e, t.Name + " (racial)", t.Spell})
			}
		}
	}
	return out
}

func counted(e TalentEffect) bool {
	return e.NotCounted == "" && !e.Debuff && e.Target != "other" && e.Schools == 0
}

// forSchools says whether the effect is always on, for spells of some schools of magic only. Those are on the sheet's own
// lines (Sheet.Schools), and each class's code plays them.
func forSchools(e TalentEffect) bool {
	return e.Schools != 0 && (e.NotCounted == "" || e.NotCounted == "school") && !e.Debuff
}

// Standard and CoAC class IDs whose formulas differ.
const (
	classWarrior     = 1
	classPaladin     = 2
	classHunter      = 3
	classRogue       = 4
	classPriest      = 5
	classDeathKnight = 6
	classShaman      = 7
	classMage        = 8
	classWarlock     = 9
	classDruid       = 11
	classBarbarian   = 12
	classBloodmage   = 20
	classStarcaller  = 26
	classSunCleric   = 27
	classReaper      = 30
)

// apFormula is attack power: level × Level + Strength × Str + Agility × Agi + Flat.
type apFormula struct{ Level, Str, Agi, Flat float64 }

// Player::UpdateAttackPowerAndDamage out of forms: a few CoAC classes by their own ID, the rest by
// the standard class they follow.
func meleeFormula(cls *ClassInfo) apFormula {
	switch cls.ID {
	case classBarbarian:
		return apFormula{3, 1, 1, -20}
	case classReaper:
		return apFormula{2, 2, 1, -20}
	case classSunCleric:
		return apFormula{0, 2, 0, -10}
	case classStarcaller:
		return apFormula{0, 1, 1, -20}
	case classBloodmage:
		return apFormula{2, 1, 1, -20}
	}
	switch followed(cls) {
	case classPaladin, classDeathKnight, classWarrior:
		return apFormula{3, 2, 0, -20}
	case classHunter, classShaman, classRogue:
		return apFormula{2, 1, 1, -20}
	case classDruid:
		return apFormula{0, 2, 0, -20}
	}
	return apFormula{0, 1, 0, -10}
}

func rangedFormula(cls *ClassInfo) apFormula {
	switch followed(cls) {
	case classHunter:
		return apFormula{2, 0, 1, -10}
	case classRogue, classWarrior:
		return apFormula{1, 0, 1, -10}
	}
	return apFormula{0, 0, 1, -10}
}

// The standard class whose rules the class follows: its fallback, or itself.
func followed(cls *ClassInfo) int {
	if cls.Fallback != 0 {
		return cls.Fallback
	}
	return cls.ID
}

// StaminaHealth is the health Stamina gives: 1 a point for the first 20, then 10.
func StaminaHealth(sta float64) float64 {
	return math.Min(sta, 20) + math.Max(sta-20, 0)*10
}

// IntellectMana is the mana Intellect gives: 1 a point for the first 20, then 15.
func IntellectMana(intellect float64) float64 {
	return math.Min(intellect, 20) + math.Max(intellect-20, 0)*15
}

// Talent bonuses counted in percentage points (crit, hit...), expertise points or defense skill.
var bonusKeys = map[string]bool{
	"hitMelee": true, "hitSpell": true, "critMelee": true, "critRanged": true, "critSpell": true,
	"hasteMelee": true, "hasteSpell": true, "dodge": true, "parry": true, "block": true,
	"expertise": true, "defense": true, "armorPenetration": true,
}

// Haste bonuses multiply, one source at a time, as the server applies each aura
// (Unit::ApplyCastTimePercentMod, ApplyAttackTimePercentMod).
var hasteBonus = map[string]bool{"hasteMelee": true, "hasteSpell": true}

// HasteFactor is how much faster a haste effect of pct percent makes casts or swings. A slow
// (pct below 0) lengthens the time by its percent, so it divides: -20 gives 1/1.2.
func HasteFactor(pct float64) float64 {
	if pct < 0 {
		return 1 / (1 - pct/100)
	}
	return 1 + pct/100
}

func isPrimary(key string) bool {
	for _, k := range PrimaryStatKeys {
		if k == key {
			return true
		}
	}
	return false
}

// Ranged weapons' subclasses: bow, gun, thrown, crossbow, wand.
const rangedWeapons = 1<<2 | 1<<3 | 1<<16 | 1<<18 | 1<<19

func fitsWeapons(mask uint32, item *ItemData) bool {
	return item != nil && item.Class == itemClassWeapon && mask&(1<<item.Subclass) != 0
}

// Wielded are the weapons the character holds, for bonuses that need one.
type Wielded struct {
	MainHand, OffHand, Ranged *ItemData
}

// WieldedIn is what the gear holds in each hand.
func WieldedIn(gear []Equipped) Wielded {
	var w Wielded
	for _, e := range gear {
		switch e.Slot {
		case "mainHand":
			w.MainHand = e.Item
		case "offHand":
			w.OffHand = e.Item
		case "ranged":
			w.Ranged = e.Item
		}
	}
	return w
}

// any says whether a weapon of the mask's kinds is in either hand or the ranged slot.
func (w Wielded) any(mask uint32) bool {
	return fitsWeapons(mask, w.MainHand) || fitsWeapons(mask, w.OffHand) || fitsWeapons(mask, w.Ranged)
}

// holds says whether the character holds what the spell asks for: a weapon of its kinds, or a shield
// (Player::HasItemFitToSpellRequirements). A spell that asks for neither has what it needs.
func (w Wielded) holds(s *Spell) bool {
	if s == nil || s.EquippedItemSubClassMask == 0 {
		return true
	}
	mask := uint32(s.EquippedItemSubClassMask)
	switch s.EquippedItemClass {
	case itemClassWeapon:
		return w.any(mask)
	case itemClassArmor:
		return mask&(1<<subclassShield) == 0 || w.OffHand != nil && w.OffHand.InventoryType == inventoryTypeShield
	}
	return true
}

// EffectTargets are the stats a talent's or racial's effect counts for with the weapons held, in
// Masterwork's keys: all five for allStats, melee and ranged crit for critMelee. An effect that
// needs a weapon counts only for the attacks made with one that fits; Unheld counts the bonuses
// (one for melee, one for ranged) whose weapon isn't held. Expertise and hit go by the main hand. One that only
// asks for a weapon to be held counts in full with it in any slot.
func EffectTargets(e TalentEffect, wielded Wielded) (targets []string, unheld int) {
	if e.Held != nil && !wielded.any(*e.Held) {
		if bonusKeys[e.Target] && e.From == "" && !e.Percent {
			unheld++
		}
		return nil, unheld
	}
	targets = []string{e.Target}
	if e.Target == "allStats" {
		targets = PrimaryStatKeys[:]
	}
	if e.Weapons != nil && e.From == "" && !e.Percent {
		w := *e.Weapons
		ranged := uint32(0)
		if e.Target == "critMelee" {
			ranged = w & rangedWeapons
		}
		melee := w &^ rangedWeapons
		targets = nil
		if melee != 0 {
			if fitsWeapons(melee, wielded.MainHand) {
				targets = append(targets, e.Target)
			} else if bonusKeys[e.Target] {
				unheld++
			}
		}
		if ranged != 0 {
			if fitsWeapons(ranged, wielded.Ranged) {
				targets = append(targets, "critRanged")
			} else {
				unheld++
			}
		}
	} else if e.Target == "critMelee" {
		targets = []string{"critMelee", "critRanged"}
	}
	return targets, unheld
}

// Sheet is the character sheet out of combat, unbuffed.
type Sheet struct {
	Primary     PrimaryStats
	Health      float64
	Mana        float64
	Armor       float64
	Resistances map[string]float64

	AttackPower       float64
	RangedAttackPower float64
	SpellPower        float64

	// Ratings and other stats from gear, talents and racials, in Masterwork's item stat keys
	// (hitRating, expertiseRating, pvePower...).
	Other map[string]float64
	// Talent and racial bonuses: percentage points of hit, crit and haste, expertise points, by
	// Masterwork's bonus keys (hitMelee, critSpell, expertise...).
	Bonus map[string]float64
	// Bonuses whose weapon isn't held.
	Unheld []SourcedEffect

	// In percent.
	MeleeCrit, RangedCrit, SpellCrit float64
	MeleeHit, SpellHit               float64
	// Haste rating and haste bonuses multiply.
	MeleeHaste, SpellHaste float64
	// Armor of the target ignored.
	ArmorPenetration float64
	// Expertise points: each takes 0.25% off the target's dodge and parry.
	Expertise float64

	// Mana per 5 seconds, out of combat and while casting.
	ManaRegen, ManaRegenCasting float64
	// PvE Power, capped as the server caps it (core.PvePowerCap); Other has the gear's sum.
	PvePower float64

	MainHandDPS, OffHandDPS, RangedDPS float64

	// What spells of some schools of magic get on top of SpellPower and SpellCrit, by the school (holy, fire...).
	Schools map[string]SchoolBonus
	// The totals that talents take a share of, by TalentEffect.From: armor, attackPower and the ratings.
	totals map[string]float64
}

// SchoolBonus is what one school of magic's spells get: spell power, and crit chance in percent.
type SchoolBonus struct {
	SpellPower, SpellCrit float64
}

// schoolNames are the schools of magic by their bit in the server's mask.
var schoolNames = []struct {
	bit  int
	name string
}{{2, "holy"}, {4, "fire"}, {8, "nature"}, {16, "frost"}, {32, "shadow"}, {64, "arcane"}}

// fromTotal says whether a share is of a total, which is worked out after the primary stats.
func fromTotal(from string) bool {
	return from != "intellectMana" && !isPrimary(from)
}

// ComputeSheet works out the character sheet at level from the class's and race's base stats,
// the gear and the talents' and racials' effects.
func ComputeSheet(cls *ClassInfo, race *RaceInfo, level int, gear *GearTotals, wielded Wielded, effects []SourcedEffect) *Sheet {
	lvl := float64(level)
	s := &Sheet{Resistances: map[string]float64{}, Other: map[string]float64{}, Bonus: map[string]float64{},
		Schools: map[string]SchoolBonus{}, totals: map[string]float64{}}

	// Gear.
	gearPrimary := map[string]float64{}
	gearOther := map[string]float64{}
	gearHealth, gearMana := 0.0, 0.0
	for k, v := range gear.Stats {
		switch {
		case isPrimary(k):
			gearPrimary[k] += v
		case k == "health":
			gearHealth += v
		case k == "mana":
			gearMana += v
		default:
			gearOther[k] += v
		}
	}
	for k, v := range gear.Resistances {
		s.Resistances[k] += v
	}

	// Talents and racials: points, percentages of the base, of the total, and points from another
	// stat.
	flat := map[string]float64{}
	basePct := map[string]float64{}
	totalPct := map[string]float64{}
	hasteF := map[string]float64{}
	var fromStat, forSchool []TalentEffect
	for _, se := range effects {
		e := se.TalentEffect
		if e.Schools != 0 {
			forSchool = append(forSchool, e)
			continue
		}
		targets, unheld := EffectTargets(e, wielded)
		for i := 0; i < unheld; i++ {
			s.Unheld = append(s.Unheld, se)
		}
		for _, t := range targets {
			switch {
			case e.From != "":
				fe := e
				fe.Target = t
				fromStat = append(fromStat, fe)
			case e.Percent:
				into := totalPct
				if e.Base {
					into = basePct
				}
				if _, ok := into[t]; !ok {
					into[t] = 1
				}
				into[t] *= 1 + e.Value/100
			case hasteBonus[t]:
				if _, ok := hasteF[t]; !ok {
					hasteF[t] = 1
				}
				hasteF[t] *= HasteFactor(e.Value)
			default:
				flat[t] += e.Value
			}
		}
	}
	for t, f := range hasteF {
		s.Bonus[t] = math.Round((f-1)*100*1e9) / 1e9
	}
	bm := func(t string) float64 {
		if v, ok := basePct[t]; ok {
			return v
		}
		return 1
	}
	tm := func(t string) float64 {
		if v, ok := totalPct[t]; ok {
			return v
		}
		return 1
	}

	for k, v := range gearOther {
		s.Other[k] += v
	}
	for t, v := range flat {
		switch {
		case isPrimary(t) || t == "health" || t == "mana" || t == "armor" || t == "manaRegenCasting":
		case strings.HasSuffix(t, "Resistance") && !strings.HasSuffix(t, "Rating"):
			s.Resistances[strings.TrimSuffix(t, "Resistance")] += v
		case hasteBonus[t]:
			// Worked out below, one source at a time.
		case bonusKeys[t]:
			s.Bonus[t] = v
		default:
			s.Other[t] += v
		}
	}

	// Primary stats, then those that take a share of another, in the server's order.
	create := func(k string) float64 { return cls.CreateStat(race, k) }
	statValue := func(k string, additional float64) float64 {
		return math.Trunc(((create(k)+gearPrimary[k])*bm(k) + flat[k] + additional) * tm(k))
	}
	primary := map[string]float64{}
	for _, k := range PrimaryStatKeys {
		primary[k] = statValue(k, 0)
	}
	source := func(from string) float64 {
		if from == "intellectMana" {
			return IntellectMana(primary["intellect"])
		}
		if fromTotal(from) {
			return s.totals[from]
		}
		return primary[from]
	}
	share := func(e TalentEffect) float64 { return source(e.From) * e.Value / 100 }
	// Hellfire Resolve's Strength reads the block rating of gear and talents' points, which no stat adds to.
	s.totals["blockRating"] = s.Other["blockRating"]
	// Dark Soul's Stamina reads the armor penetration rating with its shares of other stats, before any percentage.
	armorPenetrationRating := func() float64 {
		rating := s.Other["armorPenetrationRating"]
		for _, e := range fromStat {
			if e.Target == "armorPenetrationRating" && !fromTotal(e.From) {
				rating += math.Trunc(share(e))
			}
		}
		return rating
	}
	for _, k := range PrimaryStatKeys {
		s.totals["armorPenetrationRating"] = armorPenetrationRating()
		additional, found := 0.0, false
		for _, e := range fromStat {
			if e.Target == k && e.From != k && (!fromTotal(e.From) || e.From == "blockRating" || e.From == "armorPenetrationRating") {
				additional += share(e)
				found = true
			}
		}
		if found {
			primary[k] = statValue(k, additional)
		}
	}
	str, agi, sta, intl, spi := primary["strength"], primary["agility"], primary["stamina"], primary["intellect"], primary["spirit"]
	s.Primary = PrimaryStats{str, agi, sta, intl, spi}
	sumShares := func(target string, round bool) float64 {
		sum := 0.0
		for _, e := range fromStat {
			if e.Target != target {
				continue
			}
			if e.Special == "bodyBuilder" && str >= create("agility")+gearPrimary["agility"] {
				continue
			}
			v := share(e)
			if round || target == "attackPower" && fromTotal(e.From) {
				v = math.Trunc(v)
			}
			sum += v
		}
		return sum
	}

	// Ratings from stats, then from other ratings: Dreadful's crit rating is in what Power of Yogg-Saron reads.
	ratingShares := func(want func(from string) bool) {
		for _, e := range fromStat {
			if !isPrimary(e.Target) && strings.HasSuffix(e.Target, "Rating") && want(e.From) {
				s.Other[e.Target] += math.Trunc(share(e))
			}
		}
	}
	ratingShares(func(from string) bool { return !fromTotal(from) })
	s.totals["dodgeParryRating"] = s.Other["dodgeRating"] + s.Other["parryRating"]
	ratingShares(func(from string) bool { return from == "dodgeParryRating" })
	s.totals["critSpellRating"] = s.Other["critRating"] + s.Other["critSpellRating"]
	s.totals["armorPenetrationRating"] = s.Other["armorPenetrationRating"]
	if more := tm("armorPenetrationRating"); more != 1 {
		s.Other["armorPenetrationRating"] *= more
	}

	// Health and mana.
	s.Health = math.Trunc(((cls.Base.Health+gearHealth)*bm("health") + flat["health"] + StaminaHealth(sta) + sumShares("health", false)) * tm("health"))
	if cls.Base.Mana > 0 {
		s.Mana = math.Trunc(((cls.Base.Mana+gearMana)*bm("mana") + flat["mana"] + IntellectMana(intl) + sumShares("mana", false)) * tm("mana"))
	}

	// Armor.
	s.Armor = math.Trunc((gear.Armor*bm("armor") + agi*2 + flat["armor"] + sumShares("armor", false)) * tm("armor"))
	s.totals["armor"] = s.Armor

	// Attack power.
	m := meleeFormula(cls)
	meleeBase := lvl*m.Level + str*m.Str + agi*m.Agi + m.Flat
	ap := meleeBase + gearOther["attackPower"] + flat["attackPower"] + sumShares("attackPower", false)
	s.AttackPower = math.Max(0, math.Trunc(ap*tm("attackPower")))
	s.totals["attackPower"] = s.AttackPower
	r := rangedFormula(cls)
	rap := lvl*r.Level + agi*r.Agi + r.Flat + gearOther["attackPower"] + gearOther["rangedAttackPower"] +
		flat["rangedAttackPower"] + sumShares("rangedAttackPower", false)
	s.RangedAttackPower = math.Max(0, math.Trunc(rap))

	// Spell power: each share of a stat is counted in whole points.
	s.SpellPower = gearOther["spellPower"] + gearOther["spellDamage"] + flat["spellPower"] + sumShares("spellPower", true)

	// Spell power and crit for some schools only.
	for _, e := range forSchool {
		value := e.Value
		if e.From != "" {
			value = math.Trunc(share(e))
		}
		if e.Percent {
			continue
		}
		for _, school := range schoolNames {
			if e.Schools&school.bit == 0 {
				continue
			}
			bonus := s.Schools[school.name]
			switch e.Target {
			case "spellPower":
				bonus.SpellPower += value
			case "critSpell":
				bonus.SpellCrit += value
			default:
				continue
			}
			s.Schools[school.name] = bonus
		}
	}

	// Ratings as percentages.
	ratingPct := func(kind string, keys ...string) float64 {
		per := cls.Ratings[kind]
		if per == 0 {
			return 0
		}
		sum := 0.0
		for _, k := range keys {
			sum += s.Other[k]
		}
		return sum / per
	}

	if c := cls.Crit; c != nil && c.Melee != nil {
		base := c.Melee.Base + agi*c.Melee.PerPoint
		s.MeleeCrit = base + ratingPct("critMelee", "critRating", "critMeleeRating") + s.Bonus["critMelee"]
		s.RangedCrit = base + ratingPct("critRanged", "critRating", "critRangedRating") + s.Bonus["critRanged"]
	}
	if c := cls.Crit; c != nil && c.Spell != nil {
		s.SpellCrit = c.Spell.Base + intl*c.Spell.PerPoint + ratingPct("critSpell", "critRating", "critSpellRating") + s.Bonus["critSpell"]
	}
	s.MeleeHit = ratingPct("hitMelee", "hitRating", "hitMeleeRating") + s.Bonus["hitMelee"]
	s.SpellHit = ratingPct("hitSpell", "hitRating", "hitSpellRating") + s.Bonus["hitSpell"]
	haste := func(rating, bonus float64) float64 { return ((1+rating/100)*(1+bonus/100) - 1) * 100 }
	s.MeleeHaste = haste(ratingPct("hasteMelee", "hasteRating", "hasteMeleeRating"), s.Bonus["hasteMelee"])
	s.SpellHaste = haste(ratingPct("hasteSpell", "hasteRating", "hasteSpellRating"), s.Bonus["hasteSpell"])
	s.ArmorPenetration = ratingPct("armorPenetration", "armorPenetrationRating") + s.Bonus["armorPenetration"]
	s.Expertise = math.Trunc(ratingPct("expertise", "expertiseRating")) + s.Bonus["expertise"]

	// Mana regeneration: Spirit's (scaled by Intellect) and mana per 5 sec.
	if cls.Base.Mana > 0 && cls.Regen != nil {
		spiritRegen := math.Sqrt(math.Max(intl, 0)) * spi * *cls.Regen * tm("manaRegen")
		mp5 := s.Other["manaRegen"]/5 + sumShares("manaRegen", false)/5
		casting := math.Min(flat["manaRegenCasting"], 100) / 100
		s.ManaRegen = (mp5 + spiritRegen) * 5
		s.ManaRegenCasting = (mp5 + spiritRegen*casting) * 5
	}

	s.PvePower = math.Min(math.Max(s.Other["pvePower"], 0), core.PvePowerCap)
	if wielded.MainHand != nil {
		s.MainHandDPS = wielded.MainHand.DPS()
	}
	if wielded.OffHand != nil {
		s.OffHandDPS = wielded.OffHand.DPS()
	}
	if wielded.Ranged != nil {
		s.RangedDPS = wielded.Ranged.DPS()
	}
	return s
}

// Character is a link's character worked out from the data: its gear, what the gear adds, the
// effects of its talents and racials, and its character sheet.
type Character struct {
	Class  *ClassInfo
	Race   *RaceInfo
	SpecID int
	Level  int
	// The talents learned, at their ranks.
	Talents []LearnedTalent
	Gear    []Equipped
	// The parts of the link's gear left out.
	GearProblems []GearProblem
	GearTotals   *GearTotals
	// The data's Preview and Removed, to name what's left out.
	preview, removed *GearNames
	// The class's stances and buffs switched on, which the sim applies before the fight.
	ClassBuffs []*ClassBuff
	// The talents learned whose conditional is switched on, and those whose debuff is kept up:
	// the sim plays these out itself.
	Conditionals []*TalentInfo
	Debuffs      []*TalentInfo
	// The link's consumables: those that count, which the sim applies all fight, and those that don't.
	Consumables []ConsumableUse
	Effects     []SourcedEffect
	Sheet       *Sheet
}

// Character works out the link's character. Spells reads set bonuses and equip spells; without
// it they are left to the sim (GearTotals.Spells).
func (d *Data) Character(l *Link, spells *SpellData) (*Character, error) {
	l.Resolve(d)
	return d.character(l.ClassID, l.SpecID, l.RaceID, l.Gear, l.Ranks(), choices{
		classBuffs:   l.ClassBuffs(),
		conditionals: l.flagged("b"),
		debuffs:      l.flagged("d"),
		consumables:  l.Consumables[:],
	}, spells)
}

// What a link switches on besides talents' ranks and gear.
type choices struct {
	classBuffs, conditionals, debuffs, consumables []int
}

// PlayerCharacter works out an imported character (Link.Player's), as Character does.
func (d *Data) PlayerCharacter(p *proto.CoacPlayer, spells *SpellData) (*Character, error) {
	if p == nil {
		return nil, fmt.Errorf("no CoAC character")
	}
	var gear [len(GearSlots)]Item
	if len(p.Gear) > len(gear) {
		return nil, fmt.Errorf("%d gear slots, want at most %d", len(p.Gear), len(gear))
	}
	for i, g := range p.Gear {
		gear[i] = Item{ID: int(g.Id), Roll: int(g.Roll), Enchant: int(g.Enchant)}
	}
	ranks := map[int]int{}
	for id, rank := range p.Talents {
		ranks[int(id)] = int(rank)
	}
	ints := func(in []int32) []int {
		out := make([]int, len(in))
		for i, v := range in {
			out[i] = int(v)
		}
		return out
	}
	return d.character(int(p.ClassId), int(p.SpecId), int(p.RaceId), gear, ranks, choices{
		classBuffs:   ints(p.ClassBuffs),
		conditionals: ints(p.Conditionals),
		debuffs:      ints(p.Debuffs),
		consumables:  ints(p.Consumables),
	}, spells)
}

func (d *Data) character(classID, specID, raceID int, gear [len(GearSlots)]Item, ranks map[int]int, chosen choices, spells *SpellData) (*Character, error) {
	cls := d.Class(classID)
	if cls == nil {
		return nil, fmt.Errorf("no class %d in the data", classID)
	}
	race := d.Race(raceID)
	if race == nil {
		return nil, fmt.Errorf("no race %d in the data", raceID)
	}
	c := &Character{Class: cls, Race: race, SpecID: specID, Level: d.Characters.Level, preview: d.Preview, removed: d.Removed}
	c.Talents = ActiveTalents(cls, specID, ranks)
	c.Gear, c.GearProblems = d.Equip(gear)
	c.GearTotals = d.Gear(c.Gear, spells)
	c.ClassBuffs = cls.ClassBuffs(chosen.classBuffs, c.ranks())
	c.Conditionals = c.learnedTalents(chosen.conditionals)
	c.Debuffs = c.learnedTalents(chosen.debuffs)
	c.Consumables = d.UseConsumables(chosen.consumables, cls.ID, c.Gear)
	c.Effects = append(TalentEffects(cls, specID, ranks), RacialEffects(race, cls.ID)...)
	c.Effects = append(c.Effects, ClassBuffEffects(c.ClassBuffs, c.ranks())...)
	c.Effects = append(c.Effects, ConsumableEffects(c.Consumables)...)
	schools := talentEffects(cls, specID, ranks, forSchools)
	c.Sheet = ComputeSheet(cls, race, c.Level, c.GearTotals, WieldedIn(c.Gear), append(slices.Clone(c.Effects), schools...))
	return c, nil
}

// The talents with these IDs that the character has learned, in ID order.
func (c *Character) learnedTalents(ids []int) []*TalentInfo {
	var out []*TalentInfo
	for _, lt := range c.Talents {
		if lt.Rank > 0 && slices.Contains(ids, lt.Talent.ID) {
			out = append(out, lt.Talent)
		}
	}
	slices.SortFunc(out, func(a, b *TalentInfo) int { return a.ID - b.ID })
	return out
}

// TalentSpells are the spells of the character's talents, at the ranks learned.
func (c *Character) TalentSpells() []int {
	var out []int
	for _, lt := range c.Talents {
		if lt.Rank >= 1 && lt.Rank <= len(lt.Talent.Ranks) {
			out = append(out, lt.Talent.Ranks[lt.Rank-1].Spell)
		}
	}
	return out
}

// Learned says whether the character has learned the talent whose first rank is spell.
func (c *Character) Learned(spell int) bool {
	for _, lt := range c.Talents {
		if len(lt.Talent.Ranks) > 0 && lt.Talent.Ranks[0].Spell == spell && lt.Rank > 0 {
			return true
		}
	}
	return false
}
