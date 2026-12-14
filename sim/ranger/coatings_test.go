package ranger_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/ranger"
)

// The coatings' items and spells.
const (
	nerveVenomItem, nerveVenom     = 1041700, 570244
	burningToxinItem, burningToxin = 1041702, 570245
	oilDipItem, weaponOil          = 1041703, 567737
	jaggedEdgeItem, jaggedEdge     = 1041705, 567592
	polearmCraft                   = 707885
)

// coated has coatings on the player's main hand, off hand and ranged weapon, in that order, as
// the planner's link does; 0 for none.
func coated(player *proto.Player, items ...int) *proto.Player {
	slots := []string{"0", "0", "0", "0"}
	for _, item := range items {
		slots = append(slots, fmt.Sprint(item))
	}
	player.Coac.Link += "&k=" + strings.Join(slots, ".")
	return player
}

// A coating goes off from 30% of the hits with its weapon, and Polearm Craft has it do so 25% more often, for 25% more.
func TestBurningToxin(t *testing.T) {
	plain := run(t, coated(build(t, ranger.SpecBrigand, none), burningToxinItem, 0), 300)
	crafted := run(t, coated(build(t, ranger.SpecBrigand, only(polearmCraft)), burningToxinItem, 0), 300)
	if plain.casts[burningToxin] < 15 {
		t.Fatalf("%.1f Burning Toxins", plain.casts[burningToxin])
	}
	if more := crafted.casts[burningToxin] / plain.casts[burningToxin]; !near(more, 55.0/30, 0.08) {
		t.Errorf("Polearm Craft has it go off %.2f times as often, want 1.83", more)
	}
	each := func(f fight) float64 { return f.damage[burningToxin] / f.casts[burningToxin] }
	if more := each(crafted) / each(plain); !near(more, 1.25, 0.04) {
		t.Errorf("Polearm Craft has it deal %.2f times as much, want 1.25", more)
	}
	if none := run(t, build(t, ranger.SpecBrigand, only(polearmCraft)), 5); none.casts[burningToxin] != 0 {
		t.Error("Burning Toxin without the coating")
	}
}

// Each weapon has its own, and an archer, who never swings, has none on its melee weapons go off.
func TestCoatingsNeedTheirWeapon(t *testing.T) {
	two := run(t, coated(armed(build(t, ranger.SpecBrigand, none), daggers), nerveVenomItem, oilDipItem), 20)
	if two.casts[nerveVenom] < 30 || two.uptime[weaponOil] != 0 {
		t.Errorf("%.1f Nerve Venoms", two.casts[nerveVenom])
	}
	if archer := run(t, coated(build(t, ranger.SpecArchery, none), burningToxinItem, burningToxinItem), 5); archer.casts[burningToxin] != 0 {
		t.Errorf("%.1f Burning Toxins from an archer", archer.casts[burningToxin])
	}
}

// Oil Dip has the target take half as much Fire damage again: Burning Toxin's, on the other weapon.
func TestOilDip(t *testing.T) {
	each := func(off int) float64 {
		f := run(t, coated(armed(build(t, ranger.SpecBrigand, none), daggers), burningToxinItem, off), 200)
		return f.damage[burningToxin] / f.casts[burningToxin]
	}
	if more := each(oilDipItem) / each(0); more < 1.25 || more > 1.5 {
		t.Errorf("Burning Toxin deals %.2f times as much with Oil Dip, want nearly half as much again", more)
	}
}

// A coating on the bow goes off from the shots that use it, and one meant only for melee weapons
// isn't put there.
func TestCoatingOnTheBow(t *testing.T) {
	bow := run(t, coated(build(t, ranger.SpecArchery, none), 0, 0, burningToxinItem), 20)
	if bow.casts[burningToxin] < 15 {
		t.Errorf("%.1f Burning Toxins from the bow", bow.casts[burningToxin])
	}
	if jagged := run(t, coated(build(t, ranger.SpecArchery, none), 0, 0, jaggedEdgeItem), 5); jagged.casts[jaggedEdge] != 0 {
		t.Errorf("%.1f Jagged Edges from the bow", jagged.casts[jaggedEdge])
	}
}
