package coac

import (
	"math"
	"slices"
	"strings"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// A cast that makes class buffs stronger for a while (Primal Convergence, 100% more from the
// Boons): the server adds the percent to each of the buffs' effects as it works their amount out
// again, the value rounded toward zero (AddPct on an int32).

// ScaledValue is a buff effect's value v with pct percent more, as the server adds it.
func ScaledValue(v, pct float64) float64 {
	return v + math.Trunc(v*pct/100+math.Copysign(1e-6, v))
}

// BuffScale changes the character's class buffs' effects (those ApplyEffects put on) while it's
// on. Build it before the fight, as the sim's stat dependencies have to be made then.
type BuffScale struct {
	changes []func(sim *core.Simulation, on bool)
	// The effects it can't change.
	Unmodeled []TalentEffect
}

// NewBuffScale prepares pct percent more of the buffs' effects, as the character has them.
func (c *Character) NewBuffScale(character *core.Character, buffs []*ClassBuff, pct float64) *BuffScale {
	scale := &BuffScale{}
	ranks := c.ranks()
	wielded := WieldedIn(c.Gear)
	for _, b := range buffs {
		for _, e := range ClassBuffEffects([]*ClassBuff{b}, ranks) {
			to := e.TalentEffect
			to.Value = ScaledValue(e.Value, pct)
			if to.Value == e.Value {
				continue
			}
			targets, _ := EffectTargets(e.TalentEffect, wielded)
			melee := slices.Contains(targets, "critMelee")
			modeled := true
			for _, t := range targets {
				if t == "critRanged" && melee {
					continue
				}
				change := changeEffect(character, e.TalentEffect, to, t)
				if change == nil {
					modeled = false
					continue
				}
				scale.changes = append(scale.changes, change)
			}
			if !modeled {
				scale.Unmodeled = append(scale.Unmodeled, e.TalentEffect)
			}
		}
	}
	return scale
}

// Apply turns the change on or off.
func (s *BuffScale) Apply(sim *core.Simulation, on bool) {
	for _, change := range s.changes {
		change(sim, on)
	}
}

// changeEffect is the change of one target from effect from to effect to, mid-fight; nil for one
// the sim can't change. Only plain effects change: not a share of another stat or a base percent.
func changeEffect(character *core.Character, from, to TalentEffect, target string) func(*core.Simulation, bool) {
	if from.From != "" || from.Special != "" || from.Base {
		return nil
	}
	sign := func(on bool) float64 {
		if on {
			return 1
		}
		return -1
	}
	ratio := func(on bool, r float64) float64 {
		if on {
			return r
		}
		return 1 / r
	}
	delta := to.Value - from.Value

	if from.Percent {
		r := (1 + to.Value/100) / (1 + from.Value/100)
		if target == "manaRegen" {
			return func(_ *core.Simulation, on bool) {
				character.PseudoStats.SpiritRegenMultiplier *= ratio(on, r)
				character.UpdateManaRegenRates()
			}
		}
		s, ok := effectStat[target]
		if !ok {
			return nil
		}
		dep := character.NewDynamicMultiplyStat(s, r)
		return func(sim *core.Simulation, on bool) {
			if on {
				character.EnableDynamicStatDep(sim, dep)
			} else {
				character.DisableDynamicStatDep(sim, dep)
			}
		}
	}

	add := func(s stats.Stat, v float64) func(*core.Simulation, bool) {
		return func(sim *core.Simulation, on bool) { character.AddStatDynamic(sim, s, sign(on)*v) }
	}
	if s, ok := effectStat[target]; ok {
		return add(s, delta)
	}
	if b, ok := bonusRating[target]; ok {
		return add(b.stat, delta*b.per)
	}
	switch target {
	case "hasteMelee":
		r := HasteFactor(to.Value) / HasteFactor(from.Value)
		return func(sim *core.Simulation, on bool) { character.MultiplyMeleeSpeed(sim, ratio(on, r)) }
	case "hasteSpell":
		r := HasteFactor(to.Value) / HasteFactor(from.Value)
		return func(_ *core.Simulation, on bool) { character.MultiplyCastSpeed(ratio(on, r)) }
	case "manaRegenCasting":
		return func(_ *core.Simulation, on bool) {
			character.PseudoStats.SpiritRegenRateCasting += sign(on) * delta / 100
			character.UpdateManaRegenRates()
		}
	}
	if strings.HasSuffix(target, "Resistance") && !strings.HasSuffix(target, "Rating") {
		if s, ok := resistanceStats[strings.TrimSuffix(target, "Resistance")]; ok {
			return add(s, delta)
		}
		return nil
	}
	// A rating or another item stat.
	s, err := ItemStats(map[string]float64{target: delta}, 0, nil)
	if err != nil {
		return nil
	}
	return func(sim *core.Simulation, on bool) {
		if on {
			character.AddStatsDynamic(sim, s)
		} else {
			character.AddStatsDynamic(sim, s.Multiply(-1))
		}
	}
}
