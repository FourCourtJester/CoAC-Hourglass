package coac

import "testing"

// A coating goes on the ranged weapon only when it names ranged weapons, as Masterwork's
// consumableFits: an oil for any weapon stays off it.
func TestRangedCoating(t *testing.T) {
	bows := uint32(1<<2 | 1<<3 | 1<<18)
	toxin := &ConsumableData{ID: 9, Name: "Toxin", Kind: "weapon", Weapons: &bows}
	oil := &ConsumableData{ID: 10, Name: "Oil", Kind: "weapon"}
	d := &Data{consumablesByID: map[int]*ConsumableData{9: toxin, 10: oil}}
	weapon := func(slot string, subclass int) Equipped {
		return Equipped{Slot: slot, Item: &ItemData{Class: itemClassWeapon, Subclass: subclass}}
	}
	ids := func(mainHand, ranged int) []int {
		out := make([]int, len(ConsumableSlots))
		out[4], out[6] = mainHand, ranged
		return out
	}
	dropped := func(uses []ConsumableUse) map[string]string {
		out := map[string]string{}
		for _, u := range uses {
			out[u.Slot+" "+u.Item.Name] = u.Dropped
		}
		return out
	}
	bow, wand := weapon("ranged", 2), weapon("ranged", 19)
	sword := weapon("mainHand", 7)

	got := dropped(d.UseConsumables(ids(10, 9), 1, []Equipped{sword, bow}))
	if got["mainHand Oil"] != "" || got["ranged Toxin"] != "" {
		t.Errorf("an oil on the sword and a toxin on the bow: %v", got)
	}
	if got := dropped(d.UseConsumables(ids(0, 10), 1, []Equipped{bow})); got["ranged Oil"] == "" {
		t.Errorf("an oil for any weapon counts on the bow: %v", got)
	}
	if got := dropped(d.UseConsumables(ids(0, 9), 1, []Equipped{wand})); got["ranged Toxin"] == "" {
		t.Errorf("a bow toxin counts on a wand: %v", got)
	}
	if got := dropped(d.UseConsumables(ids(0, 9), 1, nil)); got["ranged Toxin"] == "" {
		t.Errorf("a toxin counts with no ranged weapon: %v", got)
	}
}
