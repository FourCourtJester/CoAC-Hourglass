package cultist_test

import (
	"strings"
	"testing"

	"github.com/wowsims/wotlk/sim/cultist"
)

func TestDreadnoughtDefaultRotation(t *testing.T) {
	bare := run(t, build(t, cultist.SpecDreadnought, none), 20)
	first := run(t, build(t, cultist.SpecDreadnought, every), 20)
	second := run(t, build(t, cultist.SpecDreadnought, others(t, cultist.SpecDreadnought)), 20)
	t.Logf("%.1f DPS with no talents, %.1f and %.1f with each side of the choices", bare.dps, first.dps, second.dps)
	if first.dps <= bare.dps || second.dps <= bare.dps {
		t.Error("talents didn't raise the damage")
	}
	for _, id := range []int32{572141, 806175, 808038} {
		if first.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
}

// Dreadnought's spells and what they bring all take part when the rotation uses them.
func TestDreadnoughtSpells(t *testing.T) {
	player := priority(build(t, cultist.SpecDreadnought, every), []int32{803339},
		804275, 567524, 806175, 572141, 802044, 502141, 502122)
	f := run(t, player, 20)
	t.Logf("%.1f DPS", f.dps)
	for _, id := range []int32{
		572141, // Twilight Shieldtoss
		802046, // Tentacle of Y'shaarj's slams
		680573, // Manifestation of Y'shaarj
		680576, // Eldritch Force
	} {
		if f.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
	if f.uptime[567524] <= 0 {
		t.Error("Dreadnought never came up")
	}
	// A slam when it comes, and one for each Gaze of C'Thun while it's out.
	if most := f.casts[802044] + f.casts[502141]; f.casts[802046] <= f.casts[802044] || f.casts[802046] > most {
		t.Errorf("%.1f slams, want more than %.1f and up to %.1f", f.casts[802046], f.casts[802044], most)
	}
}

// Twilight Shieldtoss can't be thrown without a shield.
func TestShieldtossNeedsAShield(t *testing.T) {
	player := build(t, cultist.SpecDreadnought, every)
	if f := run(t, priority(player, nil, 572141), 5); f.casts[572141] <= 0 {
		t.Error("never thrown with a shield")
	}
	player.Coac.Link = strings.Replace(player.Coac.Link, "."+shieldID+".", "..", 1)
	if f := run(t, priority(player, nil, 572141), 5); f.casts[572141] != 0 {
		t.Errorf("thrown %.1f times without a shield", f.casts[572141])
	}
}

// Dreadnought and Heretic keep going at 100 Insanity.
func TestNoTotalMadness(t *testing.T) {
	for _, spec := range []int{cultist.SpecDreadnought, cultist.SpecHeretic} {
		f := run(t, priority(build(t, spec, none), nil, 502122), 5)
		if f.casts[502122] < 5 {
			t.Fatalf("spec %d: only %.1f casts, not enough to reach 100 Insanity", spec, f.casts[502122])
		}
		if f.uptime[803061] != 0 {
			t.Errorf("spec %d went into Total Madness", spec)
		}
	}
}

func TestDreadnoughtTalentsRaiseDamage(t *testing.T) {
	for name, id := range map[string]int{
		"Deep Secrets": 582307, "Dreadful": 680579, "Eldritch Bastion": 560091, "Eldritch Entities": 681425,
		"Eldritch Force": 681474, "Malignant Armor": 680569, "Twilight Shieldtoss": 524876, "Y'Shaarj's Enforcer": 803236,
	} {
		gain := talentGain(t, cultist.SpecDreadnought, id, []int32{803339},
			804275, 806175, 572141, 802044, 502141, 502122, 806830, 802575)
		t.Logf("%s: %+.1f%%", name, gain*100)
		if gain <= 0 {
			t.Errorf("%s made the damage %.1f%% lower", name, -gain*100)
		}
	}
}
