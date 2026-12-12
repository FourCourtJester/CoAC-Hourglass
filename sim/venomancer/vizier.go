package venomancer

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// What Vizier's cooldowns do for its damage and its mana, beside the healing the sim doesn't measure.

// registerExtraction is Extraction: twice the Intellect and the Spirit. What crits of healing give back isn't played.
func (p *Venomancer) registerExtraction(a *coac.Ability) *core.Spell {
	buff := p.Grows(p.Grows(p.Buff(a.ID), stats.Intellect, a.Value(1)), stats.Spirit, a.Value(2))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { buff.Activate(sim) })
}

// registerReplenishment is Mycelial Replenishment: crit chance for a while, and mana at once.
func (p *Venomancer) registerReplenishment(a *coac.Ability) *core.Spell {
	buff := p.Gives(p.Buff(a.ID), classkit.CritChance(a.Value(1)))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		buff.Activate(sim)
		p.G.AddMana(sim, p.G.MaxMana()*p.Value(refreshed, 0)/100, p.mana)
	})
}
