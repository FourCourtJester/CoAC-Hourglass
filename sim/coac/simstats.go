package coac

import (
	"math"
	"slices"
	"strings"
	"sync"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// A CoAC character in the sim: its base stats, stat conversions, talents and racials put onto a
// core.Character so that, unbuffed, the sim's stats are the character sheet's (ComputeSheet).
// The sim's stats are floats where the server truncates each primary stat, so they can be a
// fraction of a point higher.

var simData struct {
	sync.RWMutex
	data   *Data
	spells *SpellData
}

// UseData sets the game data (Spellbook's) the sim reads CoAC characters against.
func UseData(data *Data, spells *SpellData) {
	simData.Lock()
	defer simData.Unlock()
	simData.data, simData.spells = data, spells
}

// SimData is the data UseData set: nil until it's called.
func SimData() (*Data, *SpellData) {
	simData.RLock()
	defer simData.RUnlock()
	return simData.data, simData.spells
}

// The game's race IDs as the sim's races. CoAC's other races have none.
var raceToSim = map[int]proto.Race{
	1: proto.Race_RaceHuman, 2: proto.Race_RaceOrc, 3: proto.Race_RaceDwarf, 4: proto.Race_RaceNightElf,
	5: proto.Race_RaceUndead, 6: proto.Race_RaceTauren, 7: proto.Race_RaceGnome, 8: proto.Race_RaceTroll,
	10: proto.Race_RaceBloodElf, 11: proto.Race_RaceDraenei,
}

// SimRace is the race in the sim's terms, RaceUnknown for one it doesn't have.
func SimRace(raceID int) proto.Race { return raceToSim[raceID] }

var primaryToSim = map[string]stats.Stat{
	"strength": stats.Strength, "agility": stats.Agility, "stamina": stats.Stamina,
	"intellect": stats.Intellect, "spirit": stats.Spirit,
}

// Effect targets that are one sim stat, for points and percentages alike.
var effectStat = map[string]stats.Stat{
	"strength": stats.Strength, "agility": stats.Agility, "stamina": stats.Stamina,
	"intellect": stats.Intellect, "spirit": stats.Spirit,
	"health": stats.Health, "mana": stats.Mana, "armor": stats.Armor,
	"attackPower": stats.AttackPower, "rangedAttackPower": stats.RangedAttackPower,
	"spellPower": stats.SpellPower,
}

// A point of each talent bonus (percentage points, expertise, defense) as sim rating.
var bonusRating = map[string]struct {
	stat stats.Stat
	per  float64
}{
	"hitMelee":         {stats.MeleeHit, core.MeleeHitRatingPerHitChance},
	"hitSpell":         {stats.SpellHit, core.SpellHitRatingPerHitChance},
	"critMelee":        {stats.MeleeCrit, core.CritRatingPerCritChance},
	"critSpell":        {stats.SpellCrit, core.CritRatingPerCritChance},
	"expertise":        {stats.Expertise, core.ExpertisePerQuarterPercentReduction},
	"defense":          {stats.Defense, core.DefenseRatingPerDefense},
	"dodge":            {stats.Dodge, core.DodgeRatingPerDodgeChance},
	"parry":            {stats.Parry, core.ParryRatingPerParryChance},
	"block":            {stats.Block, core.BlockRatingPerBlockChance},
	"armorPenetration": {stats.ArmorPenetration, core.ArmorPenPerPercentArmor},
}

// ApplyBase builds the character in the sim: its gear, base stats and what each stat converts to.
// Call it in the class's constructor, before the resource bars are enabled.
func (c *Character) ApplyBase(character *core.Character, gear *SimGear) {
	cls, race := c.Class, c.Race
	character.CoacClass = true
	character.Equipment = gear.Equipment
	if r := SimRace(race.ID); r != proto.Race_RaceUnknown {
		character.Race = r
	}

	// Base stats and conversions.
	lvl := float64(character.Level)
	m, r := meleeFormula(cls), rangedFormula(cls)
	base := c.baseStats()
	base[stats.AttackPower] = lvl*m.Level + m.Flat
	base[stats.RangedAttackPower] = lvl*r.Level + r.Flat
	if crit := cls.Crit; crit != nil && crit.Melee != nil {
		base[stats.MeleeCrit] = crit.Melee.Base * core.CritRatingPerCritChance
		character.AddStatDependency(stats.Agility, stats.MeleeCrit, crit.Melee.PerPoint*core.CritRatingPerCritChance)
	}
	if crit := cls.Crit; crit != nil && crit.Spell != nil {
		base[stats.SpellCrit] = crit.Spell.Base * core.CritRatingPerCritChance
		character.AddStatDependency(stats.Intellect, stats.SpellCrit, crit.Spell.PerPoint*core.CritRatingPerCritChance)
	}
	character.AddBaseStats(base)
	for _, d := range []struct {
		from, to stats.Stat
		amount   float64
	}{
		{stats.Strength, stats.AttackPower, m.Str}, {stats.Agility, stats.AttackPower, m.Agi},
		{stats.Agility, stats.RangedAttackPower, r.Agi},
	} {
		if d.amount != 0 {
			character.AddStatDependency(d.from, d.to, d.amount)
		}
	}
	if cls.Regen != nil {
		character.SpiritRegenCoefficient = *cls.Regen
	}

	if c.knowsAutoShot() {
		character.PseudoStats.RangedSpeedMultiplier *= autoShotHaste
	}

	// The sim's enemies are creatures. A summon deals its own damage, which its spec's code tunes: the
	// server gives a totem its owner's.
	character.PseudoStats.DamageDealtMultiplier *= c.Tuning()
}

// autoShotHaste is how much faster the server has a character that knows Auto Shot shoot, whatever else
// speeds it (AscensionAutoShotHaste.cpp). No tooltip says so.
const autoShotHaste = 1.33

// knowsAutoShot says whether the character has Auto Shot among its spells.
func (c *Character) knowsAutoShot() bool {
	const autoShot = 75
	_, spells := SimData()
	return spells != nil && slices.Contains(c.LearnedSpells(spells), autoShot)
}

// baseStats are the class's and race's base stats, as ApplyBase adds them.
func (c *Character) baseStats() stats.Stats {
	var base stats.Stats
	for _, k := range PrimaryStatKeys {
		base[primaryToSim[k]] = c.Class.CreateStat(c.Race, k)
	}
	base[stats.Health] = c.Class.Base.Health
	base[stats.Mana] = c.Class.Base.Mana
	return base
}

// ApplyEffects adds the gear's set bonuses that are only stats and the talents' and racials'
// effects. It returns the effects the sim can't model yet, and leaves out those of a passive for a
// weapon or a shield the character doesn't hold. Call it in the agent's ApplyTalents.
func (c *Character) ApplyEffects(character *core.Character, gear *SimGear) (unmodeled []SourcedEffect) {
	character.AddStats(gear.SetStats)
	base := c.baseStats()
	wielded := WieldedIn(c.Gear)
	_, spells := SimData()
	for _, se := range c.Effects {
		if !wielded.holds(spells.Spell(se.Spell)) {
			continue
		}
		targets, _ := EffectTargets(se.TalentEffect, wielded)
		// The sim's melee crit is its ranged crit too.
		melee := slices.Contains(targets, "critMelee")
		modeled := true
		for _, t := range targets {
			if t == "critRanged" && melee {
				continue
			}
			modeled = c.applyEffect(character, se.TalentEffect, c.shotRating(t), base) && modeled
			if t == "hasteMelee" && speedsRanged(se.Spell) {
				character.PseudoStats.RangedSpeedMultiplier *= HasteFactor(se.Value)
			}
		}
		if !modeled {
			unmodeled = append(unmodeled, se)
		}
	}
	return unmodeled
}

// speedsRanged says whether the spell's haste is for ranged attacks as much as melee ones
// (MOD_MELEE_RANGED_HASTE). The data has it as melee haste, which is all the character sheet shows.
func speedsRanged(spell int) bool {
	_, spells := SimData()
	s := spells.Spell(spell)
	return s != nil && slices.ContainsFunc(s.Effects(), func(e SpellEffect) bool { return e.Aura == AuraModMeleeRangedHaste })
}

// shotRatings are the ratings of ranged attacks alone, and the melee ones the sim rolls shots with.
var shotRatings = map[string]string{
	"hitRangedRating": "hitMeleeRating", "critRangedRating": "critMeleeRating", "hasteRangedRating": "hasteMeleeRating",
}

// shotRating is the target a rating counts as. The sim has no hit, crit or haste rating of ranged
// attacks alone: a spec that fights at range only shoots, so its melee ones are its shots'. Any other
// spec has no use for them.
func (c *Character) shotRating(target string) string {
	if melee, ok := shotRatings[target]; ok && c.FightsAtRange() {
		return melee
	}
	return target
}

// applyEffect puts one target of an effect onto the character; false when the sim can't.
func (c *Character) applyEffect(character *core.Character, e TalentEffect, target string, base stats.Stats) bool {
	switch {
	case e.From != "":
		return c.applyShare(character, e, target)

	case e.Percent:
		mult := 1 + e.Value/100
		if target == "manaRegen" {
			character.PseudoStats.SpiritRegenMultiplier *= mult
			return true
		}
		if target == "armorPenetrationRating" && !e.Base {
			// The sim's armor penetration is all rating, but for what a fight's buffs give in percent of armor.
			character.MultiplyStat(stats.ArmorPenetration, mult)
			return true
		}
		s, ok := effectStat[target]
		if !ok {
			return false
		}
		if e.Base {
			// Of the base and the gear's only: the base by hand, the gear's by scaling it.
			// (Armor's base is the gear's.)
			if s != stats.Armor {
				var add stats.Stats
				add[s] = base[s] * (mult - 1)
				character.AddBaseStats(add)
			}
			character.ApplyEquipScaling(s, mult)
			return true
		}
		character.MultiplyStat(s, mult)
		return true
	}

	// Points.
	if s, ok := effectStat[target]; ok {
		character.AddStat(s, e.Value)
		return true
	}
	if b, ok := bonusRating[target]; ok {
		character.AddStat(b.stat, e.Value*b.per)
		return true
	}
	switch target {
	case "critRanged":
		character.AddBonusRangedCritRating(e.Value * core.CritRatingPerCritChance)
	case "hasteMelee":
		character.PseudoStats.MeleeSpeedMultiplier *= HasteFactor(e.Value)
	case "hasteSpell":
		character.MultiplyCastSpeed(HasteFactor(e.Value))
	case "manaRegenCasting":
		character.PseudoStats.SpiritRegenRateCasting = math.Min(character.PseudoStats.SpiritRegenRateCasting+e.Value/100, 1)
	default:
		if strings.HasSuffix(target, "Resistance") && !strings.HasSuffix(target, "Rating") {
			s, ok := resistanceStats[strings.TrimSuffix(target, "Resistance")]
			if ok {
				character.AddStat(s, e.Value)
			}
			return ok || target == "holyResistance"
		}
		// A rating or another item stat.
		s, err := ItemStats(map[string]float64{target: e.Value}, 0, nil)
		if err != nil {
			return false
		}
		character.AddStats(s)
	}
	return true
}

// shareStat are the totals that are one sim stat, for talents that take a share of them.
var shareStat = map[string]stats.Stat{"armor": stats.Armor, "attackPower": stats.AttackPower}

// applyShare adds a share of one stat to another (Value percent of From).
func (c *Character) applyShare(character *core.Character, e TalentEffect, target string) bool {
	if e.Special == "bodyBuilder" {
		// It counts only while Strength is below unbuffed Agility, which the sheet worked out.
		agility := c.Class.CreateStat(c.Race, "agility") + c.GearTotals.Stats["agility"]
		if c.Sheet.Primary.Strength >= agility {
			return true
		}
	} else if e.Special != "" {
		return false
	}
	if e.From == "dodgeParryRating" || e.From == "critSpellRating" || e.From == "blockRating" ||
		e.From == "armorPenetrationRating" {
		return c.applyRatingShare(character, e, target)
	}
	from, per := stats.Stat(0), e.Value/100
	if e.From == "intellectMana" {
		from, per = stats.Intellect, per*15
	} else if s, ok := primaryToSim[e.From]; ok {
		from = s
	} else if s, ok := shareStat[e.From]; ok {
		from = s
	} else {
		return false
	}

	var to []stats.Stat
	if s, ok := effectStat[target]; ok {
		to = []stats.Stat{s}
	} else if target == "manaRegen" {
		to = []stats.Stat{stats.MP5}
	} else if ts, ok := itemStatEffects[target]; ok {
		to = ts
	} else {
		return false
	}
	for _, s := range to {
		if s != from {
			character.AddStatDependency(from, s, per)
		}
	}
	return true
}

// applyRatingShare adds a share of a rating: the points the character sheet has of it, which no fight changes. In the sim
// a rating is one stat with the chance that isn't from rating, so nothing can depend on it there.
func (c *Character) applyRatingShare(character *core.Character, e TalentEffect, target string) bool {
	value := c.Sheet.totals[e.From] * e.Value / 100
	if !isPrimary(target) {
		value = math.Trunc(value)
	}
	return c.applyEffect(character, TalentEffect{Target: target, Value: value}, target, stats.Stats{})
}
