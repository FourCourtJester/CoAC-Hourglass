package ranger_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/ranger"
)

const (
	precisionShot  = 572113
	skirmish       = 802039
	huntingShot    = 547205
	deadshot       = 573246
	incendiaryShot = 524870
	incendiaryArea = 570182
	brutalShot     = 570014
	piercedBleed   = 782754
	hawkeyeArrow   = 801192
	searingQuiver  = 500103
	fireArrows     = 681109
)

// Skirmish lasts 4 sec for each Advantage, and only then cuts costs and adds crit chance.
func TestSkirmish(t *testing.T) {
	f := run(t, priority(build(t, ranger.SpecArchery, only(802039)), nil, full(skirmish, "5"), line{id: quickShot}), 20)
	if got := f.uptime[skirmish] / f.casts[skirmish]; got < 8 || got > 20.5 {
		t.Errorf("each Skirmish is up for %.1f s, want more than one Advantage's 4 and 20 at most", got)
	}
	// Maximum Power keeps it up longer for what's cast with five Advantage.
	kept := func(take int) float64 {
		return run(t, priority(build(t, ranger.SpecArchery, but(take)), nil,
			line{id: skirmish, aura: advantage, stacks: "5", without: skirmish}, full(skullpiercer, "5"), line{id: quickShot}), 20).uptime[skirmish]
	}
	if with, without := kept(0), kept(560688); with < without+10 {
		t.Errorf("Skirmish is up for %.0f s with Maximum Power, %.0f s without", with, without)
	}
	// Brutal Shot always crits under it.
	b := run(t, priority(build(t, ranger.SpecArchery, every), nil, full(skirmish, "5"), line{id: brutalShot, aura: skirmish}, line{id: quickShot}), 20)
	if b.casts[brutalShot] < 5 || b.hits[brutalShot] > 0 {
		t.Errorf("%.1f Brutal Shots under Skirmish, %.1f of them not crits", b.casts[brutalShot], b.hits[brutalShot])
	}
}

// Pierced deals 15% of a crit at once and 35% over 4 sec. Both are shares of the crit as dealt, which
// neither PvE Power nor Strike Where It Hurts raises again (live-2026-12-20).
func TestPierced(t *testing.T) {
	for _, take := range [][]int{{705033}, {705033, 804178}} {
		p := priority(build(t, ranger.SpecArchery, only(take...)), nil, full(skullpiercer, "5"), line{id: quickShot})
		f := run(t, p, 60)
		plain := f.hits[skullpiercer] * f.damage[skullpiercer] / (f.hits[skullpiercer] + 2*f.crits[skullpiercer])
		crits := f.damage[skullpiercer] - plain
		if share := f.damage[piercedBleed] / crits; share < 0.47 || share > 0.53 {
			t.Errorf("Pierced deals %.0f%% of Skullpiercer's crits with %v, want 50%%", 100*share, take)
		}
	}
}

// Searing Quiver burns once a cast, centered on the cast's target, however many enemies the cast hits
// (live-2026-12-20).
func TestSearingQuiverOnceACast(t *testing.T) {
	f := runOn(t, priority(build(t, ranger.SpecArchery, every), nil, line{id: searingQuiver, without: searingQuiver}, line{id: huntingShot}),
		10, enemies(5, proto.MobType_MobTypeHumanoid))
	if got := f.casts[fireArrows] / f.casts[huntingShot]; got < 3 || got > 4.05 {
		t.Errorf("%.1f Fire Arrows for each Hunting Shot at five enemies, want one wave of 4 at most", got)
	}
}

// Sharpshooter adds a flat 25 to each Advantage's share (ADR 0050, live-2026-12-20): Incendiary Shot
// gains 45% a stack, not 25%.
func TestSharpshooterAddsFlat(t *testing.T) {
	per := func(l line) float64 {
		f := run(t, priority(build(t, ranger.SpecArchery, every), nil, l, line{id: quickShot}), 40)
		return f.damage[incendiaryShot] / (f.hits[incendiaryShot] + 2*f.crits[incendiaryShot])
	}
	one, five := per(line{id: incendiaryShot, aura: advantage, stacks: "1", most: "1"}), per(full(incendiaryShot, "5"))
	// 3.25 against 1.45 for flat; 2.25 against 1.25 for a quarter more.
	if got := five / one; got < 2 || got > 2.4 {
		t.Errorf("Incendiary Shot deals %.2f times as much with five Advantage as with one, want 2.24", got)
	}
}

// Deadshot waits for the last fifth of the fight, unless Silent, But Deadly allows it.
func TestDeadshotWaits(t *testing.T) {
	const silent = 524873
	late := run(t, priority(build(t, ranger.SpecArchery, but(silent)), nil, line{id: deadshot}), 10)
	free := run(t, priority(build(t, ranger.SpecArchery, others(t, ranger.SpecArchery)), nil, line{id: deadshot}), 10)
	if late.casts[deadshot] == 0 || free.casts[deadshot] < 1.2*late.casts[deadshot] {
		t.Errorf("%.1f Deadshots late in the fight, %.1f with Silent, But Deadly", late.casts[deadshot], free.casts[deadshot])
	}
}

// Hunting Shot hits three enemies and gives an Advantage for each, and Hawkeye shoots those it hit.
func TestHuntingShotFeedsAdvantage(t *testing.T) {
	cast := func(n int) fight {
		return runOn(t, priority(build(t, ranger.SpecArchery, every), nil, full(precisionShot, "5"), line{id: huntingShot}), 10, enemies(n, proto.MobType_MobTypeHumanoid))
	}
	one, three := cast(1), cast(5)
	if got := (three.hits[huntingShot] + three.crits[huntingShot] + three.misses[huntingShot]) / three.casts[huntingShot]; got < 0.9 {
		t.Errorf("%.2f enemies for each Hunting Shot", got)
	}
	if one.casts[precisionShot]/one.casts[huntingShot] >= three.casts[precisionShot]/three.casts[huntingShot] {
		t.Error("three enemies give no more Advantage than one")
	}
	if one.casts[hawkeyeArrow] < 50 || three.casts[hawkeyeArrow] < 2*one.casts[hawkeyeArrow] {
		t.Errorf("Hawkeye shoots %.0f arrows at one enemy and %.0f at three, want 100 each", one.casts[hawkeyeArrow], three.casts[hawkeyeArrow])
	}
}

// Incendiary Shot has the next three spells that spend Advantage splash half their damage.
func TestIncendiaryArrows(t *testing.T) {
	f := run(t, priority(build(t, ranger.SpecArchery, every), nil, full(incendiaryShot, "1"), full(skullpiercer, "1"), line{id: quickShot}), 20)
	if got := f.casts[incendiaryArea] / f.casts[incendiaryShot]; got < 1 || got > 3 {
		t.Errorf("%.2f splashes for each Incendiary Shot, want 3 at most", got)
	}
}
