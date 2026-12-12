package templar_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/templar"
)

const (
	argentBlade   = 807268
	argentTalent  = 804929
	scourgebane   = 801832
	scarletHammer = 807035
	tempest       = 807274
	tempestHit    = 570205
	tempestTalent = 805409
	warriorOfDawn = 560648
)

// Argent Blade always brings Scourgebane, besides what swings bring, and is for a two-hander.
func TestArgentBladeUnleashesScourgebane(t *testing.T) {
	f := run(t, priority(build(t, templar.SpecCrusader, only(argentTalent)), nil, line{id: argentBlade}), 20)
	swings := 0.2 * f.casts[auto]
	if f.casts[argentBlade] < 40 || !near(f.casts[scourgebane], f.casts[argentBlade]+swings, 0.05) {
		t.Errorf("%.1f Scourgebanes for %.1f Argent Blades", f.casts[scourgebane], f.casts[argentBlade])
	}
	light := run(t, priority(armed(build(t, templar.SpecCrusader, only(argentTalent)), blades), nil, line{id: argentBlade}), 5)
	if light.casts[argentBlade] != 0 {
		t.Errorf("%.1f Argent Blades with one-handers", light.casts[argentBlade])
	}
}

// Scourgebane comes from a fifth of auto attacks, 30% with Pure Focus, never from itself, and always crits the
// undead.
func TestScourgebane(t *testing.T) {
	const pureFocus = 705253
	rate := func(take ...int) float64 {
		f := run(t, priority(build(t, templar.SpecCrusader, only(take...)), nil, line{id: titanstrike, n: "9", aura2: oathChain}), 200)
		return f.casts[scourgebane] / (f.hits[auto] + f.crits[auto] + glances(f))
	}
	if got := rate(); got < 0.17 || got > 0.23 {
		t.Errorf("Scourgebane follows %.0f%% of swings, want 20%%", 100*got)
	}
	if got := rate(pureFocus); got < 0.26 || got > 0.34 {
		t.Errorf("with Pure Focus it follows %.0f%%, want 30%%", 100*got)
	}
	undead := runOn(t, build(t, templar.SpecCrusader, every), 5, enemies(1, proto.MobType_MobTypeUndead))
	if undead.hits[scourgebane] != 0 || undead.crits[scourgebane] < 50 {
		t.Errorf("on the undead %.0f of it crit and %.0f didn't", undead.crits[scourgebane], undead.hits[scourgebane])
	}
}

// glances is how many swings of the main hand glanced.
func glances(f fight) float64 { return f.glances[auto] }

// An Argent Blade that uses Warrior of Dawn has Scarlet Hammer take its place once, for nothing. Without
// the talent there's never one.
func TestScarletHammer(t *testing.T) {
	f := run(t, priority(build(t, templar.SpecCrusader, only(argentTalent, warriorOfDawn)), nil, line{id: argentBlade}), 50)
	without := run(t, priority(build(t, templar.SpecCrusader, only(argentTalent)), nil, line{id: argentBlade}), 50)
	if f.casts[scarletHammer] < 3 || without.casts[scarletHammer] != 0 {
		t.Errorf("%.1f Scarlet Hammers with Warrior of Dawn and %.1f without", f.casts[scarletHammer], without.casts[scarletHammer])
	}
	if f.casts[argentBlade] < without.casts[argentBlade] {
		t.Errorf("%.1f Argent Blades with Warrior of Dawn, %.1f without", f.casts[argentBlade], without.casts[argentBlade])
	}
}

// Righteous Tempest strikes six times in its 5 sec, and nothing else is cast meanwhile.
func TestRighteousTempest(t *testing.T) {
	f := run(t, priority(build(t, templar.SpecCrusader, only(tempestTalent)), nil, line{id: tempest}, line{id: lunge}), 20)
	if f.casts[tempest] < 10 || !near(f.casts[tempestHit], 6*f.casts[tempest], 0.06) {
		t.Errorf("%.1f strikes for %.1f Tempests, want six each", f.casts[tempestHit], f.casts[tempest])
	}
	if free := 300 - 5*f.casts[tempest]; f.casts[lunge]*1.25 > free+5 {
		t.Errorf("%.1f Lunges in the %.0f s no Tempest whirls", f.casts[lunge], free)
	}
}

// Warrior of Tyr has each tick of Condemn give 10 Energy: 100 ticks for 33 more Lunges or so.
func TestWarriorOfTyr(t *testing.T) {
	const warriorOfTyr = 301253
	casts := func(take ...int) float64 {
		f := run(t, priority(build(t, templar.SpecCrusader, only(take...)), nil, line{id: condemn, missing: true}, line{id: lunge}), 20)
		return f.casts[lunge]
	}
	if more := casts(warriorOfTyr) - casts(); more < 20 || more > 30 {
		t.Errorf("%.1f more Lunges, want 25", more)
	}
}

// Five crits bring High General, whose Chastise surely crits for twice as much.
func TestHighGeneral(t *testing.T) {
	const champion, highGeneral = 805415, 524617
	f := run(t, priority(build(t, templar.SpecCrusader, only(champion)), nil, line{id: chastise, aura: highGeneral}, line{id: lunge}), 50)
	if f.casts[chastise] < 1 || f.hits[chastise] != 0 {
		t.Errorf("%.1f Chastises, %.1f of them no crit", f.casts[chastise], f.hits[chastise])
	}
}
