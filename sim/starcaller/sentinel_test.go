package starcaller_test

import (
	"math"
	"testing"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/starcaller"
)

// Spells at level 60, as a rotation and the results name them.
const (
	huntress, starfire, lance, trueshot      = 680589, 804469, 502339, 520739
	moonArrow, starcall, star, eclipse, burn = 803925, 302569, 804995, 800386, 561122
	auto                                     = 0
)

// near says whether got is within share of want.
func near(got, want, share float64) bool { return math.Abs(got-want) <= want*share }

// only is every talent whose first rank is one of the spells.
func only(spells ...int) func(*coac.TalentInfo) bool {
	others := but(spells...)
	return func(t *coac.TalentInfo) bool { return !others(t) }
}

// The spells that consume Scattered Stars can't be cast on a target with none.
func TestStarSpendersNeedAStar(t *testing.T) {
	for _, id := range []int32{starfire, lance, trueshot} {
		f := run(t, priority(build(t, starcaller.SpecSentinel, only(520590, 801978)), []int32{574360}, line{id: id}), 20)
		// Aspect of the Moonwell puts up no stars, as the Aspect of the Huntress it takes the place of does.
		if f.casts[id] != 0 {
			t.Errorf("%d was cast %.0f times with no stars", id, f.casts[id])
		}
	}
}

// Huntress Shot costs a fifth of maximum mana, so it runs dry in a few casts with nothing to refill it.
func TestCostsAreAShareOfMaximumMana(t *testing.T) {
	plain := run(t, priority(build(t, starcaller.SpecSentinel, none), nil, line{id: huntress}), 20)
	cheap := run(t, priority(build(t, starcaller.SpecSentinel, only(680223)), nil, line{id: huntress}), 20)
	if !near(cheap.casts[huntress]/plain.casts[huntress], 1/0.7, 0.15) {
		t.Errorf("%.1f casts with Enduring Hunt, %.1f without", cheap.casts[huntress], plain.casts[huntress])
	}
}

// A consumed star hits, and gives mana enough to keep casting.
func TestConsumedStarsFeedTheRotation(t *testing.T) {
	without := run(t, priority(build(t, starcaller.SpecSentinel, none), nil, line{id: huntress}), 20)
	with := run(t, priority(build(t, starcaller.SpecSentinel, none), nil, line{id: lance}, line{id: huntress}), 20)
	if with.casts[star] < with.casts[lance]*0.8 {
		t.Errorf("%.1f stars consumed by %.1f Lunar Lances", with.casts[star], with.casts[lance])
	}
	if with.casts[huntress] < without.casts[huntress]*1.2 {
		t.Errorf("%.1f Huntress Shots with the stars' mana, %.1f without", with.casts[huntress], without.casts[huntress])
	}
}

// Every third Starfire Shot makes the next one Starfire Barrage.
func TestEveryThirdStarfireBringsABarrage(t *testing.T) {
	const barrage = 802682
	f := run(t, build(t, starcaller.SpecSentinel, every), 50)
	// The button's casts count the Barrages too.
	if !near(f.casts[barrage]*4, f.casts[starfire], 0.05) {
		t.Errorf("%.1f Barrages in %.1f casts of Starfire Shot", f.casts[barrage], f.casts[starfire])
	}
}

// Trueshot has two charges, one back every 18 sec.
func TestTrueshotHasCharges(t *testing.T) {
	// Lo'sho's and the rest stay out of it; Moon Arrow keeps the mana up.
	p := priority(build(t, starcaller.SpecSentinel, only(520590)), nil, line{id: trueshot}, line{id: moonArrow, mana: "60%"}, line{id: huntress})
	f := run(t, p, 50)
	if most := 2 + 300.0/18 + 1; f.casts[trueshot] > most || f.casts[trueshot] < most*0.75 {
		t.Errorf("%.1f Trueshots in five minutes, at most %.0f", f.casts[trueshot], most)
	}
}

// Lo'sho Amplification has a Starfire Shot under Lunar Eclipse burn its target for six ticks.
func TestLoshoBurns(t *testing.T) {
	lines := []line{{id: eclipse}, {id: starfire}, {id: moonArrow, mana: "40%"}, {id: huntress}}
	f := run(t, priority(build(t, starcaller.SpecSentinel, only(801978, 500205)), nil, lines...), 50)
	if f.casts[burn] < 10 {
		t.Fatalf("%.1f burns", f.casts[burn])
	}
	if !near(f.hits[burn], 6*f.casts[burn], 0.1) {
		t.Errorf("%.1f ticks from %.1f burns", f.hits[burn], f.casts[burn])
	}
	// Four phases, one every 4 sec, and the four the fight starts with.
	if f.casts[eclipse] > 300.0/16+2 {
		t.Errorf("%.1f Lunar Eclipses", f.casts[eclipse])
	}
	without := run(t, priority(build(t, starcaller.SpecSentinel, only(801978)), nil, lines...), 50)
	if without.casts[burn] != 0 {
		t.Error("burns without the talent")
	}
}

// Haste that speeds melee and ranged attacks alike speeds the bow.
func TestRangedHasteSpeedsTheBow(t *testing.T) {
	plain := run(t, priority(build(t, starcaller.SpecSentinel, none), nil), 10)
	hasted := run(t, priority(build(t, starcaller.SpecSentinel, only(704778)), nil), 10)
	if !near(hasted.casts[auto]/plain.casts[auto], 1.06, 0.015) {
		t.Errorf("%.0f shots with Starbarian, %.0f without", hasted.casts[auto], plain.casts[auto])
	}
}

// An archer stands out of melee reach.
func TestAnArcherCantStrikeInMelee(t *testing.T) {
	for _, id := range []int32{802473, 502292, 802437, 806816} {
		f := run(t, priority(build(t, starcaller.SpecSentinel, none), nil, line{id: id}), 5)
		if f.casts[id] != 0 {
			t.Errorf("%d was cast %.0f times", id, f.casts[id])
		}
	}
}

// Area spells reach the enemies around the target, each with its own stars.
func TestStarcallHitsEveryEnemy(t *testing.T) {
	p := priority(build(t, starcaller.SpecSentinel, only(800497)), nil, line{id: starcall}, line{id: moonArrow})
	one := runOn(t, p, 20, enemies(1, proto.MobType_MobTypeGiant))
	three := runOn(t, p, 20, enemies(3, proto.MobType_MobTypeGiant))
	if !near(three.damage[starcall]/one.damage[starcall], 3, 0.1) {
		t.Errorf("Starcall deals %.0f to three, %.0f to one", three.damage[starcall], one.damage[starcall])
	}
}

// Trueshot needs a star only to start: one consumed while it's cast doesn't stop it (the server's
// starcaller-trueshot-survives-star-consumption).
func TestTrueshotNeedsAStarToStart(t *testing.T) {
	sim, c := directSim(t, priority(build(t, starcaller.SpecSentinel, only(520590)), nil))
	shot := c.Target().Env.Raid.Parties[0].Players[0].GetCharacter().GetSpell(core.ActionID{SpellID: trueshot})
	if shot == nil {
		t.Fatal("no Trueshot")
	}
	if shot.DefaultCast.CastTime <= 500*time.Millisecond {
		t.Fatalf("Trueshot casts in %v: its star would last", shot.DefaultCast.CastTime)
	}
	c.ConsumingOneStar(sim)
	if !shot.CanCast(sim, c.Target()) {
		t.Error("Trueshot can't start on the last star")
	}
}

// Starfire Barrage counts as Starfire Shot: under Lunar Eclipse, Lo'sho Amplification burns its target
// too (the server's starcaller-starfire-barrage-starfire-modifiers).
func TestBarrageBurnsLikeStarfireShot(t *testing.T) {
	sim, c := directSim(t, priority(build(t, starcaller.SpecSentinel, only(801978, 500205, 704739)), nil))
	if !c.BarrageBurns(sim) {
		t.Error("Starfire Barrage didn't burn its target")
	}
}

// Arrows In The Night's explosion procs as the Huntress Shot that brought it would (the server's
// starcaller-proc-chains-mandate-warden-focus).
func TestArrowsInTheNightProcs(t *testing.T) {
	sim, c := directSim(t, priority(build(t, starcaller.SpecSentinel, only(520481)), nil))
	shot := c.Target().Env.Raid.Parties[0].Players[0].GetCharacter().GetSpell(core.ActionID{SpellID: huntress})
	if shot == nil {
		t.Fatal("no Huntress Shot")
	}
	if !c.ExplosionProcs(sim, shot) {
		t.Error("the explosion procs nothing")
	}
}

// Second Moon's comet deals both its damage effects to the target, and the second alone around it.
func TestSecondMoonStrikesTheTargetTwice(t *testing.T) {
	const talent, comet = 300252, 520422
	each := func(n int) float64 {
		f := runOn(t, priority(build(t, starcaller.SpecSentinel, only(talent)), nil, line{id: lance}, line{id: trueshot}), 100,
			enemies(n, proto.MobType_MobTypeHumanoid))
		return f.damage[comet] / f.casts[comet]
	}
	// 500 and 200 before spell power, which only the first takes.
	one, two := each(1), each(2)
	if share := two/one - 1; share < 0.05 || share > 0.35 {
		t.Errorf("the comet deals %.0f to one enemy and %.0f to two", one, two)
	}
}
