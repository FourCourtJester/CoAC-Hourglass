// Package spectest has the fights of Geomancy and Mountain King. They need every spec registered as the site has them, which
// the Primalist's own tests do by themselves.
package spectest

import (
	"testing"

	"github.com/wowsims/wotlk/sim/coac/classtest"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/primalist"
)

// class is a Primalist: Geomancy in cloth with a caster's mace, off hand and wand, and Mountain King in leather with two maces.
var class = classtest.Class{
	ID: primalist.ClassID,
	Gear: map[int]string{
		primalist.GeomancySpecID:     classtest.Cloth + classtest.Wand,
		primalist.MountainKingSpecID: classtest.Leather + classtest.Maces,
		primalist.WildwalkerSpecID:   classtest.Leather + classtest.TwoHander,
	},
}

// buffs are what each spec keeps on itself: Grove Instinct and Earthen Endurance, and Boon of the Hawk or of the Bear.
var buffs = map[int]string{
	primalist.GeomancySpecID:     "_500943s-1_572810s-1_570752s-1",
	primalist.MountainKingSpecID: "_500939s-1_572810s-1_570752s-1",
	primalist.WildwalkerSpecID:   "_500939s-1_572810s-1_570752s-1",
}

// build is a character of the spec, on the Primalist's own player and with the server's rotation.
func build(t *testing.T, spec int, take classtest.Take) *proto.Player {
	t.Helper()
	buffed := class
	buffed.Buffs = buffs[spec]
	player := buffed.Build(t, spec, take)
	switch spec {
	case primalist.GeomancySpecID:
		player.Spec = &proto.Player_Geomancy{Geomancy: &proto.Geomancy{Options: &proto.Geomancy_Options{}}}
	case primalist.MountainKingSpecID:
		player.Spec = &proto.Player_MountainKing{MountainKing: &proto.MountainKing{Options: &proto.MountainKing_Options{}}}
	case primalist.WildwalkerSpecID:
		player.Spec = &proto.Player_Wildwalker{Wildwalker: &proto.Wildwalker{Options: &proto.Wildwalker_Options{}}}
	}
	player.Rotation = nil
	return player
}

// Every spell of the specs can be cast, alone and over several enemies, with either talent of each choice and with none,
// and each talent says how it's played.
func TestEverySpecFights(t *testing.T) {
	for spec := range class.Gear {
		for name, take := range map[string]classtest.Take{"every talent": classtest.Every, "the other choices": class.Others(t, spec), "no talent": classtest.None} {
			for _, n := range []int{1, 5} {
				f := classtest.RunOn(t, build(t, spec, take), 3, classtest.Enemies(n, proto.MobType_MobTypeUndead))
				if !(f.DPS > 0) {
					t.Errorf("spec %d with %s deals %v a second to %d enemies", spec, name, f.DPS, n)
				}
			}
			stats := core.ComputeStats(&proto.ComputeStatsRequest{Raid: core.SinglePlayerRaidProto(build(t, spec, take), nil, nil, nil)})
			for _, tree := range stats.RaidStats.Parties[0].Players[0].CoacTalents {
				for _, talent := range tree.Talents {
					if talent.Rank > 0 && talent.Status == proto.CoacTalentStatus_CoacTalentUnknown {
						t.Errorf("spec %d: %s (%d) has no status", spec, talent.Name, talent.Spell)
					}
				}
			}
		}
	}
}
