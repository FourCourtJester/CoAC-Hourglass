package reaper_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/reaper"
)

const (
	underwalk  = 800797
	litany     = 805185
	ghost      = 705426
	stride     = 802426
	anima      = 705425
	shade      = 573038
	fromShadow = 561099
	shadowCrit = 561128
)

// Nothing that needs Underwalk is cast unless the character begins the fight in it.
func TestUnderwalkIsOff(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecHarvest, Only(litany, ghost)), Cast(litany), Cast(stride), Cast(reap)), 10)
	if f.Casts[litany] != 0 || f.Casts[stride] != 0 || f.Uptime[underwalk] != 0 {
		t.Errorf("%.1f Sinister Litanies and %.1f Spectre Strides with %.0f sec of Underwalk, want none", f.Casts[litany], f.Casts[stride], f.Uptime[underwalk])
	}
}

// In Underwalk, Sinister Litany gives the Reaped Souls for a Doomrend, whose cast ends Underwalk.
func TestLitany(t *testing.T) {
	opener := func(starts bool) Fight {
		build := class.Build(t, reaper.SpecHarvest, Only(800172, litany, fromShadow))
		return Run(t, Stealthed(Priority(build, Cast(litany), Cast(doomrend), Cast(reap)), starts), 20)
	}
	on, off := opener(true), opener(false)
	if on.Casts[litany] != 1 || off.Casts[litany] != 0 {
		t.Errorf("%.1f Sinister Litanies, and %.1f without Underwalk, want one and none", on.Casts[litany], off.Casts[litany])
	}
	if more := on.Casts[doomrend] - off.Casts[doomrend]; more < 0.5 || more > 1.5 {
		t.Errorf("%.2f more Doomrends, want one", more)
	}
	if on.Uptime[underwalk] <= 0 || on.Uptime[underwalk] > 1 || !Near(on.Uptime[shadowCrit], 5, 0.02) {
		t.Errorf("%.1f sec of Underwalk and %.1f of From the Shadows, want half a second and five", on.Uptime[underwalk], on.Uptime[shadowCrit])
	}
}

// The character swings from its first hit on, or after three seconds with nothing to cast.
func TestSwingsWait(t *testing.T) {
	swings := func(starts bool) Fight {
		return Run(t, Stealthed(Priority(class.Build(t, reaper.SpecHarvest, None), Cast(litany)), starts), 20)
	}
	on, off := swings(true), swings(false)
	if fewer := off.Casts[0] - on.Casts[0]; off.Casts[0] == 0 || fewer < 0.2 || fewer > 2.5 {
		t.Errorf("%.1f swings from Underwalk and %.1f without, want one or two fewer", on.Casts[0], off.Casts[0])
	}
	if !Near(on.Uptime[underwalk], 3, 0.02) {
		t.Errorf("%.1f sec of Underwalk, want three", on.Uptime[underwalk])
	}
}

// Spectre Stride leaves the character in Underwalk until it swings, and Ghost has it cast again for three seconds. Its hit
// is 584 and half of the attack power, before armor, which it has none to pass.
func TestStride(t *testing.T) {
	one := Run(t, Stealthed(Priority(class.Build(t, reaper.SpecSoul, Only(705424)), Cast(stride)), true), 50)
	if !Near(one.Casts[stride], 1, 0.01) {
		t.Errorf("%.1f Spectre Strides, want one", one.Casts[stride])
	}
	if ticks := one.Casts[anima] / one.Landed(stride); !Near(ticks, 5, 0.05) {
		t.Errorf("%.1f ticks of Anima Ambush for each that lands, want five", ticks)
	}
	if share := one.Damage[anima] / one.Damage[stride]; share < 1.2 || share > 1.6 {
		t.Errorf("Anima Ambush deals %.2f of the hit, want 1.25 and PvE Power again", share)
	}
	ghosted := Run(t, Stealthed(Priority(class.Build(t, reaper.SpecSoul, Only(litany, ghost)), Cast(litany), Cast(stride)), true), 20)
	if ghosted.Casts[stride] < 2 || ghosted.Casts[stride] > 3 {
		t.Errorf("%.1f Spectre Strides with Ghost, want two or three", ghosted.Casts[stride])
	}
}

// Shade is Underwalk again in the fight, for another Sinister Litany every three minutes.
func TestShade(t *testing.T) {
	f := Run(t, Priority(class.Build(t, reaper.SpecSoul, Only(litany, shade)), Cast(litany), Cast(shade), Cast(reap)), 20)
	if f.Casts[shade] != 2 || f.Casts[litany] < 1 || f.Casts[litany] > 2 {
		t.Errorf("%.1f Shades and %.1f Sinister Litanies, want two, and one for most of them", f.Casts[shade], f.Casts[litany])
	}
}
