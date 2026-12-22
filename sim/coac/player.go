package coac

import (
	"fmt"
	"slices"
	"strings"

	"github.com/wowsims/wotlk/sim/core/proto"
)

// Import is a link read against the game data: the character the sim runs, and what the link
// breaks of the talent rules (it is imported all the same, as Masterwork opens it).
type Import struct {
	Player   *proto.CoacPlayer
	Problems []TalentProblem
	// Set when the link names a data version and it isn't the data's: IDs may not line up.
	DataMismatch bool
}

// Player reads the link against the game data: the class, spec and race checked, every talent
// the character has resolved (signature, granted and track picks included, conditionals and
// debuffs kept apart, the class's stances and buffs kept), and its consumables.
func (l *Link) Player(data *Data) (*Import, error) {
	l.Resolve(data)
	cls := data.Class(l.ClassID)
	if cls == nil {
		return nil, fmt.Errorf("the link's class %d is not in the data", l.ClassID)
	}
	if cls.Spec(l.SpecID) == nil {
		return nil, fmt.Errorf("the link's spec %d is not a %s spec", l.SpecID, cls.Name)
	}
	if !slices.Contains(cls.Races, l.RaceID) {
		return nil, fmt.Errorf("the link's race %d can't be a %s", l.RaceID, cls.Name)
	}

	player := &proto.CoacPlayer{
		Name:        l.Name,
		ClassId:     int32(l.ClassID),
		SpecId:      int32(l.SpecID),
		RaceId:      int32(l.RaceID),
		DataVersion: l.DataVersion,
		Talents:     map[int32]int32{},
	}
	for _, item := range l.Gear {
		player.Gear = append(player.Gear, &proto.CoacItem{Id: int32(item.ID), Roll: int32(item.Roll), Enchant: int32(item.Enchant)})
	}

	chosen := l.Ranks()
	learned := map[int]int{}
	for _, lt := range ActiveTalents(cls, l.SpecID, chosen) {
		player.Talents[int32(lt.Talent.ID)] = int32(lt.Rank)
		learned[lt.Talent.ID] = lt.Rank
	}
	for _, b := range cls.ClassBuffs(l.ClassBuffs(), learned) {
		player.ClassBuffs = append(player.ClassBuffs, int32(b.ID))
	}
	for _, id := range l.flagged("b") {
		if player.Talents[int32(id)] > 0 {
			player.Conditionals = append(player.Conditionals, int32(id))
		}
	}
	for _, id := range l.flagged("d") {
		if player.Talents[int32(id)] > 0 {
			player.Debuffs = append(player.Debuffs, int32(id))
		}
	}

	// A flask takes the place of both elixirs when the character is worked out (UseConsumables).
	for _, id := range l.Consumables {
		player.Consumables = append(player.Consumables, int32(id))
	}

	return &Import{
		Player:       player,
		Problems:     NewTalentTree(cls, l.SpecID, chosen).Problems(),
		DataMismatch: l.DataVersion != "" && !strings.HasPrefix(data.DataVersion, l.DataVersion),
	}, nil
}
