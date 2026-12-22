package coac

import (
	"math"
	"slices"
	"strconv"
)

// A class's stances and long buffs, as Masterwork lists them in Conditionals (ClassInfo.Buffs). A
// link switches one on with `<id>s`. A sim applies those switched on before the fight starts, as
// pre-buffs: the player casts them before the pull and keeps them up, so the sim never casts them.

// ClassBuff is a stance or a long buff the class casts on itself (Masterwork's ClassBuff).
type ClassBuff struct {
	// The spell's first rank: how characters and links save it.
	ID int `json:"id"`
	// The rank the class has at the data's level: what it gives.
	Spell int    `json:"spell"`
	Name  string `json:"name"`
	Icon  string `json:"icon,omitempty"`
	Text  string `json:"text,omitempty"`
	// A stance (it lasts until cancelled), rather than a buff with a duration.
	Stance bool `json:"stance,omitempty"`
	// The exclusive groups it's in: only one buff of a group is up at a time.
	Groups  []int          `json:"groups,omitempty"`
	Effects []TalentEffect `json:"effects"`
	// Talents that make it stronger while they're learned.
	Boosts []BuffBoost `json:"boosts,omitempty"`
	// The talent that teaches it: the class has it only while that's learned. 0 for a buff the whole
	// class learns.
	Talent int `json:"talent,omitempty"`
}

// BuffBoost is a talent that makes a class buff stronger: so much more of its effects at each rank,
// points or, with Percent, percent.
type BuffBoost struct {
	Talent  int       `json:"talent"`
	Ranks   []float64 `json:"ranks"`
	Percent bool      `json:"percent,omitempty"`
	// The buff's effects it adds to, by their place in Effects; nil for all of them.
	Effects []int `json:"effects,omitempty"`
}

// ClassBuffKey is a link's choice key for a class buff: its first rank's spell and an s.
func ClassBuffKey(id int) string { return strconv.Itoa(id) + "s" }

// ClassBuffs are the class's stances and buffs switched on, by their IDs, that count, with the
// talents learned at their ranks: one a talent teaches only while it's learned, and of those sharing
// an exclusive group, only the first in the data (Masterwork's activeClassBuffs).
func (c *ClassInfo) ClassBuffs(on []int, ranks map[int]int) []*ClassBuff {
	want := map[int]bool{}
	for _, id := range on {
		want[id] = true
	}
	taken := map[int]bool{}
	var out []*ClassBuff
	for _, b := range c.Buffs {
		if !want[b.ID] || b.Talent != 0 && ranks[b.Talent] < 1 {
			continue
		}
		clash := false
		for _, g := range b.Groups {
			clash = clash || taken[g]
		}
		if clash {
			continue
		}
		for _, g := range b.Groups {
			taken[g] = true
		}
		out = append(out, b)
	}
	return out
}

// BoostedEffects are the buff's effects as the character casts it, with its talents' boosts at the
// ranks learned (Masterwork's boostedBuffEffects, as the server adds spell modifiers): those on all
// its effects first, then those on one, each step the points added and then the percentages, the
// value rounded toward zero.
func (b *ClassBuff) BoostedEffects(ranks map[int]int) []TalentEffect {
	out := make([]TalentEffect, len(b.Effects))
	for i, e := range b.Effects {
		e.Value = b.boost(b.boost(e.Value, ranks, func(bo BuffBoost) bool { return bo.Effects == nil }), ranks,
			func(bo BuffBoost) bool { return slices.Contains(bo.Effects, i) })
		out[i] = e
	}
	return out
}

// boostAll is the value with the boosts on all the buff's effects: for the buff spell's auras that
// Effects doesn't list.
func (b *ClassBuff) boostAll(v float64, ranks map[int]int) float64 {
	return b.boost(v, ranks, func(bo BuffBoost) bool { return bo.Effects == nil })
}

// One step of boosting: the points of the boosts that use picks, at the ranks learned, added, then
// their percentages, the value rounded toward zero.
func (b *ClassBuff) boost(v float64, ranks map[int]int, use func(BuffBoost) bool) float64 {
	var flat, pct float64
	any := false
	for _, bo := range b.Boosts {
		rank := ranks[bo.Talent]
		if rank < 1 || len(bo.Ranks) == 0 || !use(bo) {
			continue
		}
		value := bo.Ranks[min(rank, len(bo.Ranks))-1]
		if value == 0 {
			continue
		}
		any = true
		if bo.Percent {
			pct += value
		} else {
			flat += value
		}
	}
	if !any {
		return v
	}
	sum := v + flat
	nudge := 0.0
	if sum > 0 {
		nudge = 1e-6
	} else if sum < 0 {
		nudge = -1e-6
	}
	return math.Trunc(sum*(1+pct/100) + nudge)
}

// The source of a class buff's effects in the stat breakdowns, as Masterwork shows them.
const SourceConditional = "Conditional"

// ClassBuffEffects are what the class buffs give, with their boosts: counted on the sheet under
// Conditional, except what Masterwork doesn't count (an effect it marks unmodelled).
func ClassBuffEffects(buffs []*ClassBuff, ranks map[int]int) []SourcedEffect {
	var out []SourcedEffect
	for _, b := range buffs {
		for _, e := range b.BoostedEffects(ranks) {
			switch e.NotCounted {
			case "":
			case "active", "proc", "form":
				e.NotCounted = ""
				e.Stacks = 0
			default:
				continue
			}
			out = append(out, SourcedEffect{e, SourceConditional, b.Spell})
		}
	}
	return out
}

// PassiveEffect is an aura effect that's up all fight: of a talent's spell, at the rank learned, or
// of a class buff switched on.
type PassiveEffect struct {
	Spell *Spell
	SpellEffect
	// The effect's value at the character's level, a class buff's with the boosts on all its effects.
	Value float64
	// The class buff it's from; nil for a talent's.
	Buff *ClassBuff
}

// Lasts says whether the effect is there all fight: a passive talent's, or a class buff's that's switched
// on. A talent that teaches a spell has the spell's auras only while it's up.
func (e PassiveEffect) Lasts() bool { return e.Buff != nil || e.Spell.IsPassive() }

// PassiveEffects are the aura effects of the character's talents and of its class buffs switched
// on. A buff's auras the sheet doesn't read (a cost cut, Rage from damage) count this way. A passive for
// a weapon or a shield counts while the character holds one.
func (c *Character) PassiveEffects(spells *SpellData) []PassiveEffect {
	var out []PassiveEffect
	wielded := WieldedIn(c.Gear)
	add := func(id int, buff *ClassBuff, ranks map[int]int) {
		s := spells.Spell(id)
		if s == nil || !wielded.holds(s) {
			return
		}
		for _, e := range s.Effects() {
			if e.Type != EffectApplyAura {
				continue
			}
			v := s.ValueAt(e, c.Level)
			if buff != nil {
				v = buff.boostAll(v, ranks)
			}
			out = append(out, PassiveEffect{s, e, v, buff})
		}
	}
	for _, id := range c.TalentSpells() {
		add(id, nil, nil)
	}
	if len(c.ClassBuffs) > 0 {
		ranks := c.ranks()
		for _, b := range c.ClassBuffs {
			add(b.Spell, b, ranks)
		}
	}
	return out
}

// PassiveAura is the sum of the values of the passive effects of the aura type (Aura*) that pass
// keep, or all of them when keep is nil.
func PassiveAura(effects []PassiveEffect, aura int, keep func(PassiveEffect) bool) float64 {
	sum := 0.0
	for _, e := range effects {
		if e.Aura == aura && (keep == nil || keep(e)) {
			sum += e.Value
		}
	}
	return sum
}

// The talents learned, at their ranks.
func (c *Character) ranks() map[int]int {
	out := map[int]int{}
	for _, lt := range c.Talents {
		out[lt.Talent.ID] = lt.Rank
	}
	return out
}

// ClassBuffSpells are the spells of the class buffs switched on, at the character's rank.
func (c *Character) ClassBuffSpells() []int {
	var out []int
	for _, b := range c.ClassBuffs {
		out = append(out, b.Spell)
	}
	return out
}

// MoreRage is what the character's passive talents add to the most Rage it can have (MOD_INCREASE_ENERGY, in tenths).
func (c *Character) MoreRage(spells *SpellData) float64 {
	more := 0.0
	for _, e := range c.PassiveEffects(spells) {
		if e.Lasts() && e.Aura == AuraModIncreaseEnergy && e.Misc == PowerRage {
			more += e.Value / 10
		}
	}
	return more
}
