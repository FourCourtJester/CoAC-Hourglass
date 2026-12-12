package generic_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

const specGrovekeeper = 58

// What the class and spec tuning auras multiply damage to creatures by at level 60, worked out by hand
// from the server's data: each aura's base and its points for every level past its tenth.
func TestTuningIsTheServers(t *testing.T) {
	webdata.Load()
	data, _ := coac.SimData()
	for _, want := range []struct {
		name        string
		class, spec int
		mult        float64
	}{
		{"Maelstrom", 16, 14, 1.36 * 1.45},
		{"Corruption", 25, 41, 1.12 * 1.75},
		{"Rime", 23, 36, 1.36},
		{"Wildwalker", 31, 59, 0.85 * 1.32},
		{"Farstrider", 21, 29, 0.80 * 1.69},
		{"Crusader", 19, 24, 0.80 * 0.68},
		{"Infinite", 22, 32, 1},
		{"Grovekeeper, followed by its log", 31, specGrovekeeper, 1},
	} {
		c := &coac.Character{Class: data.Class(want.class), SpecID: want.spec, Level: 60}
		if got := c.Tuning(); math.Abs(got-want.mult) > 1e-6 {
			t.Errorf("%s: %.4f, want %.4f", want.name, got, want.mult)
		}
	}
}

// Every spec deals its tuning once. A spec's own code that still applies it would deal it twice: the
// class packages written before the sim did this for everyone had to.
func TestEverySpecIsTunedOnce(t *testing.T) {
	webdata.Load()
	data, _ := coac.SimData()
	tuned := 0
	for _, cls := range data.Characters.Classes {
		for _, spec := range cls.Specs {
			want := (&coac.Character{Class: data.Class(cls.ID), SpecID: spec.ID, Level: 60}).Tuning()
			if want != 1 {
				tuned++
			}
			got := inSim(bare(cls.ID, spec.ID, nil, 0)).PseudoStats.DamageDealtMultiplier
			if math.Abs(got-want) > 1e-6 {
				t.Errorf("%s %s deals %.4f times its damage with no talents, want its tuning, %.4f", spec.Name, cls.Name, got, want)
			}
		}
	}
	if tuned < 50 {
		t.Errorf("only %d specs are tuned", tuned)
	}
}
