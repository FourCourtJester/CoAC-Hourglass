package suncleric

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a Sun Cleric with no gear, and only these talents.
func bare(spec int, talents ...int) *SunCleric {
	p := &SunCleric{Kit: classkit.Bare(ClassSunCleric, spec, familySunCleric, talents...)}
	p.OwnChances = true
	return p
}

// The spells' damage at level 60 is what the server's conformance runs measured with no spell power and with more
// (apps/coa-gameplay-test/conformance/classes/sun_cleric.json in the server's source).
func TestDamageIsTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecPiety)
	shares := p.coefficients()
	for _, want := range []struct {
		name  string
		id, i int
		none  float64
		sp    float64 // What each point of spell power adds.
	}{
		{"Dawnsear", 554406, 0, 708.5, 1},
		{"Rapture", 807372, 0, 908.5, 2},
		{"a tick of Radiant Flame", 560867, 0, 182.5, 0.20692},
		{"Solar Flare", solarFlare, 1, 136.5, 0.26},
		{"Sun Ray", sunRay, 0, 808.5, 1},
		{"Glare", 807870, 1, 93.5, 0.2741},
		{"Justicar's Wrath", justicar, 0, 518.5, 0.55},
		{"Sunflare", 502396, 0, 567.5, 2.5 / 3.5},
	} {
		a := p.Ability(want.id)
		share := shares[classkit.Effect{Spell: p.First(a), Index: want.i}].SP
		if got := mean(a, want.i); math.Abs(got-want.none) > 1 {
			t.Errorf("%s deals %.1f, want %.1f", want.name, got, want.none)
		}
		if math.Abs(share-want.sp) > 1e-3 {
			t.Errorf("%s has %.4f of spell power, want %.4f", want.name, share, want.sp)
		}
	}
}

// mean is the middle of what an effect rolls.
func mean(a *coac.Ability, i int) float64 {
	e := a.Effect(i)
	lo, hi := e.Range()
	return a.RollAt(e, a.Level, float64(lo+hi)/2)
}

// Grace adds to the spell power of Dawnsear and Sunflare, and Sun's Gift attack power to Horusath Blast.
func TestTalentsShares(t *testing.T) {
	webdata.Load()
	shares := bare(SpecPiety, grace).coefficients()
	if got := shares[classkit.Effect{Spell: dawnsear}].SP; math.Abs(got-1.2) > 1e-6 {
		t.Errorf("Dawnsear has %.4f of spell power with Grace, want 1.2", got)
	}
	if got := shares[classkit.Effect{Spell: sunflare}].SP; math.Abs(got-(2.5/3.5+0.1)) > 1e-6 {
		t.Errorf("Sunflare has %.4f of spell power with Grace, want 0.8143", got)
	}
	if got := bare(SpecValkyrie, sunsGift).coefficients()[classkit.Effect{Spell: horusath}].AP; got != 0.25 {
		t.Errorf("Horusath Blast has %g of attack power with Sun's Gift, want 0.25", got)
	}
}

// The procs' chances are those the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecPiety)
	for id, want := range map[int]float64{
		searing: 0.40, heavensFire: 0.10, spears: 0.15, triumph: 0.20, burningHeat: 0.30,
		odyn: 0.20, sunsworn: 0.10, purity: 0.08, knight: 0.20, arrival: 0.40,
	} {
		if got := p.Chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
}

// What a talent makes of another spell's values is in the data, and counts once.
func TestTalentsCountOnce(t *testing.T) {
	webdata.Load()
	for _, want := range []struct {
		name         string
		spec, talent int
		id, i        int
		value        float64
	}{
		{"Sunrise's damage with Holy Fervor", SpecPiety, holyFervor, sunrise, 0, 24},
		{"Sunset's crit chance with Holy Fervor", SpecPiety, holyFervor, sunset, 0, 24},
		{"Vow of the Valkyr's damage with Holy Giant", SpecValkyrie, holyGiant, vowOfValkyr, 1, 20},
		{"Vow of the Eclipse's second strike with Twilight", SpecPiety, twilight, eclipseMore, 1, 20},
		{"Vow of Grace's mana with Luminary Mendicant", SpecSeraphim, luminary, graceShare, 0, 10},
	} {
		if got := bare(want.spec, want.talent).Value(want.id, want.i); got != want.value {
			t.Errorf("%s is %g, want %g", want.name, got, want.value)
		}
	}
}
