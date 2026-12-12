package felsworn_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/felsworn"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	twin        = 547211
	twinMain    = 803462
	twinOff     = 520243
	smite       = 501321
	smiteAgain  = 803467
	fireball    = 501288
	demon       = 804216
	felfury     = 800058
	rush        = 500423
	blood       = 802075
	reckoning   = 802058
	assault     = 803475
	assaultMain = 520262
	assaultOff  = 572585
	annihilan   = 572804
	annihilMain = 801913
	dance       = 800598
	illidari    = 561216
	immolation  = 572617
	pulse       = 800208
	ruin        = 501298
	ruinBurn    = 805748
	chaos       = 706420
	chaosBurst  = 802676
	infernal    = 560284
	fiend       = 572183
	felstrike   = 802678
	carve       = 800206
	carveHit    = 803715
	felrend     = 563268
	doomscar    = 563271
	hatred      = 805239
	hatredHit   = 807347
)

// Twin Slice strikes with each hand and is worth a Felfury, and Azzinoth's Assault takes two.
func TestFelfury(t *testing.T) {
	f := Run(t, Priority(class.Build(t, felsworn.SpecSlayer, Only(801904)), Cast(assault), Cast(twin)), 20)
	if !Near(f.Casts[twin], 2*f.Casts[assault], 0.05) {
		t.Errorf("%.1f Twin Slices for %.1f Azzinoth's Assaults, want two each", f.Casts[twin], f.Casts[assault])
	}
	if f.Casts[twinMain] != f.Casts[twin] || f.Casts[twinOff] != f.Casts[twin] || f.Casts[assaultOff] != f.Casts[assault] {
		t.Errorf("a Twin Slice strikes %.2f and %.2f times", f.Casts[twinMain]/f.Casts[twin], f.Casts[twinOff]/f.Casts[twin])
	}
}

// With Twin Fury, each hand's crit is worth a Felfury more.
func TestTwinFury(t *testing.T) {
	f := Run(t, Priority(class.Build(t, felsworn.SpecSlayer, Only(801904, 801892)), Cast(assault), Cast(twin)), 100)
	made := f.Casts[twin] + f.Crits[twinMain] + f.Crits[twinOff]
	if !Near(made, 2*f.Casts[assault], 0.06) {
		t.Errorf("%.1f Felfury made and %.1f spent", made, 2*f.Casts[assault])
	}
}

// Inner Demon lasts 5 sec for each Felfury, and Azzinoth's Assault 3 sec more each.
func TestInnerDemon(t *testing.T) {
	f := Run(t, Priority(class.Build(t, felsworn.SpecInfernal, None), Cast(demon), Cast(fireball)), 10)
	if per := f.Uptime[demon] / f.Casts[demon]; per < 3.5 || per > 5.5 {
		t.Errorf("%.1f sec for each Felfury, want 5 at most", per)
	}
	six := Run(t, Priority(class.Build(t, felsworn.SpecInfernal, None), Line{ID: demon, Stacked: felfury, AtLeast: 6, Without: demon}, Cast(fireball)), 10)
	if per := six.Uptime[demon] / six.Casts[demon]; per < 27 || per > 30.5 {
		t.Errorf("%.1f sec for six Felfury, want 30", per)
	}
	if got := f.Crits[smiteAgain]; got != 0 {
		t.Errorf("%.1f copies of Sargeron Smite crit", got)
	}
}

// Sargeron Smite strikes again for all of its damage while Inner Demon is up, and not without.
func TestSmiteStrikesAgain(t *testing.T) {
	calm := Run(t, Priority(class.Build(t, felsworn.SpecInfernal, None), Cast(smite), Cast(fireball)), 20)
	if calm.Casts[smiteAgain] != 0 || !Near(calm.Landed(fireball), 2*calm.Casts[smite], 0.06) {
		t.Errorf("%.1f copies for %.1f Smites and %.1f Fireballs, want none, and two Fireballs each", calm.Casts[smiteAgain], calm.Casts[smite], calm.Casts[fireball])
	}
	f := Run(t, Priority(class.Build(t, felsworn.SpecInfernal, None), Line{ID: demon, Stacked: felfury, AtLeast: 6, Without: demon},
		Line{ID: smite, Aura: demon}, Cast(fireball)), 50)
	per, again := f.Damage[smite]/f.Landed(smite), f.Damage[smiteAgain]/f.Casts[smiteAgain]
	if !Near(f.Casts[smiteAgain], f.Landed(smite), 0.02) || again < per || again > 1.25*per {
		t.Errorf("%.1f copies of %.0f for %.1f hits of %.0f", f.Casts[smiteAgain], again, f.Landed(smite), per)
	}
}

// Annihilan Strike surely crits above 75% health, and Dancing Blades strikes five enemies for each crit.
func TestAnnihilanAndDancingBlades(t *testing.T) {
	f := RunOn(t, Priority(class.Build(t, felsworn.SpecSlayer, Only(801903)), Cast(annihilan)), 50, Enemies(8, proto.MobType_MobTypeHumanoid))
	if f.Crits[annihilMain] < 0.25*f.Casts[annihilMain] {
		t.Errorf("%.0f%% of Annihilan Strikes crit", 100*f.Crits[annihilMain]/f.Casts[annihilMain])
	}
	crits := f.Crits[annihilMain] + f.Crits[801914]
	if got := (f.Landed(dance) + f.Misses[dance]) / crits; got < 4.4 || got > 5.2 {
		t.Errorf("Dancing Blades strikes %.1f enemies for each crit, want 5", got)
	}
}

// Fury of the Illidari asks for Inner Demon, has two charges, and strikes six times with each hand.
func TestFuryOfTheIllidari(t *testing.T) {
	build := class.Build(t, felsworn.SpecSlayer, Only(561216))
	if f := Run(t, Priority(build, Cast(illidari)), 5); f.Casts[illidari] != 0 {
		t.Errorf("%.1f without Inner Demon", f.Casts[illidari])
	}
	f := Run(t, Priority(build, Line{ID: demon, Stacked: felfury, AtLeast: 2, Without: demon}, Cast(illidari), Cast(twin)), 20)
	if f.Casts[illidari] < 4 || f.Casts[illidari] > 5 {
		t.Errorf("%.1f in five minutes, want two and three more", f.Casts[illidari])
	}
	if got := (f.Casts[twinMain] - f.Casts[twin]) / f.Casts[illidari]; got < 5.5 || got > 6 {
		t.Errorf("%.2f strikes each, want 6", got)
	}
}

// Immolation Aura burns every 3 sec, and every 2.25 with Consumed By Fel.
func TestImmolation(t *testing.T) {
	for talent, want := range map[int]float64{0: 100, 300485: 133} {
		f := Run(t, Priority(class.Build(t, felsworn.SpecSlayer, Only(800207, talent)), Line{ID: immolation, Without: immolation}), 5)
		if !Near(f.Casts[pulse], want, 0.03) {
			t.Errorf("%.1f pulses with talent %d, want %.0f", f.Casts[pulse], talent, want)
		}
	}
}

// Ruin takes two Felfury, and burns for 30% more with Inner Demon.
func TestRuin(t *testing.T) {
	calm := Run(t, Priority(class.Build(t, felsworn.SpecInfernal, Only(801895)), Cast(ruin), Cast(fireball)), 20)
	if calm.Casts[ruinBurn] != 0 || !Near(calm.Landed(fireball), 2*calm.Casts[ruin], 0.06) {
		t.Errorf("%.1f Fireballs for %.1f Ruins, with %.1f burns", calm.Casts[fireball], calm.Casts[ruin], calm.Casts[ruinBurn])
	}
}

// Bane of Chaos ticks seven times in 21 sec, and bursts every 6 sec with Inner Demon.
func TestBaneOfChaos(t *testing.T) {
	f := Run(t, Priority(class.Build(t, felsworn.SpecInfernal, Only(704368)), Cast(blood), Line{ID: demon, Stacked: felfury, AtLeast: 6}, Line{ID: chaos, Missing: true}), 20)
	if per := f.Landed(chaos)/(f.Casts[chaos]-f.Misses[chaos]) - 1; per < 6.3 || per > 7.1 {
		t.Errorf("%.2f ticks for each, want 7", per)
	}
	if f.Crits[chaos] == 0 || f.Casts[chaosBurst] < 6 || f.Casts[chaosBurst] > 16 {
		t.Errorf("%.1f ticks crit, with %.1f bursts", f.Crits[chaos], f.Casts[chaosBurst])
	}
}

// An Infernal swings every 2 sec for 15.
func TestInfernal(t *testing.T) {
	f := Run(t, Priority(class.Build(t, felsworn.SpecInfernal, Only(560284)), Cast(infernal)), 10)
	if got := f.Casts[fiend] / f.Casts[infernal]; got < 6 || got > 7.1 {
		t.Errorf("%.1f swings from each Infernal, want 7", got)
	}
}

// Reckoning is for ten seconds: Fel Fireball at once, for nothing, on four enemies.
func TestReckoning(t *testing.T) {
	f := RunOn(t, Priority(class.Build(t, felsworn.SpecInfernal, Only(802058)), Cast(reckoning), Line{ID: fireball, Aura: reckoning}), 10, Enemies(6, proto.MobType_MobTypeHumanoid))
	if f.Casts[fireball] < 24 || f.Casts[fireball] > 33 || !Near(f.Landed(fireball)+f.Misses[fireball], 4*f.Casts[fireball], 0.02) {
		t.Errorf("%.1f Fireballs on %.1f enemies in three Reckonings", f.Casts[fireball], (f.Landed(fireball)+f.Misses[fireball])/f.Casts[fireball])
	}
}

// Carve takes two and a half seconds, in which the character doesn't swing.
func TestCarve(t *testing.T) {
	build := class.Build(t, felsworn.SpecTyrant, Only(800206, 800210))
	f := Run(t, Priority(build, Cast(carve), Cast(felrend)), 20)
	plain := Run(t, Priority(build, Cast(felrend)), 20)
	if f.Casts[carve] < 5 || !Near(f.Casts[carveHit], 2*f.Casts[carve], 0.1) || f.Casts[0] >= plain.Casts[0] {
		t.Errorf("%.1f Carves strike %.1f times, with %.0f swings rather than %.0f", f.Casts[carve], f.Casts[carveHit], f.Casts[0], plain.Casts[0])
	}
}

// Each hand of Twin Slice scars, and Burning Hatred deals half of melee damage again.
func TestTyrant(t *testing.T) {
	f := Run(t, Priority(class.Build(t, felsworn.SpecTyrant, Only(685321, 805239)), Cast(hatred), Cast(twin)), 30)
	if !Near(f.Casts[doomscar], f.Landed(twinMain)+f.Landed(twinOff), 0.02) {
		t.Errorf("%.1f Doomscars for %.1f hits", f.Casts[doomscar], f.Landed(twinMain)+f.Landed(twinOff))
	}
	if f.Casts[hatred] != 3 || f.Casts[hatredHit] < 20 {
		t.Errorf("%.1f Burning Hatreds siphon %.1f times", f.Casts[hatred], f.Casts[hatredHit])
	}
}

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }

// Unphased gives 60 spell penetration at level 60, as the server's runs measured, whatever the data counts of it, and the
// debuffs of Felshock and Expose take nothing from the character's own stats.
func TestFelswornsSheet(t *testing.T) {
	// Every Infernal has Unphased, and the gear has no spell penetration.
	if got := Stat(t, class.Build(t, felsworn.SpecInfernal, None), proto.Stat_StatSpellPenetration); got != 60 {
		t.Errorf("%g spell penetration with Unphased, want 60", got)
	}
	for _, want := range []struct {
		name   string
		spec   int
		talent int
		stat   proto.Stat
		gives  float64
	}{
		{"Felshock", felsworn.SpecInfernal, 806235, proto.Stat_StatSpellHit, 0},
		{"Expose", felsworn.SpecTyrant, 300474, proto.Stat_StatMeleeCrit, 0},
	} {
		with := Stat(t, class.Build(t, want.spec, Only(want.talent)), want.stat)
		if got := with - Stat(t, class.Build(t, want.spec, None), want.stat); got != want.gives {
			t.Errorf("%s adds %g to %v, want %g", want.name, got, want.stat, want.gives)
		}
	}
}
