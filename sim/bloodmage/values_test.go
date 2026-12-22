package bloodmage

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a Bloodmage with no gear, and only these talents.
func bare(spec int, talents ...int) *Bloodmage {
	p := &Bloodmage{Kit: classkit.Bare(ClassBloodmage, spec, familyBloodmage, talents...)}
	p.Coefficients, p.OwnChances = coefficients, true
	return p
}

// The procs' chances are those that the server's runs measured, or that its scripts roll.
func TestChancesAreTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecAccursed)
	for id, want := range map[int]float64{
		fangOver: 0.20, battleweaver: 0.50, bloodRush: 0.20, soresTalent: 0.20, petrified: 0.10, lingering: 0.50, spice: 0.10,
	} {
		if got := p.Chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
}

// Rotclaw bleeds for what the server's runs measured: 584 over four seconds at the attack power of its test character,
// three times at most and twice as often with Iron Claws and Bloodmoon Strength.
func TestRotclaw(t *testing.T) {
	webdata.Load()
	const reference = 223.0
	a := bare(SpecEternal).Ability(503484)
	low, _ := a.Effect(1).Range()
	if got := 4 * (float64(low) + a.Bonus.APDotBonus*reference); math.Abs(got-584) > 2 {
		t.Errorf("the bleed deals %.0f, want 584", got)
	}
	with := bare(SpecEternal, ironClaws, moonStrength).Ability(503484)
	stacks := with.Mods.Apply(coac.SpellModMaxAuraStacks, float64(with.StackAmount))
	every := with.Mods.Apply(coac.SpellModActivationTime, float64(with.Effect(1).Amplitude))
	if stacks != 3 || every != 500 {
		t.Errorf("it stacks %g times and ticks every %g ms, want 3 and 500", stacks, every)
	}
}

// Rotclaw's first hit brings 6.3 to 16.7 Rage, its own energize's (live-2026-12-19.2), not Ravenous Strike's.
func TestRotclawRage(t *testing.T) {
	webdata.Load()
	p := bare(SpecEternal)
	if low, high := p.Ability(rotclawRage).Effect(0).Range(); low != 63 || high != 167 {
		t.Errorf("%d to %d tenths, want 63 to 167", low, high)
	}
}

// Taldaram's Torment ticks 30% more often with Fearmonger, as the server has it, and not in 30% less time.
func TestFearmonger(t *testing.T) {
	less := 1 + bareValue(fearmonger, 0)/100
	if got, want := 3000*less*(1/(2-less)/less), 3000/1.3; math.Abs(got-want) > 1 {
		t.Errorf("a tick every %.0f ms, want %.0f", got, want)
	}
}

func bareValue(id, i int) float64 {
	webdata.Load()
	return bare(SpecSanguine).Value(id, i)
}

// Thirst's numbers: 10% more from Valanar's Vengeance, 3% from Bloodmoon Blast, 10% from Vampiric Fang and 7% off the
// cast for each, and 30% less damage each time Insatiable takes its toll.
func TestThirst(t *testing.T) {
	for _, want := range []struct {
		id, i int
		value float64
	}{{thirst, 1, 10}, {thirst, 2, 3}, {fangScale, 2, 10}, {thirstCast, 2, -7}, {insatiated, 0, -30}, {ravened, 0, 100}, {sated, 0, 10}} {
		if got := bareValue(want.id, want.i); got != want.value {
			t.Errorf("effect %d of %d is %g, want %g", want.i, want.id, got, want.value)
		}
	}
}

// An empowered Heartbreak gives 165 attack and spell power at 60, and Visceral Power 95 more to the one who cast it, as
// its tooltip says.
func TestHeartbreakValues(t *testing.T) {
	webdata.Load()
	p := bare(SpecFleshweaver, heartbreak)
	if give, more := p.Value(572895, 1), p.Value(visceral, 0); give != 165 || more != 95 {
		t.Errorf("%g and %g, want 165 and 95", give, more)
	}
}
