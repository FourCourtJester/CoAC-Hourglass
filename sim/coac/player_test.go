package coac

import (
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
)

// A real Draenei Grovekeeper, from Masterwork (2026-12-05): every class and spec point spent, by the
// rules. The sim's tests (sim/coac/coactest) read the same link.
var ekawa = func() string {
	b, err := os.ReadFile("testdata/ekawa.link")
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(b))
}()

func TestImportGrovekeeper(t *testing.T) {
	data := loadPrimalist(t)
	link := ParseLink(ekawa)
	imp, err := link.Player(data)
	if err != nil {
		t.Fatal(err)
	}
	p := imp.Player
	if p.Name != "Primal Ekawa" || p.ClassId != 31 || p.SpecId != 58 || p.RaceId != 11 {
		t.Errorf("character: got %v", p)
	}
	if len(p.Gear) != len(GearSlots) {
		t.Fatalf("gear: %d slots", len(p.Gear))
	}
	// Shoulders of Critical Might; a cloak with Draconic Might; gloves with Greater Agility;
	// Hedgecutter in each hand.
	if g := p.Gear[2]; g.Id != 1154734 || g.Roll != 15272 || g.Enchant != 0 {
		t.Errorf("shoulder: got %v", g)
	}
	if g := p.Gear[3]; g.Id != 1519802 || g.Roll != 0 || g.Enchant != 31153 {
		t.Errorf("back: got %v", g)
	}
	if g := p.Gear[6]; g.Id != 292333 || g.Enchant != 20012 {
		t.Errorf("hands: got %v", g)
	}
	if p.Gear[14].Id != 248442 || p.Gear[14].Enchant != 20034 || p.Gear[15].Id != 248442 || p.Gear[15].Enchant != 23799 {
		t.Errorf("weapons: got %v, %v", p.Gear[14], p.Gear[15])
	}
	if !slices.Equal(p.Consumables, []int32{0, 0, 0, 0, 0, 0, 0}) {
		t.Errorf("consumables: got %v", p.Consumables)
	}
	// Every rank the link buys, plus the signature (Stone Grip) and the spec passive (Grove
	// Training); Earthmother's Precision's debuff switch is dropped.
	want := map[int32]int32{30633: 1, 4060: 1}
	for id, rank := range link.Ranks() {
		want[int32(id)] = int32(rank)
	}
	if len(want) != 46 || !maps.Equal(p.Talents, want) {
		t.Errorf("talents: got %v, want %v", p.Talents, want)
	}
	tree := NewTalentTree(data.Class(31), 58, link.Ranks())
	if tree.Spent("class") != 26 || tree.Spent("spec") != 25 {
		t.Errorf("points: %d class, %d spec", tree.Spent("class"), tree.Spent("spec"))
	}
	if len(imp.Problems) != 0 {
		t.Errorf("problems: %v", imp.Problems)
	}
	if imp.DataMismatch {
		t.Errorf("a link without v= can't mismatch")
	}
}

func TestImportListsWhatABuildBreaks(t *testing.T) {
	// Thorns and Earthmother's Precision bought with nothing else: rows not unlocked, and no talent
	// leading to them.
	imp, err := ParseLink("c=31&r=6&s=58&t=30968-1_29233-1").Player(loadPrimalist(t))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, problem := range imp.Problems {
		got = append(got, problem.Kind+" "+problem.Talent.Name)
	}
	want := []string{"parent Earthmother's Precision", "unlock Earthmother's Precision", "parent Thorns", "unlock Thorns"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	// Imported all the same.
	if imp.Player.Talents[30968] != 1 || imp.Player.Talents[29233] != 1 {
		t.Errorf("talents: %v", imp.Player.Talents)
	}
}

// The link's consumables are kept as they are: the flask takes the place of both elixirs when the
// character is worked out (UseConsumables, tested in webdata).
func TestImportConsumables(t *testing.T) {
	imp, err := ParseLink("c=31&r=6&s=58&k=13510.9206.9088.724").Player(loadPrimalist(t))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(imp.Player.Consumables, []int32{13510, 9206, 9088, 724, 0, 0, 0}) {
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
		// The fixtures' own version, as a link from the same data names it.
		"c=31&r=6&s=58&v=" + data.DataVersion[:8]: false,
		"c=31&r=6&s=58&v=0123abcd":                true,
		"c=31&r=6&s=58":                           false,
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
