package coac

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

func TestEkawaSimGear(t *testing.T) {
	data, spells := ekawaData(t)
	gear, _ := data.Equip(ParseLink(ekawa).Gear)
	sg, err := data.SimGear(gear, spells)
	if err != nil {
		t.Fatal(err)
	}

	// Everything the gear adds, as Gear adds it up, in the sim's stats.
	g := data.Gear(gear, spells)
	want, err := ItemStats(g.Stats, g.Armor, g.Resistances)
	if err != nil {
		t.Fatal(err)
	}
	got := sg.Equipment.Stats().Add(sg.SetStats)
	for s := range got {
		if !near(got[s], want[s]) {
			t.Errorf("%s: got %v, want %v", stats.Stat(s).StatName(), got[s], want[s])
		}
	}
	if sg.SetStats[stats.MeleeHit] != 10 || sg.SetStats[stats.MeleeCrit] != 28 {
		t.Errorf("set 489's bonuses: %v", sg.SetStats)
	}
	if len(sg.Spells) != len(g.Spells) {
		t.Errorf("spells: got %v, want %v", sg.Spells, g.Spells)
	}

	mh, oh, ranged := sg.Equipment.MainHand(), sg.Equipment.OffHand(), sg.Equipment.Ranged()
	if mh.ID != 248442 || oh.ID != 248442 {
		t.Fatalf("hands: %d, %d", mh.ID, oh.ID)
	}
	if mh.WeaponType != proto.WeaponType_WeaponTypeAxe || mh.HandType != proto.HandType_HandTypeOneHand ||
		mh.SwingSpeed != 1.4 || !near(mh.WeaponDamageMin, 47.2708) || !near(mh.WeaponDamageMax, 74.2492) {
		t.Errorf("Hedgecutter: %+v", *mh)
	}
	if ranged.Type != proto.ItemType_ItemTypeRanged || ranged.RangedWeaponType != proto.RangedWeaponType_RangedWeaponTypeBow || ranged.SwingSpeed != 3.1 {
		t.Errorf("Amber Messenger: %+v", *ranged)
	}
	if head := sg.Equipment.Head(); head.ArmorType != proto.ArmorType_ArmorTypePlate || head.Type != proto.ItemType_ItemTypeHead {
		t.Errorf("head: %+v", *head)
	}
	if mh.Enchant.EffectID == 0 {
		t.Error("the main hand's enchant is missing")
	}
}
