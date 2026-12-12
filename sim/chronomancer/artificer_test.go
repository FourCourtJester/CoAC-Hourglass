package chronomancer_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/chronomancer"
	"github.com/wowsims/wotlk/sim/core/proto"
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

// Each talent that only damage can show raises it.
func TestArtificerTalents(t *testing.T) {
	player := func(without ...int) float64 {
		return run(t, priority(build(t, chronomancer.SpecArtificer, but(without...)), nil, artificerRotation...), 300).dps
	}
	all := player()
	for id, name := range map[int]string{
		806167: "Artificer's Empowerment", 707551: "Wand Master", 500116: "Discovery",
		706122: "Concentrated Fate", 804438: "Singularity Core", 560130: "Archaeology", 706071: "Hyperwand",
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
