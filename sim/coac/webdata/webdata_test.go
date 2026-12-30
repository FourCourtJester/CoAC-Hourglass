package webdata_test

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/coactest"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The web sim reads a Masterwork link with only the data it carries, and gets the same Ekawa as the
// tests' fixtures do.
func TestLinkOnly(t *testing.T) {
	sim.RegisterAll()
	webdata.Load()
	data, _ := coac.SimData()
	fixtures, _ := coactest.EkawaData(t)
	if data.DataVersion != fixtures.DataVersion {
		t.Fatalf("the web data is %s, the fixtures %s: run tools/coac_webdata.py and tools/coac_fixtures.py on the same Spellbook", data.DataVersion, fixtures.DataVersion)
	}

	player := &proto.Player{
		Name:  "Primal Ekawa",
		Race:  proto.Race_RaceDraenei,
		Class: proto.Class_ClassPrimalist,
		Spec:  &proto.Player_Grovekeeper{Grovekeeper: &proto.Grovekeeper{Options: &proto.Grovekeeper_Options{}}},
		Coac:  &proto.CoacPlayer{Link: coactest.EkawaLink(t)},
	}
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 50, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	dps := result.RaidMetrics.Dps.Avg
	t.Logf("%.0f DPS", dps)
	if dps < 950 || dps > 1600 {
		t.Errorf("%.0f DPS: the default rotation does about 1,450", dps)
	}

	stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(player, nil, nil, nil)})
	if stats.ErrorResult != "" {
		t.Fatal(stats.ErrorResult)
	}
}

// The in-game addon's link (12/6) names the class and race and gives each enchant as its
// enchantment: Ekawa as she was in the 12/5 dummy log.
func TestImportAddonLink(t *testing.T) {
	webdata.Load()
	data, _ := coac.SimData()
	b, err := os.ReadFile("../testdata/ekawa_addon.link")
	if err != nil {
		t.Fatal(err)
	}
	imp, err := coac.ParseLink(strings.TrimSpace(string(b))).Player(data)
	if err != nil {
		t.Fatal(err)
	}
	p := imp.Player
	if p.ClassId != 31 || p.SpecId != 58 || p.RaceId != 1 {
		t.Errorf("character: got %v", p)
	}
	// Enchantment 927 is Greater Strength on bracers and gloves alike: each slot gets its own.
	want := map[int]int32{0: 0, 4: 13941, 5: 13939, 6: 20013, 9: 20023, 14: 20034, 15: 23799}
	for slot, enchant := range want {
		if p.Gear[slot].Enchant != enchant {
			t.Errorf("%s enchant: got %d, want %d", coac.GearSlots[slot], p.Gear[slot].Enchant, enchant)
		}
	}
	if g := p.Gear[0]; g.Id != 102353 || g.Roll != 1367 {
		t.Errorf("head: got %v", g)
	}
	for _, id := range []int32{11134, 9733} { // Neptulon's Wrath, Douse
		if p.Talents[id] != 1 {
			t.Errorf("talent %d: got rank %d", id, p.Talents[id])
		}
	}
}

// The addon link's sheet, unbuffed, as Masterwork's dev branch shows it (0e0b970), which matches
// the game on every stat (checked 2026-12-07).
func TestAddonLinkSheet(t *testing.T) {
	webdata.Load()
	data, spells := coac.SimData()
	b, err := os.ReadFile("../testdata/ekawa_addon.link")
	if err != nil {
		t.Fatal(err)
	}
	c, err := data.Character(coac.ParseLink(strings.TrimSpace(string(b))), spells)
	if err != nil {
		t.Fatal(err)
	}
	s := c.Sheet
	for _, ch := range []struct {
		name      string
		got, want float64
		places    float64 // shown to this many decimals
	}{
		{"strength", s.Primary.Strength, 350, 0},
		{"agility", s.Primary.Agility, 83, 0},
		{"stamina", s.Primary.Stamina, 257, 0},
		{"intellect", s.Primary.Intellect, 112, 0},
		{"spirit", s.Primary.Spirit, 72, 0},
		{"health", s.Health, 6573, 0},
		{"mana", s.Mana, 3224, 0},
		{"armor", s.Armor, 3658, 0},
		{"attack power", s.AttackPower, 752, 0},
		{"ranged attack power", s.RangedAttackPower, 145, 0},
		{"spell power", s.SpellPower, 17, 0},
		{"melee hit", s.MeleeHit, 12.6, 2},
		{"melee crit", s.MeleeCrit, 20.08, 2},
		{"melee haste", s.MeleeHaste, 5.28, 2},
		{"spell hit", s.SpellHit, 14.25, 2},
		{"spell crit", s.SpellCrit, 15.48, 2},
		{"expertise", s.Expertise, 6, 0},
		{"armor penetration", s.ArmorPenetration, 7.86, 2},
		{"PvE Power", s.PvePower, 495, 0},
		{"mana per 5 sec", s.ManaRegen, 31, 0},
		{"frost resistance", s.Resistances["frost"], 15, 0},
		{"shadow resistance", s.Resistances["shadow"], 9, 0},
	} {
		scale := math.Pow(10, ch.places)
		if math.Round(ch.got*scale) != math.Round(ch.want*scale) {
			t.Errorf("%s: %v, Masterwork shows %v", ch.name, ch.got, ch.want)
		}
	}
}

// A link's consumables count all fight, as Masterwork's planner counts them: a flask takes the
// place of both elixirs, an oil goes on the weapon in its slot. The Character tab lists each, with
// the talents' debuffs and conditionals the link switches on.
func TestConsumablesAndLoadout(t *testing.T) {
	sim.RegisterAll()
	webdata.Load()
	stats := func(link string) *proto.PlayerStats {
		player := &proto.Player{
			Name:  "Primal Ekawa",
			Class: proto.Class_ClassPrimalist,
			Spec:  &proto.Player_Grovekeeper{Grovekeeper: &proto.Grovekeeper{Options: &proto.Grovekeeper_Options{}}},
			Coac:  &proto.CoacPlayer{Link: link},
		}
		result := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(player, nil, nil, nil)})
		if result.ErrorResult != "" {
			t.Fatal(result.ErrorResult)
		}
		return result.RaidStats.Parties[0].Players[0]
	}
	link := coactest.EkawaLink(t)
	// Flask of Mighty Power, Elixir of Greater Agility, Elixir of the Sages, no food, Wizard Oil.
	plain, fed := stats(link), stats(link+"&k=6010.9187.13447.0.20750")
	gain := func(s proto.Stat) float64 {
		return fed.FinalStats.Stats[s] - plain.FinalStats.Stats[s]
	}
	if g := gain(proto.Stat_StatSpellPower); g < 24 {
		t.Errorf("Wizard Oil adds %.1f spell power, want 24 at least", g)
	}
	if g := gain(proto.Stat_StatAttackPower); g < 70 {
		t.Errorf("the flask adds %.1f attack power, want 70 at least", g)
	}
	if g := gain(proto.Stat_StatAgility); g != 0 {
		t.Errorf("the flask's place-taken elixir adds %.1f Agility", g)
	}

	byName := map[string]*proto.CoacLoadoutEntry{}
	for _, e := range fed.CoacLoadout {
		byName[e.Name] = e
		t.Logf("%s %s %d %s: %s", e.Kind, e.Slot, e.Id, e.Name, e.Note)
	}
	for name, want := range map[string]proto.CoacTalentStatus{
		"Flask of Mighty Power":     proto.CoacTalentStatus_CoacTalentModeled,
		"Wizard Oil":                proto.CoacTalentStatus_CoacTalentModeled,
		"Elixir of Greater Agility": proto.CoacTalentStatus_CoacTalentNoDamage,
		"Elixir of the Sages":       proto.CoacTalentStatus_CoacTalentNoDamage,
	} {
		e := byName[name]
		if e == nil || e.Kind != "consumable" || e.Status != want {
			t.Errorf("%s: %v, want a consumable %v", name, e, want)
		}
	}
	// The link's two enchants that have left the data are named, and an item and a food that were
	// never in it are listed by their IDs.
	odd := stats(strings.Replace(link, "&g=1519807.", "&g=999999.", 1) + "&k=0.0.0.999998")
	var missing []string
	for _, e := range odd.CoacLoadout {
		if e.Kind == "missing" {
			missing = append(missing, fmt.Sprintf("%s: %s", e.Slot, e.Name))
		} else if e.Id == 999998 {
			t.Errorf("the missing food is listed twice: %v", e)
		}
	}
	if got, want := strings.Join(missing, ", "), "head: Item 999999, back: Enchant Cloak - Draconic Might, ranged: Radley's Scope, food: Consumable 999998"; got != want {
		t.Errorf("missing %q, want %q", got, want)
	}

	debuffs := 0
	for _, e := range fed.CoacLoadout {
		if e.Kind == "debuff" {
			debuffs++
			if e.Id != 29233 || e.Spell == 0 || e.Status == proto.CoacTalentStatus_CoacTalentUnknown {
				t.Errorf("the link's debuff: %v", e)
			}
		}
	}
	if debuffs != 1 {
		t.Errorf("%d debuffs listed, want the link's one (29233d)", debuffs)
	}

	// A school's spell power isn't in the sim.
	fire := stats(link + "&k=0.6373")
	if g := fire.FinalStats.Stats[proto.Stat_StatSpellPower] - plain.FinalStats.Stats[proto.Stat_StatSpellPower]; g != 0 {
		t.Errorf("Elixir of Firepower adds %.1f spell power to every school", g)
	}
	if e := fire.CoacLoadout[len(fire.CoacLoadout)-1]; e.Name != "Elixir of Firepower" || e.Status != proto.CoacTalentStatus_CoacTalentNotYet {
		t.Errorf("Elixir of Firepower: %v, want not in the sim yet", e)
	}
}
