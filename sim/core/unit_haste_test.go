package core

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core/stats"
)

// Haste rating that's a share of another stat speeds casts from the start of the fight, as haste
// rating from gear does, not only once something else changes the unit's haste.
func TestHasteFromAnotherStatCountsFromTheStart(t *testing.T) {
	unit := &Unit{
		Env:                   &Environment{},
		PseudoStats:           stats.NewPseudoStats(),
		StatDependencyManager: stats.NewStatDependencyManager(),
	}
	unit.AddStats(stats.Stats{stats.Spirit: 500, stats.SpellHaste: 50})
	unit.AddStatDependency(stats.Spirit, stats.SpellHaste, 0.2)
	unit.finalize()

	// 50 + 20% of 500 is 150 rating.
	want := 1 / (1 + 150/(HasteRatingPerHastePercent*100))
	if math.Abs(unit.CastSpeed-want) > 1e-9 {
		t.Errorf("cast speed is %.4f at the start, want %.4f", unit.CastSpeed, want)
	}
}
