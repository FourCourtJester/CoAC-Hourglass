package coac

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// ItemData is an item as Masterwork's items.json has it (Item in src/data/schema.ts), less what a
// sim doesn't read: sources, icons, tags.
type ItemData struct {
	ID            int                `json:"id"`
	Name          string             `json:"name"`
	Quality       int                `json:"quality"`
	ItemLevel     int                `json:"itemLevel"`
	InventoryType int                `json:"inventoryType"`
	Class         int                `json:"class"`
	Subclass      int                `json:"subclass"`
	Stats         map[string]float64 `json:"stats"`
	Armor         float64            `json:"armor,omitempty"`
	// A shield's block value.
	Block       float64            `json:"block,omitempty"`
	Resistances map[string]float64 `json:"resistances,omitempty"`
	// The item set it counts for: the item's own, whatever items the set lists.
	ItemSet       int               `json:"itemSet,omitempty"`
	RandomEnchant *RandomEnchantRef `json:"randomEnchant,omitempty"`
	Spells        []ItemSpell       `json:"spells,omitempty"`
	Damage        []WeaponDamage    `json:"damage,omitempty"`
	// Weapon speed, in ms.
	Delay int `json:"delay,omitempty"`
}

// RandomEnchantRef is where an item's random rolls are: random properties (Kind "property", in
// Data.RandomEnchants) or random suffixes ("suffix", whose stats scale with Factor).
type RandomEnchantRef struct {
	Kind   string  `json:"kind"`
	Group  int     `json:"group"`
	Factor float64 `json:"factor,omitempty"`
}

// ItemSpell is a spell an item casts or applies.
type ItemSpell struct {
	ID      int `json:"id"`
	Trigger int `json:"trigger"`
	// How often a chance on hit procs.
	Proc *ProcRate `json:"proc,omitempty"`
	ItemCooldowns
}

// ItemCooldowns are an item spell's own cooldowns (the item's SpellCooldown, SpellCategory and
// SpellCategoryCooldown). The server takes them over the spell's when either cooldown is set;
// the database's -1, which Masterwork leaves out, is unset (nil here).
type ItemCooldowns struct {
	// In ms.
	Cooldown *int `json:"cooldown,omitempty"`
	Category int  `json:"category,omitempty"`
	// In ms, shared by the uses of the category.
	CategoryCooldown *int `json:"categoryCooldown,omitempty"`
}

// ProcRate is how often the server casts a proc (Masterwork's ProcRate): one of PPM (procs per
// minute, by the weapon's speed), Chance (percent per hit) or Weapon (the server's normalized
// weapon chance: main hand speed × 1.8%, off hand × 1.6%).
type ProcRate struct {
	PPM    float64 `json:"ppm,omitempty"`
	Chance float64 `json:"chance,omitempty"`
	Weapon bool    `json:"weapon,omitempty"`
	// Time after a proc before it can proc again, in ms.
	Cooldown int `json:"cooldown,omitempty"`
}

// How an item's spell is triggered (ItemSpelltriggerType).
const (
	ItemSpellOnUse       = 0
	ItemSpellOnEquip     = 1
	ItemSpellChanceOnHit = 2
)

type WeaponDamage struct {
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
	School int     `json:"school"`
}

const (
	itemClassWeapon = 2
	itemClassArmor  = 4

	subclassShield = 6
)

// Ranged weapons' inventory types: ranged, thrown, ranged right (wands, guns, crossbows), relic.
var rangedInventoryTypes = map[int]bool{15: true, 25: true, 26: true, 28: true}

// IsMeleeWeapon says whether it is a weapon held in a hand.
func (i *ItemData) IsMeleeWeapon() bool {
	return i.Class == itemClassWeapon && !rangedInventoryTypes[i.InventoryType]
}

// DPS is the weapon's damage per second: its average damage over its speed (Masterwork's dps).
func (i *ItemData) DPS() float64 {
	if len(i.Damage) == 0 || i.Delay == 0 {
		return 0
	}
	sum := 0.0
	for _, d := range i.Damage {
		sum += (d.Min + d.Max) / 2
	}
	return sum / (float64(i.Delay) / 1000)
}

// EnchantData is an enchant a player puts on gear (Masterwork's Enchant), by the spell that
// applies it.
type EnchantData struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	// The game's enchantment (SpellItemEnchantment) it applies.
	Enchantment int `json:"enchantment,omitempty"`
	// The enchantment's own text ("+9 Strength").
	Text              string             `json:"text"`
	ItemClass         int                `json:"itemClass"`
	SubclassMask      int64              `json:"subclassMask,omitempty"`
	InventoryTypeMask int64              `json:"inventoryTypeMask,omitempty"`
	Stats             map[string]float64 `json:"stats"`
	Armor             float64            `json:"armor,omitempty"`
	Resistances       map[string]float64 `json:"resistances,omitempty"`
	// Spells it adds that aren't stats: a chance on hit (Crusader), a use.
	Spells []int `json:"spells,omitempty"`
	// It does more than its stats; the rest is in Spells or only in its text.
	Partial bool `json:"partial,omitempty"`
	// How often each of Spells procs, by spell ID, for those that are a chance on hit.
	Procs map[string]ProcRate `json:"procs,omitempty"`
}

// Fits says whether the item can take the enchant (Masterwork's enchantFits).
func (e *EnchantData) Fits(item *ItemData) bool {
	if e.ItemClass != item.Class {
		return false
	}
	if e.SubclassMask != 0 && e.SubclassMask&(1<<item.Subclass) == 0 {
		return false
	}
	if e.InventoryTypeMask != 0 && e.InventoryTypeMask&(1<<item.InventoryType) == 0 {
		return false
	}
	return true
}

// EnchantmentData is one of the game's enchantments (SpellItemEnchantment): a roll applies some.
type EnchantmentData struct {
	Text        string             `json:"text"`
	Stats       map[string]float64 `json:"stats,omitempty"`
	Resistances map[string]float64 `json:"resistances,omitempty"`
	// Equip spells it applies.
	Spells []int `json:"spells,omitempty"`
}

// RandomEnchantOption is one roll of a random enchant group.
type RandomEnchantOption struct {
	// The game's ID for the roll: what a link's roll is.
	ID           int     `json:"id,omitempty"`
	Suffix       string  `json:"suffix"`
	Chance       float64 `json:"chance"`
	Enchantments []int   `json:"enchantments"`
	// Random suffixes only: each enchantment's share of the item's suffix factor, out of 10000.
	Allocation []int `json:"allocation,omitempty"`
}

type ItemSetData struct {
	Name string `json:"name"`
	// The items the game's set lists. The server counts an item for the set its own ItemSet names,
	// listed here or not.
	Items   []int      `json:"items"`
	Bonuses []SetBonus `json:"bonuses"`
}

// SetBonus is a spell the set grants once Pieces of its items are worn.
type SetBonus struct {
	Pieces int `json:"pieces"`
	Spell  int `json:"spell"`
}

// Equipped is a gear slot as worn: the item, its roll and its enchant, each nil for none.
type Equipped struct {
	Slot    string
	Item    *ItemData
	Roll    *RandomEnchantOption
	Enchant *EnchantData
}

type GearProblemKind int

const (
	// The data has no item with the link's ID: the slot is left empty.
	GearUnknownItem GearProblemKind = iota
	// The item can't roll the link's roll: the item is worn without it.
	GearUnknownRoll
	// The item rolls random stats and the link names none: it is worn without any.
	GearMissingRoll
	// The roll is a random suffix, whose stats scale with the item: not read yet.
	GearSuffixRoll
	// The data has no enchant with the link's ID (an enchant since taken out): left off.
	GearUnknownEnchant
	// The enchant doesn't go on the item: left off, as Masterwork does.
	GearEnchantDoesNotFit
)

// GearProblem is a part of the link's gear the import leaves out.
type GearProblem struct {
	Slot string
	Kind GearProblemKind
	// The item, roll or enchant ID.
	ID int
}

func (p GearProblem) String() string {
	switch p.Kind {
	case GearUnknownItem:
		return fmt.Sprintf("%s: no item %d in the data", p.Slot, p.ID)
	case GearUnknownRoll:
		return fmt.Sprintf("%s: the item has no roll %d", p.Slot, p.ID)
	case GearMissingRoll:
		return fmt.Sprintf("%s: the item rolls random stats and the link has none for it", p.Slot)
	case GearSuffixRoll:
		return fmt.Sprintf("%s: roll %d is a random suffix, not read yet", p.Slot, p.ID)
	case GearUnknownEnchant:
		return fmt.Sprintf("%s: no enchant %d in the data", p.Slot, p.ID)
	case GearEnchantDoesNotFit:
		return fmt.Sprintf("%s: enchant %d doesn't go on the item", p.Slot, p.ID)
	}
	return fmt.Sprintf("%s: problem %d with %d", p.Slot, p.Kind, p.ID)
}

// Equip looks up a link's gear in the data, slot by slot, in GearSlots order. What it can't find
// or that doesn't fit is left out and listed.
func (d *Data) Equip(gear [len(GearSlots)]Item) ([]Equipped, []GearProblem) {
	var out []Equipped
	var problems []GearProblem
	for i, slot := range GearSlots {
		g := gear[i]
		if g.ID == 0 {
			continue
		}
		item := d.Item(g.ID)
		if item == nil {
			problems = append(problems, GearProblem{slot, GearUnknownItem, g.ID})
			continue
		}
		e := Equipped{Slot: slot, Item: item}
		if r := item.RandomEnchant; r != nil {
			switch {
			case g.Roll == 0:
				problems = append(problems, GearProblem{slot, GearMissingRoll, 0})
			case r.Kind != "property":
				problems = append(problems, GearProblem{slot, GearSuffixRoll, g.Roll})
			default:
				for k, option := range d.RandomEnchants[r.Group] {
					if option.ID == g.Roll {
						e.Roll = &d.RandomEnchants[r.Group][k]
						break
					}
				}
				if e.Roll == nil {
					problems = append(problems, GearProblem{slot, GearUnknownRoll, g.Roll})
				}
			}
		} else if g.Roll != 0 {
			problems = append(problems, GearProblem{slot, GearUnknownRoll, g.Roll})
		}
		if g.Enchant != 0 {
			switch enchant := d.Enchant(g.Enchant); {
			case enchant == nil:
				problems = append(problems, GearProblem{slot, GearUnknownEnchant, g.Enchant})
			case !enchant.Fits(item):
				problems = append(problems, GearProblem{slot, GearEnchantDoesNotFit, g.Enchant})
			default:
				e.Enchant = enchant
			}
		}
		out = append(out, e)
	}
	return out, problems
}

// SetPieces counts the worn items of each set, by the set each item names, as the server does
// (AddItemsSetItem): an item counts for its own ItemSet even when the set's list has other IDs.
func SetPieces(gear []Equipped) map[int]int {
	out := map[int]int{}
	for _, e := range gear {
		if e.Item.ItemSet != 0 {
			out[e.Item.ItemSet]++
		}
	}
	return out
}

// GearSpell is a spell the gear casts or applies that isn't read as stats: the sim plays it.
type GearSpell struct {
	// Where it's from: "trinket1", "trinket1 enchant", "set 489 (2)".
	Source string
	Spell  int
	// ItemSpell*: on equip for set bonuses and a roll's spells. EnchantSpell for an enchant's:
	// a chance on hit (Crusader) or an equip spell doing more than stats.
	Trigger int
	// The gear slot, empty for a set bonus.
	Slot string
	// How often it procs, for a chance on hit.
	Proc *ProcRate
	// An item spell's own cooldowns.
	ItemCooldowns
}

// EnchantSpell is the Trigger of an enchant's spell.
const EnchantSpell = -1

// GearTotals is what the gear adds, in Masterwork's stat keys.
type GearTotals struct {
	Stats       map[string]float64
	Armor       float64
	Block       float64
	Resistances map[string]float64
	// Set bonuses active, by set: the bonus spells granted.
	SetBonuses map[int][]int
	// Spells the gear adds that aren't stats.
	Spells []GearSpell
}

func (t *GearTotals) add(stats, resistances map[string]float64, armor float64) {
	for k, v := range stats {
		t.Stats[k] += v
	}
	for k, v := range resistances {
		t.Resistances[k] += v
	}
	t.Armor += armor
}

// Adds an equip spell: as stats when every effect is one, else to the spells the sim plays.
func (t *GearTotals) equipSpell(spells *SpellData, source string, id int) {
	if spells != nil {
		if sp := spells.Spell(id); sp != nil {
			if es, ok := EquipSpellStats(sp); ok {
				t.add(es.Stats, es.Resistances, es.Armor)
				return
			}
		}
	}
	t.Spells = append(t.Spells, GearSpell{Source: source, Spell: id, Trigger: ItemSpellOnEquip, Slot: slotOf(source)})
}

// Gear adds up the gear: items, rolls, enchants and set bonuses. Equip spells that are only stats
// (a set's +10 hit rating) count as stats, read from spells; without spells, or for a spell
// spells doesn't have, they are listed with the rest.
func (d *Data) Gear(gear []Equipped, spells *SpellData) *GearTotals {
	t := &GearTotals{Stats: map[string]float64{}, Resistances: map[string]float64{}, SetBonuses: map[int][]int{}}
	for _, e := range gear {
		t.add(e.Item.Stats, e.Item.Resistances, e.Item.Armor)
		t.Block += e.Item.Block
		for _, s := range e.Item.Spells {
			if s.Trigger == ItemSpellOnEquip {
				t.equipSpell(spells, e.Slot, s.ID)
			} else {
				t.Spells = append(t.Spells, GearSpell{Source: e.Slot, Spell: s.ID, Trigger: s.Trigger, Slot: e.Slot, Proc: s.Proc,
					ItemCooldowns: s.ItemCooldowns})
			}
		}
		if e.Roll != nil {
			for _, id := range e.Roll.Enchantments {
				if ench := d.Enchantments[id]; ench != nil {
					t.add(ench.Stats, ench.Resistances, 0)
					for _, s := range ench.Spells {
						t.equipSpell(spells, e.Slot+" roll", s)
					}
				}
			}
		}
		if e.Enchant != nil {
			t.add(e.Enchant.Stats, e.Enchant.Resistances, e.Enchant.Armor)
			for _, s := range e.Enchant.Spells {
				t.Spells = append(t.Spells, enchantSpell(e, s))
			}
		}
	}
	pieces := SetPieces(gear)
	sets := make([]int, 0, len(pieces))
	for id := range pieces {
		sets = append(sets, id)
	}
	sort.Ints(sets)
	for _, id := range sets {
		set := d.ItemSets[id]
		if set == nil {
			continue
		}
		for _, b := range set.Bonuses {
			if b.Pieces <= pieces[id] {
				t.SetBonuses[id] = append(t.SetBonuses[id], b.Spell)
				t.equipSpell(spells, fmt.Sprintf("set %d (%d)", id, b.Pieces), b.Spell)
			}
		}
	}
	for k, v := range t.Stats {
		if v == 0 {
			delete(t.Stats, k)
		}
	}
	return t
}

// The slot a source names: "mainHand enchant" is the main hand's; a set bonus has none.
func slotOf(source string) string {
	slot, _, _ := strings.Cut(source, " ")
	if _, ok := gearSlotToSim[slot]; ok {
		return slot
	}
	return ""
}

// enchantSpell is one of an enchant's spells, with its proc rate.
func enchantSpell(e Equipped, id int) GearSpell {
	gs := GearSpell{Source: e.Slot + " enchant", Spell: id, Trigger: EnchantSpell, Slot: e.Slot}
	if rate, ok := e.Enchant.Procs[strconv.Itoa(id)]; ok {
		gs.Proc = &rate
	}
	return gs
}
