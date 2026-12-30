package coac

import (
	"fmt"
	"strings"
	"testing"
)

// What the link names that the data doesn't have is listed first, a coming phase's by its name.
func TestMissingGear(t *testing.T) {
	c := &Character{
		GearProblems: []GearProblem{
			{"neck", GearUnknownItem, 1},
			{"head", GearUnknownItem, 2},
			{"legs", GearUnknownEnchant, 1},
			{"back", GearUnknownRoll, 3},
			{"feet", GearMissingRoll, 0},
			{"feet", GearEnchantDoesNotFit, 4},
		},
		Consumables: []ConsumableUse{{Item: &ConsumableData{ID: 5}, Slot: "food", Dropped: notInData}},
	}
	list := func() string {
		var out []string
		for _, e := range c.Loadout(nil, nil) {
			if e.Kind != "missing" {
				t.Errorf("%v listed as %s", e, e.Kind)
			}
			out = append(out, fmt.Sprintf("%s: %s", e.Slot, e.Name))
		}
		return strings.Join(out, ", ")
	}
	if got, want := list(), "neck: Item 1, head: Item 2, legs: Enchant 1, back: Random stats 3, food: Consumable 5"; got != want {
		t.Errorf("without a preview: %q, want %q", got, want)
	}
	c.preview = &GearNames{Name: "Zul'Gurub", Items: map[int]string{1: "Rage of Mugamba"}, Consumables: map[int]string{5: "Mageblood Elixir"}}
	c.removed = &GearNames{Items: map[int]string{1: "not this one", 2: "Old Hat"}}
	if got, want := list(), "neck: Rage of Mugamba, head: Old Hat, legs: Enchant 1, back: Random stats 3, food: Mageblood Elixir"; got != want {
		t.Errorf("with a preview: %q, want %q", got, want)
	}
	for i, want := range []string{"Not out yet: from the Zul'Gurub preview.", "No longer in the game data.", "Not in the game data."} {
		if note := c.Loadout(nil, nil)[i].Note; note != want {
			t.Errorf("note %d: %q, want %q", i, note, want)
		}
	}
}
