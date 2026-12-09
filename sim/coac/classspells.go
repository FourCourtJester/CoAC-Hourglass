package coac

import "sort"

// CoAC's class tables, from the server's headers (src/server/coa) as Masterwork exports them under
// spells.json's server (docs/masterwork-spell-request.md): what a class learns by level
// (AscensionCustomClassData.h's ClassSpells), each ability's ranks by level
// (AscensionSpellProgressionData.h's Ranks) and the custom resources
// (AscensionCustomResourceData.h). tools/coac_server_tables.py reads the same rows straight from
// the server source.

// ClassSpellRow is a spell the class learns at a level.
type ClassSpellRow struct {
	ClassID       int `json:"classId"`
	RequiredLevel int `json:"requiredLevel"`
	SpellID       int `json:"spellId"`
}

// ProgressionRow is a rank of an ability, learned at a level: FirstSpellID's rank SpellID.
type ProgressionRow struct {
	ClassID       int `json:"classId"`
	FirstSpellID  int `json:"firstSpellId"`
	SpellID       int `json:"spellId"`
	RequiredLevel int `json:"requiredLevel"`
}

// ResourceTables are the custom resources' rules.
type ResourceTables struct {
	Displays         []ResourceDisplay   `json:"displays"`
	Thresholds       []ResourceThreshold `json:"thresholds"`
	Gains            []ResourceGain      `json:"gains"`
	NativePowerGains []NativePowerGain   `json:"nativePowerGains"`
	Costs            []ResourceCost      `json:"costs"`
}

// ResourceDisplay is a class's custom resource: an aura (SpellID) whose stacks are the resource,
// up to DisplayMaximum. Primalist's is Earthshaping (680441), up to 15.
type ResourceDisplay struct {
	ClassID        int    `json:"classId"`
	SpellID        int    `json:"spellId"`
	DisplayMaximum int    `json:"displayMaximum"`
	Name           string `json:"name"`
}

// ResourceThreshold casts ThresholdSpellID once the resource reaches Amount.
type ResourceThreshold struct {
	ClassID          int `json:"classId"`
	ResourceSpellID  int `json:"resourceSpellId"`
	Amount           int `json:"amount"`
	ThresholdSpellID int `json:"thresholdSpellId"`
}

// ResourceGainEvent* are when a gain rule fires (ResourceGainEvent).
const (
	ResourceGainCast                         = "Cast"
	ResourceGainFirstSuccessfulHostileTarget = "FirstSuccessfulHostileTarget"
	ResourceGainEachSuccessfulHostileTarget  = "EachSuccessfulHostileTarget"
	ResourceGainFirstSuccessfulDamagingHit   = "FirstSuccessfulDamagingHit"
	ResourceGainEachSuccessfulDamagingHit    = "EachSuccessfulDamagingHit"
	ResourceGainFirstCriticalDamagingHit     = "FirstCriticalDamagingHit"
	ResourceGainEachCriticalDamagingHit      = "EachCriticalDamagingHit"
	ResourceGainPeriodicDamageTick           = "PeriodicDamageTick"
	ResourceGainBlock                        = "Block"
)

// ResourceGain gives Amount of a resource when a spell from FirstSpellID to LastSpellID does Event:
// stacks of the resource aura (Mutation "AuraStacks"), or a cast of it ("TriggerSpell").
type ResourceGain struct {
	ClassID              int    `json:"classId"`
	FirstSpellID         int    `json:"firstSpellId"`
	LastSpellID          int    `json:"lastSpellId"`
	ResourceSpellID      int    `json:"resourceSpellId"`
	Amount               int    `json:"amount"`
	Mutation             string `json:"mutation"`
	Event                string `json:"event"`
	RequiredAuraSpellID  int    `json:"requiredAuraSpellId"`
	ForbiddenAuraSpellID int    `json:"forbiddenAuraSpellId"`
	ChancePercent        int    `json:"chancePercent"`
}

// NativePowerGain gives a power the game has (PowerType, the game's POWER_*: 1 Rage, 6 runic
// power...) when a spell does Event. InternalAmount is in the power's internal units (Rage × 10).
type NativePowerGain struct {
	ClassID              int    `json:"classId"`
	FirstSpellID         int    `json:"firstSpellId"`
	LastSpellID          int    `json:"lastSpellId"`
	PowerType            int    `json:"powerType"`
	InternalAmount       int    `json:"internalAmount"`
	Event                string `json:"event"`
	RequiredAuraSpellID  int    `json:"requiredAuraSpellId"`
	ForbiddenAuraSpellID int    `json:"forbiddenAuraSpellId"`
	AmountSpellID        int    `json:"amountSpellId"`
}

// ResourceCost spends Amount of a resource (Consumption "Fixed"), or all of it ("All"), when a spell
// from FirstSpellID to LastSpellID is cast. With PreserveCostAuraSpellID up, the cost is kept
// PreserveCostChancePercent of the time.
type ResourceCost struct {
	ClassID                   int    `json:"classId"`
	FirstSpellID              int    `json:"firstSpellId"`
	LastSpellID               int    `json:"lastSpellId"`
	ResourceSpellID           int    `json:"resourceSpellId"`
	Amount                    int    `json:"amount"`
	Consumption               string `json:"consumption"`
	PreserveCostAuraSpellID   int    `json:"preserveCostAuraSpellId"`
	PreserveCostChancePercent int    `json:"preserveCostChancePercent"`
}

// ClassSpellsAt are the spells the class has learned by level from ClassSpells, in the table's
// order, each at the highest rank learned by then (RankAt).
func (d *SpellData) ClassSpellsAt(classID, level int) []int {
	var out []int
	for _, r := range d.Server.ClassSpells {
		if r.ClassID == classID && r.RequiredLevel <= level {
			out = append(out, d.RankAt(classID, r.SpellID, level))
		}
	}
	return out
}

// RankAt is the rank of an ability the class has at level: the highest of its progression ranks
// learned by then, or the spell itself when none is. The ability is named by any of its ranks or
// by its first spell (the talent's, for a talent ability: Seismic Wave is 805462, and 572878 from
// level 58).
func (d *SpellData) RankAt(classID, spellID, level int) int {
	first := spellID
	for _, r := range d.Server.Progression {
		if r.ClassID == classID && r.SpellID == spellID {
			first = r.FirstSpellID
			break
		}
	}
	ranks := d.Ranks(classID, first)
	best := spellID
	if first != spellID {
		best = first
	}
	for _, r := range ranks {
		if r.RequiredLevel <= level {
			best = r.SpellID
		}
	}
	return best
}

// Ranks are the progression ranks of the ability whose first spell is firstSpellID, by level.
func (d *SpellData) Ranks(classID, firstSpellID int) []ProgressionRow {
	var out []ProgressionRow
	for _, r := range d.Server.Progression {
		if r.ClassID == classID && r.FirstSpellID == firstSpellID {
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].RequiredLevel < out[j].RequiredLevel })
	return out
}

// ResourceDisplay is the class's custom resource, nil for none.
func (d *SpellData) ResourceDisplay(classID int) *ResourceDisplay {
	for i, r := range d.Server.Resources.Displays {
		if r.ClassID == classID {
			return &d.Server.Resources.Displays[i]
		}
	}
	return nil
}

// ResourceGains are the class's gain rules that cover the spell.
func (d *SpellData) ResourceGains(classID, spellID int) []ResourceGain {
	var out []ResourceGain
	for _, r := range d.Server.Resources.Gains {
		if r.ClassID == classID && r.FirstSpellID <= spellID && spellID <= r.LastSpellID {
			out = append(out, r)
		}
	}
	return out
}

// ResourceCosts are the class's cost rules that cover the spell.
func (d *SpellData) ResourceCosts(classID, spellID int) []ResourceCost {
	var out []ResourceCost
	for _, r := range d.Server.Resources.Costs {
		if r.ClassID == classID && r.FirstSpellID <= spellID && spellID <= r.LastSpellID {
			out = append(out, r)
		}
	}
	return out
}
