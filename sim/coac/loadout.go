package coac

import (
	"fmt"
	"strings"

	"github.com/wowsims/wotlk/sim/core/proto"
)

// Loadout is what the character's link switches on besides talent ranks and gear, for the site's
// Character tab: the class's stances and buffs, the talents' conditionals and debuffs, and the
// consumables, each with how the sim plays it. What the link names that the data doesn't have comes
// first. Status says how the spec plays a talent (nil for
// none known); unmodeled are the effects ApplyEffects couldn't put on the character.
func (c *Character) Loadout(status TalentStatus, unmodeled []SourcedEffect) []*proto.CoacLoadoutEntry {
	if c == nil {
		return nil
	}
	out := c.missing()
	ranks := c.ranks()

	for _, b := range c.ClassBuffs {
		e := &proto.CoacLoadoutEntry{Kind: "buff", Id: int32(b.ID), Spell: int32(b.Spell), Name: b.Name, Icon: b.Icon, Text: b.Text,
			Status: proto.CoacTalentStatus_CoacTalentModeled, Note: "Up all fight: cast before the pull."}
		if b.Stance {
			e.Kind = "stance"
			e.Note = "Up all fight: taken before the pull."
		}
		if left := leftOut(b.BoostedEffects(ranks), SourceConditional, unmodeled); len(left) > 0 {
			e.Status = proto.CoacTalentStatus_CoacTalentNotYet
			e.Note += " The sim leaves out " + strings.Join(left, ", ") + "."
		}
		out = append(out, e)
	}

	talent := func(kind string, t *TalentInfo, what string) {
		e := &proto.CoacLoadoutEntry{Kind: kind, Id: int32(t.ID), Name: t.Name}
		if rank := ranks[t.ID]; rank > 0 && rank <= len(t.Ranks) {
			e.Spell, e.Text = int32(t.Ranks[rank-1].Spell), t.Ranks[rank-1].Text
		}
		var note string
		if status != nil {
			e.Status, note = status(t, int(e.Spell))
			note = strings.TrimPrefix(note, t.Name+": ")
		}
		switch e.Status {
		case proto.CoacTalentStatus_CoacTalentModeled:
			e.Note = "The sim plays out " + what + "."
		case proto.CoacTalentStatus_CoacTalentNoDamage:
			e.Note = "No effect on the sim."
		case proto.CoacTalentStatus_CoacTalentNotYet:
			e.Note = "Not in the sim yet."
		case proto.CoacTalentStatus_CoacTalentSetting:
			e.Note = "The sim plays out " + what + " only when a setting turns it on."
		default:
			e.Note = "The spec doesn't say how the sim plays it."
		}
		if note != "" {
			e.Note += " " + strings.ToUpper(note[:1]) + note[1:]
			if !strings.HasSuffix(note, ".") {
				e.Note += "."
			}
		}
		out = append(out, e)
	}
	for _, t := range c.Conditionals {
		talent("conditional", t, "when it's up")
	}
	for _, t := range c.Debuffs {
		talent("debuff", t, "its debuff on the target")
	}

	for _, u := range c.Consumables {
		if u.Dropped == notInData {
			continue // among the missing
		}
		item := u.Item
		e := &proto.CoacLoadoutEntry{Kind: "consumable", Id: int32(item.ID), Name: item.Name, Icon: item.Icon, Text: item.Text,
			Slot: u.Slot, Quality: int32(item.Quality)}
		if e.Name == "" {
			e.Name = fmt.Sprintf("Item %d", item.ID)
		}
		if u.Dropped != "" {
			e.Status, e.Note = proto.CoacTalentStatus_CoacTalentNoDamage, u.Dropped+": it doesn't count."
			out = append(out, e)
			continue
		}
		e.Status, e.Note = proto.CoacTalentStatus_CoacTalentModeled, "Up all fight."
		if len(item.Procs) > 0 {
			e.Status, e.Note = coatingStatus(item)
		}
		var effects []TalentEffect
		var left []string
		for _, fx := range item.Effects {
			if fx.NotCounted != "" {
				left = append(left, effectLabel(fx))
			} else {
				effects = append(effects, fx)
			}
		}
		left = append(left, leftOut(effects, SourceConsumables, unmodeled)...)
		if len(left) > 0 {
			e.Status = proto.CoacTalentStatus_CoacTalentNotYet
			if len(left) == len(item.Effects) {
				e.Note = "Not in the sim yet: " + strings.Join(left, ", ") + "."
			} else {
				e.Note += " The sim leaves out " + strings.Join(left, ", ") + "."
			}
		}
		out = append(out, e)
	}
	return out
}

// coatingStatus says how the sim plays a weapon's coating: a slow does nothing to a raid boss.
func coatingStatus(item *ConsumableData) (proto.CoacTalentStatus, string) {
	_, spells := SimData()
	for id := range item.Procs {
		if s := spells.Spell(id); s != nil && !ignoredSpell(s) {
			return proto.CoacTalentStatus_CoacTalentModeled, "From hits with the weapon it's on."
		}
	}
	return proto.CoacTalentStatus_CoacTalentNoDamage, "Raid bosses can't be slowed."
}

// leftOut labels the effects, of those from source, that ApplyEffects couldn't put on the character.
func leftOut(effects []TalentEffect, source string, unmodeled []SourcedEffect) []string {
	var out []string
	for _, fx := range effects {
		for _, u := range unmodeled {
			if u.Source == source && u.Target == fx.Target && u.Value == fx.Value && u.Percent == fx.Percent {
				out = append(out, effectLabel(fx))
				break
			}
		}
	}
	return out
}

// effectLabel names an effect shortly: "+10 spellPower (one school)", "+5% strength".
func effectLabel(e TalentEffect) string {
	unit := ""
	if e.Percent {
		unit = "%"
	}
	label := fmt.Sprintf("%+g%s %s", e.Value, unit, e.Target)
	switch e.NotCounted {
	case "":
	case "school":
		label += " (one school)"
	default:
		label += " (" + e.NotCounted + ")"
	}
	return label
}

// missing are the link's items, enchants, random stats and consumables the data doesn't have: gear
// since taken out, or a coming phase's. They don't count in the sim. A roll the link doesn't give and
// an enchant that doesn't fit aren't listed: Masterwork leaves those out too.
func (c *Character) missing() []*proto.CoacLoadoutEntry {
	preview, removed := c.preview, c.removed
	if preview == nil {
		preview = &GearNames{}
	}
	if removed == nil {
		removed = &GearNames{}
	}
	var out []*proto.CoacLoadoutEntry
	add := func(slot, what string, id int, coming, gone map[int]string) {
		e := &proto.CoacLoadoutEntry{Kind: "missing", Id: int32(id), Slot: slot, Name: fmt.Sprintf("%s %d", what, id),
			Status: proto.CoacTalentStatus_CoacTalentNotYet, Note: "Not in the game data."}
		if name := coming[id]; name != "" {
			e.Name, e.Note = name, fmt.Sprintf("Not out yet: from the %s preview.", preview.Name)
		} else if name := gone[id]; name != "" {
			e.Name, e.Note = name, "No longer in the game data."
		}
		out = append(out, e)
	}
	for _, p := range c.GearProblems {
		switch p.Kind {
		case GearUnknownItem:
			add(p.Slot, "Item", p.ID, preview.Items, removed.Items)
		case GearUnknownEnchant:
			add(p.Slot, "Enchant", p.ID, preview.Enchants, removed.Enchants)
		case GearUnknownRoll, GearSuffixRoll:
			add(p.Slot, "Random stats", p.ID, nil, nil)
		}
	}
	for _, u := range c.Consumables {
		if u.Dropped == notInData {
			add(u.Slot, "Consumable", u.Item.ID, preview.Consumables, removed.Consumables)
		}
	}
	return out
}
