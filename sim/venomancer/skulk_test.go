package venomancer_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/venomancer"
)

const (
	venomFang = 502903
	skulked   = 800843
	tunnel    = 800906
	bugging   = 706026
	bugged    = 707358
)

// A fight that begins in Skulk opens with a Venom Fang that costs nothing and deals four times as much; none does by
// itself.
func TestSkulk(t *testing.T) {
	opener := func(starts bool, talents ...int) Fight {
		return Run(t, Stealthed(Priority(class.Build(t, venomancer.SpecStalking, Only(talents...)), Cast(venomFang)), starts), 400)
	}
	on, off := opener(true), opener(false)
	if off.Uptime[skulked] != 0 || off.Uptime[tunnel] != 0 || on.Uptime[tunnel] > 0.1 {
		t.Errorf("%.1f sec of Tunneling in Skulk, and %.1f without it, want none of either", on.Uptime[tunnel], off.Uptime[tunnel])
	}
	// The first Venom Fang's Energy is another one's later, so there's one more of them, and three more's damage.
	each := off.Each(venomFang)
	if more := (on.Damage[venomFang] - off.Damage[venomFang]) / each; more < 2.7 || more > 5 {
		t.Errorf("the opener deals %.1f more Venom Fangs' damage, want three, and its Energy's", more)
	}
	bugs := opener(true, bugging)
	if !Near(bugs.Uptime[bugged], 4, 0.02) {
		t.Errorf("%.1f sec of Bugging, want four", bugs.Uptime[bugged])
	}
	// It has the opener and what follows in four seconds deal 30% more, and nothing after that.
	if more := bugs.Damage[venomFang] / on.Damage[venomFang]; more < 1.003 || more > 1.04 {
		t.Errorf("Bugging has the fight's Venom Fangs deal %.3f times as much, want a little more", more)
	}
}
