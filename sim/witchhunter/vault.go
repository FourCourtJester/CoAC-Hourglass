package witchhunter

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Vault, for what its talents give: the character dashes to the side and keeps fighting. A rotation has to cast it, and
// Daring Escape (AscensionWitchHunterAbilities.cpp).

// vaulting is Bringer of Darkness, for a Vault that costs nothing.
type vaulting struct {
	freeVault *core.Aura
}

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
	if p.Has(bringer) {
		p.freeVault = p.Buff(brought)
	}
	paid := func(*core.Simulation, *core.Unit) bool { return classkit.Up(p.freeVault) || p.G.CurrentRage() >= cost }
	return p.Use(a, paid, func(sim *core.Simulation, target *core.Unit) {
		if classkit.Up(p.freeVault) {
			p.freeVault.Deactivate(sim)
		} else {
			p.G.SpendRage(sim, cost, p.rage)
		}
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

// brings is Bringer of Darkness after a Repulse: Vault is ready, and costs nothing for a while.
func (p *WitchHunter) brings(sim *core.Simulation) {
	if p.freeVault != nil {
		classkit.Ready(sim, p.Casts[vault])
		p.freeVault.Activate(sim)
	}
}
