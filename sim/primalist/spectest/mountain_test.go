package spectest

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
	"github.com/wowsims/wotlk/sim/primalist"
)

// The spells a Mountain King's rotation names, at level 60, and what they bring.
const (
	quake, ragingEarth, mountainHammer = 505157, 681089, 681424
	seismicSmash, earthenAvatar        = 300693, 680421
	threeHammers, hammerHit, shattered = 520466, 520468, 520729
	mountainFury, furyHit              = 806185, 806186
	bashed, wildclaw, primalRush       = 680949, 520566, 502724
	thanesRage, aftershock, earthsRage = 804124, 301086, 806068
	callOfTheMountain, primalGuardian  = 680472, 503716
	rockBarrier                        = 503630
)

const mountainKing = primalist.MountainKingSpecID

// The server's runs measured what 20,000 spell power or attack power adds to these, with 15% off for its tuning of the
// class and another 9% off the Physical ones for the dummy's armor.
func TestMountainKingsShares(t *testing.T) {
	const tuning, armor, power = 0.85, 0.91, 20000.0
	k := kit(mountainKing)
	for _, want := range []struct {
		name      string
		spell, i  int
		periodic  bool
		ap        bool
		per, more float64
		added     float64
	}{
		{"spell power to Quake", quake, 2, false, false, tuning, 0, 3593 - 193},
		// A one-hander's normalized strike adds 2.4 sec of attack power.
		{"attack power to Quake", quake, 2, false, true, tuning, 2.4 / 14, 4807 - 193},
		{"attack power to a Geode", geode, 0, false, true, tuning * armor, 0, 1455 - 141},
		{"spell power to a Geode", geode, 0, false, false, tuning * armor, 0, 5538 - 141},
		// Three ticks, and a run with 2,000 attack power.
		{"attack power to Raging Earth", ragingEarth, 0, true, true, tuning * 3 / 10, 0, 869 - 461},
	} {
		sp, ap := k.Ability(want.spell).Coefficients(want.i, want.periodic)
		share := sp
		if want.ap {
			share = ap
		}
		if got := (share + want.more) * power * want.per; math.Abs(got-want.added) > want.added*0.02 {
			t.Errorf("%s adds %.0f, want %.0f", want.name, got, want.added)
		}
	}
}

// What talents change about the spells.
func TestMountainKingsTalentsValues(t *testing.T) {
	for _, want := range []struct {
		name      string
		got, want float64
	}{
		{"Mountain Hammer with Everythings A Nail", kit(mountainKing, 680405).Ability(mountainHammer).DamageMultiplier(false), 1.5},
		{"Earthen Avatar's damage with Legacy of the Bronzebeards", kit(mountainKing, 680424).Value(earthenAvatar, 0), 30},
		{"its haste", kit(mountainKing, 680424).Value(earthenAvatar, 1), 40},
		{"Mountain Fury's time with Earth Destroyer", kit(mountainKing, 560508).Ability(mountainFury).Mods.Apply(coac.SpellModDuration, 4000), 8000},
		{"Bash's chance with Tilling the Earth", kit(mountainKing, 681375).Ability(680964).Mods.Apply(coac.SpellModChanceOfSuccess, 30), 36},
		{"Rock Barrier's cut of costs with Earthenforged Barrier", kit(mountainKing, 680408).Value(rockBarrier, 1), -25},
	} {
		if math.Abs(want.got-want.want) > 1e-6 {
			t.Errorf("%s: %g, want %g", want.name, want.got, want.want)
		}
	}
}

// Quake has two charges that come back every 8 sec, and each leaves three ticks of Raging Earth.
func TestQuake(t *testing.T) {
	f := plays(t, mountainKing, classtest.Only(803974, 706622), classtest.Cast(quake))
	// 300 sec of recharges and the charge it starts with more.
	if f.Casts[quake] < 34 || f.Casts[quake] > 39.5 {
		t.Errorf("%.1f Quakes in 5 minutes, want 38 or 39 less the mana it lacks", f.Casts[quake])
	}
	if ticks := f.Landed(ragingEarth) / f.Casts[quake]; ticks < 2.7 || ticks > 3 {
		t.Errorf("%.2f ticks of Raging Earth for each Quake, want 3", ticks)
	}
	more := plays(t, mountainKing, classtest.Only(803974, 680419), classtest.Cast(quake), classtest.Cast(wildclaw))
	if more.Casts[quake] < f.Casts[quake]+1 {
		t.Errorf("%.1f Quakes with Quakeformer, %.1f without", more.Casts[quake], f.Casts[quake])
	}
}

// Seismic Smash gives Thane's Rage and Aftershock, and auto attacks give Aftershock by themselves.
func TestSeismicSmash(t *testing.T) {
	f := plays(t, mountainKing, classtest.Only(300693), classtest.Cast(therazanesRage), classtest.Cast(seismicSmash))
	if f.Casts[seismicSmash] < 5 {
		t.Fatalf("%.1f Seismic Smashes", f.Casts[seismicSmash])
	}
	if up := f.Uptime[thanesRage] / f.Casts[seismicSmash]; up < 7 || up > 15.1 {
		t.Errorf("Thane's Rage is up %.1f sec for each Smash, want the 8 sec between two", up)
	}
	if f.Uptime[aftershock] < 60 {
		t.Errorf("Aftershock is up %.0f sec", f.Uptime[aftershock])
	}
}

// The Three Hammers fly three at a time, or longer when more come while they do, and each gives a Shattering.
func TestThreeHammers(t *testing.T) {
	// Auto attacks alone launch them.
	f := plays(t, mountainKing, classtest.Only(520466, 520469), classtest.Cast(threeHammers))
	if f.Casts[threeHammers] < 4.9 || f.Casts[threeHammers] > 6 {
		t.Errorf("%.1f Judgements, want one a minute", f.Casts[threeHammers])
	}
	if hammers := f.Casts[hammerHit] / f.Casts[threeHammers]; hammers < 3 || hammers > 17 {
		t.Errorf("%.1f hammers for each Judgement, want between one volley and 15 sec of them", hammers)
	}
	if f.Uptime[shattered] < 30 {
		t.Errorf("Shattering is up %.0f sec", f.Uptime[shattered])
	}
}

// Mountain Fury strikes as it's cast and every 2 sec for 4 sec, 8 with Earth Destroyer, which has it ready sooner.
func TestMountainFury(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(therazanesRage), classtest.Cast(mountainFury)}
	f := plays(t, mountainKing, classtest.Only(806185), lines...)
	if hits := f.Casts[furyHit] / f.Casts[mountainFury]; hits < 2.8 || hits > 3 {
		t.Errorf("%.2f strikes for each Mountain Fury, want 3", hits)
	}
	more := plays(t, mountainKing, classtest.Only(806185, 560508), lines...)
	if hits := more.Casts[furyHit] / more.Casts[mountainFury]; hits < 4.7 || hits > 5 {
		t.Errorf("%.2f strikes with Earth Destroyer, want 5", hits)
	}
	if more.Casts[mountainFury] < f.Casts[mountainFury]+2 {
		t.Errorf("%.1f Mountain Furies with Earth Destroyer, %.1f without", more.Casts[mountainFury], f.Casts[mountainFury])
	}
}

// Primal Rush and Quake stack Earth's Rage, and five of them are Call of the Mountain.
func TestEarthsRage(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(quake), classtest.Cast(primalRush)}
	one := plays(t, mountainKing, classtest.Only(803974, 300695), lines...)
	if one.Uptime[earthsRage] < 150 {
		t.Errorf("Earth's Rage is up %.0f sec", one.Uptime[earthsRage])
	}
	// Each enemy struck gives one, so five enemies give all of them at once.
	five := classtest.RunOn(t, classtest.Priority(build(t, mountainKing, classtest.Only(803974, 300695)), lines...), 20, classtest.Enemies(5, proto.MobType_MobTypeUndead))
	if five.Uptime[callOfTheMountain] < 100 || five.Uptime[callOfTheMountain] < one.Uptime[callOfTheMountain]+50 {
		t.Errorf("Call of the Mountain is up %.0f sec against five enemies, %.0f against one", five.Uptime[callOfTheMountain], one.Uptime[callOfTheMountain])
	}
	if five.Uptime[thanesRage] > 0 {
		t.Errorf("Thane's Rage is up %.0f sec without Quaking Thane", five.Uptime[thanesRage])
	}
}

// A third of the auto attacks that land Bash, and the Avatar is over for Primal Guardian to come.
func TestMountainKingsProcs(t *testing.T) {
	f := plays(t, mountainKing, classtest.Only(680964), classtest.Cast(wildclaw))
	if share := f.Casts[bashed] / f.Landed(0); math.Abs(share-0.30) > 0.02 {
		t.Errorf("%.3f Bashes for each auto attack that lands, want 0.30", share)
	}
	guard := plays(t, mountainKing, classtest.Only(680421, 300728), classtest.Cast(earthenAvatar))
	if up := guard.Uptime[primalGuardian] / guard.Casts[earthenAvatar]; up < 10 {
		t.Errorf("Primal Guardian is up %.1f sec for each Earthen Avatar, want 15 or more", up)
	}
}

// Taking a talent away that gives damage loses some. The margin is for the dice of so few fights.
func TestMountainKingsTalentsAddDamage(t *testing.T) {
	lines := []classtest.Line{
		classtest.Cast(earthenAvatar), classtest.Cast(therazanesRage), classtest.Cast(threeHammers), classtest.Cast(mountainFury),
		classtest.Cast(seismicCrash), {ID: earthquake, Missing: true}, {ID: geodeBarrage, Aura: aftershock},
		classtest.Cast(quake), classtest.Cast(primalRush), classtest.Cast(mountainHammer), classtest.Cast(wildclaw),
	}
	run := func(take classtest.Take) float64 {
		return classtest.Run(t, classtest.Priority(build(t, mountainKing, take), lines...), 100).DPS
	}
	all := run(classtest.Every)
	for _, talent := range []int{803974, 570157, 570183, 300695, 680964, 706622, 680421, 560147, 520466, 680424, 806185, 520469, 560508, 560150} {
		if without := run(classtest.But(talent)); without >= all*1.002 {
			t.Errorf("without %d: %.0f DPS, %.0f with it", talent, without, all)
		}
	}
}

// Stone Skin, which a Mountain King has from the start, is 0.65% more damage from the Seismic spells a point of parry
// rating; Unyielding Form's flat chance to parry and Call of the Mountain's don't count (live-2026-12-20).
func TestStoneSkinCountsParryRating(t *testing.T) {
	const added = 100.0
	fight := func(take classtest.Take, rating float64) (*core.Simulation, *primalist.Primalist) {
		player := build(t, mountainKing, take)
		var bonus stats.Stats
		bonus[stats.Parry] = rating
		player.BonusStats = &proto.UnitStats{Stats: bonus[:]}
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(player, nil, nil, nil),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
		})
		sim.Reset()
		return sim, sim.Raid.Parties[0].Players[0].(*primalist.Primalist)
	}
	_, before := fight(classtest.None, 0)
	sim, p := fight(classtest.Only(706161), added)
	if !p.Coac.Learned(primalist.StoneSkinID) || p.Coac.Sheet.Bonus["parry"] <= 0 {
		t.Fatalf("Stone Skin %v, Unyielding Form's parry %.1f%%: the test needs both", p.Coac.Learned(primalist.StoneSkinID),
			p.Coac.Sheet.Bonus["parry"])
	}
	rating := before.GetStat(stats.Parry)
	want := (1 + 0.65*(rating+added)/100) / (1 + 0.65*rating/100)
	spells := func(p *primalist.Primalist) []*core.Spell {
		return []*core.Spell{p.SeismicSpike, p.SeismicWave, p.SeismicCrash}
	}
	check := func(when string) {
		for i, spell := range spells(p) {
			if spell == nil {
				continue
			}
			if got := spell.DamageMultiplier / spells(before)[i].DamageMultiplier; math.Abs(got-want) > 1e-9 {
				t.Errorf("%s: %.0f more parry rating gives %s %.4f, want %.4f", when, added, spell.ActionID, got, want)
			}
		}
	}
	check("as the fight starts")
	if p.CallOfTheMountain != nil {
		p.CallOfTheMountain.Activate(sim)
		check("with Call of the Mountain")
	}
}
