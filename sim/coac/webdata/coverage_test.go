package webdata_test

import (
	"flag"
	"os"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

var update = flag.Bool("update", false, "rewrite docs/rotation-coverage.md")

const coverageDoc = "../../../docs/rotation-coverage.md"

// docs/rotation-coverage.md is every spec's rotation rules against the web data. It fails when the
// data changes the report: rerun with -update and read the diff.
func TestRotationCoverage(t *testing.T) {
	webdata.Load()
	data, spells := coac.SimData()
	got := coac.CoverageReport(spells.Coverage(data), data.DataVersion)
	if *update {
		if err := os.WriteFile(coverageDoc, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(coverageDoc)
	if err != nil {
		t.Fatalf("%v: run go test ./sim/coac/webdata -run TestRotationCoverage -update", err)
	}
	if string(want) != got {
		t.Errorf("%s is out of date: run go test ./sim/coac/webdata -run TestRotationCoverage -update", coverageDoc)
	}
}
