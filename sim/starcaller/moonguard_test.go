package starcaller_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/starcaller"
)

const (
	starburst, starsweep, moonblade = 801996, 806811, 801125
	bladeOfTheMoon                  = 802681
	fullMoon, newMoon               = 800393, 800394
)

// A consumed star can turn Celestial Strike into Moonblade.
func TestBladeOfTheMoon(t *testing.T) {
	lines := []line{{id: celestial, aura: bladeOfTheMoon}, {id: starsweep}, {id: lance}, {id: starsunder}, {id: celestial}}
	with := run(t, priority(build(t, starcaller.SpecMoonGuard, every), nil, lines...), 50)
	if with.casts[moonblade] < 3 || with.uptime[bladeOfTheMoon] > 100 {
		t.Errorf("%.1f Moonblades, ready for %.0f sec", with.casts[moonblade], with.uptime[bladeOfTheMoon])
	}
	without := run(t, priority(build(t, starcaller.SpecMoonGuard, but(802680)), nil, lines...), 10)
	if without.casts[moonblade] != 0 {
		t.Error("Moonblades without the talent")
	}
}

// Consuming stars brings Starsweep back sooner: it has 20 sec of cooldown, less 3 for each star, half
// more with Dancing in the Moonlight.
func TestStarsShortenStarsweep(t *testing.T) {
	f := run(t, priority(build(t, starcaller.SpecMoonGuard, every), nil, line{id: starsweep}, line{id: starsunder}, line{id: celestial}), 50)
	if f.casts[starsweep] < 300.0/20*1.3 {
		t.Errorf("%.1f Starsweeps in five minutes", f.casts[starsweep])
	}
}

// Vengeful Inspiration speeds the swings by 30%, and their crits put up stars.
func TestVengefulInspiration(t *testing.T) {
	plain := run(t, priority(build(t, starcaller.SpecMoonGuard, none), nil, line{id: lance}), 50)
	with := run(t, priority(build(t, starcaller.SpecMoonGuard, only(680784)), nil, line{id: lance}), 50)
	if with.hits[auto] < plain.hits[auto]*1.15 || with.casts[lance] < plain.casts[lance]*1.3 {
		t.Errorf("%.0f swings and %.1f Lunar Lances, %.0f and %.1f without", with.hits[auto], with.casts[lance], plain.hits[auto], plain.casts[lance])
	}
}

// Cycle of the Moon is Full Moon for half the fight and New Moon for the other.
func TestCycleOfTheMoon(t *testing.T) {
	f := run(t, build(t, starcaller.SpecMoonPriest, every), 20)
	if !near(f.uptime[fullMoon], 150, 0.05) || !near(f.uptime[newMoon], 150, 0.05) {
		t.Errorf("Full Moon for %.0f sec, New Moon for %.0f", f.uptime[fullMoon], f.uptime[newMoon])
	}
}

// Moon Priest's Huntress Shot puts up two more stars under Lunar Eclipse.
func TestMoonPriestsLunarHuntressShot(t *testing.T) {
	lines := []line{{id: lance}, {id: moonArrow, mana: "30%"}, {id: huntress}}
	plain := run(t, priority(build(t, starcaller.SpecMoonPriest, none), nil, lines...), 50)
	lunar := run(t, priority(build(t, starcaller.SpecMoonPriest, none), nil, append([]line{{id: eclipse}}, lines...)...), 50)
	if lunar.casts[star] < plain.casts[star]*1.2 {
		t.Errorf("%.1f stars with Lunar Eclipse, %.1f without", lunar.casts[star], plain.casts[star])
	}
}

// Every spell of every spec can be cast, alone and over several enemies, with either talent of each
// choice, and nothing is left running into the next fight.
func TestEverySpecFightsWithEveryTalent(t *testing.T) {
	for _, spec := range []int{starcaller.SpecSentinel, starcaller.SpecWarden, starcaller.SpecMoonGuard, starcaller.SpecMoonPriest} {
		for _, p := range []struct {
			name string
			dps  float64
		}{
			{"one talent of each choice", run(t, build(t, spec, every), 20).dps},
			{"the other of each", run(t, build(t, spec, others(t, spec)), 20).dps},
			{"no talents", run(t, build(t, spec, none), 20).dps},
		} {
			if p.dps <= 0 {
				t.Errorf("spec %d with %s: %.0f DPS", spec, p.name, p.dps)
			}
		}
	}
}
