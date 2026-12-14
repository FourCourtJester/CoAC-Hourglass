package coac

import (
	"maps"
	"strings"
	"testing"
)

// Ported from Masterwork's src/planner/build.test.ts, talents.test.ts and consumables.test.ts: the
// parts of a share link Hourglass reads. Rolls stay as the game's IDs here (Masterwork turns them
// into suffixes), and weights and rolls by name aren't read.

func TestLinkGear(t *testing.T) {
	l := ParseLink("c=12&r=1&g=100+22844..300-1095+2606.........7")
	if l.ClassID != 12 || l.RaceID != 1 {
		t.Errorf("class and race: got %d, %d", l.ClassID, l.RaceID)
	}
	want := [len(GearSlots)]Item{}
	want[0] = Item{ID: 100, Enchant: 22844}
	want[2] = Item{ID: 300, Roll: 1095, Enchant: 2606}
	want[11] = Item{ID: 7}
	if l.Gear != want {
		t.Errorf("gear: got %v, want %v", l.Gear, want)
	}
	if GearSlots[11] != "finger2" {
		t.Errorf("slot 11 is %s", GearSlots[11])
	}
}

func TestLinkPlusReadsBackAsSpace(t *testing.T) {
	for _, text := range []string{"g=..300-1100 2606", "g=..300-1100+2606", "g=..300-1100%2B2606"} {
		if got := ParseLink(text).Gear[2]; got != (Item{ID: 300, Roll: 1100, Enchant: 2606}) {
			t.Errorf("%s: got %v", text, got)
		}
	}
}

func TestLinkName(t *testing.T) {
	if got := ParseLink("n=Grom%20%26%20Co&c=12").Name; got != "Grom & Co" {
		t.Errorf("got %q", got)
	}
	if got := ParseLink("n=" + strings.Repeat("x", 40)).Name; len(got) != NameMax {
		t.Errorf("long name: got %d characters", len(got))
	}
	if l := ParseLink("n=%20%20&c=12"); l.Name != "" || l.ClassID != 12 {
		t.Errorf("blank name: got %q, class %d", l.Name, l.ClassID)
	}
}

func TestLinkConsumables(t *testing.T) {
	cases := map[string][len(ConsumableSlots)]int{
		"c=12&g=100&k=13512...13931": {13512, 0, 0, 13931, 0, 0, 0},
		"k=..":                       {},
		"k=.9206..13931.20750":       {0, 9206, 0, 13931, 20750, 0, 0},
		"k=x.-3.1.5":                 {0, 0, 1, 5, 0, 0, 0},
		"k=":                         {},
		"k=....1041702..1041700":     {0, 0, 0, 0, 1041702, 0, 1041700},
	}
	for text, want := range cases {
		if got := ParseLink(text).Consumables; got != want {
			t.Errorf("%s: got %v, want %v", text, got, want)
		}
	}
}

func TestLinkIgnoresJunk(t *testing.T) {
	l := ParseLink("c=x&g=abc.0.300-999.7-+.12+x&x=bogus~of the Owl")
	want := [len(GearSlots)]Item{}
	want[2] = Item{ID: 300, Roll: 999}
	if l.ClassID != 0 || l.Gear != want {
		t.Errorf("got class %d, gear %v", l.ClassID, l.Gear)
	}
}

func TestLinkFromTheAddressBar(t *testing.T) {
	l := ParseLink("  https://fourcourtjester.github.io/CoAC-Masterwork/#/?c=31&r=6&s=58&v=7d4474de  ")
	if l.ClassID != 31 || l.RaceID != 6 || l.SpecID != 58 || l.DataVersion != "7d4474de" {
		t.Errorf("got %+v", l)
	}
}

func TestLinkTalents(t *testing.T) {
	cases := map[string]map[string]int{
		"1-2_5-1":          {"1": 2, "5": 1},
		"x-1_2-0_3-2":      {"3": 2},
		"x:1,2:0,3:2":      {"3": 2}, // Links from before the shorter format.
		"30-1_30d-1":       {"30": 1, "30d": 1},
		"30-1_30d-2_xd-1":  {"30": 1},
		"40-1_40b-1_40x-1": {"40": 1, "40b": 1},
		"1-6_2-1.5_3-":     {},
		"":                 {},
	}
	for text, want := range cases {
		if got := ParseTalents(text); !maps.Equal(got, want) {
			t.Errorf("%q: got %v, want %v", text, got, want)
		}
	}
	// Conditionals and debuffs are dropped from what the sim reads.
	l := ParseLink("t=30-1_30d-1_40-2_40b-1")
	if got := l.Ranks(); !maps.Equal(got, map[int]int{30: 1, 40: 2}) {
		t.Errorf("ranks: got %v", got)
	}
}

func TestSerializeWeights(t *testing.T) {
	got, err := SerializeWeights(map[string]float64{
		"hit": 1.5, "strength": 2.345678, "spirit": -0.2, "pvePower": 0, "crit": 0.00123456, "attackPower": 1000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := "str2.35_spi-0.2_ap1000_hit1.5_crit0.00123"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if _, err := SerializeWeights(map[string]float64{"hitMelee": 1}); err == nil {
		t.Errorf("a stat with no code should be refused")
	}
}

func TestReplaceWeights(t *testing.T) {
	cases := []struct {
		link    string
		weights map[string]float64
		want    string
	}{
		// Only w changes; the rest comes back character for character, dropped keys and all.
		{
			"https://fourcourtjester.github.io/CoAC-Masterwork/#/?n=Grom%20%26%20Co&c=31&g=1..3+2621&w=str2_hit1.5&t=31209-1_29233d-1&k=13510&zz=keep+me",
			map[string]float64{"strength": 1.25, "crit": 0.8, "pvePower": 0},
			"https://fourcourtjester.github.io/CoAC-Masterwork/#/?n=Grom%20%26%20Co&c=31&g=1..3+2621&w=str1.25_crit0.8&t=31209-1_29233d-1&k=13510&zz=keep+me",
		},
		// Masterwork's character ID (i) goes back first, as it came, beside the name and description.
		{"i=c_mx81k2-ab9&n=Ekawa&d=ZG%20set&c=31&s=58&g=1&w=str2&t=5-1", map[string]float64{"agility": 1}, "i=c_mx81k2-ab9&n=Ekawa&d=ZG%20set&c=31&s=58&g=1&w=agi1&t=5-1"},
		// The description (d) goes back to Masterwork as it came.
		{"n=Ekawa&d=ZG%20set%20%26%20more&c=31&s=58&g=1&t=5-1", map[string]float64{"strength": 1}, "n=Ekawa&d=ZG%20set%20%26%20more&c=31&s=58&g=1&w=str1&t=5-1"},
		// No w: it goes where Masterwork writes it, before t, k and x.
		{"c=31&g=1&t=5-1&k=7", map[string]float64{"strength": 1}, "c=31&g=1&w=str1&t=5-1&k=7"},
		{"c=31&g=1&k=7", map[string]float64{"strength": 1}, "c=31&g=1&w=str1&k=7"},
		{"c=31", map[string]float64{"strength": 1}, "c=31&w=str1"},
		{"#/?", map[string]float64{"strength": 1}, "#/?w=str1"},
		// No weights left: w is taken out.
		{"c=31&w=str2&t=5-1", map[string]float64{"pvePower": 0}, "c=31&t=5-1"},
		// A second w is taken out; Masterwork reads the first.
		{"w=str2&c=31&w=agi1", map[string]float64{"agility": 3}, "w=agi3&c=31"},
	}
	for _, c := range cases {
		got, err := ReplaceWeights(c.link, c.weights)
		if err != nil {
			t.Errorf("%s: %v", c.link, err)
		} else if got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.link, got, c.want)
		}
	}
	// What the link holds besides w reads the same after.
	before := ekawa
	after, _ := ReplaceWeights(before, map[string]float64{"hit": 2})
	a, b := ParseLink(before), ParseLink(after)
	if !strings.Contains(after, "&w=hit2&t=") {
		t.Errorf("w should go before t: %s", after)
	}
	if a.Gear != b.Gear || !maps.Equal(a.Talents, b.Talents) || a.Consumables != b.Consumables || a.Name != b.Name {
		t.Errorf("replacing weights changed the build: %s", after)
	}
}
