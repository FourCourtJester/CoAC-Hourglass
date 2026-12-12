package webdata_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strconv"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// The site's blank characters (web/src/data/blankTalents.json) have every talent of their spec, as
// coac.FullTalents gives it from the web data. After tools/coac_webdata.py, write the file again:
//
//	UPDATE=1 go test --tags=with_db ./coac/webdata -run TestBlankTalents
const blankTalentsFile = "../../../web/src/data/blankTalents.json"

func TestBlankTalents(t *testing.T) {
	webdata.Load()
	data, _ := coac.SimData()
	out := map[string]string{}
	for i := range data.Characters.Classes {
		cls := &data.Characters.Classes[i]
		for _, spec := range cls.Specs {
			if talents := coac.FullTalents(cls, spec.ID); talents != "" {
				out[strconv.Itoa(spec.ID)] = talents
			}
		}
	}
	want, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	if os.Getenv("UPDATE") != "" {
		if err := os.WriteFile(blankTalentsFile, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if got, _ := os.ReadFile(blankTalentsFile); !bytes.Equal(got, want) {
		t.Fatalf("%s is out of date with the web data: run UPDATE=1 go test --tags=with_db ./coac/webdata -run TestBlankTalents", blankTalentsFile)
	}
}
