package witchdoctor

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a Witch Doctor with no gear, and only these talents.
func bare(spec int, talents ...int) *WitchDoctor {
	return &WitchDoctor{Kit: classkit.Bare(ClassWitchDoctor, spec, familyWitchDoctor, talents...)}
}

// mean is the middle of what an effect rolls.
func mean(a *coac.Ability, i int) float64 {
	e := a.Effect(i)
	lo, hi := e.Range()
	return a.RollAt(e, a.Level, float64(lo+hi)/2)
}

// The spells' damage at level 60 is what the server's conformance runs measured
// (apps/coa-gameplay-test/conformance/classes/witch_doctor.json in the server's source), with the stats they noted.
func TestDamageIsTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecVoodoo)
	shares := p.coefficients()
	for _, want := range []struct {
		name    string
		id, i   int
		sp, rap float64
		dealt   float64
	}{
		{"a Shadow Puppet", 501087, 0, 0, 0, 164},
		{"Shadowflare", 501146, 0, 20000, 47, 7606.7},
		{"a tick of Hex of Malice", 504608, 0, 0, 0, 159.06},
		{"Spirit Glaive", 562719, 0, 0, 47, 573},
		{"Spirit Eclipse's blast", eclipseWide, 0, 0, 47, 135},
	} {
		a := p.Ability(want.id)
		share := shares[classkit.Effect{Spell: p.First(a), Index: want.i}]
		if got := mean(a, want.i) + share.SP*want.sp + share.RAP*want.rap; math.Abs(got-want.dealt) > 1.5 {
			t.Errorf("%s deals %.1f, want %.1f", want.name, got, want.dealt)
		}
	}
}

// Overflowing Juju raises the shares of spell power by a fifth.
func TestOverflowingJuju(t *testing.T) {
	webdata.Load()
	plain, more := bare(SpecVoodoo).coefficients(), bare(SpecVoodoo, overflowing).coefficients()
	for _, id := range []int{wrath, juju, shadowflare, arrow, hexfireWrath} {
		e := classkit.Effect{Spell: id}
		if got := more[e].SP / plain[e].SP; math.Abs(got-1.2) > 1e-9 {
			t.Errorf("%d has %.3f of its share with Overflowing Juju, want 1.2", id, got)
		}
	}
}

// The procs' chances are those of their tooltips, which the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecVoodoo)
	for id, want := range map[int]float64{
		loaSpirits1: 0.08, loaSpirits2: 0.15, mojoMadness: 0.05, overflow: 0.15, traditional: 0.20, mass: 0.30, berserking: 0.25,
	} {
		if got := p.Chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
}
