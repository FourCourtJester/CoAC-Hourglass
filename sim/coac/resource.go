package coac

import (
	"time"

	"github.com/wowsims/wotlk/sim/core"
)

// A class's custom resource (Server.Resources), as the server keeps it (AscensionCompat.cpp,
// SpellEffects.cpp): the stacks of an aura on the character, up to the resource's display maximum.
//
//   - A cast fails while the resource is below the amount the spell's first cost rule asks, or below the threshold
//     whose aura it needs.
//   - A cast spell (not a triggered one) gains its Cast rules' amounts, then spends its cost: the
//     amount (Fixed), all of it (All) or nothing (None, for a spell whose own effect spends it).
//   - Its hits gain the hit rules' amounts: on the first or each target it lands on, the first or
//     each hit that deals damage, the first or each crit. A periodic tick gains the tick rules'.
//   - A gain rule needs its required aura up and its forbidden aura down, and rolls its chance.
//   - The spell's ASCENSION_MODIFY_AURA_STACKS effects (175) add or take their amount of stacks.
//
// The sim plays the threshold auras only as what a cast needs, and TriggerSpell gains as nothing.

// Resource is a class's custom resource on its character.
type Resource struct {
	Display ResourceDisplay
	// The stacks.
	Aura *core.Aura
	// Keeps, when it's true, what a cast would spend: its cost and its own effects' spends (Charged
	// Conduit, say).
	Keep func(sim *core.Simulation) bool
	// Blocks, when it's true, what the spells' effects would add.
	NoGain func(sim *core.Simulation) bool

	char    *core.Character
	classID int
	// Each spell's rules, by its ID, read once.
	gains map[int32][]ResourceGain
	costs map[int32]*ResourceCost
	// What a cast of each spell asks for, by its ID.
	needs map[int32]int32
	// Each spell's effect deltas, by its ID.
	deltas map[int32]int
	// When each spell last gained on a First hit event, so it gains once a cast.
	first map[firstKey]time.Duration
}

type firstKey struct {
	spell *core.Spell
	event string
}

// NewResource is the class's custom resource on the character, nil for a class with none.
func NewResource(char *core.Character, classID int) *Resource {
	_, spells := SimData()
	d := spells.ResourceDisplay(classID)
	if d == nil {
		return nil
	}
	r := &Resource{
		Display: *d,
		char:    char,
		classID: classID,
		gains:   map[int32][]ResourceGain{},
		costs:   map[int32]*ResourceCost{},
		needs:   map[int32]int32{},
		deltas:  map[int32]int{},
		first:   map[firstKey]time.Duration{},
	}
	maxStacks := int32(d.DisplayMaximum)
	if s := spells.Spell(d.SpellID); maxStacks <= 0 && s != nil {
		maxStacks = int32(s.StackAmount)
	}
	if maxStacks <= 0 {
		maxStacks = 1000
	}
	r.Aura = char.RegisterAura(core.Aura{
		Label:     d.Name,
		ActionID:  core.ActionID{SpellID: int32(d.SpellID)},
		Duration:  core.NeverExpires,
		MaxStacks: maxStacks,
	})
	core.MakePermanent(char.RegisterAura(core.Aura{
		Label: d.Name + " Rules",
		OnReset: func(*core.Aura, *core.Simulation) {
			clear(r.first)
		},
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if cast(spell) {
				r.onCast(sim, spell)
			}
		},
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if cast(spell) {
				r.onHit(sim, spell, result)
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			for _, g := range r.gainsOf(spell) {
				if g.Event == ResourceGainPeriodicDamageTick {
					r.gain(sim, g)
				}
			}
		},
	}))
	return r
}

// cast says whether the spell is one the character casts, which the server's rules count, not one
// another spell triggers: a spell of the rotation's.
func cast(spell *core.Spell) bool {
	return spell.Flags.Matches(core.SpellFlagAPL)
}

// Stacks is how much of the resource the character has.
func (r *Resource) Stacks() int32 {
	if !r.Aura.IsActive() {
		return 0
	}
	return r.Aura.GetStacks()
}

// Add gives the character n of the resource (takes it, for n below 0), kept between 0 and the
// maximum.
func (r *Resource) Add(sim *core.Simulation, n int32) {
	stacks := min(max(r.Stacks()+n, 0), r.Aura.MaxStacks)
	switch {
	case stacks == 0:
		r.Aura.Deactivate(sim)
	case !r.Aura.IsActive():
		r.Aura.Activate(sim)
		r.Aura.SetStacks(sim, stacks)
	default:
		r.Aura.SetStacks(sim, stacks)
	}
}

// Cost is the spell's cost rule, nil for none.
func (r *Resource) Cost(spellID int32) *ResourceCost {
	if c, ok := r.costs[spellID]; ok {
		return c
	}
	_, spells := SimData()
	var c *ResourceCost
	for _, rule := range spells.ResourceCosts(r.classID, int(spellID)) {
		if rule.ResourceSpellID == r.Display.SpellID {
			c = &rule
			break
		}
	}
	r.costs[spellID] = c
	return c
}

// Needs is how much of the resource a cast of the spell asks for: its cost rule's amount or, for a spell whose rank has
// none, the amount that brings the threshold aura it can only be cast with (CasterAuraSpell).
func (r *Resource) Needs(spellID int32) int32 {
	if n, ok := r.needs[spellID]; ok {
		return n
	}
	_, spells := SimData()
	needs := int32(0)
	if c := r.Cost(spellID); c != nil {
		needs = int32(c.Amount)
	} else if s := spells.Spell(int(spellID)); s != nil && s.CasterAuraSpell != 0 {
		for _, t := range spells.Server.Resources.Thresholds {
			if t.ClassID == r.classID && t.ResourceSpellID == r.Display.SpellID && t.ThresholdSpellID == s.CasterAuraSpell {
				needs = int32(t.Amount)
			}
		}
	}
	r.needs[spellID] = needs
	return needs
}

// CanCast says whether the character has what a cast of the spell asks for.
func (r *Resource) CanCast(spellID int32) bool { return r.Stacks() >= r.Needs(spellID) }

// Gate is the cast condition of a spell that may ask for some of the resource. A nil resource or a spell that asks for
// none leaves the condition as it is.
func (r *Resource) Gate(spellID int32, cond core.CanCastCondition) core.CanCastCondition {
	if r == nil || r.Needs(spellID) == 0 {
		return cond
	}
	return func(sim *core.Simulation, target *core.Unit) bool {
		return r.CanCast(spellID) && (cond == nil || cond(sim, target))
	}
}

func (r *Resource) gainsOf(spell *core.Spell) []ResourceGain {
	id := spell.ActionID.SpellID
	if g, ok := r.gains[id]; ok {
		return g
	}
	_, spells := SimData()
	var out []ResourceGain
	for _, g := range spells.ResourceGains(r.classID, int(id)) {
		if g.ResourceSpellID == r.Display.SpellID && g.Mutation == "AuraStacks" {
			out = append(out, g)
		}
	}
	r.gains[id] = out
	return out
}

// delta is what the spell's own effects add to the resource, less what they take.
func (r *Resource) delta(spellID int32) int {
	if d, ok := r.deltas[spellID]; ok {
		return d
	}
	_, spells := SimData()
	d := 0
	if s := spells.Spell(int(spellID)); s != nil {
		for _, e := range s.Effects() {
			if e.Type == EffectAscensionModifyAuraStacks && e.Trigger == r.Display.SpellID {
				d += e.Misc
			}
		}
	}
	r.deltas[spellID] = d
	return d
}

// gain gives the rule's amount, when its auras allow and its chance rolls.
func (r *Resource) gain(sim *core.Simulation, g ResourceGain) {
	if g.RequiredAuraSpellID != 0 && !r.auraUp(g.RequiredAuraSpellID) {
		return
	}
	if g.ForbiddenAuraSpellID != 0 && r.auraUp(g.ForbiddenAuraSpellID) {
		return
	}
	if g.ChancePercent > 0 && g.ChancePercent < 100 && sim.RandomFloat(r.Display.Name) >= float64(g.ChancePercent)/100 {
		return
	}
	r.Add(sim, int32(g.Amount))
}

func (r *Resource) auraUp(spellID int) bool {
	a := r.char.GetAuraByID(core.ActionID{SpellID: int32(spellID)})
	return a != nil && a.IsActive()
}

func (r *Resource) onCast(sim *core.Simulation, spell *core.Spell) {
	id := spell.ActionID.SpellID
	for _, g := range r.gainsOf(spell) {
		if g.Event == ResourceGainCast {
			r.gain(sim, g)
		}
	}
	keep := r.Keep != nil && r.Keep(sim)
	if c := r.Cost(id); c != nil && !keep && !r.preserved(sim, c) {
		switch c.Consumption {
		case "Fixed":
			r.Add(sim, -int32(c.Amount))
		case "All":
			r.Add(sim, -r.Stacks())
		}
	}
	switch d := r.delta(id); {
	case d < 0 && !keep:
		r.Add(sim, int32(d))
	case d > 0 && (r.NoGain == nil || !r.NoGain(sim)):
		r.Add(sim, int32(d))
	}
}

// preserved says whether the cost rule's preserve aura keeps the cost this time.
func (r *Resource) preserved(sim *core.Simulation, c *ResourceCost) bool {
	return c.PreserveCostAuraSpellID != 0 && r.auraUp(c.PreserveCostAuraSpellID) &&
		sim.RandomFloat(r.Display.Name+" Preserve") < float64(c.PreserveCostChancePercent)/100
}

func (r *Resource) onHit(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
	if !result.Landed() {
		return
	}
	for _, g := range r.gainsOf(spell) {
		damaging := result.Damage > 0
		switch g.Event {
		case ResourceGainEachSuccessfulHostileTarget:
		case ResourceGainEachSuccessfulDamagingHit:
			if !damaging {
				continue
			}
		case ResourceGainEachCriticalDamagingHit:
			if !damaging || !result.DidCrit() {
				continue
			}
		case ResourceGainFirstSuccessfulHostileTarget, ResourceGainFirstSuccessfulDamagingHit, ResourceGainFirstCriticalDamagingHit:
			if g.Event != ResourceGainFirstSuccessfulHostileTarget && !damaging ||
				g.Event == ResourceGainFirstCriticalDamagingHit && !result.DidCrit() {
				continue
			}
			key := firstKey{spell, g.Event}
			if at, ok := r.first[key]; ok && at == sim.CurrentTime {
				continue
			}
			r.first[key] = sim.CurrentTime
		default:
			continue
		}
		r.gain(sim, g)
	}
}
