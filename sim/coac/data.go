// Package coac reads Conquest of AzerothCore characters: the Masterwork Gear Planner's share links,
// and Masterwork's data, which the IDs in a link refer to. See docs/masterwork-import.md.
//
// Masterwork (github.com/FourCourtJester/CoAC-Masterwork) is the source of truth: the link format is
// its src/planner/build.ts, and the talent rules its src/planner/talentTree.ts and talents.ts. Where
// this package and Masterwork disagree, Masterwork is right.
package coac

import (
	"encoding/json"
	"fmt"
	"io"
)

// Data is the part of Masterwork's public/data/items.json the import reads.
type Data struct {
	DataVersion string         `json:"dataVersion"`
	Characters  CharactersData `json:"characters"`
}

type CharactersData struct {
	// The level the class data is for: CoAC's level cap, 60.
	Level   int         `json:"level"`
	Classes []ClassInfo `json:"classes"`
	Races   []RaceInfo  `json:"races"`
}

type ClassInfo struct {
	ID    int        `json:"id"`
	Name  string     `json:"name"`
	Token string     `json:"token,omitempty"`
	Specs []SpecInfo `json:"specs,omitempty"`
	// Power type: 0 mana, 1 rage, 2 focus, 3 energy, 6 runic power.
	Power int `json:"power"`
	// CoAC custom classes: the standard class whose rules they follow.
	Fallback int   `json:"fallback,omitempty"`
	Races    []int `json:"races"`
	// The points to spend in the class tree and the spec's; nil means DefaultTalentPoints.
	TalentPoints *TalentPoints `json:"talentPoints,omitempty"`
	Talents      []*TalentInfo `json:"talents,omitempty"`
}

type SpecInfo struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Token       string `json:"token,omitempty"`
	PrimaryStat string `json:"primaryStat,omitempty"`
}

type TalentPoints struct {
	Class int `json:"class"`
	Spec  int `json:"spec"`
}

// TalentInfo is a talent: a CharacterAdvancement entry.
type TalentInfo struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	// The spec whose tree it's in; 0 for the class tree.
	Spec int `json:"spec,omitempty"`
	// Granted without points, once what it Requires is learned.
	Automatic bool `json:"automatic,omitempty"`
	// A free choice: talents sharing a group are the options of one pick (a tier of a track).
	ChoiceGroup int `json:"choiceGroup,omitempty"`
	// The level a choice opens at: orders a track's tiers.
	Level int `json:"level,omitempty"`
	// Its place in its tree, from 0 at the top left; nil in data without places.
	Row    *int `json:"row,omitempty"`
	Column *int `json:"column,omitempty"`
	// Points each rank costs; 0 for a free talent.
	Cost int `json:"cost,omitempty"`
	// Points spent in its tree, on talents that unlock sooner, before it unlocks.
	Unlock int `json:"unlock,omitempty"`
	// Talents to learn first, at any rank.
	Requires []int `json:"requires,omitempty"`
	// The talents above it the game draws a line from (its ConnectedNodes).
	Connects []int `json:"connects,omitempty"`
	// The specs that learn it with the spec, at rank 1, out of the class tree's points.
	Signature []int        `json:"signature,omitempty"`
	Ability   bool         `json:"ability,omitempty"`
	Ranks     []TalentRank `json:"ranks"`
}

type TalentRank struct {
	Spell   int            `json:"spell"`
	Text    string         `json:"text,omitempty"`
	Effects []TalentEffect `json:"effects,omitempty"`
}

// TalentEffect is what Masterwork counts of a talent's rank in its stat totals. The sim plays the
// talent's spells instead; these say what kind of talent it is.
type TalentEffect struct {
	Target  string  `json:"target"`
	Value   float64 `json:"value"`
	Percent bool    `json:"percent,omitempty"`
	// Why it isn't always on: "active" (a buff cast), "proc", "form".
	NotCounted string `json:"notCounted,omitempty"`
	// A debuff on the target.
	Debuff bool `json:"debuff,omitempty"`
}

type RaceInfo struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// LoadData reads Masterwork's items.json (or a file of the same shape holding only what Data reads).
func LoadData(r io.Reader) (*Data, error) {
	var data Data
	if err := json.NewDecoder(r).Decode(&data); err != nil {
		return nil, fmt.Errorf("reading Masterwork data: %w", err)
	}
	return &data, nil
}

func (d *Data) Class(id int) *ClassInfo {
	for i := range d.Characters.Classes {
		if d.Characters.Classes[i].ID == id {
			return &d.Characters.Classes[i]
		}
	}
	return nil
}

func (d *Data) Race(id int) *RaceInfo {
	for i := range d.Characters.Races {
		if d.Characters.Races[i].ID == id {
			return &d.Characters.Races[i]
		}
	}
	return nil
}

func (c *ClassInfo) Spec(id int) *SpecInfo {
	for i := range c.Specs {
		if c.Specs[i].ID == id {
			return &c.Specs[i]
		}
	}
	return nil
}
