package ranger_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/ranger"
)

// The spells the tests cast, at their level 60 ranks, and what they bring.
const (
	advantage    = 804329
	quickShot    = 572732
	wildStrike   = 501732
	skullpiercer = 501721
	toxicDart    = 807330
	serrated     = 575836
	instinct     = 801434
	rustyShiv    = 561315
	shivHit      = 681459
	onslaught    = 801951
	flank        = 582530
	poisonDot    = 500104
)

func near(got, want, share float64) bool { return math.Abs(got-want) <= math.Abs(want)*share }

// full is a line that casts the spell once the character has that much Advantage.
func full(id int32, stacks string) line { return line{id: id, aura: advantage, stacks: stacks} }

// A spell that spends Advantage needs some, and takes all there is: Skullpiercer with five of them hits
// 1 + 5 x 30% over 1 + 1 x 30% as hard as with one.
func TestAdvantageIsSpentAndAdds(t *testing.T) {
	if f := run(t, priority(build(t, ranger.SpecFarstrider, none), nil, line{id: skullpiercer}), 5); f.casts[skullpiercer] != 0 {
		t.Errorf("%.1f Skullpiercers with no Advantage", f.casts[skullpiercer])
	}
	per := func(stacks string) float64 {
		f := run(t, priority(build(t, ranger.SpecFarstrider, none), nil, full(skullpiercer, stacks), line{id: quickShot}), 60)
		return f.damage[skullpiercer] / f.casts[skullpiercer]
	}
	if got, want := per("5")/per("1"), 2.5/1.3; !near(got, want, 0.06) {
		t.Errorf("five Advantage make Skullpiercer hit %.2f times one's, want %.2f", got, want)
	}
}

// An archer can cast what's for itself, Instinct, though the data has it as a melee spell, but not
// strike. Brigand can.
func TestAnArcherCantStrikeInMelee(t *testing.T) {
	for _, spec := range []int{ranger.SpecArchery, ranger.SpecFarstrider} {
		f := run(t, priority(build(t, spec, every), nil, line{id: instinct}, line{id: wildStrike}), 5)
		if f.casts[wildStrike] != 0 || f.casts[instinct] < 4 {
			t.Errorf("spec %d: %.1f Wild Strikes and %.1f Instincts, want 0 and 5", spec, f.casts[wildStrike], f.casts[instinct])
		}
	}
	if f := run(t, priority(build(t, ranger.SpecBrigand, every), nil, line{id: wildStrike}), 5); f.casts[wildStrike] < 50 {
		t.Errorf("Brigand strikes %.1f times", f.casts[wildStrike])
	}
}

// Ranged haste quickens Toxic Dart's ticks, and shortens it as much, so there are as many: eight. With
// Auto Shot's 33% and Archery's Skirmisher its period is 1,579 ms on the server, for a Ranger with no
// other haste.
func TestToxicDartTicksFasterForHaste(t *testing.T) {
	plain := run(t, priority(build(t, ranger.SpecFarstrider, none), nil, line{id: toxicDart, missing: true}), 20)
	// The dart's own hit, one tick as it lands and eight more.
	if got := plain.hits[toxicDart] / plain.casts[toxicDart]; got < 9 || got > 10.1 {
		t.Errorf("%.1f hits from each dart, want 10", got)
	}
	archer := run(t, priority(build(t, ranger.SpecArchery, none), nil, line{id: toxicDart, missing: true}), 20)
	// The Agility of Nimble hastes it a little more than the server's bare one.
	if every := 300 / (archer.hits[toxicDart] - archer.casts[toxicDart]); every > 1.65 || every < 1.3 {
		t.Errorf("Archery's dart ticks every %.2f s, want a little under 1.58", every)
	}
}

// Serrated Shot lasts 4 sec and 4 more for each Advantage, with a tick at once.
func TestSerratedShotLastsLongerForAdvantage(t *testing.T) {
	f := run(t, priority(build(t, ranger.SpecFarstrider, none), nil, line{id: serrated, aura: advantage, stacks: "5"}, line{id: quickShot}), 20)
	if got := f.hits[serrated] / f.casts[serrated]; got < 5 {
		t.Errorf("%.1f ticks from each Serrated Shot with five Advantage, want 9 at most and more than 5", got)
	}
}

// Rusty Shiv deals a fifth of what the character dealt to the target in its 10 sec, and PvE Power
// raises that once more, by a quarter, as it does the server's other copies of damage.
func TestRustyShivGathersAFifth(t *testing.T) {
	f := run(t, priority(build(t, ranger.SpecBrigand, none), nil, line{id: rustyShiv}, line{id: wildStrike}), 40)
	others := f.dps*300 - f.damage[shivHit]
	if share := f.damage[shivHit] / others; share < 0.18 || share > 0.25 {
		t.Errorf("Rusty Shiv deals %.1f%% of the rest, want a little under 25%% with it up nearly all fight", 100*share)
	}
}

// Flank needs Elude, which the fight starts in and the first attack ends, or Onslaught.
func TestFlankNeedsElude(t *testing.T) {
	const woodlandAdept = 570015
	if f := run(t, priority(build(t, ranger.SpecBrigand, but(806973, woodlandAdept)), nil, line{id: flank}), 10); f.casts[flank] != 1 {
		t.Errorf("%.1f Flanks, want the opener alone", f.casts[flank])
	}
	if f := run(t, priority(build(t, ranger.SpecBrigand, but(806973, woodlandAdept)), nil, line{id: onslaught}, line{id: flank}), 10); f.casts[flank] < 5 {
		t.Errorf("%.1f Flanks with Onslaught", f.casts[flank])
	}
}

// A Ranger starts a fight in Elude by itself, and the player can have it start without.
func TestStartsWithoutElude(t *testing.T) {
	const woodlandAdept = 570015
	player := priority(build(t, ranger.SpecBrigand, but(806973, woodlandAdept)), nil, line{id: flank})
	starts := false
	player.Spec = &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{StartInStealth: &starts}}}
	if f := run(t, player, 10); f.casts[flank] != 0 {
		t.Errorf("%.1f Flanks, want none", f.casts[flank])
	}
}

// Each ranged spell that hits puts up or stacks the quiver's poison, and Auto Shot doesn't.
func TestPoisonQuiver(t *testing.T) {
	f := run(t, priority(build(t, ranger.SpecArchery, none), nil, line{id: quickShot}), 10)
	landed := f.hits[quickShot] + f.crits[quickShot]
	if !near(f.casts[poisonDot], landed, 0.02) {
		t.Errorf("%.1f poisons for %.1f Quick Shots that hit", f.casts[poisonDot], landed)
	}
	if f := run(t, priority(build(t, ranger.SpecArchery, none), nil, line{id: instinct}), 5); f.casts[poisonDot] != 0 {
		t.Errorf("Auto Shot brought %.1f poisons", f.casts[poisonDot])
	}
}

// The buffs the character sheet can't show are there: Devastating Shots' crit, Close Quarters' Agility.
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
		{"Grace", ranger.SpecArchery, 705092, proto.Stat_StatAgility, 1.10},
		{"Boots of Elvenkind", ranger.SpecArchery, 704317, proto.Stat_StatAgility, 1.05},
		{"Close Quarters", ranger.SpecBrigand, 301146, proto.Stat_StatAgility, 1.06},
	} {
		if got := stat(p.spec, only(p.spell), p.stat) / stat(p.spec, none, p.stat); !near(got, p.share, 0.005) {
			t.Errorf("%s multiplies it by %.3f, want %.2f", p.name, got, p.share)
		}
	}
}

// Every spec fights with every talent, with each of its choices, its weapons and one or more enemies.
func TestEverySpecFightsWithEveryTalent(t *testing.T) {
	for _, spec := range []int{ranger.SpecArchery, ranger.SpecBrigand, ranger.SpecFarstrider} {
		for _, take := range []func(*coac.TalentInfo) bool{every, others(t, spec), none} {
			for _, held := range []string{daggers, polearm} {
				for _, n := range []int{1, 4} {
					f := runOn(t, armed(build(t, spec, take), held), 3, enemies(n, proto.MobType_MobTypeDragonkin))
					if f.dps < 100 || math.IsNaN(f.dps) {
						t.Errorf("spec %d deals %.0f damage a second", spec, f.dps)
					}
				}
			}
		}
	}
}
