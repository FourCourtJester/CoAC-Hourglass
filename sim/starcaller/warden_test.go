package starcaller_test

import (
	"regexp"
	"testing"

	"github.com/wowsims/wotlk/sim/starcaller"
)

const (
	starsunder, fan, umbral, astral = 802473, 681545, 681565, 805563
	blade, precision, celestial     = 806816, 680214, 502292
	echoOfWarden, mandate           = 801129, 805439
	maiev                           = 807672
)

// Warden swings its weapon, though its main stat is Intellect, and never its bow.
func TestWardenFightsWithItsBlade(t *testing.T) {
	f := run(t, build(t, starcaller.SpecWarden, every), 20)
	if f.hits[auto] == 0 || f.casts[3018] != 0 {
		t.Errorf("%.0f auto attacks, %.0f shots", f.hits[auto], f.casts[3018])
	}
}

// Lunar Combatant puts spell power into every swing.
func TestLunarCombatantStrikesWithSpellPower(t *testing.T) {
	// The passive comes with the level, so the other melee spec is what it's held against.
	with := run(t, priority(build(t, starcaller.SpecWarden, none), nil), 100)
	without := run(t, priority(build(t, starcaller.SpecMoonGuard, none), nil), 100)
	// Warden's weapon is a 3.6 speed two-hander: twice the other's damage at most by itself.
	if with.damage[auto]/with.casts[auto] < 2.2*without.damage[auto]/without.casts[auto] {
		t.Errorf("%.0f a swing, %.0f without", with.damage[auto]/with.casts[auto], without.damage[auto]/without.casts[auto])
	}
}

// Aspect of the Warden strikes three times more on a tenth of the auto attacks, a fifth with Aspect
// Mastery, and nothing is added while another Aspect is up.
func TestAspectOfTheWarden(t *testing.T) {
	plain := run(t, priority(build(t, starcaller.SpecWarden, none), nil), 200)
	mastered := run(t, priority(build(t, starcaller.SpecWarden, only(704389)), nil), 200)
	if !near(mastered.casts[echoOfWarden]/plain.casts[echoOfWarden], 2, 0.15) {
		t.Errorf("%.1f strikes with Aspect Mastery, %.1f without", mastered.casts[echoOfWarden], plain.casts[echoOfWarden])
	}
	stars := run(t, priority(build(t, starcaller.SpecWarden, none), []int32{803888}), 20)
	if stars.casts[echoOfWarden] != 0 || stars.casts[800507] == 0 {
		t.Errorf("under Aspect of the Stars: %.1f of the Warden's strikes, %.1f flares", stars.casts[echoOfWarden], stars.casts[800507])
	}
}

// Warden's Precision launches two blades for each Warden's Blade.
func TestWardensPrecision(t *testing.T) {
	f := run(t, priority(build(t, starcaller.SpecWarden, only(680212)), nil, line{id: blade}), 20)
	if !near(f.casts[precision], 2*f.casts[blade], 0.1) {
		t.Errorf("%.1f blades from %.1f casts", f.casts[precision], f.casts[blade])
	}
}

// Shadowsong's Mandate has crits bring Warden's Blade, free of its cooldown.
func TestMandateBringsWardensBlade(t *testing.T) {
	lines := []line{{id: blade}, {id: celestial}}
	plain := run(t, priority(build(t, starcaller.SpecWarden, only(805439)), nil, lines...), 50)
	with := run(t, priority(build(t, starcaller.SpecWarden, only(805439)), nil, append([]line{{id: mandate}}, lines...)...), 50)
	if with.casts[blade] <= plain.casts[blade] {
		t.Errorf("%.1f Warden's Blades with the Mandate, %.1f without", with.casts[blade], plain.casts[blade])
	}
}

// Umbral Blade strikes the target once and consumes its stars.
func TestUmbralBlade(t *testing.T) {
	f := run(t, priority(build(t, starcaller.SpecWarden, only(680703, 680704)), nil, line{id: umbral}, line{id: fan}, line{id: starsunder}, line{id: celestial}), 50)
	if f.casts[umbral] < 10 || f.casts[star] < f.casts[umbral]*0.8 {
		t.Errorf("%.1f Umbral Blades, %.1f stars", f.casts[umbral], f.casts[star])
	}
}

// Stellar Amplification readies Astral Blade, and Pulverizing Blade raises Starsunder.
func TestWardenTalentsAddDamage(t *testing.T) {
	full := run(t, build(t, starcaller.SpecWarden, every), 200)
	for _, talent := range []struct {
		name string
		id   int
	}{
		{"Fury of the Stars", 704603}, {"Stellar Amplification", 801143}, {"Infused Blades", 807160},
		{"Pulverizing Blade", 805437}, {"Warden's Precision", 680212}, {"Avatar of Vengeance", 680822},
		{"Moonlit Impaler", 561222}, {"Wrath of the Moon", 680775}, {"Spirit of Vengeance", 680711},
	} {
		if f := run(t, build(t, starcaller.SpecWarden, but(talent.id)), 200); f.dps >= full.dps {
			t.Errorf("%.0f DPS without %s, %.0f with it", f.dps, talent.name, full.dps)
		}
	}
}

// A crit of Astral Blade strikes twice more with Maiev's Guard.
func TestMaievsGuard(t *testing.T) {
	f := run(t, priority(build(t, starcaller.SpecWarden, only(707635)), nil, line{id: astral}), 100)
	if !near(f.casts[maiev], 2*f.crits[astral], 0.02) {
		t.Errorf("%.2f more strikes from %.2f crits", f.casts[maiev], f.crits[astral])
	}
}

// An Aspect switched on in the planner is the one the fight starts in, before the spec's own.
func TestStartsInTheLinksAspect(t *testing.T) {
	player := build(t, starcaller.SpecWarden, none)
	player.Coac.Link = regexp.MustCompile(`([?&]t=[^&]*)`).ReplaceAllString(player.Coac.Link, "${1}_800510s-1")
	f := run(t, priority(player, nil), 20)
	if f.casts[echoOfWarden] != 0 || f.casts[800507] == 0 {
		t.Errorf("with Aspect of the Stars switched on: %.1f of the Warden's strikes, %.1f flares", f.casts[echoOfWarden], f.casts[800507])
	}
}
