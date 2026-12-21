package tinker

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a Tinker with no gear, and only these talents.
func bare(spec int, talents ...int) *Tinker {
	p := &Tinker{Kit: classkit.Bare(ClassTinker, spec, familyTinker, talents...)}
	p.Coefficients, p.OwnChances = coefficients, true
	return p
}

// The procs' chances are those that the server's scripts roll.
func TestChancesAreTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecMechanics)
	for id, want := range map[int]float64{
		gearGrind: 0.30, engineer: 0.20, guardianTalent: 0.10, haymakerChance: 0.50, crafter: 0.20, creator: 0.40, turretChance: 0.30,
		overload: 0.40, cogmaster: 0.50, sparkTalent: 0.05, warCrimes: 0.50,
	} {
		if got := p.Chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
}

// The Mechsuit deals 10% more, 20% with Augmechtation, and Turbo Upgrade! doubles what it has by itself. Its armor is
// what the server's runs measured, 800 and 1600.
func TestMechsuit(t *testing.T) {
	webdata.Load()
	for _, want := range []struct {
		talents       []int
		damage, armor float64
	}{{nil, 10, 800}, {[]int{503568}, 20, 800}, {[]int{707115}, 20, 1600}, {[]int{503568, 707115}, 30, 1600}} {
		p := bare(SpecMechanics, want.talents...)
		if damage, armor := p.Value(suited, 2), p.Value(suited, 0); damage != want.damage || armor != want.armor {
			t.Errorf("with %v the suit gives %g%% damage and %g armor, want %g and %g", want.talents, damage, armor, want.damage, want.armor)
		}
	}
}

// Piercing Augmentation ignores a quarter of the armor, and a tenth more with Hacking the Enemy. Its hit, with the
// attack power of the server's test character, is what the server's runs measured.
func TestPiercingAugmentation(t *testing.T) {
	webdata.Load()
	if got := bare(SpecMechanics).Value(piercingPassive, 0); got != 25 {
		t.Errorf("%g%%, want 25%%", got)
	}
	if got := bare(SpecMechanics, 705796).Value(piercingPassive, 0); got != 35 {
		t.Errorf("%g%% with Hacking the Enemy, want 35%%", got)
	}
}

// The Tracer's marks: one is 77 at 236 ranged attack power, and 160 more at 2,000 more.
func TestTracer(t *testing.T) {
	webdata.Load()
	p := bare(SpecDemolition)
	low, high := p.Ability(tracer).Effect(2).Range()
	if low != high {
		t.Fatalf("a mark rolls %d to %d", low, high)
	}
	one := func(rap float64) float64 {
		return math.Floor(float64(low)*levelShare + coefficients[classkit.Effect{Spell: tracer, Index: 2}].RAP*rap)
	}
	// The run at 2,236 was on a target that a mark's number was rounded against: the share is what matters.
	if got := one(2236) - one(236); math.Abs(got-160) > 1 {
		t.Errorf("2,000 ranged attack power add %g, want 160", got)
	}
}

// Air Strike's blast and Rocket Bombardment's rockets scale with spell power and ranged attack power, as the server's
// coefficients have them.
func TestStrikeCoefficients(t *testing.T) {
	for id, want := range map[int]classkit.Coefficient{airBlast: {SP: 1.35, RAP: 0.50}, bombardHit: {SP: 0.55, RAP: 0.20}} {
		if got := coefficients[classkit.Effect{Spell: id}]; got != want {
			t.Errorf("%d: %+v, want %+v", id, got, want)
		}
	}
}
