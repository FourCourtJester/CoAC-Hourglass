package templar_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/templar"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	lunge           = 570233
	chastise        = 503141
	condemn         = 567539
	titanstrike     = 806835
	consecration    = 803893
	consecrationHit = 804148
	blade           = 803880
	bladeTalent     = 803872
	oathChain       = 704576
	oathLunge       = 804904
	auto            = 0
)

func near(got, want, share float64) bool { return math.Abs(got-want) <= math.Abs(want)*share }

// each is what a cast of the spell deals.
func (f fight) each(id int32) float64 { return f.damage[id] / f.casts[id] }

// An Oath Breaker needs the Oath Chain, which Righteous Lunge starts, and takes it.
func TestOathBreakersNeedTheChain(t *testing.T) {
	alone := run(t, priority(build(t, templar.SpecCrusader, none), nil, line{id: chastise}), 5)
	if alone.casts[chastise] != 0 {
		t.Errorf("%.0f Chastises with no Oath", alone.casts[chastise])
	}
	after := run(t, priority(build(t, templar.SpecCrusader, none), nil, line{id: chastise}, line{id: lunge}), 5)
	if after.casts[chastise] < 20 || !near(after.casts[chastise], after.casts[lunge], 0.05) {
		t.Errorf("%.0f Chastises for %.0f Lunges, want one each", after.casts[chastise], after.casts[lunge])
	}
}

// The Oath Chain runs out 15 sec after its first Oath, or 24 with Deep Meditation and Oath Flow, however many
// Oaths follow.
func TestTheChainKeepsItsTime(t *testing.T) {
	const deepMeditation, oathFlow = 300522, 705283
	for _, want := range []struct {
		take []int
		long float64
	}{{nil, 15}, {[]int{deepMeditation}, 20}, {[]int{deepMeditation, oathFlow}, 24}} {
		// The second Lunge of each chain comes a little later, and doesn't renew it.
		f := run(t, priority(build(t, templar.SpecZealot, only(want.take...)), nil, line{id: lunge, aura2: oathChain, belowAura: "2"}), 5)
		if chains := f.casts[lunge] / 2; chains < 300/want.long*0.8 || chains > 300/want.long*1.1 {
			t.Errorf("%.1f chains in five minutes, want one every %.0f s", chains, want.long)
		}
	}
}

// Three of Righteous Lunge's Oaths make a Chastise deal 2.05 times as much, and one 1.35.
func TestOathsAddUp(t *testing.T) {
	with := func(oaths string) float64 {
		return run(t, priority(build(t, templar.SpecCrusader, none), nil, line{id: chastise, aura2: oathLunge, n: oaths}, line{id: lunge}), 100).each(chastise)
	}
	if got := with("3") / with("1"); !near(got, 2.05/1.35, 0.05) {
		t.Errorf("three Oaths make it %.2f times one's, want %.2f", got, 2.05/1.35)
	}
}

// Keeping the Oath leaves the Oaths, so one Lunge is enough for a whole chain of Chastises.
func TestKeepingTheOath(t *testing.T) {
	f := run(t, priority(build(t, templar.SpecOathkeeper, only(92109)), nil, line{id: lunge, aura2: oathChain, belowAura: "1"}, line{id: chastise}), 5)
	if f.casts[lunge] > 21 || f.casts[chastise] < 4*f.casts[lunge] {
		t.Errorf("%.0f Chastises for %.0f Lunges", f.casts[chastise], f.casts[lunge])
	}
}

// Under Keeping the Oath each Oath starts the chain's time again, up to ten, and no more come until it runs out.
func TestKeepingTheOathChain(t *testing.T) {
	with := func(n string) float64 {
		return run(t, priority(build(t, templar.SpecOathkeeper, only(92109)), nil, line{id: chastise, aura2: oathChain, n: n}, line{id: lunge}), 5).casts[chastise]
	}
	if ten, eleven := with("10"), with("11"); ten < 10 || eleven != 0 {
		t.Errorf("%.1f Chastises with ten Oaths and %.1f with eleven, want some and none", ten, eleven)
	}
}

// Condemn stacks three times, or four with Tyr's Blessing, and its ticks grow with it.
func TestCondemnStacks(t *testing.T) {
	const tyrsBlessing = 705285
	dealt := func(take ...int) float64 {
		return run(t, priority(build(t, templar.SpecCrusader, only(take...)), nil, line{id: condemn}), 20).damage[condemn]
	}
	if got := dealt(tyrsBlessing) / dealt(); !near(got, 4.0/3, 0.05) {
		t.Errorf("a fourth stack makes it %.2f times the damage, want 1.33", got)
	}
}

// Titanstrike waits for the last 35% of the fight, unless Testament of Strength has it strike anyone.
func TestTitanstrike(t *testing.T) {
	const strength = 300514
	plain := run(t, priority(build(t, templar.SpecCrusader, none), nil, line{id: titanstrike}), 5)
	if n := plain.casts[titanstrike]; n < 12 || n > 15 {
		t.Errorf("%.1f Titanstrikes, want one every 8 s of the last 105", n)
	}
	strong := run(t, priority(build(t, templar.SpecCrusader, only(strength)), nil, line{id: strength}, line{id: titanstrike}), 5)
	// Two testaments: the second comes before 35%, so each brings three more but for what the execute has.
	if more := strong.casts[titanstrike] - plain.casts[titanstrike]; more < 4 || more > 7 {
		t.Errorf("%.1f more with Testament of Strength, want 6 or so", more)
	}
}

// Blade of Faith's ticks crit, ten of them in 30 sec.
func TestBladeOfFaithTicks(t *testing.T) {
	f := run(t, priority(build(t, templar.SpecCrusader, only(bladeTalent)), nil, line{id: blade, missing: true}, line{id: lunge, aura2: oathChain, belowAura: "1"}), 50)
	base := run(t, priority(build(t, templar.SpecCrusader, only(bladeTalent)), nil, line{id: lunge, aura2: oathChain, belowAura: "1"}), 5)
	if f.casts[blade] < 8 || f.casts[blade] > 11 || f.damage[blade] <= 0 || base.casts[blade] != 0 {
		t.Errorf("%.1f Blades of Faith in five minutes", f.casts[blade])
	}
}

// Libram of Consecration strikes for each hit of an ability, on four more enemies, and only one Libram is up
// at a time.
func TestLibrams(t *testing.T) {
	const fervor = 805423
	lines := []line{{id: consecration}, {id: lunge}}
	one := run(t, priority(build(t, templar.SpecCrusader, none), nil, lines...), 20)
	five := runOn(t, priority(build(t, templar.SpecCrusader, none), nil, lines...), 20, enemies(6, proto.MobType_MobTypeHumanoid))
	struck := func(f fight) float64 {
		return f.hits[consecrationHit] + f.crits[consecrationHit] + f.misses[consecrationHit]
	}
	if struck(one) < 10 || !near(struck(five), 5*struck(one), 0.15) {
		t.Errorf("%.1f strikes on one enemy and %.1f on six, want five times as many", struck(one), struck(five))
	}
	both := run(t, priority(build(t, templar.SpecCrusader, only(fervor)), nil, line{id: consecration}, line{id: fervor}), 5)
	if both.uptime[consecration] > 1 || both.uptime[fervor] < 39 {
		t.Errorf("Libram of Consecration is up for %.0f s and Fervor, read after it, for %.0f", both.uptime[consecration], both.uptime[fervor])
	}
}

// Testament of Hope's copies swing for 20 sec, three of them with Tyr's Guard.
func TestTestamentOfHope(t *testing.T) {
	const hope, tyrsGuard = 1397742, 560649
	swings := func(take ...int) float64 {
		f := run(t, priority(build(t, templar.SpecCrusader, only(take...)), nil, line{id: hope}), 5)
		return f.casts[hope] - 2
	}
	// A 3.5 sec sword swings five times in each of the two.
	if two, three := swings(hope), swings(hope, tyrsGuard); two < 18 || two > 24 || !near(three, 1.5*two, 0.1) {
		t.Errorf("%.0f swings of two copies and %.0f of three", two, three)
	}
}

// The passives reach the stats.
func TestPassivesReachTheStats(t *testing.T) {
	stat := func(spec int, take func(*coac.TalentInfo) bool, s proto.Stat) float64 {
		r := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(build(t, spec, take), nil, nil, nil)})
		return r.RaidStats.Parties[0].Players[0].FinalStats.Stats[s]
	}
	if got := stat(templar.SpecZealot, only(705250), proto.Stat_StatAgility) / stat(templar.SpecZealot, none, proto.Stat_StatAgility); !near(got, 1.10, 0.01) {
		t.Errorf("Martial Paladin multiplies Agility by %.3f, want 1.10", got)
	}
	// Aggramar's Rage is for Holy spells, not for the character's crit chance.
	if got, want := stat(templar.SpecCrusader, only(560650), proto.Stat_StatMeleeCrit), stat(templar.SpecCrusader, none, proto.Stat_StatMeleeCrit); !near(got, want, 0.001) {
		t.Errorf("Aggramar's Rage makes the crit rating %.1f, want it left at %.1f", got, want)
	}
}

// Every spec fights with every talent, with each of its choices, its weapons and one or more enemies.
func TestEverySpecFightsWithEveryTalent(t *testing.T) {
	for _, spec := range []int{templar.SpecCrusader, templar.SpecZealot, templar.SpecOathkeeper} {
		for _, take := range []func(*coac.TalentInfo) bool{every, others(t, spec), none} {
			for _, held := range []string{heavy, blades} {
				for _, n := range []int{1, 4} {
					f := runOn(t, armed(build(t, spec, take), held), 3, enemies(n, proto.MobType_MobTypeUndead))
					if f.dps <= 0 || math.IsNaN(f.dps) {
						t.Errorf("spec %d deals %.1f a second to %d enemies with %s", spec, f.dps, n, held)
					}
				}
			}
		}
	}
}
