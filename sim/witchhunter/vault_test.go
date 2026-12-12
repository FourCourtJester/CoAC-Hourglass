package witchhunter_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/witchhunter"
)

const (
	vault  = 500085
	escape = 500086
)

// raging is the build with a hundred Rage to start with.
func raging(player *proto.Player) *proto.Player {
	player.Spec = &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{StartingRage: 100}}}
	return player
}

// Vault is cast for what its talents give: six caltrops in melee, and none for an archer, who has the mana.
func TestVault(t *testing.T) {
	const strategist, renegade = 681156, 524812
	if f := Run(t, raging(Priority(class.Build(t, witchhunter.SpecBlackKnight, Only(vault, renegade)), Cast(vault))), 20); f.Casts[vault] < 1 || f.Casts[caltrop] != 6*f.Casts[vault] {
		t.Errorf("%.1f caltrops from %.1f Vaults, want six each", f.Casts[caltrop], f.Casts[vault])
	}
	if f := Run(t, raging(Priority(class.Build(t, witchhunter.SpecBoltslinger, Only(vault, strategist, renegade)), Cast(vault))), 20); f.Casts[vault] < 1 || f.Casts[caltrop] != 0 {
		t.Errorf("%.1f caltrops from an archer's %.1f Vaults", f.Casts[caltrop], f.Casts[vault])
	}
	if f := Run(t, raging(Priority(class.Build(t, witchhunter.SpecBoltslinger, None), Cast(vault))), 5); f.Casts[vault] != 0 {
		t.Errorf("%.1f Vaults for nothing", f.Casts[vault])
	}
}

// Escape Artist's Rage pays for more Vaults, which it has ready again.
func TestEscapeArtist(t *testing.T) {
	const strategist, artist = 681156, 705490
	with := Run(t, Priority(class.Build(t, witchhunter.SpecBoltslinger, Only(vault, strategist, artist, escape)), Cast(vault), Cast(escape)), 20)
	if with.Casts[escape] < 5 || with.Casts[vault] < with.Casts[escape]*0.5 {
		t.Errorf("%.1f Daring Escapes and %.1f Vaults", with.Casts[escape], with.Casts[vault])
	}
}

// Bringer of Darkness has every Repulse bring another Vault, for nothing.
func TestBringerOfDarkness(t *testing.T) {
	const strategist, bringer, repulse = 681156, 500101, 680236
	fight := func(talents ...int) Fight {
		build := class.Build(t, witchhunter.SpecHoundmaster, Only(append(talents, vault, strategist, repulse)...))
		return Run(t, raging(Priority(build, Cast(vault), Cast(680273))), 20)
	}
	with, without := fight(bringer), fight()
	if with.Casts[680273] < 5 || with.Casts[vault] < with.Casts[680273] {
		t.Errorf("%.1f Vaults for %.1f Repulses, want one for each at least", with.Casts[vault], with.Casts[680273])
	}
	if with.Casts[vault] <= without.Casts[vault]+3 {
		t.Errorf("%.1f Vaults, and %.1f without the talent", with.Casts[vault], without.Casts[vault])
	}
}
