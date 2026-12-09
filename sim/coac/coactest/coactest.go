// Package coactest loads the CoAC test character, Primal Ekawa (a Draenei Grovekeeper), and the
// slice of Masterwork's data it needs (sim/coac/testdata, cut by tools/coac_fixtures.py), for the
// sim's tests.
package coactest

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
)

func testdata(name string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "testdata", name)
}

// EkawaLink is Primal Ekawa's Masterwork link.
func EkawaLink(t testing.TB) string {
	t.Helper()
	b, err := os.ReadFile(testdata("ekawa.link"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

// EkawaData is the Primalist class, Ekawa's items and their spells, and the Primalist's own spells
// (grovekeeper_spells.json) with them.
func EkawaData(t testing.TB) (*coac.Data, *coac.SpellData) {
	t.Helper()
	open := func(name string) *os.File {
		f, err := os.Open(testdata(name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}
	data, err := coac.LoadData(open("primalist.json"), open("ekawa_items.json"))
	if err != nil {
		t.Fatal(err)
	}
	spells, err := coac.LoadSpells(open("ekawa_spells.json"))
	if err != nil {
		t.Fatal(err)
	}
	class, err := coac.LoadSpells(open("grovekeeper_spells.json"))
	if err != nil {
		t.Fatal(err)
	}
	spells.Merge(class)
	return data, spells
}

// Ekawa is Ekawa imported, with the data it was read against.
func Ekawa(t testing.TB) (*coac.Import, *coac.Data, *coac.SpellData) {
	t.Helper()
	data, spells := EkawaData(t)
	imported, err := coac.ParseLink(EkawaLink(t)).Player(data)
	if err != nil {
		t.Fatal(err)
	}
	return imported, data, spells
}
