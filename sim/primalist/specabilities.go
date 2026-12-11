package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The first ranks of Wildwalker's abilities (spec 59), each a talent of its tree.
const (
	RylaksBiteID         = 706342
	TotemicSmashID       = 800178
	ElementalBerserkerID = 706338
	FrenziedRoarID       = 800133
	SavageFrenzyID       = 806549

	// Rylak's Bite's charges, which the data has only in its description ("2 Charges, 10 sec
	// recharge").
	rylaksBiteCharges  = 2
	rylaksBiteRecharge = 10 * time.Second
	// Totemic Smash's area part hits up to 5 enemies, the primary counted (500945's max targets).
	totemicSmashTargets = 5
)

// The spec abilities' spells and auras, nil for one the character doesn't have.
type specAbilities struct {
	RylaksBite        *core.Spell
	TotemicSmash      *core.Spell
	FrenziedRoar      *core.Spell
	FrenziedRoarAura  *core.Aura
	SavageFrenzy      *core.Spell
	SavageFrenzyAura  *core.Aura
	rylaksBiteCharges int
	// restoreRylaksBite gives back a charge of Rylak's Bite (Primal Rage).
	restoreRylaksBite func(sim *core.Simulation)

	// smashHit plays a Totemic Smash on target, cast or echoed, and gives the primary target's
	// result.
	smashHit func(sim *core.Simulation, target *core.Unit, spell *core.Spell) *core.SpellResult
}

func (p *Primalist) registerSpecAbilities() {
	p.registerRylaksBite()
	p.registerTotemicSmash()
	p.registerFrenziedRoar()
	p.registerSavageFrenzy()
}

// How the server totals a spell's weapon damage (Spell::EffectWeaponDmg): a NORMALIZED_WEAPON_DMG
// or WEAPON_DAMAGE effect adds its bonus, and a WEAPON_PERCENT_DAMAGE effect multiplies the weapon
// damage so far. The effects run in order, so a percent before the bonus leaves the bonus alone.

// Rylak's Bite: a main hand strike of normalized weapon damage × 120% and a bonus, with 2 charges
// that come back one at a time every 10 sec. The server's AscensionFlatAfterWeaponPercent applies
// the percent to the weapon damage alone, and zeroes the bonus's growth per level. Its script's
// charge spell (707293) isn't played: the sim counts the charges itself.
func (p *Primalist) registerRylaksBite() {
	if !p.Coac.Learned(RylaksBiteID) {
		return
	}
	a := p.Ability(RylaksBiteID)
	ni := a.EffectIndex(coac.EffectNormalizedWeaponDmg, 0)
	bonus := a.ModValue(ni, float64(a.Effect(ni).Value()))
	pct := a.Value(a.EffectIndex(coac.EffectWeaponPercentDamage, 0)) / 100

	// rechargeAt is when the charge that's coming back is back, while one is.
	var rechargeAt time.Duration
	var pending *core.PendingAction
	var recharge func(sim *core.Simulation)
	recharge = func(sim *core.Simulation) {
		p.rylaksBiteCharges++
		pending = nil
		if p.rylaksBiteCharges < rylaksBiteCharges {
			rechargeAt = sim.CurrentTime + rylaksBiteRecharge
			pending = core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: rechargeAt, OnAction: recharge})
		}
	}
	p.RegisterResetEffect(func(*core.Simulation) { p.rylaksBiteCharges, pending = rylaksBiteCharges, nil })
	// A charge given back comes at once. The one recharging keeps recharging, unless the charges
	// are full again.
	p.restoreRylaksBite = func(sim *core.Simulation) {
		if p.rylaksBiteCharges >= rylaksBiteCharges {
			return
		}
		p.rylaksBiteCharges++
		p.RylaksBite.CD.Set(sim.CurrentTime)
		if p.rylaksBiteCharges == rylaksBiteCharges && pending != nil {
			pending.Cancel(sim)
			pending = nil
		}
	}

	config := p.SpellConfig(a)
	// The cooldown timer stands for the charges: ready while one is left, else when the next is back.
	config.Cast.CD = core.Cooldown{Timer: p.NewTimer(), Duration: rylaksBiteRecharge}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if p.rylaksBiteCharges == rylaksBiteCharges {
			rechargeAt = sim.CurrentTime + rylaksBiteRecharge
			pending = core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: rechargeAt, OnAction: recharge})
		}
		p.rylaksBiteCharges--
		if p.rylaksBiteCharges > 0 {
			spell.CD.Set(sim.CurrentTime)
		} else {
			spell.CD.Set(rechargeAt)
		}
		damage := (spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower())*pct + bonus) * p.bleedBonus(target)
		spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
	}
	p.RylaksBite = p.RegisterSpell(config)
}

// Totemic Smash: on the primary target, one main hand strike of normalized weapon damage × 140%,
// a bonus, and the area part, a roll and 35% of attack power, which Elemental Berserker raises by
// 30%; on up to 4 other enemies, the area part alone, rolling melee special hit and crit.
// Elemental Berserker's effect 0 is on a mask the Smash doesn't have (that of Pulverize's 500945),
// but the server's script applies it to the Smash's area part, so the sim does too.
func (p *Primalist) registerTotemicSmash() {
	if !p.Coac.Learned(TotemicSmashID) {
		return
	}
	a := p.Ability(TotemicSmashID)
	pct := a.Value(a.EffectIndex(coac.EffectWeaponPercentDamage, 0)) / 100
	bonus := a.Value(a.EffectIndex(coac.EffectNormalizedWeaponDmg, 0))
	ai := a.EffectIndex(coac.EffectSchoolDamage, 0)
	berserker := 1.0
	if p.Coac.Learned(ElementalBerserkerID) {
		berserker += p.Ability(ElementalBerserkerID).Value(0) / 100
	}
	area := func(sim *core.Simulation, spell *core.Spell) float64 {
		return a.Damage(sim, spell, ai, false) * berserker
	}

	p.smashHit = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) *core.SpellResult {
		damage := spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower())*pct + bonus + area(sim, spell)
		result := spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
		for _, enemy := range enemies(sim, target, totemicSmashTargets)[1:] {
			spell.CalcAndDealDamage(sim, enemy, area(sim, spell), spell.OutcomeMeleeSpecialHitAndCrit)
		}
		for _, hook := range p.smashed {
			hook(sim, spell, result)
		}
		return result
	}

	config := p.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.smashHit(sim, target, spell)
	}
	p.TotemicSmash = p.RegisterSpell(config)
}

// Frenzied Roar: off the GCD, 20 Rage and 15 sec of +20% melee haste.
func (p *Primalist) registerFrenziedRoar() {
	if !p.Coac.Learned(FrenziedRoarID) {
		return
	}
	a := p.Ability(FrenziedRoarID)
	rage, rageGain := p.NewRageMetrics(a.ActionID()), rageValue(a)
	haste := 1 + a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModMeleeHaste))/100

	p.FrenziedRoarAura = p.RegisterAura(core.Aura{
		Label:    "Frenzied Roar",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			p.MultiplyMeleeSpeed(sim, haste)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			p.MultiplyMeleeSpeed(sim, 1/haste)
		},
	})

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		p.AddRage(sim, rageGain, rage)
		p.FrenziedRoarAura.Activate(sim)
	}
	p.FrenziedRoar = p.RegisterSpell(config)
}

// Savage Frenzy: off the GCD, 18 sec of more damage done and attack speed. Its movement speed
// isn't played.
func (p *Primalist) registerSavageFrenzy() {
	if !p.Coac.Learned(SavageFrenzyID) {
		return
	}
	a := p.Ability(SavageFrenzyID)
	damage := 1 + a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModDamagePercentDone))/100
	haste := 1 + a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModMeleeRangedHaste))/100

	p.SavageFrenzyAura = p.RegisterAura(core.Aura{
		Label:    "Savage Frenzy",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			p.PseudoStats.DamageDealtMultiplier *= damage
			p.MultiplyMeleeSpeed(sim, haste)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			p.PseudoStats.DamageDealtMultiplier /= damage
			p.MultiplyMeleeSpeed(sim, 1/haste)
		},
	})

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		p.SavageFrenzyAura.Activate(sim)
	}
	p.SavageFrenzy = p.RegisterSpell(config)
}
