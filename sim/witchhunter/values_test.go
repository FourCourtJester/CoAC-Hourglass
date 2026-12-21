package witchhunter

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a Witch Hunter with no gear, and only these talents.
func bare(spec int, talents ...int) *WitchHunter {
	return &WitchHunter{Kit: classkit.Bare(ClassWitchHunter, spec, familyWitchHunter, talents...)}
}

// The spells' damage at level 60 is what the server's conformance runs measured
// (apps/coa-gameplay-test/conformance/classes/witch_hunter.json in the server's source), on a character with 282 attack
// power and 239 ranged attack power, and the spell power they noted.
func TestDamageIsTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecInquisition)
	shares := p.coefficients()
	const ap, rap = 282.0, 239.0
	for _, want := range []struct {
		name  string
		id, i int
		sp    float64
		dealt float64
	}{
		{"Death Trap", deathTrapHit, 0, 0, 3382},
		{"Scourge Trap", scourgeHit, 0, 0, 4382},
		{"Scourge Trap with spell power", scourgeHit, 0, 10000, 24382},
		{"a tick of Shadow Trap", shadowTrapped, 0, 0, 845.0 / 4},
		{"a wave of Flourish", flourishPulse, 0, 0, 489},
		{"Stake", 681350, 0, 0, 747},
		{"a tick of Knight's Seal", sealCurse, 0, 0, 185},
		{"Chains of Darkness", chainsHit, 1, 0, 125},
		{"Chains of Darkness with spell power", chainsHit, 1, 20000, 11125},
		{"Vampiric Rage", rage, 0, 0, 357},
		{"a tick of Tormentor", 501349, 0, 0, 1109.4 / 7},
		{"Feast of Talons' tick", crows, 0, 0, 1817.7 / 6},
	} {
		a := p.Ability(want.id)
		share := shares[classkit.Effect{Spell: p.First(a), Index: want.i}]
		low, _ := a.Effect(want.i).Range()
		got := a.RollAt(a.Effect(want.i), a.Level, float64(low)) + share.AP*ap + share.RAP*rap + share.SP*want.sp
		if math.Abs(got-want.dealt) > 2.5 {
			t.Errorf("%s deals %.1f, want %.1f", want.name, got, want.dealt)
		}
	}
	blast := p.Ability(807710)
	if got := 2 * (blast.Value(0) + shares[classkit.Effect{Spell: brandBlast}].AP*ap); math.Abs(got-2658) > 3 {
		t.Errorf("Brand of the Damned deals %.0f to a demon, want 2,658", got)
	}
}

// Cinder and Ashes raises the shares of spell power by a quarter of it.
func TestCinderAndAshes(t *testing.T) {
	webdata.Load()
	plain, more := bare(SpecInquisition).coefficients(), bare(SpecInquisition, cinder).coefficients()
	for _, id := range []int{judgement, edgeMain, edgeOff} {
		e := classkit.Effect{Spell: id}
		if got := more[e].SP - plain[e].SP; math.Abs(got-0.25) > 1e-9 {
			t.Errorf("%d has %.2f more of the spell power, want 0.25", id, got)
		}
	}
}

// The procs' chances are those of their tooltips, which the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecInquisition)
	for id, want := range map[int]float64{
		slayerDark: 0.10, boltslinger: 0.25, slinging: 0.08, expulsion: 0.05, anguish: 0.05, raging: 0.50, lightbringer: 0.15,
		brushing2: 0.20, heavy: 0.25, everything: 0.15, shadowstorm: 0.20, grasp: 0.25, dawnKnight: 0.40,
	} {
		if got := p.Chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
	if got := p.Spells.Spell(sinned).ProcChance; got != 25 {
		t.Errorf("Flames of the Sinned has %d%%, want 25%%", got)
	}
}

// Houndmaster's hounds deal 8% more to creatures at level 60 (887093, AscensionClassTuningData.h's SummonEntries).
func TestHoundsTuning(t *testing.T) {
	webdata.Load()
	if got := bare(SpecHoundmaster).Value(summonTuning, 0); got != 8 {
		t.Errorf("Houndmaster's hounds deal %g%% more, want 8%%", got)
	}
}
