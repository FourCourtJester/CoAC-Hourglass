package coac

import (
	"math"
	"testing"
)

// testSheet is the sheet of a character whose class gives nothing but Strength 100, Agility 50 and Intellect 40, with the
// gear's stats and the effects.
func testSheet(gear map[string]float64, armor float64, wielded Wielded, effects ...TalentEffect) *Sheet {
	cls := &ClassInfo{ID: 99, Base: ClassBase{PrimaryStats: PrimaryStats{Strength: 100, Agility: 50, Intellect: 40}}}
	var sourced []SourcedEffect
	for _, e := range effects {
		sourced = append(sourced, SourcedEffect{TalentEffect: e})
	}
	return ComputeSheet(cls, &RaceInfo{}, 60, &GearTotals{Stats: gear, Armor: armor}, wielded, sourced)
}

// Talents that take a share of a total read it once it's worked out, attack power from one in whole points.
func TestSheetSharesOfTotals(t *testing.T) {
	// Armor 1,000 and 100 from Agility; attack power 90 from Strength.
	s := testSheet(map[string]float64{}, 1000, Wielded{},
		TalentEffect{Target: "attackPower", From: "armor", Value: 2.1},
		TalentEffect{Target: "spellPower", From: "attackPower", Value: 50})
	if want := 90.0 + 23; s.AttackPower != want {
		t.Errorf("attack power %g with 2.1%% of 1,100 armor, want %g", s.AttackPower, want)
	}
	if s.SpellPower != 56 {
		t.Errorf("spell power %g from half of it, want 56", s.SpellPower)
	}

	// Dreadful's crit rating is in what Power of Yogg-Saron reads.
	s = testSheet(map[string]float64{"dodgeRating": 10, "parryRating": 5, "critSpellRating": 7}, 0, Wielded{},
		TalentEffect{Target: "critRating", From: "dodgeParryRating", Value: 100},
		TalentEffect{Target: "attackPower", From: "critSpellRating", Value: 250})
	if s.Other["critRating"] != 15 || s.AttackPower != 90+55 {
		t.Errorf("crit rating %g and attack power %g, want 15 and 145", s.Other["critRating"], s.AttackPower)
	}

	s = testSheet(map[string]float64{"blockRating": 30}, 0, Wielded{}, TalentEffect{Target: "strength", From: "blockRating", Value: 50})
	if s.Primary.Strength != 115 {
		t.Errorf("Strength %g with half of 30 block rating, want 115", s.Primary.Strength)
	}
}

// A percentage of the armor penetration rating raises the rating, a share of Strength's too; what reads the rating has it
// before that.
func TestSheetArmorPenetrationRating(t *testing.T) {
	s := testSheet(map[string]float64{"armorPenetrationRating": 190}, 0, Wielded{},
		TalentEffect{Target: "armorPenetrationRating", From: "strength", Value: 10},
		TalentEffect{Target: "armorPenetrationRating", Value: 10, Percent: true},
		TalentEffect{Target: "stamina", From: "armorPenetrationRating", Value: 100})
	if got := s.Other["armorPenetrationRating"]; math.Abs(got-220) > 1e-9 {
		t.Errorf("armor penetration rating %g, want a tenth over 190 and a tenth of 100 Strength, 220", got)
	}
	if s.Primary.Stamina != 200 {
		t.Errorf("Stamina %g, want the rating before the percentage, 200", s.Primary.Stamina)
	}
}

// Spell power and crit for some schools stay out of the totals.
func TestSheetSchools(t *testing.T) {
	s := testSheet(map[string]float64{"spellPower": 20}, 0, Wielded{},
		TalentEffect{Target: "spellPower", From: "agility", Value: 35, Schools: 2, NotCounted: "school"},
		TalentEffect{Target: "critSpell", Value: 3, Schools: 2 | 32})
	if s.SpellPower != 20 || s.Bonus["critSpell"] != 0 {
		t.Errorf("spell power %g and crit %g, want the gear's alone", s.SpellPower, s.Bonus["critSpell"])
	}
	if got := s.Schools["holy"]; got != (SchoolBonus{SpellPower: 17, SpellCrit: 3}) {
		t.Errorf("Holy spells get %+v", got)
	}
	if got := s.Schools["shadow"]; got != (SchoolBonus{SpellCrit: 3}) {
		t.Errorf("Shadow spells get %+v", got)
	}
}

// An effect that asks for a weapon to be held counts in full with one in any slot, and not at all without.
func TestSheetHeld(t *testing.T) {
	const sword, mace = 7, 4
	held := uint32(1 << sword)
	item := func(subclass int) *ItemData { return &ItemData{Class: itemClassWeapon, Subclass: subclass} }
	haste := TalentEffect{Target: "hasteMelee", Value: 10, Held: &held}
	for name, want := range map[string]struct {
		w     Wielded
		haste float64
	}{
		"a sword in the main hand": {Wielded{MainHand: item(sword)}, 10},
		"a sword in the off hand":  {Wielded{MainHand: item(mace), OffHand: item(sword)}, 10},
		"maces":                    {Wielded{MainHand: item(mace), OffHand: item(mace)}, 0},
	} {
		s := testSheet(nil, 0, want.w, haste)
		if math.Abs(s.Bonus["hasteMelee"]-want.haste) > 1e-9 {
			t.Errorf("%g%% haste with %s, want %g", s.Bonus["hasteMelee"], name, want.haste)
		}
		if unheld := len(s.Unheld) == 1; unheld != (want.haste == 0) {
			t.Errorf("with %s, %d bonuses aren't held", name, len(s.Unheld))
		}
	}

	penetration := testSheet(nil, 0, Wielded{}, TalentEffect{Target: "armorPenetration", Value: 8})
	if penetration.ArmorPenetration != 8 {
		t.Errorf("%g%% armor penetration, want 8", penetration.ArmorPenetration)
	}
}
