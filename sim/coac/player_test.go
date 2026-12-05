package coac

import (
	"maps"
	"slices"
	"testing"
)

// The illustrative Tauren Grovekeeper of docs/masterwork-import.md.
const thornleaf = "https://fourcourtjester.github.io/CoAC-Masterwork/#/?n=Thornleaf&c=31&r=6&s=58" +
	"&g=19372.19377..19436-1095+2621&t=31209-1_30968-1_11243-1_29233-1_29233d-1&k=13510...724&w=str2_hit1.5"

func TestImportGrovekeeper(t *testing.T) {
	data := loadPrimalist(t)
	imp, err := ParseLink(thornleaf).Player(data)
	if err != nil {
		t.Fatal(err)
	}
	p := imp.Player
	if p.Name != "Thornleaf" || p.ClassId != 31 || p.SpecId != 58 || p.RaceId != 6 {
		t.Errorf("character: got %v", p)
	}
	if len(p.Gear) != len(GearSlots) {
		t.Fatalf("gear: %d slots", len(p.Gear))
	}
	if p.Gear[0].Id != 19372 || p.Gear[1].Id != 19377 || p.Gear[2].Id != 0 {
		t.Errorf("gear: got %v", p.Gear[:3])
	}
	if g := p.Gear[3]; g.Id != 19436 || g.Roll != 1095 || g.Enchant != 2621 {
		t.Errorf("back: got %v", g)
	}
	if !slices.Equal(p.Consumables, []int32{13510, 0, 0, 724, 0, 0}) {
		t.Errorf("consumables: got %v", p.Consumables)
	}
	// What the link buys, the signature (Stone Grip), the spec passive (Grove Training) and the
	// track pick (Grovekeeper's Presence); Earthmother's Precision's debuff switch is dropped.
	want := map[int32]int32{31209: 1, 30968: 1, 29233: 1, 30633: 1, 4060: 1, 11243: 1}
	if !maps.Equal(p.Talents, want) {
		t.Errorf("talents: got %v, want %v", p.Talents, want)
	}
	// The example buys rows it hasn't unlocked: imported all the same, with what it breaks.
	var broken []string
	for _, problem := range imp.Problems {
		if problem.Kind == ProblemUnlock {
			broken = append(broken, problem.Talent.Name)
		}
	}
	if !slices.Equal(broken, []string{"Earthmother's Precision", "Thorns"}) {
		t.Errorf("problems: %v", imp.Problems)
	}
	if imp.DataMismatch {
		t.Errorf("a link without v= can't mismatch")
	}
}

func TestImportFlaskOverElixirs(t *testing.T) {
	imp, err := ParseLink("c=31&r=6&s=58&k=13510.9206.9088.724").Player(loadPrimalist(t))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(imp.Player.Consumables, []int32{13510, 0, 0, 724, 0, 0}) {
		t.Errorf("got %v", imp.Player.Consumables)
	}
}

func TestImportTrackPick(t *testing.T) {
	data := loadPrimalist(t)
	// Both options of the level 20 tier: the first in the data (Grovekeeper's Presence) counts.
	imp, err := ParseLink("c=31&r=6&s=58&t=6243-1_11243-1_11163-1_11163b-1").Player(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := imp.Player.Talents[6243]; ok || imp.Player.Talents[11243] != 1 {
		t.Errorf("level 20 tier: got %v", imp.Player.Talents)
	}
	// Flourishing Growth switched on in Masterwork is picked: the link holds 11163-1 with its b.
	if imp.Player.Talents[11163] != 1 {
		t.Errorf("level 40 tier: got %v", imp.Player.Talents)
	}
	// A b key alone picks nothing, as in Masterwork.
	imp, _ = ParseLink("c=31&r=6&s=58&t=11163b-1").Player(data)
	if _, ok := imp.Player.Talents[11163]; ok {
		t.Errorf("a b key alone: got %v", imp.Player.Talents)
	}
}

func TestImportChecksClassSpecRace(t *testing.T) {
	data := loadPrimalist(t)
	for _, link := range []string{"c=30&r=6&s=58", "c=31&r=6&s=59x", "c=31&r=6&s=1", "c=31&r=9&s=58", "c=31&s=58"} {
		if _, err := ParseLink(link).Player(data); err == nil {
			t.Errorf("%s should be refused", link)
		}
	}
}

func TestImportDataVersion(t *testing.T) {
	data := loadPrimalist(t)
	for link, mismatch := range map[string]bool{
		"c=31&r=6&s=58&v=ac842f3e": false,
		"c=31&r=6&s=58&v=0123abcd": true,
		"c=31&r=6&s=58":            false,
	} {
		imp, err := ParseLink(link).Player(data)
		if err != nil {
			t.Fatal(err)
		}
		if imp.DataMismatch != mismatch {
			t.Errorf("%s: mismatch %v", link, imp.DataMismatch)
		}
	}
}
