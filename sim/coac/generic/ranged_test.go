package generic_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim"
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Ranger's Archery, a spec that shoots, and Guardian's Gladiator, one that doesn't.
const (
	classRanger, specArchery     = 21, 28
	classGuardian, specGladiator = 18, 19

	// Their talents, by ID.
	deftHands, doubleThePace = 34159, 4186 // 5% and 10% melee and ranged haste
	swordTraining            = 30000       // Melee haste alone, 30% at rank 3

	// Items, and the ranged weapon's place among a character's.
	bow        = 1414559
	rangedSlot = 16
)

// bare is a character of the spec with those talents and that ranged weapon (0 for none) only.
func bare(class, spec int, talents map[int32]int32, ranged int32) *proto.Player {
	sim.RegisterAll()
	webdata.Load()
	data, _ := coac.SimData()
	gear := make([]*proto.CoacItem, rangedSlot+1)
	for i := range gear {
		gear[i] = &proto.CoacItem{}
	}
	gear[rangedSlot].Id = ranged
	return &proto.Player{
		Class: proto.Class_ClassCoac,
		Spec:  &proto.Player_CoacGeneric{CoacGeneric: &proto.CoacGeneric{Options: &proto.CoacGeneric_Options{}}},
		Coac: &proto.CoacPlayer{ClassId: int32(class), SpecId: int32(spec), RaceId: int32(data.Characters.Races[0].ID),
			Talents: talents, Gear: gear},
	}
}

// inSim is the player's character as a fight starts with it.
func inSim(player *proto.Player) *core.Character {
	env, _, _ := core.NewEnvironment(core.SinglePlayerRaidProto(player, nil, nil, nil), core.MakeSingleTargetEncounter(0), false)
	return env.Raid.Parties[0].Players[0].GetCharacter()
}

func same(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

// Haste for melee and ranged attacks speeds both. Haste for melee attacks leaves the bow alone.
func TestHasteForMeleeAndRangedSpeedsTheBow(t *testing.T) {
	archer := inSim(bare(classRanger, specArchery, map[int32]int32{deftHands: 1, doubleThePace: 1}, bow))
	if got := archer.PseudoStats.RangedSpeedMultiplier; !same(got, 1.05*1.10) {
		t.Errorf("Deft Hands and Double The Pace have the bow shoot %.4f times as fast, want %.4f", got, 1.05*1.10)
	}
	if got := archer.PseudoStats.MeleeSpeedMultiplier; !same(got, 1.05*1.10) {
		t.Errorf("and the blade strike %.4f times as fast, want %.4f", got, 1.05*1.10)
	}
	gladiator := inSim(bare(classGuardian, specGladiator, map[int32]int32{swordTraining: 3}, 0)).PseudoStats
	if !same(gladiator.MeleeSpeedMultiplier, 1.3) || gladiator.RangedSpeedMultiplier != 1 {
		t.Errorf("Sword Training speeds melee attacks by %.2f and ranged ones by %.2f, want 1.30 and 1",
			gladiator.MeleeSpeedMultiplier, gladiator.RangedSpeedMultiplier)
	}
}

// Nimble gives 20% of Agility as ranged haste rating, which an archer's shots get.
func TestRangedRatingsReachAnArchersShots(t *testing.T) {
	const nimble = 0.20
	archer := inSim(bare(classRanger, specArchery, nil, bow))
	if got, want := archer.GetStat(stats.MeleeHaste), nimble*archer.GetStat(stats.Agility); want <= 0 || !same(got, want) {
		t.Errorf("%.2f haste rating, want %.2f", got, want)
	}
}
