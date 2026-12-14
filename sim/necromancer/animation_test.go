package necromancer_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/necromancer"
)

// The server's rotation raises minions, and they deal damage: the Skeletal Archers' arrows, the
// Plaguefather's Zombie Plague and the Frost Wyrm's breath, beside the minions' swings.
func TestAnimationDefaultRotation(t *testing.T) {
	f := run(t, necro(t, "Animation", necromancer.SpecAnimation))
	t.Logf("%.1f DPS", f.dps)
	// Animate: Skeletal Archer, Animate: Plaguefather.
	for _, id := range []int32{805040, 805048} {
		if f.casts[id] <= 0 {
			t.Errorf("spell %d wasn't cast", id)
		}
	}
	// Skeletal Arrow, Zombie Plague, Frost Wyrm Breath, and auto attacks.
	for _, id := range []int32{800609, 504022, 807339, 0} {
		if f.pets[id] <= 0 {
			t.Errorf("the minions' %d dealt no damage", id)
		}
	}
}

// The Undead command switched on in the planner is the one the minions start in. Pacified, they
// don't attack or cast, and Command: Undead fails; in Assault or with none switched on, they fight.
func TestUndeadCommandFromTheLink(t *testing.T) {
	const assault, pacify = 500982, 500983
	minions := func(f fight) (total float64) {
		for _, d := range f.pets {
			total += d
		}
		return total
	}
	none := run(t, necro(t, "Animation", necromancer.SpecAnimation))
	assaulting := run(t, commanding(necro(t, "Animation", necromancer.SpecAnimation), assault))
	pacified := run(t, commanding(necro(t, "Animation", necromancer.SpecAnimation), pacify))
	t.Logf("minions %.0f with none, %.0f in Assault, %.0f Pacified; Command: Undead cast %.1f times", minions(none), minions(assaulting), minions(pacified), none.casts[commandUndead])
	if minions(none) <= 0 || minions(assaulting) <= 0 {
		t.Error("the minions dealt no damage in Assault")
	}
	if minions(pacified) > 0 {
		t.Errorf("the Pacified minions dealt %.0f damage", minions(pacified))
	}
	if pacified.casts[commandUndead] > 0 {
		t.Errorf("Command: Undead was cast %.1f times with the minions Pacified", pacified.casts[commandUndead])
	}
}

// commanding switches the Undead command on in the player's link, as the planner does.
func commanding(player *proto.Player, command int) *proto.Player {
	player.Coac.Link = regexp.MustCompile(`([?&]t=[^&]*)`).ReplaceAllString(player.Coac.Link, fmt.Sprintf("${1}_%ds-1", command))
	return player
}
