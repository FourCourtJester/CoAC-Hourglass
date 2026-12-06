package coac

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"
)

// Primalist's rows from the server source at the live tag Masterwork built from (live-2026-12-05.2, 3d83ca2), by
// tools/coac_server_tables.py.
func primalistServer(t *testing.T) *SpellData {
	t.Helper()
	b, err := os.ReadFile("testdata/primalist_server.json")
	if err != nil {
		t.Fatal(err)
	}
	d := &SpellData{}
	if err := json.Unmarshal(b, &d.Server); err != nil {
		t.Fatal(err)
	}
	return d
}

// Masterwork's export carries the server's rows as they are.
func TestExportHasTheServerRows(t *testing.T) {
	got, want := loadGrovekeeperSpells(t).Server, primalistServer(t).Server
	if !reflect.DeepEqual(got.ClassSpells, want.ClassSpells) {
		t.Error("class spells differ")
	}
	if !reflect.DeepEqual(got.Progression, want.Progression) {
		t.Error("progression differs")
	}
	if !reflect.DeepEqual(got.Resources, want.Resources) {
		t.Errorf("resources differ:\n%+v\n%+v", got.Resources, want.Resources)
	}
	// Every class spell and rank is in the export.
	spells := loadGrovekeeperSpells(t)
	for _, r := range want.Progression {
		if spells.Spell(r.SpellID) == nil {
			t.Errorf("no spell %d", r.SpellID)
		}
	}
	for _, r := range want.ClassSpells {
		if spells.Spell(r.SpellID) == nil {
			t.Errorf("no spell %d", r.SpellID)
		}
	}
}

func TestPrimalistClassSpells(t *testing.T) {
	d := primalistServer(t)
	if n := len(d.Server.ClassSpells); n != 42 {
		t.Errorf("%d class spells, want 42", n)
	}
	if n := len(d.Server.Progression); n != 150 {
		t.Errorf("%d ranks, want 150", n)
	}

	at1 := d.ClassSpellsAt(31, 1)
	if !slices.Contains(at1, 500402) || len(at1) != 11 {
		t.Errorf("level 1: %v", at1)
	}
	at60 := d.ClassSpellsAt(31, 60)
	if len(at60) != 42 {
		t.Errorf("level 60: %d spells", len(at60))
	}
	// Geode Barrage at its rank 8 from level 60, not its rank 9 (68).
	if !slices.Contains(at60, 502776) || slices.Contains(at60, 500402) || slices.Contains(at60, 502777) {
		t.Errorf("Geode Barrage at 60: %v", at60)
	}

	for _, c := range []struct{ spell, level, want int }{
		{805462, 58, 572878}, // Seismic Wave, a talent: rank 7 from 58
		{805462, 57, 572877},
		{805462, 21, 805462}, // the talent's own spell before its first rank
		{572874, 60, 572878}, // named by a lower rank
		{500402, 5, 500402},
		{500402, 6, 502769},
		{6603, 60, 6603}, // Auto Attack has no ranks
	} {
		if got := d.RankAt(31, c.spell, c.level); got != c.want {
			t.Errorf("RankAt(%d, level %d) = %d, want %d", c.spell, c.level, got, c.want)
		}
	}
}

func TestPrimalistResources(t *testing.T) {
	d := primalistServer(t)
	disp := d.ResourceDisplay(31)
	if disp == nil || disp.SpellID != 680441 || disp.DisplayMaximum != 15 || disp.Name != "Earthshaping" {
		t.Fatalf("display: %+v", disp)
	}
	// Every rank of Geode Barrage builds a stack of Earthshaping, with the level 10 passive (92149).
	for _, id := range []int{500402, 502769, 502776} {
		gains := d.ResourceGains(31, id)
		if len(gains) != 1 {
			t.Fatalf("%d: %v", id, gains)
		}
		g := gains[0]
		if g.ResourceSpellID != 680441 || g.Amount != 1 || g.Mutation != "AuraStacks" ||
			g.Event != ResourceGainCast || g.RequiredAuraSpellID != 92149 || g.ChancePercent != 100 {
			t.Errorf("%d: %+v", id, g)
		}
	}
	// Ranks 2 and up of 803981 build two.
	if g := d.ResourceGains(31, 503260); len(g) != 1 || g[0].Amount != 2 {
		t.Errorf("503260: %v", g)
	}
	if c := d.ResourceCosts(31, 502776); len(c) != 0 {
		t.Errorf("Primalist spends no Earthshaping by rule: %v", c)
	}
}
