package primalist

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// mountainKing is a Mountain King with every talent of its tree.
func mountainKing(t *testing.T) *Primalist {
	t.Helper()
	return built(t, specPlayer(t, MountainKingSpecID, func(p *proto.Player) {
		p.Spec = &proto.Player_MountainKing{MountainKing: &proto.MountainKing{Options: &proto.MountainKing_Options{}}}
	}, true))
}

// Mountain Thane has Earth's Rage stack to 7, as the server's runs do, and Earthmaker takes 3 sec off the Seismic spells'
// 8 sec cooldown.
func TestMountainKingsModifiers(t *testing.T) {
	p := mountainKing(t)
	if p.EarthsRage.MaxStacks != 7 {
		t.Errorf("Earth's Rage stacks to %d, want 7", p.EarthsRage.MaxStacks)
	}
	if got := p.SeismicSmash.SharedCD.Duration.Seconds(); got != 5 {
		t.Errorf("Seismic Smash's cooldown is %g sec, want 5", got)
	}
	if got := p.MountainFury.CD.Duration.Seconds(); got != 25 {
		t.Errorf("Mountain Fury's cooldown is %g sec, want 25", got)
	}
	if got := p.EarthenAvatarAura.Duration.Seconds(); got != 20 {
		t.Errorf("Earthen Avatar lasts %g sec, want 20", got)
	}
}

// King of the Mountain gives 30% of Stamina as attack power: the server's runs measured 22 of 75 and 57 of 190.
func TestKingOfTheMountain(t *testing.T) {
	p := mountainKing(t)
	before := p.GetStat(stats.AttackPower)
	more := p.ApplyStatDependencies(stats.Stats{stats.Stamina: 100})
	if got := more[stats.AttackPower] / more[stats.Stamina]; math.Abs(got-0.30) > 1e-6 {
		t.Errorf("a point of Stamina gives %.3f attack power, want 0.30 (%.0f in all)", got, before)
	}
}

// The server's runs measured what 20,000 attack power and 1,000 Stamina add to Seismic Smash, with 15% off for its tuning of
// the class and another 9% for the dummy's armor.
func TestSeismicSmashShares(t *testing.T) {
	const dealt = 0.85 * 0.91
	for name, want := range map[string][2]float64{
		"20,000 attack power": {20000 * smashAttackPower * dealt, 3540 - 136},
		"1,000 Stamina":       {1000 * smashStamina * dealt, 523 - 136},
	} {
		if math.Abs(want[0]-want[1]) > want[1]*0.02 {
			t.Errorf("%s adds %.0f, want %.0f", name, want[0], want[1])
		}
	}
}
