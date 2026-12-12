package witchhunter

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Vault, for what its talents give: the character dashes to the side and keeps fighting. A rotation has to cast it, and
// Daring Escape (AscensionWitchHunterAbilities.cpp).

// vaultCaltrops is how many caltrops Renegade has a Vault drop where the character stood.
const vaultCaltrops = 6

// registerVault is Vault, for its Rage: mana with Strategist and, next to the boss, caltrops under it with Renegade. The
// sim doesn't cast it for the movement alone.
func (p *WitchHunter) registerVault(a *coac.Ability) *core.Spell {
	cost := float64(a.ManaCost) / 10
	drops := p.Has(renegade) && p.G.AutoAttacks.AutoSwingMelee
	if !p.Has(strategist) && !drops {
		return p.Nothing(a)
	}
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.G.CurrentRage() >= cost }, func(sim *core.Simulation, target *core.Unit) {
		p.G.SpendRage(sim, cost, p.rage)
		if p.Has(strategist) {
			p.restore(sim, p.Value(strategy, 0))
		}
		if drops {
			for i := 0; i < vaultCaltrops; i++ {
				p.spikes.Cast(sim, target)
			}
		}
	})
}

// registerEscape is Daring Escape, for Escape Artist: ten Rage, and Vault ready again.
func (p *WitchHunter) registerEscape(a *coac.Ability) *core.Spell {
	if !p.Has(escapeArtist) {
		return p.Nothing(a)
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.enrage(sim, p.Value(escaped, 1))
		classkit.Ready(sim, p.Casts[vault])
	})
}
