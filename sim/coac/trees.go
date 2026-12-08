package coac

import (
	"strings"

	"github.com/wowsims/wotlk/sim/core/proto"
)

// TalentStatus says how a spec's sim plays a talent the character has, by the spell of its rank,
// and a note on what it does with it.
type TalentStatus func(t *TalentInfo, spell int) (proto.CoacTalentStatus, string)

// TalentTrees are the character's trees as Masterwork draws them, for the site's Talents tab: the
// class tree, the spec's, and the track of free picks, each talent with the character's rank and,
// for one the character has, how the sim plays it (status may be nil).
func (c *Character) TalentTrees(status TalentStatus) []*proto.CoacTalentTree {
	if c == nil || c.Class == nil {
		return nil
	}
	ranks := map[int]int{}
	for _, l := range c.Talents {
		ranks[l.Talent.ID] = l.Rank
	}
	talent := func(t *TalentInfo) *proto.CoacTalent {
		rank := ranks[t.ID]
		out := &proto.CoacTalent{
			Id:          int32(t.ID),
			Name:        t.Name,
			Rank:        int32(rank),
			MaxRank:     int32(len(t.Ranks)),
			Ability:     t.Ability,
			Bought:      IsBought(t),
			ChoiceGroup: int32(t.ChoiceGroup),
			Level:       int32(t.Level),
		}
		if t.Row != nil && t.Column != nil {
			out.Placed, out.Row, out.Column = true, int32(*t.Row), int32(*t.Column)
		}
		for _, id := range t.Connects {
			out.Connects = append(out.Connects, int32(id))
		}
		for _, id := range t.Requires {
			out.Requires = append(out.Requires, int32(id))
		}
		if len(t.Ranks) > 0 {
			out.Spell, out.Text = int32(t.Ranks[0].Spell), t.Ranks[0].Text
		}
		if rank > 0 && rank <= len(t.Ranks) {
			out.Spell, out.Text = int32(t.Ranks[rank-1].Spell), t.Ranks[rank-1].Text
			if status != nil {
				var note string
				out.Status, note = status(t, int(out.Spell))
				// The notes name their talent first; the tab shows the name already.
				out.Note = strings.TrimPrefix(note, t.Name+": ")
			}
		}
		return out
	}
	tree := func(name, kind string, talents []*TalentInfo) *proto.CoacTalentTree {
		out := &proto.CoacTalentTree{Name: name, Kind: kind}
		for _, t := range talents {
			out.Talents = append(out.Talents, talent(t))
		}
		return out
	}

	classTree, specTree := Trees(c.Class, c.SpecID)
	specName := "Spec"
	if spec := c.Class.Spec(c.SpecID); spec != nil {
		specName = spec.Name
	}
	trees := []*proto.CoacTalentTree{tree(c.Class.Name, "class", classTree), tree(specName, "spec", specTree)}
	var track []*TalentInfo
	for _, tier := range TrackTiers(c.Class, c.SpecID) {
		track = append(track, tier.Options...)
	}
	if len(track) > 0 {
		trees = append(trees, tree(c.Class.Name+" track", "track", track))
	}
	return trees
}
