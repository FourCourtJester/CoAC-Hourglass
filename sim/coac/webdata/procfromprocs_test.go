package webdata_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// Triggered hits roll Spark of Infernus, Dive's Manual and Stormwitch Staff, whose auras keep
// SPELL_ATTR3_CAN_PROC_FROM_PROCS, but not Ancient Whetstone, which the server takes it off
// (AscensionWorldforgedItemProcs.cpp, live-2026-12-19.2).
func TestTriggeredHitsRollItemProcs(t *testing.T) {
	webdata.Load()
	_, spells := coac.SimData()
	for id, want := range map[int]bool{201007: true, 312227: true, 304075: true, 303052: true, 201174: false} {
		r := coac.NewProcRule(spells.Spell(id), spells)
		if got := r.Attributes&coac.ProcAttrTriggeredCanProc != 0; got != want {
			t.Errorf("%d (%s): triggered hits proc it %v, want %v", id, spells.Spell(id).SpellName, got, want)
		}
	}
}
