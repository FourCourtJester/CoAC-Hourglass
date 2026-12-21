package runemaster_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/runemaster"
)

// What the server's live-2026-12-20 fixes have the class do.

const (
	forbidden   = 705543
	steamTalent = 706531
	wildSteam   = 803737
	leyfrost    = 712308
	leyfrosted  = 712464
	invocation  = 807204
)

// A copy has the PvE Power of the damage it copies, and none again: Runeblade's off hand deals half of its hit.
func TestCopiesTakePvePowerOnce(t *testing.T) {
	f := Run(t, Priority(class.Build(t, runemaster.SpecEngravement, None), Cast(blade)), 20)
	if share := per(f, offHand) / per(f, blade); share < 0.46 || share > 0.54 {
		t.Errorf("the off hand deals %.3f of Runeblade's hit, want half", share)
	}
}

// Air's copy takes what Forbidden Engraving adds to the engravings.
func TestAirTakesTheEngravingsModifiers(t *testing.T) {
	plain := Run(t, Priority(class.Build(t, runemaster.SpecEngravement, None), Cast(blade)), 50)
	more := Run(t, Priority(class.Build(t, runemaster.SpecEngravement, Only(forbidden)), Cast(blade)), 50)
	if n := per(more, airs) / per(plain, airs); n < 1.12 || n > 1.28 {
		t.Errorf("Air deals %.3f times as much with Forbidden Engraving, want 1.2", n)
	}
}

// Earth, Wind and Fire has the explosion cast Wild Steam once for each five enemies it strikes.
func TestWildSteamForEachFive(t *testing.T) {
	build := Priority(class.Build(t, runemaster.SpecEngravement, Only(712299, steamTalent)), Cast(brand), Cast(blade))
	f := RunOn(t, build, 10, Enemies(10, proto.MobType_MobTypeDemon))
	if n := f.Casts[wildSteam] / f.Casts[explosion]; n < 1.99 || n > 2.01 {
		t.Errorf("%.2f of Wild Steam for each explosion on ten enemies, want two", n)
	}
}

// Flame Glyph's ticks crit with the spell crit chance.
func TestFlameGlyphTicksCrit(t *testing.T) {
	build := class.Build(t, runemaster.SpecGlyphic, Only(705625, 705564, 805727))
	f := Run(t, Priority(build, Line{ID: ruin, Aura: 520092}, Cast(burst)), 20)
	if share := f.Crits[flameGlyph] / f.Landed(flameGlyph); share < 0.04 {
		t.Errorf("%.3f of the ticks of Flame Glyph crit, want the spell crit chance", share)
	}
}

// Leyfrost has the next Fracture crit, and goes with it.
func TestLeyfrostFracture(t *testing.T) {
	build := class.Build(t, runemaster.SpecRiftblade, Only(645435, 803018, 705565, leyfrost, 801104, invocation))
	f := Run(t, Priority(build, Cast(hurricane), Line{ID: fracture, Aura: leyfrosted}, Line{ID: hoarfrost, Missing: true}, Cast(burst)), 20)
	if f.Landed(fracture) == 0 || f.Crits[fracture] != f.Landed(fracture) {
		t.Errorf("%.1f of %.1f Fractures with Leyfrost crit, want all", f.Crits[fracture], f.Landed(fracture))
	}
}
