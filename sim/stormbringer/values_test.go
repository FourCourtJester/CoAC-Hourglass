package stormbringer

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a Stormbringer with no gear, and only these talents.
func bare(spec int, talents ...int) *Stormbringer {
	webdata.Load()
	p := &Stormbringer{Kit: classkit.Bare(ClassStormbringer, spec, familyStormbringer, talents...)}
	// The generic player reads the shares the data only has in tooltips.
	p.G.TooltipCoefficients = true
	return p
}

func near(got, want, share float64) bool { return math.Abs(got-want) <= math.Abs(want)*share }

// The procs' chances are those the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	p := bare(SpecLightning)
	for id, want := range map[int]float64{
		electrocutioner: 0.05, lightningRod: 0.15, strikesTwice: 0.25, thunderWave: 0.05, stormChaser: 0.33,
		waterfall: 1, auratChance: 0.15,
	} {
		if got := p.Chance(id); !near(got, want, 1e-6) {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
	// Each Static raises a chance by a twentieth of itself: Lightning Rod's 15% is 90% with a hundred.
	if each := p.Value(staticCharge, 1); each != 5 {
		t.Errorf("each Static raises a chance by %g%%, want 5%%", each)
	}
}

// average is what effect i of the spell deals on average with so much spell power and the share of it the sim gives it,
// and its talents' multiplier.
func (p *Stormbringer) average(id, i int, periodic bool, share, power float64) float64 {
	a := p.Ability(id)
	e := a.Effect(i)
	if share == 0 {
		share, _ = a.Coefficients(i, periodic)
	}
	lowest, highest := e.Range()
	low, high := a.RollAt(e, 60, float64(lowest)), a.RollAt(e, 60, float64(highest))
	return ((low+high)/2 + share*power) * a.DamageMultiplier(periodic)
}

// The server's runs measured these hits with 20,000 spell power. Its tuning of the class raises each by 38%, which the
// sim gives the character itself.
func TestMeasuredHits(t *testing.T) {
	const tuning, power = 1.38, 20000
	lightning, wind := bare(SpecLightning), bare(SpecWind)
	for _, want := range []struct {
		name     string
		p        *Stormbringer
		spell, i int
		periodic bool
		share    float64
		times    float64
		want     float64
	}{
		{"Call Lightning", lightning, 501395, 0, false, 0, 1, 29240},
		{"Shock", lightning, 504634, 0, false, 0, 1, 15880},
		{"Arm of Thorim", lightning, 567520, 0, false, 0, 1, 38055},
		{"Electrocute", lightning, 501428, 0, false, 0, 1, 13294},
		{"Forked Lightning", lightning, 582304, 0, false, 0, 1, 14438},
		{"Discharge", lightning, 807259, 0, false, 0, 1, 7307},
		{"Conjure Storm", lightning, 501420, 0, false, 0, 1, 6460},
		{"Volt's six ticks", lightning, 501409, 0, true, 0, 6, 32800},
		{"Eye of the Storm's three ticks", lightning, eyeTick, 0, false, eyeTickPower, 3, 34600},
		{"Thunder Wave", lightning, thunderWaveHit, 0, false, wavePower, 1, 18300},
		{"Ride the Lightning", lightning, rideTheLightning, 2, false, ridePower, 1, 14345},
		{"Thunder Fist", lightning, thunderFist, 0, false, thunderFistPower, 1, 13248},
		{"Aeroblast", wind, aeroblast, 0, false, 0, 1, 19290},
		{"a tick of Updraft", wind, updraft, 0, true, updraftPower, 1, 2118},
		{"Gale", wind, 570141, 0, false, 0, 1, 12209},
	} {
		got := want.p.average(want.spell, want.i, want.periodic, want.share, power) * want.times * tuning
		if !near(got, want.want, 0.02) {
			t.Errorf("%s deals %.0f, want %.0f", want.name, got, want.want)
		}
	}
}

// What talents make of a spell's share of spell power, as the server's runs measured it.
func TestTalentsShares(t *testing.T) {
	for _, want := range []struct {
		name    string
		spec    int
		spell   int
		talents []int
		share   float64
	}{
		{"Call Lightning with Invoking Storms", SpecLightning, 501395, []int{707793}, 1.30},
		{"Arm of Thorim with Invoking Storms", SpecLightning, 567520, []int{707793}, 1.56},
		{"Shock with Master Elementalist", SpecWind, 504634, []int{705662}, 0.65},
		{"Aeroblast with Master Elementalist", SpecWind, aeroblast, []int{705662}, 0.835},
	} {
		if got, _ := bare(want.spec, want.talents...).Ability(want.spell).Coefficients(0, false); !near(got, want.share, 1e-3) {
			t.Errorf("%s has %.4f of spell power, want %.4f", want.name, got, want.share)
		}
	}
}

// What talents change about the spells' values.
func TestTalentsValues(t *testing.T) {
	for _, want := range []struct {
		name      string
		got, want float64
	}{
		{"Storm Ascendance", bare(SpecLightning).Value(ascendance, 1), 20},
		{"Storm Ascendance with Power Surge", bare(SpecLightning, 800699).Value(ascendance, 1), 30},
		{"its seconds with Ascension", bare(SpecLightning, 301260).Duration(ascendance).Seconds(), 25},
		{"Shock's ticks' share", bare(SpecLightning).Value(shockShare, 0), 10},
		{"with Voltaic Bursts", bare(SpecLightning, 705639).Value(shockShare, 0), 15},
		{"Fulmination", bare(SpecLightning, 707792).Value(volt, 1), 30},
		{"Fast as Lightning", bare(SpecLightning, 570057).Value(electrocuting, 2), 20},
		{"Thundershocker", bare(SpecLightning, thundershocker).Value(stormRooted, 2), 30},
		{"Superconductor", bare(SpecLightning, superconductor).Value(superconductor, 0), 1},
		{"Discharge's mana with Concentrated Static", bare(SpecLightning, 570722).Value(807259, 1), 20},
		{"Invigoration", bare(SpecWind).Value(invigorated, 0), 3},
		{"Invigoration with Aurat Scripts", bare(SpecWind, auratScripts).Value(invigorated, 0), 5},
		{"its seconds with Everlasting Invigoration", bare(SpecWind, 707800).Duration(invigorated).Seconds(), 25},
		{"Unshackle's haste", bare(SpecWind).Value(unshackle, 2), 30},
		{"with Unbound Elementalist", bare(SpecWind, 705702).Value(unshackle, 2), 36},
		{"Unshackle's damage with Unbound Elementalist", bare(SpecWind, 705702).Value(unshackle, 1), 30},
		{"Skyfall", bare(SpecWind).Value(skyfallHit, 0), 2683},
		{"Windpelt with Power the Elements", bare(SpecWind, 707799).Ability(windpelt).DamageMultiplier(false), 1.2},
		{"Updraft's seconds with Quickdraft", bare(SpecWind, 707801).Duration(updraft).Seconds(), 26},
		{"the seconds between its ticks", bare(SpecWind, 707801).Ability(updraft).Mods.Apply(coac.SpellModActivationTime, 3), 2.1},
	} {
		if !near(want.got, want.want, 1e-3) {
			t.Errorf("%s: %g, want %g", want.name, want.got, want.want)
		}
	}
}
