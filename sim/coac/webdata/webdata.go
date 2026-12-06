// Package webdata is the cut of Masterwork's data the web sim carries, written by
// tools/coac_webdata.py. Load hands it to coac.UseData.
package webdata

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"fmt"
	"io"
	"sync"

	"github.com/wowsims/wotlk/sim/coac"
)

//go:embed items.json.gz
var itemsGz []byte

//go:embed spells.json.gz
var spellsGz []byte

var (
	once   sync.Once
	data   *coac.Data
	spells *coac.SpellData
)

// Load makes the embedded data the sim's (coac.UseData). Only the first call reads it; every call
// hands it over again, so it wins over data an earlier coac.UseData set, test fixtures included.
func Load() {
	once.Do(func() {
		var err error
		if data, err = coac.LoadData(gunzip(itemsGz)); err != nil {
			panic(fmt.Sprintf("webdata: %v", err))
		}
		if spells, err = coac.LoadSpells(gunzip(spellsGz)); err != nil {
			panic(fmt.Sprintf("webdata: %v", err))
		}
	})
	coac.UseData(data, spells)
}

func gunzip(b []byte) io.Reader {
	r, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		panic(fmt.Sprintf("webdata: %v", err))
	}
	return r
}
