package chronomancer_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/chronomancer"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// A better Artificer rotation than the server's rules, which cast no Continuum spell.
var artificerRotation = []line{
	{id: 801304}, {id: 803897, mana: "15%"}, {id: 520043},
	{id: 804438, aura: 804455, stacks: "3"}, {id: 572417, aura: 804455, stacks: "3"},
	{id: 582760}, {id: 520707}, {id: 561357},
}

// The server's rotation plays with no talents, with one of each choice, and with every talent, and
// more talents deal more damage.
func TestArtificerDefaultRotation(t *testing.T) {
	bare := run(t, build(t, chronomancer.SpecArtificer, none), 20)
	first := run(t, build(t, chronomancer.SpecArtificer, every), 20)
	second := run(t, build(t, chronomancer.SpecArtificer, others(t, chronomancer.SpecArtificer)), 20)
	t.Logf("%.1f DPS with no talents, %.1f and %.1f with each side of the choices", bare.dps, first.dps, second.dps)
	if first.dps <= bare.dps || second.dps <= bare.dps {
		t.Error("talents didn't raise the damage")
	}
	for _, id := range []int32{561064, 520707, 572417, 802597, 582760, 560134, 806201} {
		if first.damage[id] <= 0 {
			t.Errorf("spell %d dealt no damage", id)
		}
	}
}

// Each talent that only damage can show raises it. Singularity Core doesn't since live-2026-12-20:
// the server took the spell and attack power off its strike and gave Wand of Time's roll spell power,
// so the global cooldown it takes is worth more on Wand of Time.
func TestArtificerTalents(t *testing.T) {
	player := func(without ...int) float64 {
		return run(t, priority(build(t, chronomancer.SpecArtificer, but(without...)), nil, artificerRotation...), 300).dps
	}
	all := player()
	for id, name := range map[int]string{
		806167: "Artificer's Empowerment", 707551: "Wand Master", 500116: "Discovery",
		706122: "Concentrated Fate", 560130: "Archaeology", 706071: "Hyperwand",
		560129: "Elder Wand", 804452: "Conduction Burst", 520171: "Magic Sensitivity", 706121: "Pulse Driver",
		806209: "Threads of Eternity", 806216: "Wand Mastery",
	} {
		if without := player(id); without >= all {
			t.Errorf("%s: %.1f DPS with it, %.1f without", name, all, without)
		}
	}
}

// Only one Continuum spell is up at a time, and Conduction Burst counts them all.
func TestContinuumSpellsEndEachOther(t *testing.T) {
	f := run(t, priority(build(t, chronomancer.SpecArtificer, every), nil,
		line{id: 804438}, line{id: 806203}, line{id: 804435}, line{id: 804436}, line{id: 520707}, line{id: 561357}), 50)
	total := 0.0
	for _, id := range []int32{804438, 806203, 804435, 804436} {
		if f.uptime[id] <= 0 {
			t.Errorf("Continuum spell %d never came up", id)
		}
		total += f.uptime[id]
	}
	if total > 300 {
		t.Errorf("the Continuum spells are up %.1f sec of a 300 sec fight", total)
	}
}

// Shatter Echo needs a fragment, and Wand of Time only gives one with Echo Fragments' talent spells
// in the tree, which every Artificer has.
func TestShatterEchoNeedsFragments(t *testing.T) {
	alone := run(t, priority(build(t, chronomancer.SpecArtificer, every), nil, line{id: 572417}), 5)
	if alone.casts[572417] != 0 {
		t.Errorf("Shatter Echo cast %.1f times with nothing to give a fragment", alone.casts[572417])
	}
	fed := run(t, priority(build(t, chronomancer.SpecArtificer, every), nil, line{id: 572417}, line{id: 520707}), 20)
	if fed.casts[572417] <= 0 {
		t.Error("Shatter Echo never cast after Wand of Time")
	}
}

// Wand of Time always crits the undead and demons.
func TestWandOfTimeCrits(t *testing.T) {
	for mob, always := range map[proto.MobType]bool{
		proto.MobType_MobTypeUndead: true, proto.MobType_MobTypeDemon: true, proto.MobType_MobTypeBeast: false,
	} {
		f := runOn(t, priority(build(t, chronomancer.SpecArtificer, every), nil, line{id: 520707}), 50, enemies(1, mob))
		if landed := f.hits[520707] + f.crits[520707]; always != (f.crits[520707] == landed) || landed <= 0 {
			t.Errorf("%s: %.1f of %.1f Wands of Time crit", mob, f.crits[520707], landed)
		}
	}
}

// With Flux Emitter up, Wand of Time strikes two enemies more, and three with Sporadic Incantations;
// Splitting Time has Crystal Cannon strike two more.
func TestWandAttacksSpread(t *testing.T) {
	for _, want := range []struct {
		name    string
		without []int
		lines   []line
		spell   int32
		enemies float64
	}{
		{"Wand of Time", []int{804435, 806216}, []line{{id: 520707}}, 520707, 1},
		{"Wand of Time under Flux Emitter", []int{570061}, []line{{id: 804435}, {id: 520707}}, 520707, 3},
		{"Crystal Cannon with Splitting Time", nil, []line{{id: 582760}}, 560134, 3},
		{"Crystal Cannon", []int{706130}, []line{{id: 582760}}, 560134, 1},
	} {
		f := runOn(t, priority(build(t, chronomancer.SpecArtificer, but(want.without...)), nil, want.lines...), 50, enemies(6, proto.MobType_MobTypeBeast))
		struck := f.hits[want.spell] + f.crits[want.spell] + f.misses[want.spell]
		if per := struck / f.casts[want.spell]; math.Abs(per-want.enemies) > 0.25 {
			t.Errorf("%s strikes %.2f enemies, want %.0f", want.name, per, want.enemies)
		}
	}
}

// adding gives the player more of a stat.
func adding(player *proto.Player, stat stats.Stat, amount float64) *proto.Player {
	var bonus stats.Stats
	bonus[stat] = amount
	player.BonusStats = &proto.UnitStats{Stats: bonus[:]}
	return player
}

// perHit is a spell's damage for each hit and crit it landed.
func perHit(f fight, id int32) float64 {
	return f.damage[id] / (f.hits[id] + f.crits[id])
}

// Since live-2026-12-20 the server gives Wand of Time's roll 3/3.5 of spell power and takes the spell
// and ranged attack power off Singularity Core's strike.
func TestWandOfTimeTakesSpellPower(t *testing.T) {
	player := func(sp float64) fight {
		return run(t, adding(priority(build(t, chronomancer.SpecArtificer, every), nil, artificerRotation...), stats.SpellPower, sp), 50)
	}
	low, high := player(0), player(1000)
	wand, core := perHit(high, 520707)/perHit(low, 520707), perHit(high, 804437)/perHit(low, 804437)
	t.Logf("1000 spell power: Wand of Time ×%.2f, Singularity Core's strike ×%.3f", wand, core)
	if wand < 1.5 {
		t.Errorf("1000 spell power raises Wand of Time ×%.2f", wand)
	}
	if math.Abs(core-1) > 0.03 {
		t.Errorf("1000 spell power raises Singularity Core's strike ×%.3f", core)
	}
}

// Shatter Echo adds up its percent damage modifiers since live-2026-12-20: Pulse Driver's 30% on top
// of three fragments' 120% and Hyperwand's 30% is 2.8/2.5, not ×1.3.
func TestShatterEchoModifiersAdd(t *testing.T) {
	with := run(t, priority(build(t, chronomancer.SpecArtificer, every), nil, artificerRotation...), 50)
	without := run(t, priority(build(t, chronomancer.SpecArtificer, but(706121)), nil, artificerRotation...), 50)
	ratio := perHit(with, 572417) / perHit(without, 572417)
	t.Logf("Pulse Driver: Shatter Echo ×%.3f", ratio)
	if ratio < 1.05 || ratio > 1.2 {
		t.Errorf("Pulse Driver raises Shatter Echo ×%.3f, want about %.3f", ratio, 2.8/2.5)
	}
}

// Splitting Time sets off its burst on a third of Artificer's Wand's hits, since live-2026-12-20.
func TestSplittingTime(t *testing.T) {
	f := run(t, priority(build(t, chronomancer.SpecArtificer, every), nil, artificerRotation...), 50)
	wand := f.hits[561064] + f.crits[561064]
	bursts := f.casts[555731]
	t.Logf("%.1f bursts from %.1f wand hits", bursts, wand)
	if share := bursts / wand; math.Abs(share-0.33) > 0.03 || f.damage[555731] <= 0 {
		t.Errorf("%.1f bursts from %.1f wand hits, dealing %.0f", bursts, wand, f.damage[555731])
	}
	if none := run(t, priority(build(t, chronomancer.SpecArtificer, but(706130)), nil, artificerRotation...), 20); none.casts[555731] != 0 {
		t.Errorf("Splitting Time burst %.1f times without the talent", none.casts[555731])
	}
}

// Hasty Strike and Thread Flux Emitter's explosion keep the scaling of the hit they copy since
// live-2026-12-20: PvE Power doesn't take them up again, so their share of the damage stays. The
// character starts at the cap; taking it all away is the control.
func TestCopiesGetPvePowerOnce(t *testing.T) {
	rotation := append([]line(nil), artificerRotation...)
	for i := range rotation {
		if rotation[i].id == 804438 {
			rotation[i].id = 804435
		}
	}
	player := func(power float64) fight {
		return run(t, adding(priority(build(t, chronomancer.SpecArtificer, others(t, chronomancer.SpecArtificer)), nil, rotation...), stats.PvePower, power), 50)
	}
	capped, none := player(0), player(-5000)
	t.Logf("%.1f DPS, %.1f with no PvE Power", capped.dps, none.dps)
	if capped.dps <= none.dps*1.1 {
		t.Fatalf("PvE Power raised the damage %.1f to %.1f", none.dps, capped.dps)
	}
	for _, id := range []int32{803706, 572168} {
		before, after := none.damage[id]/none.dps, capped.damage[id]/capped.dps
		if before <= 0 || math.Abs(after/before-1) > 0.03 {
			t.Errorf("spell %d: %.4f of the damage with no PvE Power, %.4f at the cap", id, before, after)
		}
	}
}
