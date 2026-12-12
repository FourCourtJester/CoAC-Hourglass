package classkit

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Strikes with each hand, and casts that strike with both.

// offHandShare is the share of its weapon's damage that the off hand deals before any talent.
const offHandShare = 0.5

// OffHandMore raises what the off hand deals, swings too, by pct (MOD_OFFHAND_DAMAGE_PCT).
func (k *Kit) OffHandMore(pct float64) {
	k.offHand *= 1 + pct/100
	if k.G.HasOHWeapon() {
		k.G.AutoAttacks.OHConfig().DamageMultiplier *= 1 + pct/100
	}
}

// MainStrike is the damage of a strike of the main hand: pct percent of its weapon's and flat more. Either is nil for
// the whole weapon, and for nothing more.
func (k *Kit) MainStrike(a *coac.Ability, pct, flat func(*core.Spell) float64) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	normalized := Normalized(a)
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return strike(spell, k.MainHand(sim, spell, normalized), pct, flat)
	}
}

// OffStrike is MainStrike for the off hand. A Physical strike deals the off hand's share, of what's added to the
// weapon's damage too; one of another school deals it whole (Spell::EffectWeaponDmg).
func (k *Kit) OffStrike(a *coac.Ability, pct, flat func(*core.Spell) float64) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	normalized := Normalized(a)
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		dealt := strike(spell, k.OffHand(sim, spell, normalized), pct, flat)
		if a.SchoolMask&Physical != 0 {
			dealt *= k.offHand
		}
		return dealt
	}
}

func strike(spell *core.Spell, roll float64, pct, flat func(*core.Spell) float64) float64 {
	if pct != nil {
		roll *= pct(spell) / 100
	}
	if flat != nil {
		roll += flat(spell)
	}
	return roll
}

// Both registers the button's cast as a strike with each hand, off only with a weapon there. Each lands or misses by
// itself. done, if not nil, runs once both have struck.
func (k *Kit) Both(button *coac.Ability, main, off *core.Spell, done func(sim *core.Simulation, target *core.Unit)) *core.Spell {
	return k.Use(button, nil, func(sim *core.Simulation, target *core.Unit) {
		k.StrikeBoth(sim, target, main, off)
		if done != nil {
			done(sim, target)
		}
	})
}

// StrikeBoth strikes the target with each hand.
func (k *Kit) StrikeBoth(sim *core.Simulation, target *core.Unit, main, off *core.Spell) {
	main.Cast(sim, target)
	if k.G.HasOHWeapon() {
		off.Cast(sim, target)
	}
}
