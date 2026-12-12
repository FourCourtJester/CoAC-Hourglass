package witchdoctor_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/witchdoctor"
)

const (
	shadowstalker = 807040
	voodooHunger  = 705942
	hungry        = 807213
	bloodMirage   = 501136
)

// A fight that begins in Shadowstalker has every stack of Voodoo Hunger for the first Malefic Arrow, which deals twice as
// much for it.
func TestShadowstalker(t *testing.T) {
	opener := func(starts bool) Fight {
		build := class.Build(t, witchdoctor.SpecShadowhunting, Only(shadowstalker, voodooHunger))
		return Run(t, Stealthed(Priority(build, Cast(wrath)), starts), 400)
	}
	on, off := opener(true), opener(false)
	if off.Uptime[hungry] != 0 || on.Uptime[shadowstalker] > 0.1 {
		t.Errorf("%.1f sec of Voodoo Hunger without Shadowstalker, and %.1f sec of that from its start, want none", off.Uptime[hungry], on.Uptime[shadowstalker])
	}
	if more := (on.Damage[wrath] - off.Damage[wrath]) / off.Each(wrath); more < 0.7 || more > 1.3 {
		t.Errorf("the opener deals %.2f more Malefic Arrows' damage, want one", more)
	}
}

// In the fight, Shadowstalker lasts until the next attack, with a stack every half second.
func TestShadowstalkerInFight(t *testing.T) {
	build := class.Build(t, witchdoctor.SpecShadowhunting, Only(shadowstalker, voodooHunger))
	f := Run(t, Priority(build, Cast(shadowstalker), Cast(wrath)), 50)
	if f.Casts[shadowstalker] != 2 || f.Uptime[shadowstalker] > 8 {
		t.Errorf("%.1f Shadowstalkers for %.1f sec, want two that the next shot ends", f.Casts[shadowstalker], f.Uptime[shadowstalker])
	}
}

// Mirage hides the character too, until it attacks.
func TestMirageHides(t *testing.T) {
	f := Run(t, Priority(class.Build(t, witchdoctor.SpecVoodoo, Every), Cast(bloodMirage), Cast(flare)), 20)
	if per := f.Uptime[bloodMirage] / f.Casts[bloodMirage]; !(per <= 2) {
		t.Errorf("%.1f Mirages for %.1f sec in all, want the next cast to end each", f.Casts[bloodMirage], f.Uptime[bloodMirage])
	}
}
