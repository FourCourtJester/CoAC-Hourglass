package webdata_test

import (
	"os"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

const specMapDoc = "../../../docs/spec-map.md"

// The specs with class code, and how far along each is. The rest play on the generic player.
var specStatus = map[int]string{
	58:  "**live**",   // Grovekeeper
	14:  "**alpha**",  // Maelstrom
	43:  "**alpha**",  // Moon Priest
	44:  "**alpha**",  // Sentinel
	45:  "**alpha**",  // Warden
	100: "**alpha**",  // Moon Guard
	59:  "**alpha**",  // Wildwalker
	60:  "class only", // Mountain King
	95:  "class only", // Geomancy
}

// docs/spec-map.md is what every spec needs of the sim. It fails when the data changes the map:
// rerun with -update and read the diff.
func TestSpecMap(t *testing.T) {
	webdata.Load()
	data, spells := coac.SimData()
	got := coac.SpecMapReport(spells.SpecMap(data), specStatus, data.DataVersion)
	if *update {
		if err := os.WriteFile(specMapDoc, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(specMapDoc)
	if err != nil {
		t.Fatalf("%v: run go test ./coac/webdata -run TestSpecMap -update", err)
	}
	if string(want) != got {
		t.Errorf("%s is out of date: run go test ./coac/webdata -run TestSpecMap -update", specMapDoc)
	}
}
