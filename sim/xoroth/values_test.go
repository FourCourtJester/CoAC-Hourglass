package xoroth

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/coac/webdata"
)

// bare is a Knight of Xoroth with no gear, and only these talents.
func bare(spec int, talents ...int) *Knight {
	p := &Knight{Kit: classkit.Bare(ClassKnightOfXoroth, spec, familyXoroth, talents...)}
	p.OwnChances = true
	return p
}

// mean is the middle of what an effect rolls.
func mean(a *coac.Ability, i int) float64 {
	e := a.Effect(i)
	lo, hi := e.Range()
	return a.RollAt(e, a.Level, float64(lo+hi)/2)
}

// The spells' damage at level 60 is what the server's conformance runs measured
// (apps/coa-gameplay-test/conformance/classes/knight_of_xoroth.json in the server's source). The Knight's damage is cut
// by a fifth there, as it is in the sim.
func TestDamageIsTheServers(t *testing.T) {
	webdata.Load()
	const tuning = 0.8
	p := bare(SpecHellfire)
	shares := p.coefficients()
	for _, want := range []struct {
		name             string
		id, i            int
		power            float64 // The attack power it was measured with.
		fires            float64 // How much Demonfire it took.
		dealt            float64
		spell, spellWith float64 // Spell power, and the damage with it, if measured.
	}{
		// The server counted sixty casts of each.
		{"Flames of Xoroth", 573448, 0, 416, 1, 19072.8 / 60, 3000, 116272.8 / 60},
		{"Hellmaw", 573336, 2, 416, 1, 16047.4 / 60, 3000, 47151.4 / 60},
		{"Implosion", implosion, 1, 416, 1, 20745.6 / 60, 3000, 164745.6 / 60},
		{"Flesh Hook", 501490, 0, 416, 0, 204.5 / 0.9125, 0, 0}, // The dummy's armor leaves 91%.,
	} {
		a := p.Ability(want.id)
		share := shares[classkit.Effect{Spell: p.First(a), Index: want.i}]
		mult := tuning * (1 + want.fires*p.perFire(a))
		rest := want.dealt/mult - mean(a, want.i) - share.AP*want.power
		if want.name == "Implosion" {
			// It has a quarter of the character's Strength too, which wasn't written down.
			rest = math.Max(0, rest-share.Strength*400)
		}
		if math.Abs(rest) > 0.05*want.dealt {
			t.Errorf("%s deals %.0f, want %.0f", want.name, (want.dealt/mult-rest)*mult, want.dealt)
		}
		if want.spell > 0 {
			if got := (want.spellWith - want.dealt) / want.spell / mult; math.Abs(got-share.SP) > 0.01 {
				t.Errorf("%s has %.3f of spell power, want %.3f", want.name, share.SP, got)
			}
		}
	}
}

// What each Demonfire adds is what the server multiplies by.
func TestDemonfire(t *testing.T) {
	webdata.Load()
	p := bare(SpecWar)
	for _, want := range []struct {
		name    string
		id      int
		most    float64
		least   float64
		against float64
	}{
		{"Skulltaker", 803900, 6, 1, 3.5},
		{"Flames of Xoroth", 573448, 6, 1, 2.6667},
		{"Warbringer", 802586, 6, 1, 1.7627},
		{"Hellmaw", 573336, 3, 1, 1.3333},
	} {
		each := p.perFire(p.Ability(want.id))
		if got := (1 + want.most*each) / (1 + want.least*each); math.Abs(got-want.against) > 0.001 {
			t.Errorf("%s with %g Demonfire deals %.4f of what it does with %g, want %.4f", want.name, want.most, got, want.least, want.against)
		}
	}
}

// The procs' chances are those the server rolls.
func TestChancesAreTheServers(t *testing.T) {
	webdata.Load()
	p := bare(SpecWar)
	for id, want := range map[int]float64{
		omen: 0.10, dread: 0.15, hellBlender: 0.40, hellborn1: 0.05, hellborn2: 0.10, rebuke: 0.15,
		reprimand: 0.20, partners: 0.25, splinters: 0.30, curseFromHell: 0.15,
	} {
		if got := p.Chance(id); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d: %g, want %g", id, got, want)
		}
	}
}

// Ragefist lets the character have 10 more Rage, or 20.
func TestRagefist(t *testing.T) {
	_, spells := coac.SimData()
	for want, talents := range map[float64][]int{0: nil, 10: {300384}, 20: {301356}} {
		if got := bare(SpecWar, talents...).G.Coac.MoreRage(spells); got != want {
			t.Errorf("%v more Rage with the talents %v, want %v", got, talents, want)
		}
	}
}
