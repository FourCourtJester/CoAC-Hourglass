package venomancer

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a Venomancer with no gear, and only these talents.
func bare(spec int, talents ...int) *Venomancer {
	p := &Venomancer{Kit: classkit.Bare(ClassVenomancer, spec, familyVenomancer, talents...)}
	p.OwnChances = true
	return p
}

// The spells' damage at level 60 is what the server's conformance runs measured
// (apps/coa-gameplay-test/conformance/classes/venomancer.json in the server's source), with the spell power they noted,
// on a character with 282 attack power.
func TestDamageIsTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecStalking)
	shares := p.coefficients()
	const ap = 282.0
	for _, want := range []struct {
		name  string
		id, i int
		sp    float64
		dealt float64
	}{
		{"Spindlebind", 502895, 0, 0, 446},
		{"Spindlebind with spell power", 502895, 0, 5000, 2446},
		{"Venom Fang", 502903, 0, 0, 293.5},
		{"Venom Fang with spell power", 502903, 0, 5000, 2293.5},
		{"Nerubian Sting", 502911, 1, 0, 431.5},
		{"Nerubian Sting with spell power", 502911, 1, 5000, 1681.5},
		{"Contagion", contagious, 0, 0, 90},
		{"a tick of Wicked Poison", wicked, 0, 0, 67},
		{"a tick of Wicked Poison with spell power", wicked, 0, 20000, 1200.2},
		{"Brood Trap", broodTrapHit, 0, 0, 862},
		{"Brood Trap with spell power", broodTrapHit, 0, 20000, 30862},
		{"a Fungarian", fungarianHit, 0, 0, 223.16},
		{"a tick of Rotfang", 807605, 0, 0, 80},
		{"a tick of Facemelter", 572901, 0, 0, 139},
		{"a tick of Withering Venom", 707090, 0, 0, 370},
		{"a tick of Beetle Slime", slime, 0, 0, 49.5},
	} {
		a := p.Ability(want.id)
		share := shares[classkit.Effect{Spell: p.First(a), Index: want.i}]
		low, high := a.Effect(want.i).Range()
		got := a.RollAt(a.Effect(want.i), a.Level, float64(low+high)/2) + share.AP*ap + share.SP*want.sp
		if math.Abs(got-want.dealt) > 3 {
			t.Errorf("%s deals %.1f, want %.1f", want.name, got, want.dealt)
		}
	}
}

// What Brood Marks multiply a spell by is what the server measured for Widowmaker, from 640.
func TestBroodMarks(t *testing.T) {
	for marks, want := range map[int]float64{1: 800, 2: 1024, 3: 1312, 4: 1664, 5: 2240} {
		if got := 640 * markStrength[marks]; math.Abs(got-want) > 0.5 {
			t.Errorf("%d Brood Marks: %.0f, want %.0f", marks, got, want)
		}
	}
}

// Serpent's Embrace raises the share of spell power, and Withered that of Withering Venom.
func TestShares(t *testing.T) {
	webdata.Load()
	plain := bare(SpecRot).coefficients()
	for _, want := range []struct {
		spec, talent, id int
		more             float64
	}{{SpecRot, embrace1, fang, 1.15}, {SpecRot, embrace2, fang, 1.30}, {SpecStalking, withered, withering, 1.15}, {SpecFortitude, venomics, blighted, 1.30}} {
		e := classkit.Effect{Spell: want.id}
		if got := bare(want.spec, want.talent).coefficients()[e].SP / plain[e].SP; math.Abs(got-want.more) > 1e-9 {
			t.Errorf("%d raises the share of %d by %.3f, want %.3f", want.talent, want.id, got, want.more)
		}
	}
}

// The procs' chances are those of their tooltips, which the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecRot)
	for id, want := range map[int]float64{
		blight: 0.30, adrenal: 0.25, weakening: 0.35, rotLich: 0.20, rottingAway: 0.15, growth: 0.35, infestation: 0.10, coils: 0.08,
		cycle: 0.20, vile: 0.10, deathSpray: 0.05, contagion: 0.30, eruption: 0.25, neurotoxins: 0.40, acidfang: 0.40,
		deadlySting: 0.10, spiderLord: 0.40, tome: 0.08, avatar: 0.10, weaverForm: 0.15,
	} {
		if got := p.Chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
}

// The character's creatures hit as the server's summon scripts have them (AscensionVenomancerSummons.cpp, ADR 0036),
// and a tick of Cloud of Rot deals what the server measured at level 60.
func TestCreatures(t *testing.T) {
	pair := func(low, high float64) [2]float64 { return [2]float64{low, high} }
	for _, want := range []struct {
		name      string
		got, want [2]float64
	}{
		{"a Spiderling", pair(bites(60, 282, 0, true)), pair(14.81+14.1, 18.51+21.15)},
		{"a Spiderling with spell power", pair(bites(60, 282, 500, true)), pair(14.81+35, 18.51+52.5)},
		{"a Scarab", pair(bites(60, 282, 500, false)), pair(14.1, 21.15)},
		{"a Fungarian", pair(blows(60, 0)), pair(34.56, 43.2)},
		{"a Fungarian with spell power", pair(blows(60, 500)), pair(34.56+55, 43.2+70)},
	} {
		if math.Abs(want.got[0]-want.want[0]) > 0.05 || math.Abs(want.got[1]-want.want[1]) > 0.05 {
			t.Errorf("%s deals %.2f to %.2f, want %.2f to %.2f", want.name, want.got[0], want.got[1], want.want[0], want.want[1])
		}
	}
	if got := cloudDamage * summonScale(60); math.Abs(got-565) > 0.5 {
		t.Errorf("Cloud of Rot deals %.1f, want 565", got)
	}
}

// Wilt and Spore take a fifth of spell power.
func TestWiltAndSporeShares(t *testing.T) {
	webdata.Load()
	shares := bare(SpecRot).coefficients()
	for _, id := range []int{wilt, spore} {
		if got := shares[classkit.Effect{Spell: id}].SP; got != 0.20 {
			t.Errorf("%d takes %.3f of spell power, want 0.20", id, got)
		}
	}
}
