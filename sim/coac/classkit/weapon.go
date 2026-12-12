package classkit

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The weapons' rolls, with attack power: normalized, or at the weapon's own speed. 0 with no such weapon.

// MainHand is a roll of the main hand's weapon.
func (k *Kit) MainHand(sim *core.Simulation, spell *core.Spell, normalized bool) float64 {
	if !k.G.HasMHWeapon() {
		return 0
	}
	return roll(sim, held(k.G.AutoAttacks.MH(), k.G.WeaponFromMainHand), spell.MeleeAttackPower(), normalized)
}

// OffHand is a roll of the off hand's weapon, before the half of it that a Physical strike loses.
func (k *Kit) OffHand(sim *core.Simulation, spell *core.Spell, normalized bool) float64 {
	if !k.G.HasOHWeapon() {
		return 0
	}
	return roll(sim, held(k.G.AutoAttacks.OH(), k.G.WeaponFromOffHand), spell.MeleeAttackPower(), normalized)
}

// Shot is a roll of the ranged weapon.
func (k *Kit) Shot(sim *core.Simulation, spell *core.Spell, target *core.Unit, normalized bool) float64 {
	if !k.G.HasRangedWeapon() {
		return 0
	}
	return roll(sim, held(k.G.AutoAttacks.Ranged(), k.G.WeaponFromRanged), spell.RangedAttackPower(target), normalized)
}

// held is the weapon the character swings, or the one it only holds, as a caster does.
func held(swung *core.Weapon, from func(critMultiplier float64) core.Weapon) *core.Weapon {
	if swung.SwingSpeed > 0 {
		return swung
	}
	weapon := from(0)
	return &weapon
}

func roll(sim *core.Simulation, weapon *core.Weapon, power float64, normalized bool) float64 {
	if normalized {
		return weapon.CalculateNormalizedWeaponDamage(sim, power)
	}
	return weapon.CalculateWeaponDamage(sim, power)
}

// Normalized says whether the spell's weapon damage is for a weapon of its kind's usual speed.
func Normalized(a *coac.Ability) bool {
	return a.EffectIndex(coac.EffectNormalizedWeaponDmg, 0) >= 0
}

// WeaponHit is a weapon strike's damage from the roll of its weapon. The server goes through the spell's
// effects in order, flat damage and percent of what there is so far alike (Spell::EffectWeaponDmg), but for
// the spells it has the percent come first for (AscensionFlatAfterWeaponPercent), which percentFirst says.
// more is flat damage the character's stats or the scripts add.
func WeaponHit(a *coac.Ability, roll, more float64, percentFirst bool) float64 {
	pct, flat := 1.0, more
	for _, e := range a.Effects() {
		switch e.Type {
		case coac.EffectWeaponPercentDamage:
			share := a.Value(e.Index) / 100
			pct *= share
			if !percentFirst {
				flat *= share
			}
		case coac.EffectNormalizedWeaponDmg, coac.EffectWeaponDamage, coac.EffectWeaponDamageNoschool:
			flat += a.Value(e.Index)
		}
	}
	return roll*pct + flat
}

// Weapon is a hit with the weapon the spell is for, its data's percent and flat damage, and what the
// character's stats add, for a Strike's Base.
func (k *Kit) Weapon(a *coac.Ability, percentFirst bool) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	normalized, flat := Normalized(a), weaponEffect(a)
	return func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
		roll := 0.0
		if a.DmgClass == coac.DmgClassRanged {
			roll = k.Shot(sim, spell, target, normalized)
		} else {
			roll = k.MainHand(sim, spell, normalized)
		}
		return WeaponHit(a, roll, k.Power(a, flat, false, spell), percentFirst)
	}
}

// weaponEffect is the index of the weapon strike's flat damage, or of its percent when it has none.
func weaponEffect(a *coac.Ability) int {
	for _, e := range a.Effects() {
		switch e.Type {
		case coac.EffectNormalizedWeaponDmg, coac.EffectWeaponDamage, coac.EffectWeaponDamageNoschool:
			return e.Index
		}
	}
	return max(0, a.EffectIndex(coac.EffectWeaponPercentDamage, 0))
}

// AP, RAP and Stat are the character's attack powers and any of its stats.
func (k *Kit) AP() float64               { return k.G.GetStat(stats.AttackPower) }
func (k *Kit) RAP() float64              { return k.G.GetStat(stats.RangedAttackPower) }
func (k *Kit) Stat(s stats.Stat) float64 { return k.G.GetStat(s) }
