package coac

// Consumables as Masterwork's planner keeps them (consumables.ts): a flask or a battle and a
// guardian elixir, one food, and an oil or stone on each weapon, the ranged one too, as the server
// stacks them. Their stats are up all fight, counted on the sheet under Consumables.

// ConsumableData is a consumable item whose buff changes stats while it lasts (Masterwork's
// Consumable).
type ConsumableData struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Quality int    `json:"quality"`
	Icon    string `json:"icon,omitempty"`
	// "flask", "battleElixir", "guardianElixir", "food" or "weapon".
	Kind string `json:"kind"`
	// The game's text for what it does.
	Text    string         `json:"text"`
	Effects []TalentEffect `json:"effects"`
	// Weapon oils and stones: the weapons they go on (bits 1 << weapon subclass); any when nil.
	Weapons *uint32 `json:"weapons,omitempty"`
	// Only these classes can use it (an allowableClass mask); any when nil.
	ClassMask *int64 `json:"classMask,omitempty"`
	// What a weapon's coating casts on a hit with it, by the spell, and how often.
	Procs map[int]CoatingProc `json:"procs,omitempty"`
}

// CoatingProc is how often a hit has a coating's spell go off, in percent.
type CoatingProc struct {
	Chance float64 `json:"chance"`
}

// Consumable is the consumable item with this ID; nil when the data has none.
func (d *Data) Consumable(id int) *ConsumableData {
	return d.consumablesByID[id]
}

// The source of consumables' effects in the stat breakdowns, as Masterwork shows them.
const SourceConsumables = "Consumables"

// The kind of consumable each slot takes, in ConsumableSlots' order.
var consumableSlotKinds = [len(ConsumableSlots)]string{"flask", "battleElixir", "guardianElixir", "food", "weapon", "weapon", "weapon"}

// ConsumableUse is a consumable a link puts in a slot: one that counts, or why it doesn't.
type ConsumableUse struct {
	Slot string
	Item *ConsumableData
	// Why it doesn't count; "" when it does.
	Dropped string
}

// notInData is why a consumable the data doesn't have is dropped.
const notInData = "Not in the game data"

// UseConsumables reads the consumables in their slots (item IDs, in ConsumableSlots' order; 0 for
// empty) for the class and its gear: those that count, as Masterwork's activeConsumables, and
// those that don't, with why.
func (d *Data) UseConsumables(ids []int, classID int, gear []Equipped) []ConsumableUse {
	var out []ConsumableUse
	flask := false
	for i, id := range ids {
		if i >= len(ConsumableSlots) || id == 0 {
			continue
		}
		slot := ConsumableSlots[i]
		c := d.Consumable(id)
		if c == nil {
			out = append(out, ConsumableUse{Slot: slot, Item: &ConsumableData{ID: id}, Dropped: notInData})
			continue
		}
		use := ConsumableUse{Slot: slot, Item: c}
		switch {
		case c.Kind != consumableSlotKinds[i]:
			use.Dropped = "It doesn't go in this slot"
		case c.ClassMask != nil && *c.ClassMask != 0 && *c.ClassMask != -1 && uint32(*c.ClassMask)&(1<<(classID-1)) == 0:
			use.Dropped = "The class can't use it"
		// The server procs a coating on the ranged weapon with ranged attacks, but only one that
		// names bows, guns or crossbows is meant for one (Masterwork's consumableFits).
		case c.Kind == "weapon" && slot == "ranged" && c.Weapons == nil:
			use.Dropped = "Only a coating that names ranged weapons goes there"
		case c.Kind == "weapon" && !fitsWeapon(c, equippedIn(gear, slot)):
			use.Dropped = "It doesn't go on the weapon there"
		}
		flask = flask || (slot == "flask" && use.Dropped == "")
		out = append(out, use)
	}
	// A link might hold both: the flask wins.
	if flask {
		for i := range out {
			if (out[i].Slot == "battle" || out[i].Slot == "guardian") && out[i].Dropped == "" {
				out[i].Dropped = "The flask takes the place of elixirs"
			}
		}
	}
	return out
}

func equippedIn(gear []Equipped, slot string) *ItemData {
	for _, g := range gear {
		if g.Slot == slot {
			return g.Item
		}
	}
	return nil
}

func fitsWeapon(c *ConsumableData, weapon *ItemData) bool {
	if weapon == nil || weapon.Class != itemClassWeapon {
		return false
	}
	return c.Weapons == nil || *c.Weapons&(1<<weapon.Subclass) != 0
}

// ConsumableEffects are what the consumables that count give, under Consumables. An effect the
// sheet doesn't count (a school's spell power) is left out.
func ConsumableEffects(uses []ConsumableUse) []SourcedEffect {
	var out []SourcedEffect
	for _, u := range uses {
		if u.Dropped != "" {
			continue
		}
		for _, e := range u.Item.Effects {
			if e.NotCounted == "" {
				out = append(out, SourcedEffect{e, SourceConsumables, 0})
			}
		}
	}
	return out
}
