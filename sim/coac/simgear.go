package coac

import (
	"fmt"
	"sort"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The gear as the sim wears it. The sim's item database is keyed by item ID, but a CoAC item's
// stats depend on its roll, so the gear is built straight into core.Equipment from Masterwork's
// data and never goes through the database: two characters can wear one item with different rolls.

// SimGear is the gear in the sim's terms.
type SimGear struct {
	Equipment core.Equipment
	// Set bonuses that are only stats. The sim adds them to the character.
	SetStats stats.Stats
	// Spells the gear adds that aren't stats, for the sim to play: procs, on-use effects, an
	// enchant's chance on hit.
	Spells []GearSpell
}

var gearSlotToSim = map[string]proto.ItemSlot{
	"head": proto.ItemSlot_ItemSlotHead, "neck": proto.ItemSlot_ItemSlotNeck,
	"shoulder": proto.ItemSlot_ItemSlotShoulder, "back": proto.ItemSlot_ItemSlotBack,
	"chest": proto.ItemSlot_ItemSlotChest, "wrist": proto.ItemSlot_ItemSlotWrist,
	"hands": proto.ItemSlot_ItemSlotHands, "waist": proto.ItemSlot_ItemSlotWaist,
	"legs": proto.ItemSlot_ItemSlotLegs, "feet": proto.ItemSlot_ItemSlotFeet,
	"finger1": proto.ItemSlot_ItemSlotFinger1, "finger2": proto.ItemSlot_ItemSlotFinger2,
	"trinket1": proto.ItemSlot_ItemSlotTrinket1, "trinket2": proto.ItemSlot_ItemSlotTrinket2,
	"mainHand": proto.ItemSlot_ItemSlotMainHand, "offHand": proto.ItemSlot_ItemSlotOffHand,
	"ranged": proto.ItemSlot_ItemSlotRanged,
}

// The game's inventory types (InventoryType in ItemTemplate.h) as the sim's item types.
var inventoryTypeToSim = map[int]proto.ItemType{
	1: proto.ItemType_ItemTypeHead, 2: proto.ItemType_ItemTypeNeck, 3: proto.ItemType_ItemTypeShoulder,
	5: proto.ItemType_ItemTypeChest, 20: proto.ItemType_ItemTypeChest, // robe
	6: proto.ItemType_ItemTypeWaist, 7: proto.ItemType_ItemTypeLegs, 8: proto.ItemType_ItemTypeFeet,
	9: proto.ItemType_ItemTypeWrist, 10: proto.ItemType_ItemTypeHands, 11: proto.ItemType_ItemTypeFinger,
	12: proto.ItemType_ItemTypeTrinket, 16: proto.ItemType_ItemTypeBack,
	13: proto.ItemType_ItemTypeWeapon, 14: proto.ItemType_ItemTypeWeapon, 17: proto.ItemType_ItemTypeWeapon,
	21: proto.ItemType_ItemTypeWeapon, 22: proto.ItemType_ItemTypeWeapon, 23: proto.ItemType_ItemTypeWeapon,
	15: proto.ItemType_ItemTypeRanged, 25: proto.ItemType_ItemTypeRanged, 26: proto.ItemType_ItemTypeRanged,
	28: proto.ItemType_ItemTypeRanged,
}

var inventoryTypeToHand = map[int]proto.HandType{
	13: proto.HandType_HandTypeOneHand, 17: proto.HandType_HandTypeTwoHand,
	21: proto.HandType_HandTypeMainHand, 22: proto.HandType_HandTypeOffHand,
	14: proto.HandType_HandTypeOffHand, 23: proto.HandType_HandTypeOffHand,
}

// Weapon subclasses (ItemSubclassWeapon) held in a hand.
var weaponSubclassToSim = map[int]proto.WeaponType{
	0: proto.WeaponType_WeaponTypeAxe, 1: proto.WeaponType_WeaponTypeAxe,
	4: proto.WeaponType_WeaponTypeMace, 5: proto.WeaponType_WeaponTypeMace,
	6: proto.WeaponType_WeaponTypePolearm, 7: proto.WeaponType_WeaponTypeSword,
	8: proto.WeaponType_WeaponTypeSword, 10: proto.WeaponType_WeaponTypeStaff,
	13: proto.WeaponType_WeaponTypeFist, 15: proto.WeaponType_WeaponTypeDagger,
}

// Ranged weapon subclasses, and relics (armor subclasses 7 to 10).
var rangedSubclassToSim = map[int]proto.RangedWeaponType{
	2: proto.RangedWeaponType_RangedWeaponTypeBow, 3: proto.RangedWeaponType_RangedWeaponTypeGun,
	16: proto.RangedWeaponType_RangedWeaponTypeThrown, 18: proto.RangedWeaponType_RangedWeaponTypeCrossbow,
	19: proto.RangedWeaponType_RangedWeaponTypeWand,
}
var relicSubclassToSim = map[int]proto.RangedWeaponType{
	7: proto.RangedWeaponType_RangedWeaponTypeLibram, 8: proto.RangedWeaponType_RangedWeaponTypeIdol,
	9: proto.RangedWeaponType_RangedWeaponTypeTotem, 10: proto.RangedWeaponType_RangedWeaponTypeSigil,
}

// Armor subclasses 1 to 4 are cloth, leather, mail and plate, as the sim numbers them.
const (
	armorSubclassShield = 6
	inventoryTypeShield = 14
	inventoryTypeHeld   = 23
	inventoryTypeRelic  = 28
)

// simItem is the item's kind in the sim's terms: type, armor, weapon and hand.
func simItem(item *ItemData) core.Item {
	out := core.Item{
		ID:      int32(item.ID),
		Name:    item.Name,
		Type:    inventoryTypeToSim[item.InventoryType],
		Quality: proto.ItemQuality(item.Quality),
	}
	switch {
	case item.InventoryType == inventoryTypeShield:
		out.WeaponType = proto.WeaponType_WeaponTypeShield
	case item.InventoryType == inventoryTypeHeld:
		out.WeaponType = proto.WeaponType_WeaponTypeOffHand
	case item.InventoryType == inventoryTypeRelic:
		out.RangedWeaponType = relicSubclassToSim[item.Subclass]
	case item.Class == itemClassArmor && item.Subclass >= 1 && item.Subclass <= 4:
		out.ArmorType = proto.ArmorType(item.Subclass)
	case item.Class == itemClassWeapon && out.Type == proto.ItemType_ItemTypeRanged:
		out.RangedWeaponType = rangedSubclassToSim[item.Subclass]
	case item.Class == itemClassWeapon:
		out.WeaponType = weaponSubclassToSim[item.Subclass]
	}
	out.HandType = inventoryTypeToHand[item.InventoryType]
	// The sim's weapon swings one school; a weapon's extra damage lines are added to it.
	for _, d := range item.Damage {
		out.WeaponDamageMin += d.Min
		out.WeaponDamageMax += d.Max
	}
	out.SwingSpeed = float64(item.Delay) / 1000
	return out
}

// statsFrom turns Masterwork stats into the sim's.
func statsFrom(where string, itemStats, resistances map[string]float64, armor float64) (stats.Stats, error) {
	s, err := ItemStats(itemStats, armor, resistances)
	if err != nil {
		return s, fmt.Errorf("%s: %w", where, err)
	}
	return s, nil
}

// SimGear builds the gear for the sim: each item with its roll and its equip spells that are only
// stats folded into its stats, and its enchant. Spells reads the equip spells, as for Gear.
func (d *Data) SimGear(gear []Equipped, spells *SpellData) (*SimGear, error) {
	out := &SimGear{}
	for _, e := range gear {
		slot, ok := gearSlotToSim[e.Slot]
		if !ok {
			return nil, fmt.Errorf("unknown gear slot %q", e.Slot)
		}
		item := simItem(e.Item)

		// The item, its roll and their equip spells, added up as Gear does.
		t := &GearTotals{Stats: map[string]float64{}, Resistances: map[string]float64{}}
		t.add(e.Item.Stats, e.Item.Resistances, e.Item.Armor)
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
		var err error
		if item.Stats, err = statsFrom(e.Slot, t.Stats, t.Resistances, t.Armor); err != nil {
			return nil, err
		}
		item.Stats[stats.BlockValue] += e.Item.Block
		out.Spells = append(out.Spells, t.Spells...)

		if e.Enchant != nil {
			es, err := statsFrom(e.Slot+" enchant", e.Enchant.Stats, e.Enchant.Resistances, e.Enchant.Armor)
			if err != nil {
				return nil, err
			}
			item.Enchant = core.Enchant{EffectID: int32(e.Enchant.ID), Stats: es}
			for _, s := range e.Enchant.Spells {
				out.Spells = append(out.Spells, enchantSpell(e, s))
			}
		}
		out.Equipment[slot] = item
	}

	// Set bonuses.
	pieces := SetPieces(gear)
	sets := make([]int, 0, len(pieces))
	for id := range pieces {
		sets = append(sets, id)
	}
	sort.Ints(sets)
	t := &GearTotals{Stats: map[string]float64{}, Resistances: map[string]float64{}}
	for _, id := range sets {
		if set := d.ItemSets[id]; set != nil {
			for _, b := range set.Bonuses {
				if b.Pieces <= pieces[id] {
					t.equipSpell(spells, fmt.Sprintf("set %d (%d)", id, b.Pieces), b.Spell)
				}
			}
		}
	}
	setStats, err := statsFrom("set bonuses", t.Stats, t.Resistances, t.Armor)
	if err != nil {
		return nil, err
	}
	out.SetStats = setStats
	out.Spells = append(out.Spells, t.Spells...)
	return out, nil
}
