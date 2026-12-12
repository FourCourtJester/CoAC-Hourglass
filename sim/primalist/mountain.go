package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Mountain King's abilities (spec 60), each a talent of its tree, and what they cast (AscensionPrimalist*.cpp; see
// docs/mountain-king-notes.md).
const (
	SeismicSmashID    = 300693
	ThanesRageID      = 804124
	QuakeID           = 803974
	RagingEarthID     = 706622
	RagingEarthHitID  = 681089
	MountainHammerID  = 681130
	QuakingThaneID    = 561193
	EarthenAvatarID   = 680421
	ThreeHammersID    = 520466
	ThreeHammersVolly = 520467
	ThreeHammersHitID = 520468
	ShatteringID      = 520469
	ShatteringBuffID  = 520729
	MountainFuryID    = 806185
	MountainFuryHitID = 806186

	// Quake's charges, which the data has only in its description ("2 Charges, 8 sec recharge").
	quakeCharges  = 2
	quakeRecharge = 8 * time.Second
	// quakingThaneHits is how many enemies a Quake strikes for Thane's Rage.
	quakingThaneHits = 5
	// The server's scripts add these shares of attack power and Stamina.
	smashAttackPower, smashStamina = 0.22, 0.5
	furyStamina                    = 1.25
	// thanesRageStamina is the share of Strength that Thane's Rage gives as Stamina.
	thanesRageStamina = 0.10
)

// mountain are the spec's spells and auras, nil for one the character doesn't have.
type mountain struct {
	SeismicSmash      *core.Spell
	ThanesRage        *core.Aura
	Quake             *core.Spell
	RagingEarth       *core.Spell
	MountainHammer    *core.Spell
	EarthenAvatar     *core.Spell
	EarthenAvatarAura *core.Aura
	ThreeHammers      *core.Spell
	ThreeHammersAura  *core.Aura
	HammerHit         *core.Spell
	Shattering        *core.Aura
	MountainFury      *core.Spell
	MountainFuryHit   *core.Spell

	quakeCharges *spellCharges
}

func (p *Primalist) registerMountain() {
	p.registerThanesRage()
	p.registerSeismicSmash()
	p.registerRagingEarth()
	p.registerQuake()
	p.registerMountainHammer()
	p.registerEarthenAvatar()
	p.registerThreeHammers()
	p.registerMountainFury()
}

// flatValue is an effect's value where the server's script takes away what it gains per level.
func flatValue(a *Ability, i int) float64 {
	return a.ModValue(i, float64(a.Effect(i).Value()))
}

// cutCooldown takes time off what's left of the spell's cooldowns.
func cutCooldown(sim *core.Simulation, spell *core.Spell, by time.Duration) {
	if spell == nil {
		return
	}
	for _, timer := range []*core.Timer{spell.CD.Timer, spell.SharedCD.Timer} {
		if timer != nil && timer.ReadyAt() > sim.CurrentTime {
			timer.Set(max(sim.CurrentTime, timer.ReadyAt()-by))
		}
	}
}

// Thane's Rage: 10% of Strength as Stamina and 20% of Stamina as attack power, for 15 sec. Seismic Smash gives it, and
// with Quaking Thane so do Mountain Hammer and a Quake on 5 enemies.
func (p *Primalist) registerThanesRage() {
	if !p.Coac.Learned(SeismicSmashID) && !p.Coac.Learned(QuakingThaneID) {
		return
	}
	a := p.Ability(ThanesRageID)
	power := a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModAttackPowerOfStatPercent)) / 100
	stamina := p.NewDynamicStatDependency(stats.Strength, stats.Stamina, thanesRageStamina)
	attackPower := p.NewDynamicStatDependency(stats.Stamina, stats.AttackPower, power)
	p.ThanesRage = p.RegisterAura(core.Aura{
		Label:    "Thane's Rage",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			p.EnableDynamicStatDep(sim, stamina)
			p.EnableDynamicStatDep(sim, attackPower)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			p.DisableDynamicStatDep(sim, attackPower)
			p.DisableDynamicStatDep(sim, stamina)
		},
	})
}

// quakingThane gives Thane's Rage with Quaking Thane.
func (p *Primalist) quakingThane(sim *core.Simulation) {
	if p.Coac.Learned(QuakingThaneID) {
		p.ThanesRage.Activate(sim)
	}
}

// Seismic Smash: Physical damage in a line, with shares of attack power and Stamina, on the Seismic spells' cooldown. The
// cast gives Thane's Rage, which its own damage has, and Aftershock.
func (p *Primalist) registerSeismicSmash() {
	if !p.Coac.Learned(SeismicSmashID) {
		return
	}
	a := p.Ability(SeismicSmashID)
	aftershock := p.aftershock()
	config := p.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.ThanesRage.Activate(sim)
		aftershock.Activate(sim)
		for _, enemy := range enemies(sim, target, a.Targets(0)) {
			damage := a.Roll(sim, 0) + smashAttackPower*spell.MeleeAttackPower() + smashStamina*p.GetStat(stats.Stamina)
			spell.CalcAndDealDamage(sim, enemy, damage, spell.OutcomeMeleeSpecialHitAndCrit)
		}
	}
	p.SeismicSmash = p.RegisterSpell(config)
}

// Quake: a main hand strike of normalized weapon damage and Nature damage to the enemies near, on 2 charges. Raging Earth
// has it leave a fissure. Its slower swings for the enemies aren't played.
func (p *Primalist) registerQuake() {
	if !p.Coac.Learned(QuakeID) {
		return
	}
	a := p.Ability(QuakeID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)
	config := p.SpellConfig(a)
	charges := p.newCharges(&config, quakeCharges, quakeRecharge)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		charges.spend(sim)
		struck := 0
		for _, enemy := range enemies(sim, target, a.MaxAffectedTargets) {
			damage := spell.Unit.MHNormalizedWeaponDamage(sim, spell.MeleeAttackPower()) + a.Damage(sim, spell, i, false)
			if spell.CalcAndDealDamage(sim, enemy, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit).Landed() {
				struck++
			}
		}
		if struck >= quakingThaneHits {
			p.quakingThane(sim)
		}
		if p.RagingEarth != nil {
			p.RagingEarth.Cast(sim, target)
		}
	}
	p.Quake = p.RegisterSpell(config)
	charges.spell, p.quakeCharges = p.Quake, charges
}

// Raging Earth: a fissure under the character after each Quake, Nature damage to the enemies on it every 2 sec for 6. A new
// one takes the last one's place.
func (p *Primalist) registerRagingEarth() {
	if !p.Coac.Learned(RagingEarthID) {
		return
	}
	a := p.Ability(RagingEarthHitID)
	n, period, _ := a.Ticks(0)
	var tick float64
	config := p.SpellConfig(a)
	triggered(&config)
	config.DamageMultiplier = a.DamageMultiplier(true)
	config.Dot = core.DotConfig{
		IsAOE:         true,
		Aura:          core.Aura{Label: "Raging Earth"},
		NumberOfTicks: n,
		TickLength:    period,
		OnTick: func(sim *core.Simulation, _ *core.Unit, dot *core.Dot) {
			for _, enemy := range enemies(sim, p.CurrentTarget, a.MaxAffectedTargets) {
				dot.Spell.CalcAndDealPeriodicDamage(sim, enemy, tick, dot.OutcomeTick)
			}
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		tick = a.Damage(sim, spell, 0, true)
		spell.AOEDot().Apply(sim)
	}
	p.RagingEarth = p.RegisterSpell(config)
}

// Mountain Hammer: Physical damage that rolls as magic does, to 5 enemies with Hammer Time!, on a 60 sec cooldown. Its stun
// isn't played.
func (p *Primalist) registerMountainHammer() {
	if !p.Coac.Learned(MountainHammerID) {
		return
	}
	a := p.Ability(MountainHammerID)
	targets := max(1, int(a.Mods.Apply(coac.SpellModJumpTargets, float64(a.EffectChainTarget[0]))))
	config := p.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, enemy := range enemies(sim, target, targets) {
			spell.CalcAndDealDamage(sim, enemy, a.Damage(sim, spell, 0, false), spell.OutcomeMagicHitAndCrit)
		}
		p.quakingThane(sim)
	}
	p.MountainHammer = p.RegisterSpell(config)
}

// Earthen Avatar: off the GCD, 20 sec of more damage done and melee haste, twice as much with Legacy of the Bronzebeards.
// The damage it takes off isn't played.
func (p *Primalist) registerEarthenAvatar() {
	a := p.Ability(EarthenAvatarID)
	damage := 1 + a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModDamagePercentDone))/100
	haste := 1 + a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModMeleeHaste))/100
	p.EarthenAvatarAura = p.RegisterAura(core.Aura{
		Label:    "Earthen Avatar",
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
	if !p.Coac.Learned(EarthenAvatarID) {
		// Mountain Avatar gives the aura without it.
		return
	}
	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		p.EarthenAvatarAura.Activate(sim)
	}
	p.EarthenAvatar = p.RegisterSpell(config)
}

// volley is the hammers flying at an enemy.
type volley struct {
	until time.Duration
	id    int
}

// Judgement of The Three Hammers: for 15 sec, any direct damage of her own has a 20% chance to hurl three hammers over 2
// sec. A chance that comes while they fly has them fly on at the same pace for 2 sec more. Mountain Hammer's damage
// modifiers count for them, and each that deals damage gives a stack of Shattering.
func (p *Primalist) registerThreeHammers() {
	if !p.Coac.Learned(ThreeHammersID) {
		return
	}
	p.registerShattering()
	a, flight, hit := p.Ability(ThreeHammersID), p.Ability(ThreeHammersVolly), p.Ability(ThreeHammersHitID)
	base := flatValue(hit, 0)
	sp, ap := hit.Coefficients(0, false)

	config := p.SpellConfig(hit)
	triggered(&config)
	config.DamageMultiplier *= p.Ability(MountainHammerID).DamageMultiplier(false)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		damage := base + sp*spell.SpellPower() + ap*spell.MeleeAttackPower()
		result := spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeSpecialHitAndCrit)
		if p.Shattering != nil && result.Landed() && result.Damage > 0 {
			addStack(sim, p.Shattering)
		}
	}
	p.HammerHit = p.RegisterSpell(config)

	lasts := time.Duration(flight.DurationMs()) * time.Millisecond
	_, every, _ := flight.Ticks(0)
	volleys := map[int32]*volley{}
	p.RegisterResetEffect(func(*core.Simulation) { clear(volleys) })
	var fly func(sim *core.Simulation, target *core.Unit, v *volley, id int)
	fly = func(sim *core.Simulation, target *core.Unit, v *volley, id int) {
		if v.id != id || sim.CurrentTime > v.until {
			return
		}
		p.HammerHit.Cast(sim, target)
		core.StartDelayedAction(sim, core.DelayedActionOptions{
			DoAt:     sim.CurrentTime + every,
			OnAction: func(sim *core.Simulation) { fly(sim, target, v, id) },
		})
	}
	hurl := func(sim *core.Simulation, target *core.Unit) {
		v := volleys[target.UnitIndex]
		if v == nil {
			v = &volley{until: -1}
			volleys[target.UnitIndex] = v
		}
		flying := sim.CurrentTime <= v.until
		v.until = sim.CurrentTime + lasts
		if !flying {
			v.id++
			fly(sim, target, v, v.id)
		}
	}

	proc := p.talentProc(ThreeHammersID)
	p.ThreeHammersAura = p.RegisterAura(core.Aura{
		Label:    "Judgement of The Three Hammers",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Landed() && result.Damage > 0 && proc.takes(spell) && proc.roll(sim, "Three Hammers") {
				hurl(sim, result.Target)
			}
		},
	})
	button := p.SpellConfig(a)
	button.ProcMask = core.ProcMaskEmpty
	button.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { p.ThreeHammersAura.Activate(sim) }
	p.ThreeHammers = p.RegisterSpell(button)
}

// Shattering: each of the Three Hammers' hits gives 1% crit chance and 1% damage for 10 sec, up to ten times.
func (p *Primalist) registerShattering() {
	if !p.Coac.Learned(ShatteringID) {
		return
	}
	a := p.Ability(ShatteringBuffID)
	crit := a.Value(0)
	damage := a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModDamagePercentDone)) / 100
	each := stats.Stats{stats.MeleeCrit: crit * core.CritRatingPerCritChance, stats.SpellCrit: crit * core.CritRatingPerCritChance}
	p.Shattering = p.RegisterAura(core.Aura{
		Label:     "Shattering",
		ActionID:  a.ActionID(),
		Duration:  time.Duration(a.DurationMs()) * time.Millisecond,
		MaxStacks: int32(a.StackAmount),
		OnStacksChange: func(_ *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
			p.AddStatsDynamic(sim, each.Multiply(float64(newStacks-oldStacks)))
			p.PseudoStats.DamageDealtMultiplier *= (1 + damage*float64(newStacks)) / (1 + damage*float64(oldStacks))
		},
	})
}

// Mountain Fury: Physical damage to up to 12 enemies in front as it's cast and every 2 sec after, with a share of Stamina.
// It isn't a channel on the server, so the character fights on. Its pull and the damage it takes off aren't played.
func (p *Primalist) registerMountainFury() {
	if !p.Coac.Learned(MountainFuryID) {
		return
	}
	a, hit := p.Ability(MountainFuryID), p.Ability(MountainFuryHitID)
	i := hit.EffectIndex(coac.EffectSchoolDamage, 0)
	base := flatValue(hit, i)
	sp, ap := hit.Coefficients(i, false)
	config := p.SpellConfig(hit)
	triggered(&config)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, enemy := range enemies(sim, target, hit.MaxAffectedTargets) {
			damage := base + sp*spell.SpellPower() + ap*spell.MeleeAttackPower() + furyStamina*p.GetStat(stats.Stamina)
			spell.CalcAndDealDamage(sim, enemy, damage, spell.OutcomeMeleeSpecialHitAndCrit)
		}
	}
	p.MountainFuryHit = p.RegisterSpell(config)

	n, period, atApply := a.Ticks(0)
	button := p.SpellConfig(a)
	button.ProcMask = core.ProcMaskEmpty
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		if atApply {
			p.MountainFuryHit.Cast(sim, target)
		}
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period:   period,
			NumTicks: int(n),
			OnAction: func(sim *core.Simulation) { p.MountainFuryHit.Cast(sim, p.CurrentTarget) },
		})
	}
	p.MountainFury = p.RegisterSpell(button)
}
