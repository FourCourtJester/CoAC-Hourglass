package webdata_test

import (
	"os"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

const specMapDoc = "../../../docs/spec-map.md"

// The specs with class code, and how far along each is. The rest play on the generic player. Each
// class sets its own in specstatus_<class>_test.go, so no two classes edit the same line.
var specStatus = map[int]string{}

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
