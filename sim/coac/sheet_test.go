package coac

import (
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

// Ekawa's character from Spellbook's data (testdata, cut by tools/coac_fixtures.py).
func ekawaData(t *testing.T) (*Data, *SpellData) {
	t.Helper()
	var files []*os.File
	for _, name := range []string{"testdata/primalist.json", "testdata/ekawa_items.json", "testdata/ekawa_spells.json"} {
		f, err := os.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		files = append(files, f)
	}
	data, err := LoadData(files[0], files[1])
	if err != nil {
		t.Fatal(err)
	}
	spells, err := LoadSpells(files[2])
	if err != nil {
		t.Fatal(err)
	}
	return data, spells
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-3 }

func TestEkawaGear(t *testing.T) {
	data, spells := ekawaData(t)
	gear, problems := data.Equip(ParseLink(ekawa).Gear)
	if len(gear) != 17 {
		t.Fatalf("got %d items", len(gear))
	}
	// Two of her enchants have left the data (no recipe for them in the game): Draconic Might and
	// Radley's Scope. The link still loads without them.
	if want := []GearProblem{{"back", GearUnknownEnchant, 31153}, {"ranged", GearUnknownEnchant, 992452}}; !reflect.DeepEqual(problems, want) {
		t.Fatalf("problems %v, want %v", problems, want)
	}
	// Three Black Dragonscale pieces: the 1154xxx items name set 489, which lists the classic IDs.
	if got := SetPieces(gear)[489]; got != 3 {
		t.Errorf("set 489: %d pieces", got)
	}
	g := data.Gear(gear, spells)
	if got := g.SetBonuses[489]; len(got) != 2 || got[0] != 39510 || got[1] != 39509 {
		t.Errorf("set bonuses: %v", got)
	}
	want := map[string]float64{
		// Items, three rolls "of Critical Might" (+5 Strength, +4 crit rating) and the enchants:
		// chest +4 all stats, bracers +9, off hand +15.
		"strength": 157, "agility": 44, "stamina": 143, "intellect": 4, "spirit": 4,
		// The set's +10 hit and +28 crit rating.
		"hitRating": 57, "critRating": 156,
		"expertiseRating": 60, "hasteRating": 24, "armorPenetrationRating": 5,
		"attackPower": 221, "spellPower": 11, "manaRegen": 6, "pvePower": 495, "pvpPower": 18,
	}
	for k, v := range want {
		if g.Stats[k] != v {
			t.Errorf("%s: got %v, want %v", k, g.Stats[k], v)
		}
	}
	if len(g.Stats) != len(want) {
		t.Errorf("stats: got %v", g.Stats)
	}
	if g.Armor != 3186 || g.Resistances["fire"] != 10 {
		t.Errorf("armor %v, resistances %v", g.Armor, g.Resistances)
	}
	// What the sim plays: the neck's slow, the trinket's use, Crusader.
	var sources []string
	for _, s := range g.Spells {
		sources = append(sources, s.Source)
	}
	if got := strings.Join(sources, ","); got != "neck,trinket2,mainHand enchant,mainHand enchant" {
		t.Errorf("spells from %s", got)
	}
	// Without spells, the set bonuses are left to the sim.
	if g := data.Gear(gear, nil); g.Stats["hitRating"] != 47 || len(g.Spells) != 6 {
		t.Errorf("without spells: hit rating %v, %d spells", g.Stats["hitRating"], len(g.Spells))
	}
}

func TestEkawaSheet(t *testing.T) {
	data, spells := ekawaData(t)
	c, err := data.Character(ParseLink(ekawa), spells)
	if err != nil {
		t.Fatal(err)
	}
	s := c.Sheet
	// The class's level-60 base (ascension_class_stats), the race's stats and the class's adjustment
	// for the race (raceStats), then gear, × 1.1 Focus × 1.1 Ancient Power for Strength: Strength
	// (89 base + 1 Draenei + 3 adjustment + 157 gear) × 1.21.
	if s.Primary != (PrimaryStats{Strength: 302, Agility: 115, Stamina: 260, Intellect: 99, Spirit: 68}) {
		t.Errorf("primary: %+v", s.Primary)
	}
	checks := []struct {
		name      string
		got, want float64
	}{
		// (3697 + 20 + 240 × 10) × 1.08 Stone Cold.
		{"health", s.Health, 6606},
		// 1824 + 20 + 79 × 15.
		{"mana", s.Mana, 3029},
		{"armor", s.Armor, 3186 + 115*2},
		// As a druid out of form: Strength × 2 - 20, plus gear's.
		{"attack power", s.AttackPower, 302*2 - 20 + 221},
		{"ranged attack power", s.RangedAttackPower, 115 - 10 + 221},
		{"spell power", s.SpellPower, 11},
		// 3.0685 + 115 × 0.053445, 156 / 14 rating, 3 Keen Senses.
		{"melee crit", s.MeleeCrit, 3.0685 + 115*0.053445 + 156.0/14 + 3},
		{"spell crit", s.SpellCrit, 1.5539 + 99*0.0121 + 156.0/14 + 3},
		// 57 / 10 rating, 6 Ancient Power, 1 Grovekeeper's Presence, 1 Heroic Presence.
		{"melee hit", s.MeleeHit, 5.7 + 8},
		{"spell hit", s.SpellHit, 57.0/8 + 8},
		{"melee haste", s.MeleeHaste, ((1+24/7.6923/100)*1.03 - 1) * 100},
		{"spell haste", s.SpellHaste, ((1+24.0/10/100)*1.03 - 1) * 100},
		{"expertise", s.Expertise, 24},
		{"armor penetration", s.ArmorPenetration, 5 / 3.8182},
		{"mana regen", s.ManaRegen, math.Sqrt(99)*68*0.00825*5 + 6},
		{"mana regen casting", s.ManaRegenCasting, 6},
		{"PvE Power", s.PvePower, 495},
		{"main hand DPS", s.MainHandDPS, (47.2708 + 74.2492) / 2 / 1.4},
	}
	for _, c := range checks {
		if !near(c.got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestGearProblems(t *testing.T) {
	data, _ := ekawaData(t)
	var gear [len(GearSlots)]Item
	gear[0] = Item{ID: 1519807, Enchant: 20010} // A bracer enchant on a helm.
	gear[1] = Item{ID: 999999}
	gear[2] = Item{ID: 1154734}                 // Rolls, and none given.
	gear[4] = Item{ID: 1154707, Roll: 1}        // Not one of its rolls.
	gear[6] = Item{ID: 292333, Enchant: 225080} // An enchant since taken out.
	gear[9] = Item{ID: 261198, Roll: 15272}     // Rolls nothing.
	equipped, problems := data.Equip(gear)
	if len(equipped) != 5 {
		t.Errorf("equipped %d", len(equipped))
	}
	want := []GearProblem{
		{"head", GearEnchantDoesNotFit, 20010},
		{"neck", GearUnknownItem, 999999},
		{"shoulder", GearMissingRoll, 0},
		{"chest", GearUnknownRoll, 1},
		{"hands", GearUnknownEnchant, 225080},
		{"feet", GearUnknownRoll, 15272},
	}
	if len(problems) != len(want) {
		t.Fatalf("problems: %v", problems)
	}
	for i := range want {
		if problems[i] != want[i] {
			t.Errorf("problem %d: got %v, want %v", i, problems[i], want[i])
		}
	}
}

func TestRatingStats(t *testing.T) {
	cases := map[int]string{
		224:          "hitRating",
		1792:         "critRating",
		1 << 5:       "hitMeleeRating",
		1<<5 | 1<<7:  "hitMeleeRating,hitSpellRating",
		1 << 23:      "expertiseRating",
		7<<17 | 1<<2: "hasteRating,dodgeRating",
	}
	for mask, want := range cases {
		if got := strings.Join(RatingStats(mask), ","); got != want {
			t.Errorf("%d: got %s, want %s", mask, got, want)
		}
	}
}

// Class buffs switched on in the link (`<spell>s`) count on the sheet, with Ekawa's talents' boosts:
// Bountiful Boons (6298) at rank 2 makes Primal Instinct's 232 attack power 278 and Boon of the
// Bear's 10% attack power 12%.
func TestEkawaClassBuffs(t *testing.T) {
	data, spells := ekawaData(t)
	plain, err := data.Character(ParseLink(ekawa), spells)
	if err != nil {
		t.Fatal(err)
	}
	c, err := data.Character(ParseLink(ekawa+"_800197s-1_500939s-1_500943s-1"), spells)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, b := range c.ClassBuffs {
		names = append(names, b.Name)
	}
	// Boon of the Hawk shares the Boons' group, so Boon of the Bear, before it in the data, counts.
	if len(names) != 2 || names[0] != "Boon of the Bear" || names[1] != "Primal Instinct" {
		t.Errorf("class buffs %v, want Boon of the Bear and Primal Instinct", names)
	}
	// Boon of the Hawk, on its own: its 14% multiplies Environmentalist's 3% and the rating's 2.4%.
	hawk, err := data.Character(ParseLink(ekawa+"_500943s-1"), spells)
	if err != nil {
		t.Fatal(err)
	}
	if want := (1.024*1.03*1.14 - 1) * 100; !near(hawk.Sheet.SpellHaste, want) {
		t.Errorf("spell haste with Boon of the Hawk %v, want %v", hawk.Sheet.SpellHaste, want)
	}
	t.Logf("attack power %.1f -> %.1f; melee haste %.2f -> %.2f", plain.Sheet.AttackPower, c.Sheet.AttackPower,
		plain.Sheet.MeleeHaste, c.Sheet.MeleeHaste)
}

func TestHasteFactor(t *testing.T) {
	// 10% and 10% make 21%; a 20% slow lengthens casts by 20%.
	if got := HasteFactor(10) * HasteFactor(10); !near(got, 1.21) {
		t.Errorf("10%% and 10%% haste: %v, want 1.21", got)
	}
	if got := HasteFactor(-20); !near(got, 1/1.2) {
		t.Errorf("a 20%% slow: %v, want 1/1.2", got)
	}
}
