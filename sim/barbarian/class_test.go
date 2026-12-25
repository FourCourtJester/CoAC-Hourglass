package barbarian_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/barbarian"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	ancestralStrike  = 802450
	smash            = 501034
	whirl            = 500453
	whirlOffHand     = 805232
	unbridledRage    = 801761
	onslaught        = 801758
	outrage          = 801759
	warband          = 560883
	bornInBlood      = 560521
	headhuntersSpear = 503406
	throwWeapon      = 572614
	breakSpell       = 560934
	auto             = 0
)

func near(got, want, share float64) bool { return math.Abs(got-want) <= math.Abs(want)*share }

// Smash is for an Enraged Barbarian. Unbridled Rage is an enrage, and so is Onslaught.
func TestSmashNeedsAnEnrage(t *testing.T) {
	calm := run(t, priority(build(t, barbarian.SpecAncestry, none), nil, line{id: smash}), 5)
	if calm.casts[smash] != 0 {
		t.Errorf("%.1f Smashes while calm", calm.casts[smash])
	}
	for _, enrage := range []int32{unbridledRage, onslaught} {
		f := run(t, priority(build(t, barbarian.SpecAncestry, none), nil, line{id: enrage}, line{id: smash}), 5)
		if f.casts[smash] < 5 {
			t.Errorf("%.1f Smashes with %d", f.casts[smash], enrage)
		}
	}
}

// While Enraged the GCD is 1 sec, not 1.5 (Barbaric Rage).
func TestEnragedCastsAreQuicker(t *testing.T) {
	calm := run(t, priority(build(t, barbarian.SpecBrutality, none), nil, line{id: breakSpell}), 5)
	enraged := run(t, priority(build(t, barbarian.SpecBrutality, only(706353)), nil, line{id: unbridledRage}, line{id: breakSpell, aura: unbridledRage}), 5)
	calmRate, enragedRate := calm.casts[breakSpell]/300, enraged.casts[breakSpell]/enraged.uptime[unbridledRage]
	// Energy runs out for both, so it's only a little quicker over the whole of it.
	if enragedRate < 1.2*calmRate {
		t.Errorf("%.2f casts a second while Enraged, %.2f while calm", enragedRate, calmRate)
	}
}

// Born in Blood gives 12 Energy over 4 sec, so Warband, which gives it five times, pays for itself and more.
func TestWarbandFeedsTheRotation(t *testing.T) {
	plain := run(t, priority(build(t, barbarian.SpecAncestry, none), nil, line{id: ancestralStrike}), 20)
	with := run(t, priority(build(t, barbarian.SpecAncestry, only(warband)), nil, line{id: warband}, line{id: ancestralStrike}), 20)
	// Four Warbands of 48 Energy or so, less their 30, are two more strikes.
	if with.casts[warband] < 3 || with.casts[ancestralStrike] < plain.casts[ancestralStrike]+1 {
		t.Errorf("%.1f strikes with %.1f Warbands, %.1f with none", with.casts[ancestralStrike], with.casts[warband], plain.casts[ancestralStrike])
	}
	if up := with.uptime[bornInBlood] / with.casts[warband]; up < 12 || up > 17 {
		t.Errorf("Born in Blood is up for %.1f s of each Warband, want 16", up)
	}
}

// Outrage lasts 10 sec, and 10 more at most for its Physical crits, or 20 with Bloodthirsty.
func TestOutrageLastsForCrits(t *testing.T) {
	const bloodthirsty = 300497
	lasts := func(take ...int) float64 {
		f := run(t, priority(build(t, barbarian.SpecBrutality, only(take...)), nil, line{id: unbridledRage}, line{id: outrage}, line{id: smash}, line{id: ancestralStrike}), 20)
		return f.uptime[outrage] / f.casts[outrage]
	}
	if got := lasts(outrage); got < 12 || got > 20.1 {
		t.Errorf("Outrage lasts %.1f s, want 10 to 20", got)
	}
	if got := lasts(outrage, bloodthirsty); got < 20 || got > 30.1 {
		t.Errorf("with Bloodthirsty it lasts %.1f s, want more than 20 and 30 at most", got)
	}
}

// Ancestral Strike is for a 2.7 sec weapon, so a 3.6 sec one makes it a third stronger.
func TestAncestralStrikeFollowsTheWeaponsSpeed(t *testing.T) {
	per := func(held string) float64 {
		f := run(t, priority(armed(build(t, barbarian.SpecAncestry, none), held), nil, line{id: ancestralStrike}), 60)
		return f.damage[ancestralStrike] / f.casts[ancestralStrike]
	}
	// The two-hander also has 55 attack power and its haste, and each blade crit and hit.
	if got := per(heavy) / per(blades); !near(got, 3.6/2.7, 0.12) {
		t.Errorf("with 3.6 sec instead of 2.7 it hits %.2f times as hard, want %.2f", got, 3.6/2.7)
	}
}

// Two weapons both strike with Smash and Barbaric Whirl, and one doesn't.
func TestTheOffHandStrikesToo(t *testing.T) {
	const offSmash = 578284
	lines := []line{{id: unbridledRage}, {id: smash}, {id: whirl}}
	two := run(t, priority(build(t, barbarian.SpecAncestry, every), nil, lines...), 5)
	one := run(t, priority(armed(build(t, barbarian.SpecAncestry, every), heavy), nil, lines...), 5)
	if !near(two.casts[offSmash], two.casts[smash], 0.01) || two.casts[whirlOffHand] < 0.5*two.casts[whirl] {
		t.Errorf("%.1f and %.1f off hand strikes for %.1f Smashes and %.1f Whirls", two.casts[offSmash], two.casts[whirlOffHand], two.casts[smash], two.casts[whirl])
	}
	if one.casts[offSmash] != 0 || one.casts[whirlOffHand] != 0 {
		t.Error("an off hand strike without a weapon there")
	}
}

// Battle Rhythm gives Energy for a crit of the off-hand Smash, which Smash casts, as well as of Smash's own (live-2026-12-19.2),
// but once a moment: once when both hands crit, and once for a Whirl that crits on many enemies with both.
func TestBattleRhythm(t *testing.T) {
	const offSmash, battleRhythm, energy = 578284, 800193, bornInBlood
	f := run(t, priority(build(t, barbarian.SpecAncestry, only(battleRhythm)), nil, line{id: unbridledRage}, line{id: smash}), 20)
	either := f.crits[smash] + f.crits[offSmash] - f.crits[smash]*f.crits[offSmash]/f.casts[smash]
	if f.crits[offSmash] < 2 || !near(f.gains[energy], either, 0.1) {
		t.Errorf("Energy %.1f times for %.1f Smashes, %.1f and %.1f of whose hands crit, want %.1f", f.gains[energy], f.casts[smash], f.crits[smash], f.crits[offSmash], either)
	}
	w := runOn(t, priority(build(t, barbarian.SpecAncestry, only(battleRhythm)), nil, line{id: unbridledRage}, line{id: whirl}), 20, enemies(4, proto.MobType_MobTypeUnknown))
	if w.gains[energy] == 0 || w.gains[energy] > w.casts[whirl] {
		t.Errorf("Energy %.1f times for %.1f Whirls", w.gains[energy], w.casts[whirl])
	}
}

// In melee reach a Barbarian can throw a Headhunter's Spear, but not its weapon, which has a least range.
// Headhunting stands back: it throws both and strikes nobody.
func TestWhereEachSpecStands(t *testing.T) {
	lines := []line{{id: headhuntersSpear}, {id: throwWeapon}, {id: ancestralStrike}}
	close := run(t, priority(build(t, barbarian.SpecBrutality, only(804137)), nil, lines...), 5)
	if close.casts[headhuntersSpear] < 30 || close.casts[throwWeapon] != 0 || close.casts[ancestralStrike] < 10 {
		t.Errorf("in melee reach, %.0f spears, %.0f throws and %.0f strikes", close.casts[headhuntersSpear], close.casts[throwWeapon], close.casts[ancestralStrike])
	}
	afar := run(t, priority(build(t, barbarian.SpecHeadhunting, only(804137)), nil, lines...), 5)
	if afar.casts[headhuntersSpear] < 30 || afar.casts[throwWeapon] < 10 || afar.casts[ancestralStrike] != 0 {
		t.Errorf("from afar, %.0f spears, %.0f throws and %.0f strikes", afar.casts[headhuntersSpear], afar.casts[throwWeapon], afar.casts[ancestralStrike])
	}
	// The thrown weapon goes by itself, every 2.2 sec or a little less, spears or not. A cast of Throw Weapon
	// holds it, so there it goes in the global cooldown of the next spear.
	for _, spells := range [][]line{{{id: ancestralStrike}}, {{id: headhuntersSpear}}} {
		f := run(t, priority(build(t, barbarian.SpecHeadhunting, only(804137)), nil, spells...), 5)
		if n := f.casts[auto]; n < 300/2.2 || n > 300/1.8 {
			t.Errorf("%.0f throws by itself in five minutes, want one every 2.2 s at most", n)
		}
	}
	if n, spears := afar.casts[auto], afar.casts[headhuntersSpear]; n < 0.8*spears || n > 1.5*spears {
		t.Errorf("%.0f throws by itself between casts, want about one for each of %.0f spears", n, spears)
	}
}

// The passives reach the stats.
func TestPassivesReachTheStats(t *testing.T) {
	stat := func(spec int, take func(*coac.TalentInfo) bool, s proto.Stat) float64 {
		r := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(build(t, spec, take), nil, nil, nil)})
		return r.RaidStats.Parties[0].Players[0].FinalStats.Stats[s]
	}
	for _, p := range []struct {
		name  string
		spec  int
		spell int
		stat  proto.Stat
		share float64
	}{
		{"Savage Strength", barbarian.SpecHeadhunting, 560886, proto.Stat_StatAgility, 1.10},
		{"Symbol of the Warspear", barbarian.SpecBrutality, 804730, proto.Stat_StatAttackPower, 1.10},
	} {
		if got := stat(p.spec, only(p.spell), p.stat) / stat(p.spec, none, p.stat); !near(got, p.share, 0.01) {
			t.Errorf("%s multiplies it by %.3f, want %.2f", p.name, got, p.share)
		}
	}
	// Battering Ram's 20% of armor, as rating.
	gain := stat(barbarian.SpecBrutality, only(561326), proto.Stat_StatArmorPenetration) - stat(barbarian.SpecBrutality, none, proto.Stat_StatArmorPenetration)
	if !near(gain, 20*core.ArmorPenPerPercentArmor, 0.001) {
		t.Errorf("Battering Ram gives %.1f armor penetration rating, want %.1f", gain, 20*core.ArmorPenPerPercentArmor)
	}
}

// Every spec fights with every talent, with each of its choices, its weapons and one or more enemies.
func TestEverySpecFightsWithEveryTalent(t *testing.T) {
	for _, spec := range []int{barbarian.SpecBrutality, barbarian.SpecHeadhunting, barbarian.SpecAncestry} {
		for _, take := range []func(*coac.TalentInfo) bool{every, others(t, spec), none} {
			for _, held := range []string{heavy, twoHeavy, blades, shielded} {
				for _, n := range []int{1, 4} {
					f := runOn(t, armed(build(t, spec, take), held), 3, enemies(n, proto.MobType_MobTypeHumanoid))
					if f.dps < 100 || math.IsNaN(f.dps) {
						t.Errorf("spec %d with %s deals %.0f damage a second", spec, held, f.dps)
					}
				}
			}
		}
	}
}

// With no weapon in the main hand, Ancestral Strike isn't adjusted for the weapon's speed, and the fight still
// adds up to a number.
func TestNoWeapon(t *testing.T) {
	for _, spec := range []int{barbarian.SpecBrutality, barbarian.SpecAncestry} {
		f := run(t, priority(armed(build(t, spec, none), "0.0.0"), nil, line{id: ancestralStrike}), 5)
		if math.IsNaN(f.dps) || math.IsInf(f.dps, 0) || f.damage[ancestralStrike] <= 0 {
			t.Errorf("spec %d: %.1f DPS, %.1f from Ancestral Strike", spec, f.dps, f.damage[ancestralStrike])
		}
	}
}
