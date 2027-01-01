// Package coac reads Conquest of AzerothCore characters: the Masterwork Gear Planner's share links,
// and the game data the IDs in a link refer to, Spellbook's (github.com/FourCourtJester/CoAC-Spellbook,
// the coac-spellbook submodule), which Masterwork reads too. See docs/masterwork-import.md.
//
// Masterwork (github.com/FourCourtJester/CoAC-Masterwork) is the source of truth for links: the format is
// its src/planner/build.ts, and the talent rules its src/planner/talentTree.ts and talents.ts. Where
// this package and Masterwork disagree, Masterwork is right.
package coac

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
)

// Data is the part of Spellbook's data/items.json the import reads.
type Data struct {
	DataVersion string         `json:"dataVersion"`
	Characters  CharactersData `json:"characters"`

	Items    []*ItemData    `json:"items,omitempty"`
	Enchants []*EnchantData `json:"enchants,omitempty"`
	// The game's enchantments (SpellItemEnchantment), by ID: what a roll applies.
	Enchantments map[int]*EnchantmentData `json:"enchantments,omitempty"`
	// Random properties' rolls, by group (an item's RandomEnchant.Group).
	RandomEnchants map[int][]RandomEnchantOption `json:"randomEnchants,omitempty"`
	ItemSets       map[int]*ItemSetData          `json:"itemSets,omitempty"`
	// Flasks, elixirs, food and weapon oils whose buffs change stats.
	Consumables []*ConsumableData `json:"consumables,omitempty"`
	// What a link may have that isn't in the data: what Masterwork shows ahead of a coming phase
	// (nil when there's no preview), and what the data had before.
	Preview *GearNames `json:"preview,omitempty"`
	Removed *GearNames `json:"removed,omitempty"`

	itemsByID       map[int]*ItemData
	enchantsByID    map[int]*EnchantData
	consumablesByID map[int]*ConsumableData
}

// GearNames names gear the sim doesn't have, by ID.
type GearNames struct {
	// A coming phase's name ("Zul'Gurub").
	Name        string         `json:"name,omitempty"`
	Items       map[int]string `json:"items,omitempty"`
	Enchants    map[int]string `json:"enchants,omitempty"`
	Consumables map[int]string `json:"consumables,omitempty"`
}

type CharactersData struct {
	// The level the class data is for: CoAC's level cap, 60.
	Level   int         `json:"level"`
	Classes []ClassInfo `json:"classes"`
	Races   []RaceInfo  `json:"races"`
}

type ClassInfo struct {
	ID    int        `json:"id"`
	Name  string     `json:"name"`
	Token string     `json:"token,omitempty"`
	Specs []SpecInfo `json:"specs,omitempty"`
	// Power type: 0 mana, 1 rage, 2 focus, 3 energy, 6 runic power.
	Power int `json:"power"`
	// CoAC custom classes: the standard class whose rules they follow.
	Fallback int   `json:"fallback,omitempty"`
	Races    []int `json:"races"`
	// The points to spend in the class tree and the spec's; nil means DefaultTalentPoints.
	TalentPoints *TalentPoints `json:"talentPoints,omitempty"`
	Talents      []*TalentInfo `json:"talents,omitempty"`
	// What the class can wear and wield; nil in data from before Masterwork recorded it.
	Proficiency *Proficiency `json:"proficiency,omitempty"`
	// Base health, mana and primary stats at the data's level.
	Base ClassBase `json:"base"`
	// The class's adjustment to each race's primary stats, by race ID (CoAC's level-60 stats,
	// ascension_race_class_stats). nil in data from before Masterwork read them.
	RaceStats map[int]PrimaryStats `json:"raceStats,omitempty"`
	// Rating for 1% (1 point of skill for defense, 1 expertise) at the data's level, by Masterwork's
	// rating name: hitMelee, critMelee, hasteMelee, expertise, armorPenetration and so on.
	Ratings map[string]float64 `json:"ratings,omitempty"`
	// Crit chance from Agility (melee) and Intellect (spells), in percent.
	Crit *ClassCrit `json:"crit,omitempty"`
	// Spirit's mana regeneration: per second, sqrt(Intellect) × Spirit × Regen.
	Regen *float64 `json:"regen,omitempty"`
	// The class's stances and long buffs, which a link switches on as conditionals (classbuffs.go).
	Buffs []*ClassBuff `json:"buffs,omitempty"`
}

type Proficiency struct {
	// Armor and weapon subclasses.
	Armor     []int `json:"armor"`
	Weapons   []int `json:"weapons"`
	DualWield bool  `json:"dualWield,omitempty"`
	CanParry  *bool `json:"canParry,omitempty"`
	CanBlock  *bool `json:"canBlock,omitempty"`
}

// PrimaryStats are the five primary stats, as Masterwork names them.
type PrimaryStats struct {
	Strength  float64 `json:"strength"`
	Agility   float64 `json:"agility"`
	Stamina   float64 `json:"stamina"`
	Intellect float64 `json:"intellect"`
	Spirit    float64 `json:"spirit"`
}

// PrimaryStatKeys are the primary stats' keys, in the game's order.
var PrimaryStatKeys = [...]string{"strength", "agility", "stamina", "intellect", "spirit"}

// Get is the stat by its key; 0 for anything else.
func (p PrimaryStats) Get(key string) float64 {
	switch key {
	case "strength":
		return p.Strength
	case "agility":
		return p.Agility
	case "stamina":
		return p.Stamina
	case "intellect":
		return p.Intellect
	case "spirit":
		return p.Spirit
	}
	return 0
}

// CreateStat is a primary stat before gear and talents: the class's base, the race's and the
// class's adjustment for the race, stopping at zero as the server does.
func (c *ClassInfo) CreateStat(race *RaceInfo, key string) float64 {
	v := c.Base.Get(key)
	if race != nil {
		v += race.Stats.Get(key) + c.RaceStats[race.ID].Get(key)
	}
	return math.Max(0, v)
}

type ClassBase struct {
	PrimaryStats
	Health float64 `json:"health"`
	Mana   float64 `json:"mana"`
}

// CritCurve is a crit chance in percent: Base + PerPoint × the stat.
type CritCurve struct {
	Base     float64 `json:"base"`
	PerPoint float64 `json:"perPoint"`
}

type ClassCrit struct {
	Melee *CritCurve `json:"melee,omitempty"`
	Spell *CritCurve `json:"spell,omitempty"`
}

type SpecInfo struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Token       string `json:"token,omitempty"`
	PrimaryStat string `json:"primaryStat,omitempty"`
}

type TalentPoints struct {
	Class int `json:"class"`
	Spec  int `json:"spec"`
}

// TalentInfo is a talent: a CharacterAdvancement entry.
type TalentInfo struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	// The spec whose tree it's in; 0 for the class tree.
	Spec int `json:"spec,omitempty"`
	// Granted without points, once what it Requires is learned.
	Automatic bool `json:"automatic,omitempty"`
	// A free choice: talents sharing a group are the options of one pick (a tier of a track).
	ChoiceGroup int `json:"choiceGroup,omitempty"`
	// The level a choice opens at: orders a track's tiers.
	Level int `json:"level,omitempty"`
	// Its place in its tree, from 0 at the top left; nil in data without places.
	Row    *int `json:"row,omitempty"`
	Column *int `json:"column,omitempty"`
	// Points each rank costs; 0 for a free talent.
	Cost int `json:"cost,omitempty"`
	// Points spent in its tree, on talents that unlock sooner, before it unlocks.
	Unlock int `json:"unlock,omitempty"`
	// Talents to learn first, at any rank.
	Requires []int `json:"requires,omitempty"`
	// The talents above it the game draws a line from (its ConnectedNodes).
	Connects []int `json:"connects,omitempty"`
	// The specs that learn it with the spec, at rank 1, out of the class tree's points.
	Signature []int        `json:"signature,omitempty"`
	Ability   bool         `json:"ability,omitempty"`
	Ranks     []TalentRank `json:"ranks"`
}

type TalentRank struct {
	Spell   int            `json:"spell"`
	Text    string         `json:"text,omitempty"`
	Effects []TalentEffect `json:"effects,omitempty"`
}

// TalentEffect is what Masterwork counts of a talent's rank in its stat totals. The sim plays the
// talent's spells instead; these say what kind of talent it is.
type TalentEffect struct {
	Target  string  `json:"target"`
	Value   float64 `json:"value"`
	Percent bool    `json:"percent,omitempty"`
	// A percentage of the base value only (base stats and gear's, base health, gear's armor),
	// applied before points from other effects; other percentages apply to the total.
	Base bool `json:"base,omitempty"`
	// Points from another stat: Value percent of it. "intellectMana" is the mana Intellect gives.
	// "armor", "attackPower", "dodgeParryRating", "critSpellRating" and "blockRating" are totals, worked
	// out after the primary stats; "armorPenetrationRating" is the rating before any percentage of it.
	From string `json:"from,omitempty"`
	// A server script changes how it counts: "bodyBuilder" only counts while Strength is below
	// unbuffed Agility.
	Special string `json:"special,omitempty"`
	// Only with these weapons (bits 1 << weapon subclass).
	Weapons *uint32 `json:"weapons,omitempty"`
	// Only while a weapon of these (bits 1 << weapon subclass) is in either hand or the ranged slot: then
	// it counts in full.
	Held *uint32 `json:"held,omitempty"`
	// Only for spells of these schools of magic (2 Holy, 4 Fire... 126 all): spell power or crit kept out
	// of the general total.
	Schools int `json:"schools,omitempty"`
	// A proc's buff stacking this many times, at its most.
	Stacks int `json:"stacks,omitempty"`
	// Why it isn't always on: "active" (a buff cast), "proc", "form", or "school" for some schools only.
	NotCounted string `json:"notCounted,omitempty"`
	// A debuff on the target.
	Debuff bool `json:"debuff,omitempty"`
}

type RaceInfo struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	// Added to the class's base stats.
	Stats PrimaryStats `json:"stats"`
	// The race's passives that change stats, always on.
	Traits []RaceTrait `json:"traits,omitempty"`
}

type RaceTrait struct {
	Spell   int            `json:"spell"`
	Name    string         `json:"name"`
	Text    string         `json:"text,omitempty"`
	Effects []TalentEffect `json:"effects"`
	// Only these classes have it (bit 1 << (class - 1)); every class when nil.
	ClassMask *int64 `json:"classMask,omitempty"`
}

// ClassTraits are the race's stat passives that the class has.
func (r *RaceInfo) ClassTraits(classID int) []RaceTrait {
	var out []RaceTrait
	for _, t := range r.Traits {
		if t.ClassMask == nil || uint32(*t.ClassMask)&(1<<(classID-1)) != 0 {
			out = append(out, t)
		}
	}
	return out
}

// LoadData reads Spellbook's items.json, or files of the same shape holding parts of it: each
// file's keys replace those read before.
func LoadData(files ...io.Reader) (*Data, error) {
	var data Data
	for _, r := range files {
		if err := json.NewDecoder(r).Decode(&data); err != nil {
			return nil, fmt.Errorf("reading the game data: %w", err)
		}
	}
	data.itemsByID = map[int]*ItemData{}
	for _, item := range data.Items {
		data.itemsByID[item.ID] = item
	}
	data.enchantsByID = map[int]*EnchantData{}
	for _, e := range data.Enchants {
		data.enchantsByID[e.ID] = e
	}
	data.consumablesByID = map[int]*ConsumableData{}
	for _, c := range data.Consumables {
		data.consumablesByID[c.ID] = c
	}
	return &data, nil
}

// Item is the item with this ID; nil when the data has none.
func (d *Data) Item(id int) *ItemData {
	return d.itemsByID[id]
}

// Enchant is the enchant its spell applies; nil when the data has none.
func (d *Data) Enchant(id int) *EnchantData {
	return d.enchantsByID[id]
}

func (d *Data) Class(id int) *ClassInfo {
	for i := range d.Characters.Classes {
		if d.Characters.Classes[i].ID == id {
			return &d.Characters.Classes[i]
		}
	}
	return nil
}

func (d *Data) Race(id int) *RaceInfo {
	for i := range d.Characters.Races {
		if d.Characters.Races[i].ID == id {
			return &d.Characters.Races[i]
		}
	}
	return nil
}

func (c *ClassInfo) Spec(id int) *SpecInfo {
	for i := range c.Specs {
		if c.Specs[i].ID == id {
			return &c.Specs[i]
		}
	}
	return nil
}
