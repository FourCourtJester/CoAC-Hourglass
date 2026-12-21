package spectest

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
	"github.com/wowsims/wotlk/sim/primalist"
)

const wildwalker = primalist.WildwalkerSpecID

// pvePower is what the test gear's PvE Power multiplies damage by.
const pvePower = 1.225

const (
	smash, bite, shred, bones         = 802557, 706494, 502732, 806552
	shredBleed, rexxarBleed, bonesHit = 504684, 806562, 806553
	mishaHit, totemWarrior            = 560975, 555732
)

// side is what the character or its Spirit Beast did with each spell in a fight, on average.
type side struct{ casts, hits, crits, misses, damage map[int32]float64 }

func sideOf(actions []*proto.ActionMetrics, n float64) side {
	s := side{map[int32]float64{}, map[int32]float64{}, map[int32]float64{}, map[int32]float64{}, map[int32]float64{}}
	for _, a := range actions {
		id := a.Id.GetSpellId()
		for _, tg := range a.Targets {
			s.casts[id] += float64(tg.Casts) / n
			s.hits[id] += float64(tg.Hits+tg.Crits+tg.Glances) / n
			s.crits[id] += float64(tg.Crits) / n
			s.misses[id] += float64(tg.Misses+tg.Dodges+tg.Parries+tg.Blocks) / n
			s.damage[id] += tg.Damage / n
		}
	}
	return s
}

// hunt has a Wildwalker with the talents fight so many enemies, and gives what it and its beast did.
func hunt(t *testing.T, enemies int, take classtest.Take, lines ...classtest.Line) (own, beast side, dps float64) {
	t.Helper()
	const iterations = 60
	result := core.RunRaidSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(classtest.Priority(build(t, wildwalker, take), lines...), nil, nil, nil),
		Encounter:  classtest.Enemies(enemies, proto.MobType_MobTypeBeast),
		SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
	})
	if result.ErrorResult != "" {
		t.Fatal(result.ErrorResult)
	}
	m := result.RaidMetrics.Parties[0].Players[0]
	if len(m.Pets) != 1 {
		t.Fatalf("%d pets, want the Spirit Beast", len(m.Pets))
	}
	return sideOf(m.Actions, iterations), sideOf(m.Pets[0].Actions, iterations), m.Dps.Avg
}

func roughly(t *testing.T, what string, got, want, share float64) {
	t.Helper()
	if !classtest.Near(got, want, share) {
		t.Errorf("%s: %.4g, want about %.4g", what, got, want)
	}
}

// The beast swings every 2 sec, and uses Claw as often as 100 Focus and 24 more every 4 sec let it.
func TestSpiritBeast(t *testing.T) {
	_, beast, _ := hunt(t, 1, classtest.None, classtest.Cast(wildclaw))
	roughly(t, "swings", beast.casts[0], 151, 0.02)
	roughly(t, "Claws", beast.casts[primalist.ClawID], (100+24*74)/25.0, 0.03)

	// Fury of the Wild: half of Boon of the Bear's 10% haste.
	_, wild, _ := hunt(t, 1, classtest.Only(801234), classtest.Cast(wildclaw))
	roughly(t, "swings with Fury of the Wild", wild.casts[0]/beast.casts[0], 1.05, 0.01)
}

// Primal Shred has 8 ticks, the first at once, on up to 5 enemies.
func TestPrimalShred(t *testing.T) {
	lines := []classtest.Line{{ID: shred, Unmarked: shredBleed}}
	// The hits also count each bleed that lands.
	landed := func(b side) float64 { return b.casts[shredBleed] - b.misses[shredBleed] }
	ticks := func(b side) float64 { return b.hits[shredBleed] - landed(b) }
	own, one, _ := hunt(t, 1, classtest.Only(500940), lines...)
	roughly(t, "ticks a bleed", ticks(one)/landed(one), 8, 0.05)
	ownAll, seven, _ := hunt(t, 7, classtest.Only(500940), lines...)
	roughly(t, "enemies bleeding", (ticks(seven)/ownAll.casts[shred])/(ticks(one)/own.casts[shred]), 5, 0.1)

	// Spiritual Frenzy has each of the beast's swings that lands strike up to three enemies.
	_, frenzied, _ := hunt(t, 7, classtest.Only(500940, primalist.SpiritualFrenzyID), lines...)
	if got := frenzied.casts[primalist.SpiritualFrenzyHit] / frenzied.casts[0]; got < 2 || got > 3 {
		t.Errorf("with Spiritual Frenzy each swing strikes %.2f times, want 2 to 3", got)
	}
}

// What each of the beast's talents brings is there with it and not without it.
func TestBeastTalentsBring(t *testing.T) {
	lines := []classtest.Line{classtest.Cast(806549), classtest.Cast(bones), classtest.Cast(smash), {ID: shred, Unmarked: shredBleed}, classtest.Cast(bite), classtest.Cast(wildclaw)}
	for _, c := range []struct {
		name       string
		talent     int
		needs      []int
		own, beast int32
	}{
		{"Bring Me Their Bones", 806552, nil, 0, bonesHit},
		{"Rexxar's Might", 806559, nil, 0, rexxarBleed},
		{"Legacy of Rexxar", 800184, []int{500940}, mishaHit, mishaHit},
		{"Totem Warrior", 704099, nil, totemWarrior, 0},
	} {
		own, beast, _ := hunt(t, 1, classtest.Only(append(c.needs, c.talent)...), lines...)
		ownWithout, beastWithout, _ := hunt(t, 1, classtest.Only(c.needs...), lines...)
		if c.own != 0 && (own.damage[c.own] <= 0 || ownWithout.damage[c.own] > 0) {
			t.Errorf("%s: the character's %d deals %.0f, and %.0f without it", c.name, c.own, own.damage[c.own], ownWithout.damage[c.own])
		}
		if c.beast != 0 && (beast.damage[c.beast] <= 0 || beastWithout.damage[c.beast] > 0) {
			t.Errorf("%s: the beast's %d deals %.0f, and %.0f without it", c.name, c.beast, beast.damage[c.beast], beastWithout.damage[c.beast])
		}
	}
	for name, talent := range map[string]int{"Bestial Wrath": 803347, "Rylak's Blessing": 802595, "Empowered Boons": 706340, "Fury of the Wild": 801234} {
		needs := []int{706342, 800178, 500940}
		_, _, with := hunt(t, 1, classtest.Only(append(needs, talent)...), lines...)
		_, _, without := hunt(t, 1, classtest.Only(needs...), lines...)
		if with <= without && name != "Empowered Boons" {
			t.Errorf("%s: %.1f damage a second with it, %.1f without", name, with, without)
		}
	}
}

// Totem Warrior strikes again for 40% of the main hand's Wildclaw damage, on which PvE Power doesn't count again
// (live-2026-12-20). The off hand's doesn't strike again.
func TestTotemWarrior(t *testing.T) {
	own, _, _ := hunt(t, 1, classtest.Only(704099), classtest.Cast(wildclaw))
	roughly(t, "Totem Warrior's share", own.damage[totemWarrior]/own.damage[wildclaw], 0.4, 0.002)
}

// Bring Me Their Bones deals 310 and half of the beast's attack power, with nothing for its level (the server's
// AscensionPrimalistBones.cpp), and the enemy's armor takes none of it.
func TestBringMeTheirBones(t *testing.T) {
	take := classtest.Only(806552)
	player := classtest.Priority(build(t, wildwalker, take), classtest.Cast(bones), classtest.Cast(wildclaw))
	hit := func(armor float64) (strike, claw float64) {
		const iterations = 150
		encounter := classtest.Enemies(1, proto.MobType_MobTypeBeast)
		encounter.Targets[0].Stats[proto.Stat_StatArmor] = armor
		result := core.RunRaidSim(&proto.RaidSimRequest{
			Raid: core.SinglePlayerRaidProto(player, nil, nil, nil), Encounter: encounter,
			SimOptions: &proto.SimOptions{Iterations: iterations, RandomSeed: 1},
		})
		if result.ErrorResult != "" {
			t.Fatal(result.ErrorResult)
		}
		beast := sideOf(result.RaidMetrics.Parties[0].Players[0].Pets[0].Actions, iterations)
		// A crit deals twice as much.
		each := func(id int32) float64 { return beast.damage[id] / (beast.hits[id] + beast.crits[id]) }
		return each(bonesHit), each(primalist.ClawID)
	}
	strike, claw := hit(1000)
	// The beast has 57% of the Wildwalker's melee attack power, which Primal Might raises by 10% with a two-hander.
	power := 252 + 0.57*1.10*classtest.Stat(t, player, proto.Stat_StatAttackPower)
	roughly(t, "the strike", strike, (310+0.5*power)*1.05*pvePower, 0.01)

	armored, clawed := hit(6000)
	roughly(t, "the strike on more armor", armored, strike, 0.01)
	if clawed >= claw*0.9 {
		t.Errorf("Claw deals %.1f on 6,000 armor and %.1f on 1,000: the armor does nothing", clawed, claw)
	}
}

// Savage Frenzy gives the owner 807286, 30% more damage and attack speed, and the beast 806549, 20% more damage and 30%
// attack speed; Son of Ursoc makes each half 50% stronger (live-2026-12-20).
func TestSavageFrenzySplit(t *testing.T) {
	for _, c := range []struct {
		name                                   string
		take                                   classtest.Take
		ownDamage, ownSpeed, beastDmg, beastSp float64
	}{
		{"Savage Frenzy", classtest.Only(806549), 1.3, 1.3, 1.2, 1.3},
		{"with Son of Ursoc", classtest.Only(806549, 706176), 1.45, 1.45, 1.3, 1.45},
	} {
		sim := core.NewSim(&proto.RaidSimRequest{
			Raid:       core.SinglePlayerRaidProto(build(t, wildwalker, c.take), nil, nil, nil),
			Encounter:  core.MakeSingleTargetEncounter(0),
			SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
		})
		sim.Reset()
		p := sim.Raid.Parties[0].Players[0].(*primalist.Primalist)
		if p.SavageFrenzyAura == nil || len(p.Pets) != 1 {
			t.Fatalf("%s: no Savage Frenzy or no Spirit Beast", c.name)
		}
		beast := &p.Pets[0].Unit
		before := [4]float64{p.PseudoStats.DamageDealtMultiplier, p.PseudoStats.MeleeSpeedMultiplier,
			beast.PseudoStats.DamageDealtMultiplier, beast.PseudoStats.MeleeSpeedMultiplier}
		p.SavageFrenzyAura.Activate(sim)
		after := [4]float64{p.PseudoStats.DamageDealtMultiplier, p.PseudoStats.MeleeSpeedMultiplier,
			beast.PseudoStats.DamageDealtMultiplier, beast.PseudoStats.MeleeSpeedMultiplier}
		for i, what := range []string{"the owner's damage", "the owner's attack speed", "the beast's damage", "the beast's attack speed"} {
			want := [4]float64{c.ownDamage, c.ownSpeed, c.beastDmg, c.beastSp}[i]
			roughly(t, c.name+": "+what, after[i]/before[i], want, 0.001)
		}
	}
}

// The beast has its own 5% crit and what its owner's melee crit has past 5%, its owner's melee hit, and as much expertise
// as that hit, a quarter of a percent for each 1/8 of a percent (live-2026-12-20).
func TestBeastInherits(t *testing.T) {
	sim := core.NewSim(&proto.RaidSimRequest{
		Raid:       core.SinglePlayerRaidProto(build(t, wildwalker, classtest.None), nil, nil, nil),
		Encounter:  core.MakeSingleTargetEncounter(0),
		SimOptions: &proto.SimOptions{Iterations: 1, RandomSeed: 1},
	})
	sim.Reset()
	p := sim.Raid.Parties[0].Players[0].(*primalist.Primalist)
	beast := p.Pets[0]
	crit := func(u *core.Unit) float64 { return u.GetStat(stats.MeleeCrit) / core.CritRatingPerCritChance }
	hit := p.GetStat(stats.MeleeHit) / core.MeleeHitRatingPerHitChance
	roughly(t, "the beast's crit", crit(&beast.Unit), 5+max(0, crit(&p.Unit)-5), 0.001)
	roughly(t, "the beast's hit", beast.GetStat(stats.MeleeHit), p.GetStat(stats.MeleeHit), 0.001)
	roughly(t, "the beast's expertise", beast.GetStat(stats.Expertise)/core.ExpertisePerQuarterPercentReduction, hit*26/8, 0.001)
	if crit(&p.Unit) <= 5 {
		t.Errorf("the owner has %.1f%% melee crit, so the test shows nothing", crit(&p.Unit))
	}
}
