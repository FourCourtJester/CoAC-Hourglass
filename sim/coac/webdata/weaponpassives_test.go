package webdata_test

import (
	"math"
	"testing"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/webdata"
	"github.com/wowsims/wotlk/sim/core"
)

// A passive for a kind of weapon counts with that weapon in hand, and one for a shield with a shield.
func TestWeaponPassivesAskForTheirWeapon(t *testing.T) {
	const (
		mace, sword, shield = 22384, 220623, 1389227

		guardian, swordTraining, oneHandedMastery = 18, 802297, 300541
		barbarian, thanesGuard                    = 12, 800132
	)
	webdata.Load()
	data, _ := coac.SimData()
	// speed and damage are what the talent alone multiplies melee speed and damage by.
	with := func(class, talent, mainHand, offHand int) (speed, damage float64) {
		c := &coac.Character{Class: data.Class(class), Level: data.Characters.Level}
		for _, tl := range c.Class.Talents {
			if len(tl.Ranks) == 0 || tl.Ranks[0].Spell != talent {
				continue
			}
			c.Talents = []coac.LearnedTalent{{Talent: tl, Rank: len(tl.Ranks)}}
			for _, e := range tl.Ranks[len(tl.Ranks)-1].Effects {
				if e.Target == "hasteMelee" {
					c.Effects = append(c.Effects, coac.SourcedEffect{TalentEffect: e, Spell: tl.Ranks[len(tl.Ranks)-1].Spell})
				}
			}
		}
		if c.Talents == nil {
			t.Fatalf("no talent %d in class %d", talent, class)
		}
		c.Race = data.Race(c.Class.Races[0])
		c.Gear = []coac.Equipped{{Slot: "mainHand", Item: data.Item(mainHand)}, {Slot: "offHand", Item: data.Item(offHand)}}
		char := &core.Character{}
		char.PseudoStats.MeleeSpeedMultiplier, char.PseudoStats.DamageDealtMultiplier = 1, 1
		c.ApplyEffects(char, &coac.SimGear{})
		caster := coac.NewCaster(char, c)
		caster.ApplyDamageAuras()
		return char.PseudoStats.MeleeSpeedMultiplier, char.PseudoStats.DamageDealtMultiplier
	}
	for _, want := range []struct {
		name                     string
		class, talent, main, off int
		speed, damage            float64
	}{
		{"Sword Training with a sword", guardian, swordTraining, sword, 0, 1.3, 1},
		{"Sword Training with a mace", guardian, swordTraining, mace, 0, 1, 1},
		{"One-Handed Mastery with a mace", guardian, oneHandedMastery, mace, 0, 1, 1.1},
		{"One-Handed Mastery with nothing", guardian, oneHandedMastery, 0, 0, 1, 1},
		{"Thane's Guard with a shield", barbarian, thanesGuard, mace, shield, 1.4, 1},
		{"Thane's Guard with a second mace", barbarian, thanesGuard, mace, mace, 1, 1},
	} {
		speed, damage := with(want.class, want.talent, want.main, want.off)
		if math.Abs(speed-want.speed) > 1e-9 || math.Abs(damage-want.damage) > 1e-9 {
			t.Errorf("%s: %.2f speed and %.2f damage, want %.2f and %.2f", want.name, speed, damage, want.speed, want.damage)
		}
	}
}
