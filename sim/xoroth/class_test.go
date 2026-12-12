package xoroth_test

import (
	"testing"

	. "github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/xoroth"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	infernal   = 501518
	meatsaw    = 578119
	skulltaker = 803900
	sever      = 501505
	flames     = 573448
	melt       = 803334
	hellrider  = 803889
	unleash    = 801002
	heart      = 805669
	rage       = 520295
	demonfire  = 500906
	reaped     = 504581
	death      = 801055

	gore       = 680944
	bludgeon   = 520005
	blade      = 524920
	bladeFire  = 524919
	warbringer = 802586
	leech      = 680204

	hellmaw    = 573336
	mawBurst   = 802620
	seeking    = 560668
	storm      = 802342
	ember      = 801018
	apocalypse = 560817
	impBlast   = 561041
	slap       = 630930

	shieldgore = 806874
	callImp    = 804883
	impSwing   = 805966
	implosion  = 524897
	tornFlesh  = 800341
	bellows    = 520292
	curse      = 804169
	abyssal    = 805074
)

// Infernal Strike is worth two Demonfire, and Skulltaker takes them all, twice as strong for each.
func TestDemonfire(t *testing.T) {
	build := class.Build(t, xoroth.SpecWar, None)
	six := Run(t, Priority(build, Line{ID: skulltaker, Stacked: demonfire, AtLeast: 6}, Cast(infernal)), 50)
	if !Near(six.Casts[infernal]-six.Misses[infernal], 3*six.Casts[skulltaker], 0.12) {
		t.Errorf("%.1f Infernal Strikes for %.1f Skulltakers with six Demonfire, want three each", six.Casts[infernal], six.Casts[skulltaker])
	}
	two := Run(t, Priority(build, Cast(skulltaker), Cast(infernal)), 50)
	high, low := six.Each(skulltaker), two.Each(skulltaker)
	if got := high / low; got < 2 || got > 2.7 {
		t.Errorf("Skulltaker with six Demonfire deals %.2f of what it does with two, want %.2f", got, 7.0/3)
	}
}

// With Murderous Might and To Ashes, what the data has for a spell counts once.
func TestSpendersTalentsCountOnce(t *testing.T) {
	lines := []Line{Cast(skulltaker), Cast(infernal)}
	plain := Run(t, Priority(class.Build(t, xoroth.SpecWar, None), lines...), 200)
	more := Run(t, Priority(class.Build(t, xoroth.SpecWar, Only(520290)), lines...), 200)
	if got := more.Each(skulltaker) / plain.Each(skulltaker); !Near(got, 1.25, 0.02) {
		t.Errorf("Murderous Might has Skulltaker deal %.3f, want 1.25", got)
	}
}

// Gore has two charges, 8 sec apart, and each spender that deals damage brings one with Ripper.
func TestGore(t *testing.T) {
	f := Run(t, Priority(class.Build(t, xoroth.SpecWar, Only(805555, 520295)), Cast(rage), Cast(gore)), 20)
	// Two at first, then one every 8 sec; Ripper is every War Knight's, but no spender is cast.
	if f.Casts[gore] < 30 || f.Casts[gore] > 39.5 {
		t.Errorf("%.1f Gores in five minutes, want one every 8 sec and one more", f.Casts[gore])
	}
	more := Run(t, Priority(class.Build(t, xoroth.SpecWar, Only(805555, 520295)), Cast(rage), Cast(skulltaker), Cast(gore)), 20)
	if more.Casts[gore] < 1.1*f.Casts[gore] {
		t.Errorf("%.1f Gores with Skulltaker, want more than %.1f", more.Casts[gore], f.Casts[gore])
	}
}

// Brimstone Bludgeon has Sever's button, unleashes the Pestilence, and with Gorged strikes again after a second.
func TestBrimstoneBludgeon(t *testing.T) {
	f := RunOn(t, Priority(class.Build(t, xoroth.SpecWar, Only(801054, 800710)), Cast(sever)), 20, Enemies(3, proto.MobType_MobTypeHumanoid))
	if f.Casts[sever] < 18 || f.Casts[sever] > 21 {
		t.Errorf("%.1f Brimstone Bludgeons, want one every 15 sec", f.Casts[sever])
	}
	if !Near(f.Casts[death], 3*f.Casts[sever], 0.02) || f.Landed(sever)+f.Misses[sever] < 2.5*f.Casts[sever] {
		t.Errorf("%.1f Unleash Deaths on three enemies for %.1f Brimstone Bludgeons", f.Casts[death], f.Casts[sever])
	}
	again := Run(t, Priority(class.Build(t, xoroth.SpecWar, Only(801054, 800710, 680199, 805555)), Cast(sever), Cast(gore)), 20)
	if !Near(again.Casts[bludgeon], again.Casts[sever], 0.1) || again.Casts[sever] > 12 || again.Casts[leech] == 0 {
		t.Errorf("%.1f second blows and %.1f leeches for %.1f Brimstone Bludgeons with Gorged", again.Casts[bludgeon], again.Casts[leech], again.Casts[sever])
	}
}

// Warbringer has Flames of Xoroth's place.
func TestWarbringer(t *testing.T) {
	f := RunOn(t, Priority(class.Build(t, xoroth.SpecWar, None), Cast(warbringer), Cast(flames), Cast(infernal)), 20, Enemies(4, proto.MobType_MobTypeHumanoid))
	if f.Casts[warbringer] < 20 || f.Casts[flames] != 0 || f.Landed(warbringer)+f.Misses[warbringer] < 3*f.Casts[warbringer] {
		t.Errorf("%.1f Warbringers on %.1f enemies, and %.1f Flames of Xoroth", f.Casts[warbringer], (f.Landed(warbringer)+f.Misses[warbringer])/f.Casts[warbringer], f.Casts[flames])
	}
}

// Unleash Pestilence skips a cooldown every 30 sec, and Boundless Fury counts once.
func TestUnleashPestilence(t *testing.T) {
	plain := Run(t, Priority(class.Build(t, xoroth.SpecWar, Only(801054)), Cast(unleash)), 200)
	if !Near(plain.Casts[death], plain.Casts[unleash], 0.01) || plain.Casts[unleash] < 12 || plain.Casts[unleash] > 15 {
		t.Errorf("%.1f Unleash Deaths for %.1f Unleash Pestilences", plain.Casts[death], plain.Casts[unleash])
	}
	more := Run(t, Priority(class.Build(t, xoroth.SpecWar, Only(801054, 704954)), Cast(unleash)), 200)
	if got := more.Each(death) / plain.Each(death); !Near(got, 1.30, 0.03) {
		t.Errorf("Boundless Fury has Unleash Death deal %.3f, want 1.3", got)
	}
}

// Burning Blade sends out fire for melee crits, for six attacks and one more for each Demonfire.
func TestBurningBlade(t *testing.T) {
	f := Run(t, Priority(class.Build(t, xoroth.SpecWar, Only(524920)), Cast(blade), Cast(infernal)), 50)
	if f.Casts[blade] < 4 || f.Casts[bladeFire] == 0 || f.Casts[bladeFire] > 12*f.Casts[blade] {
		t.Errorf("%.1f lines of fire for %.1f Burning Blades", f.Casts[bladeFire], f.Casts[blade])
	}
}

// Dread turns a Meatsaw into Annihilation.
func TestAnnihilation(t *testing.T) {
	f := Run(t, Priority(class.Build(t, xoroth.SpecWar, Only(706502)), Cast(meatsaw)), 50)
	if f.Casts[reaped] < 0.5 || f.Casts[reaped] > 4 {
		t.Errorf("%.1f Annihilations for %.1f Meatsaws", f.Casts[reaped], f.Casts[meatsaw])
	}
}

// Hellmaw burns four times in 12 sec, and bursts for half of it as it ends with Into the Maw.
func TestHellmaw(t *testing.T) {
	f := Run(t, Priority(class.Build(t, xoroth.SpecHellfire, Only(806965, 802619)), Line{ID: hellmaw, Missing: true, Stacked: demonfire, AtLeast: 1}, Cast(infernal)), 50)
	if per := f.Landed(hellmaw)/(f.Casts[hellmaw]-f.Misses[hellmaw]) - 1; per < 3.6 || per > 4.05 {
		t.Errorf("%.2f ticks for each, want four", per)
	}
	if f.Casts[mawBurst] < 0.8*(f.Casts[hellmaw]-f.Misses[hellmaw]) {
		t.Errorf("%.1f bursts for %.1f Hellmaws", f.Casts[mawBurst], f.Casts[hellmaw])
	}
}

// Seeking Flame is worth two Demonfire, and Hellstorm's embers last for what it takes.
func TestHellstorm(t *testing.T) {
	f := Run(t, Priority(class.Build(t, xoroth.SpecHellfire, Only(805671, 802342)), Line{ID: storm, Stacked: demonfire, AtLeast: 6}, Cast(seeking)), 50)
	if per := f.Casts[ember] / f.Casts[storm]; f.Casts[storm] < 3 || per < 12.5 || per > 14.1 {
		t.Errorf("%.1f embers for each of %.1f Hellstorms with six Demonfire, want fourteen", per, f.Casts[storm])
	}
}

// The Greater Imp slaps every 3 sec, and unleashes with the character.
func TestGreaterImp(t *testing.T) {
	f := Run(t, Priority(class.Build(t, xoroth.SpecHellfire, Only(804786)), Cast(unleash)), 20)
	if f.Casts[slap] < 95 || f.Casts[slap] > 102 {
		t.Errorf("%.1f Burning Slaps in five minutes, want a hundred", f.Casts[slap])
	}
	if f.Casts[apocalypse] != f.Casts[unleash] || f.Casts[impBlast] < 8*f.Casts[unleash] {
		t.Errorf("%.1f of the character's and %.1f hits of the imp's for %.1f Unleash Pestilences", f.Casts[apocalypse], f.Casts[impBlast], f.Casts[unleash])
	}
}

// Shieldgore has Infernal Strike's place and tears flesh, and Implosion brings an imp for each Demonfire and one more.
func TestDefiance(t *testing.T) {
	f := Run(t, Priority(class.Build(t, xoroth.SpecDefiance, Only(804883, 300388, 524897)), Line{ID: implosion, Stacked: demonfire, AtLeast: 6}, Cast(shieldgore), Cast(infernal)), 20)
	if f.Casts[shieldgore] < 20 || f.Casts[infernal] != 0 || f.Landed(tornFlesh) < 60 {
		t.Errorf("%.1f Shieldgores, %.1f Infernal Strikes and %.1f ticks of Torn Flesh", f.Casts[shieldgore], f.Casts[infernal], f.Landed(tornFlesh))
	}
	// Seven imps swing six times each.
	if per := f.Casts[impSwing] / f.Casts[implosion]; per < 36 || per > 42.1 {
		t.Errorf("%.1f swings from the imps of each Implosion, want 42", per)
	}
	called := Run(t, Priority(class.Build(t, xoroth.SpecDefiance, Only(804883)), Cast(callImp)), 20)
	if per := called.Casts[impSwing] / called.Casts[callImp]; per < 5 || per > 6.1 {
		t.Errorf("%.1f swings from each Hellfire Imp, want six", per)
	}
}

// Hellfire Bellows strikes before and behind every 15 sec, 3 sec sooner for each Demonfire, and Curse of Xoroth ticks
// five times.
func TestBellowsAndCurse(t *testing.T) {
	f := Run(t, Priority(class.Build(t, xoroth.SpecDefiance, Only(807587, 804169, 520295, 805669)), Cast(rage), Cast(heart), Line{ID: curse, Missing: true}, Line{ID: bellows, Stacked: demonfire, AtLeast: 2}, Cast(shieldgore)), 20)
	if f.Casts[bellows] < 20 || f.Casts[bellows] > 36 {
		t.Errorf("%.1f Hellfire Bellows, want one every 9 sec with two Demonfire", f.Casts[bellows])
	}
	if per := f.Landed(curse)/(f.Casts[curse]-f.Misses[curse]) - 1; per < 4.5 || per > 5.05 {
		t.Errorf("%.2f ticks for each Curse of Xoroth, want five", per)
	}
}

func TestEverySpecFights(t *testing.T)       { class.EverySpecFights(t) }
func TestEveryTalentHasAStatus(t *testing.T) { class.EveryTalentHasAStatus(t) }

// The Rage a player starts the fight with pays for what's cast before any comes in.
func TestStartingRage(t *testing.T) {
	casts := func(rage float64) float64 {
		build := Priority(class.Build(t, xoroth.SpecWar, Only(805555)), Cast(gore))
		build.Spec = &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{StartingRage: rage}}}
		return Run(t, build, 100).Casts[gore]
	}
	if none, full := casts(0), casts(100); full-none < 1 {
		t.Errorf("%.1f Gores from no Rage and %.1f from 100, want more", none, full)
	}
}
