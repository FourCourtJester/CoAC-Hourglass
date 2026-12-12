package classkit

import "github.com/wowsims/wotlk/sim/core"

// What raises the damage of the character's crits, its swings' and its abilities' alike (MOD_CRIT_DAMAGE_BONUS).
// What's up at a time adds up, as shares of a crit's bonus.

// harder is one thing that raises it: pct of the bonus for crits of the mask's schools, as many times as times says.
type harder struct {
	mask  int
	pct   float64
	times func() float64
}

// Harder raises the damage of the character's crits of the mask's schools by pct of their bonus, while when holds:
// always for nil. Tell Sharpen as when changes.
func (k *Kit) Harder(mask int, pct float64, when func() bool) {
	k.harder = append(k.harder, harder{mask, pct, func() float64 {
		if when == nil || when() {
			return 1
		}
		return 0
	}})
}

// HarderWith has the aura raise the damage of crits of the mask's schools, pct of their bonus for every stack it has.
func (k *Kit) HarderWith(aura *core.Aura, mask int, pct float64) *core.Aura {
	stacks := 0.0
	k.harder = append(k.harder, harder{mask, pct, func() float64 { return stacks }})
	PerStack(aura, func(_ *core.Simulation, now float64) {
		stacks = now
		k.Sharpen()
	})
	return aura
}

// CritBonus is the share that raises the bonus of crits of the mask's schools now.
func (k *Kit) CritBonus(mask int) float64 {
	pct := 0.0
	for _, h := range k.harder {
		if h.mask&mask != 0 {
			pct += h.pct * h.times()
		}
	}
	return pct / 100
}

// Sharpen gives the swings' crits what there is of it. The abilities ask for themselves.
func (k *Kit) Sharpen() {
	if len(k.harder) == 0 {
		return
	}
	multiplier := 1 + (k.G.DefaultMeleeCritMultiplier()-1)*(1+k.CritBonus(Physical))
	for _, swing := range []*core.Spell{k.G.AutoAttacks.MHAuto(), k.G.AutoAttacks.OHAuto(), k.G.AutoAttacks.RangedAuto()} {
		if swing != nil {
			swing.CritMultiplier = multiplier
		}
	}
}

// Above says whether the target has more than a share of its health left, which falls evenly as the fight goes.
func Above(sim *core.Simulation, share float64) bool {
	return sim.GetRemainingDurationPercent() > share
}

// WhenBelow runs do as the target falls to the share of its health. Call it as a fight starts.
func WhenBelow(sim *core.Simulation, share float64, do func(*core.Simulation)) {
	After(sim, core.DurationFromSeconds(sim.Duration.Seconds()*(1-share)), do)
}
