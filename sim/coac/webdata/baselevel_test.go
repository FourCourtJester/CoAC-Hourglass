package webdata_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// A spell whose base level is above its spell level counts the caster's levels from the base one: the
// Pyromancer's Incinerator, of spell level 20 and base level 30, gives 45 spell penetration at 60, as the
// server's own runs measured, and not 50.
func TestLevelsCountFromTheBaseLevel(t *testing.T) {
	webdata.Load()
	_, spells := coac.SimData()
	incinerator := spells.Spell(807510)
	if got := incinerator.ValueAt(incinerator.Effects()[0], 60); got != -45 {
		t.Errorf("Incinerator takes %g off the target's resistance, want -45", got)
	}
}
