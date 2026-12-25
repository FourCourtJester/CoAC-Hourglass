package cultist_test

import (
	"testing"

	"github.com/wowsims/wotlk/sim/cultist"
)

func TestHereticDefaultRotation(t *testing.T) {
	bare := run(t, build(t, cultist.SpecHeretic, none), 20)
	first := run(t, build(t, cultist.SpecHeretic, every), 20)
	second := run(t, build(t, cultist.SpecHeretic, others(t, cultist.SpecHeretic)), 20)
	t.Logf("%.1f DPS with no talents, %.1f and %.1f with each side of the choices", bare.dps, first.dps, second.dps)
	if first.dps <= bare.dps || second.dps <= bare.dps {
		t.Error("talents didn't raise the damage")
	}
	for _, id := range []int32{502241, 502141, 808038} {
		if first.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
	// It swings its weapons, though its main stat is Intellect.
	if first.damage[0] <= 0 || first.uptime[600327] <= 0 {
		t.Error("no auto attacks, or no Saronite Blessing from their crits")
	}
}

// Heretic's cooldowns come up, and Eldritch Eye's Malevolences always crit.
func TestHereticSpells(t *testing.T) {
	player := priority(build(t, cultist.SpecHeretic, every), []int32{803339},
		804275, 520326, 704476, 502141, 502122, 802049, 502241)
	f := run(t, player, 20)
	t.Logf("%.1f DPS", f.dps)
	for _, id := range []int32{520326, 704476, 802049, 600327} {
		if f.uptime[id] <= 0 {
			t.Errorf("aura %d never came up", id)
		}
	}

	eye := run(t, priority(build(t, cultist.SpecHeretic, every), nil, 802049, 502241), 20)
	// Five to each Eldritch Eye with Saronite Mind.
	if least := 4 * eye.casts[802049]; eye.crits[502241] < least {
		t.Errorf("%.1f critical Malevolences for %.1f Eldritch Eyes, want at least %.1f", eye.crits[502241], eye.casts[802049], least)
	}
}

func TestHereticTalentsRaiseDamage(t *testing.T) {
	for name, id := range map[string]int{
		"As The Prophecy Foretold": 504642, "Blessing of Yogg-Saron": 807128, "Horrific Revelations": 524877,
		"Saronite Blessing": 301262, "Yogg-Saron's Embrace": 301984,
	} {
		// Horrific Revelations adds little enough that a hundred fights can't tell it from luck.
		gain := talentGainOver(t, 500, cultist.SpecHeretic, id, []int32{803339},
			804275, 520326, 704476, 502141, 502122, 806830, 502241, 808038)
		t.Logf("%s: %+.1f%%", name, gain*100)
		// Blessing of Yogg-Saron and the like are granted by level, so there's no build without them.
		if gain < 0 {
			t.Errorf("%s made the damage %.1f%% lower", name, -gain*100)
		}
	}
}

// Satiate gives its mana and 60 Insanity over the channel.
func TestSatiate(t *testing.T) {
	player := build(t, cultist.SpecHeretic, none)
	with := run(t, priority(player, nil, 804275, 502122), 20)
	without := run(t, priority(player, nil, 502122), 20)
	if with.casts[804275] <= 0 || with.casts[502122] <= without.casts[502122] {
		t.Errorf("%.1f Satiates and %.1f Blades, want more Blades than the %.1f without it", with.casts[804275], with.casts[502122], without.casts[502122])
	}
}
