package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Mountain King's passive and proc talents (spec 60), and the spells and auras they cast.
const (
	KingOfTheMountainID  = 570183
	KingAttackPowerID    = 570270 // The server has it up with King of the Mountain (spell_linked_spell).
	MountainGiantID      = 680395
	StoneSoldierID       = 570157
	StoneSkinID          = 806583
	BashID               = 680964
	BashedID             = 680949
	ThanesGuidanceID     = 680410
	ThanesGuidanceCutID  = 680411
	BlessedByTheEarthID  = 300695
	CallOfTheMountainID  = 680406
	MountainBuffID       = 680472
	TerrasmashID         = 706220
	MountainAvatarID     = 707616
	MountainAvatarTimeID = 712446
	PrimalGuardianID     = 300728
	PrimalGuardianBuffID = 503716
	QuakeformerID        = 680419
	EarthmakerID         = 560150
	EarthmakerCutID      = 560151
	ResourcesID          = 560548
	ReplenishmentID      = 1257670
	EarthmotherFuryID    = 680412
	EarthmotherFuryGenID = 520134
	ForgedBarrierID      = 680408

	// mountainStacks are the stacks of Earth's Rage that give Call of the Mountain.
	mountainStacks = 5
	// baseParry is the chance to parry the server starts a character with, in percent.
	baseParry = 5
)

// stoneSkinMask are the spells Stone Skin raises: Geode Barrage's stones, Geode and the Seismic spells (Unit::SpellPctDamageModsDone).
var stoneSkinMask = [3]uint32{4176, 4194592, 263168}

// mountainTalents are what the talents put up and cast, nil for one the character doesn't have.
type mountainTalents struct {
	Bash              *core.Spell
	CallOfTheMountain *core.Aura
	PrimalGuardian    *core.Aura
	Replenishment     *core.Aura

	// parried has Stone Skin count more chance to parry, in percent; nil without it.
	parried func(more float64)
	// recastBarrier is whether Rock Barrier is going because it's cast again.
	recastBarrier bool
}

func (p *Primalist) registerMountainTalents() {
	p.registerStoneSoldier()
	p.registerStoneSkin()
	p.registerBlessedByTheEarth()
	if p.Coac.Learned(MountainGiantID) {
		p.registerAftershock(MountainGiantID, "Mountain Giant", core.ProcMaskMeleeWhiteHit)
	}
	p.registerBash()
	p.registerThanesGuidance()
	p.registerTerrasmash()
	p.registerMountainAvatar()
	p.registerPrimalGuardian()
	p.registerQuakeformer()
	p.registerEarthmaker()
	p.registerResources()
	p.registerRockBarrierTalents()
}

// whenDealt has do run for each hit of hers that deals damage and that the talent's row takes and rolls, ticks too if
// ticks.
func (p *Primalist) whenDealt(talent int, name string, ticks bool, do func(*core.Simulation, *core.Spell, *core.SpellResult)) {
	proc := p.talentProc(talent)
	hit := func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if result.Landed() && result.Damage > 0 && proc.takes(spell) && proc.roll(sim, name) {
			do(sim, spell, result)
		}
	}
	aura := core.Aura{Label: name + " Talent", OnSpellHitDealt: hit}
	if ticks {
		aura.OnPeriodicDamageDealt = hit
	}
	p.passive(aura)
}

// King of the Mountain: 30% of Stamina as attack power. The ratings from Strength are in Masterwork's effects.
func (p *Primalist) applyKingOfTheMountain() {
	if !p.Coac.Learned(KingOfTheMountainID) {
		return
	}
	_, data := coac.SimData()
	p.AddStatDependency(stats.Stamina, stats.AttackPower, auraValue(data.Spell(KingAttackPowerID), coac.AuraModAttackPowerOfStatPercent)/100)
}

// Stone Soldier: more damage from the off hand, its swings and Wildclaw's. The hit chance is in Masterwork's effects.
func (p *Primalist) registerStoneSoldier() {
	rank := p.learnedRank(StoneSoldierID)
	if rank == 0 || !p.AutoAttacks.IsDualWielding {
		return
	}
	a := p.Ability(rank)
	more := 1 + a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModOffhandDamagePct))/100
	p.AutoAttacks.OHConfig().DamageMultiplier *= more
	if p.WildclawOffhand != nil {
		p.WildclawOffhand.DamageMultiplier *= more
	}
}

// Stone Skin: the chance to parry is as much more damage from Geode Barrage, Geode and the Seismic spells. The sim counts
// the rating the character starts the fight with, and what Call of the Mountain and Primal Guardian add.
func (p *Primalist) registerStoneSkin() {
	if !p.Coac.Learned(StoneSkinID) {
		return
	}
	affected := &procSpells{spells: p.procCandidates, family: p.Ability(StoneSkinID).SpellFamilyName, mask: stoneSkinMask}
	more, parry := 1.0, 0.0
	set := func(to float64) {
		parry = to
		was := more
		more = 1 + parry/100
		for _, spell := range p.procCandidates() {
			if spell != nil && affected.has(spell) {
				spell.DamageMultiplier *= more / was
			}
		}
	}
	p.parried = func(by float64) { set(parry + by) }
	p.RegisterResetEffect(func(*core.Simulation) {
		set(baseParry + p.GetStat(stats.Parry)/core.ParryRatingPerParryChance)
	})
}

// addParry has Stone Skin count more chance to parry, in percent, or less.
func (p *Primalist) addParry(more float64) {
	if p.parried != nil {
		p.parried(more)
	}
}

// earthsRage is Earth's Rage (806068), which Stonefaced and Blessed by the Earth give, built once: 3% melee haste a stack, 4%
// with Stonebound, up to 5 for 8 sec, 7 with Mountain Thane. 5 of them bring Call of the Mountain.
func (p *Primalist) earthsRage() *core.Aura {
	if p.EarthsRage != nil {
		return p.EarthsRage
	}
	p.registerCallOfTheMountain()
	a := p.Ability(EarthsRageID)
	haste := float64(int(a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModMeleeHaste)))) / 100
	p.EarthsRage = p.RegisterAura(core.Aura{
		Label:     "Earth's Rage",
		ActionID:  a.ActionID(),
		Duration:  time.Duration(a.DurationMs()) * time.Millisecond,
		MaxStacks: int32(a.Mods.Apply(coac.SpellModMaxAuraStacks, float64(a.StackAmount))),
		OnStacksChange: func(_ *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
			p.MultiplyMeleeSpeed(sim, (1+haste*float64(newStacks))/(1+haste*float64(oldStacks)))
			if p.CallOfTheMountain == nil {
				return
			}
			if newStacks >= mountainStacks {
				p.CallOfTheMountain.Activate(sim)
			} else {
				p.CallOfTheMountain.Deactivate(sim)
			}
		},
	})
	return p.EarthsRage
}

// Call of the Mountain: 5% more damage and 5% parry while Earth's Rage has 5 stacks.
func (p *Primalist) registerCallOfTheMountain() {
	if !p.Coac.Learned(CallOfTheMountainID) {
		return
	}
	a := p.Ability(MountainBuffID)
	damage := 1 + a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModDamagePercentDone))/100
	parry := a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModParryPercent))
	p.CallOfTheMountain = p.RegisterAura(core.Aura{
		Label:    "Call of the Mountain",
		ActionID: a.ActionID(),
		Duration: core.NeverExpires,
		OnGain: func(*core.Aura, *core.Simulation) {
			p.PseudoStats.DamageDealtMultiplier *= damage
			p.addParry(parry)
		},
		OnExpire: func(*core.Aura, *core.Simulation) {
			p.PseudoStats.DamageDealtMultiplier /= damage
			p.addParry(-parry)
		},
	})
}

// Blessed by the Earth: each enemy Primal Rush or Quake damages gives a stack of Earth's Rage.
func (p *Primalist) registerBlessedByTheEarth() {
	if !p.Coac.Learned(BlessedByTheEarthID) {
		return
	}
	rage := p.earthsRage()
	p.whenDealt(BlessedByTheEarthID, "Blessed by the Earth", false, func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
		if spell == p.PrimalRush || spell == p.Quake {
			addStack(sim, rage)
		}
	})
}

// Bash: an auto attack of either hand has a 30% chance, 36% with Tilling the Earth, to strike with the main hand's weapon
// again. Its stun isn't played.
func (p *Primalist) registerBash() {
	if !p.Coac.Learned(BashID) {
		return
	}
	a, hit := p.Ability(BashID), p.Ability(BashedID)
	share := hit.Value(hit.EffectIndex(coac.EffectWeaponPercentDamage, 0)) / 100
	config := p.SpellConfig(hit)
	triggered(&config)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		damage := spell.Unit.MHWeaponDamage(sim, spell.MeleeAttackPower()) * share
		spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeWeaponSpecialHitAndCrit)
	}
	p.Bash = p.RegisterSpell(config)

	chance := a.Mods.Apply(coac.SpellModChanceOfSuccess, p.talentProc(BashID).chance*100) / 100
	core.MakeProcTriggerAura(&p.Unit, core.ProcTrigger{
		Name:       "Bash",
		ActionID:   a.ActionID(),
		Callback:   core.CallbackOnSpellHitDealt,
		ProcMask:   core.ProcMaskMeleeWhiteHit,
		Outcome:    core.OutcomeLanded,
		ProcChance: chance,
		Handler: func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			p.Bash.Cast(sim, result.Target)
		},
	})
}

// Thane's Guidance: each auto attack that lands takes a second off the cooldowns of Mountain Hammer and Primal Rush.
func (p *Primalist) registerThanesGuidance() {
	if !p.Coac.Learned(ThanesGuidanceID) {
		return
	}
	sooner := time.Duration(-p.Ability(ThanesGuidanceCutID).Value(0)) * time.Millisecond
	core.MakeProcTriggerAura(&p.Unit, core.ProcTrigger{
		Name:     "Thane's Guidance",
		ActionID: core.ActionID{SpellID: ThanesGuidanceID},
		Callback: core.CallbackOnSpellHitDealt,
		ProcMask: core.ProcMaskMeleeWhiteHit,
		Outcome:  core.OutcomeLanded,
		Handler: func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			cutCooldown(sim, p.MountainHammer, sooner)
			cutCooldown(sim, p.PrimalRush, sooner)
		},
	})
}

// Terrasmash: the off hand's damage, Wildclaw's too, has a 30% chance to launch a Geode.
func (p *Primalist) registerTerrasmash() {
	if !p.Coac.Learned(TerrasmashID) {
		return
	}
	p.registerGeode()
	proc := p.talentProc(TerrasmashID)
	p.passive(core.Aura{
		Label: "Terrasmash Talent",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if spell.ProcMask.Matches(core.ProcMaskMeleeOH) && result.Landed() && result.Damage > 0 && proc.takes(spell) && proc.roll(sim, "Terrasmash") {
				p.RockBarrierGeode.Cast(sim, result.Target)
			}
		},
	})
}

// Mountain Avatar: damage of Geode Barrage or a Geode has a 5% chance to give Earthen Avatar for 5 sec, or 5 sec more of it.
func (p *Primalist) registerMountainAvatar() {
	if !p.Coac.Learned(MountainAvatarID) {
		return
	}
	more := time.Duration(p.Ability(MountainAvatarTimeID).Value(0)) * time.Millisecond
	p.whenDealt(MountainAvatarID, "Mountain Avatar", true, func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
		avatar := p.EarthenAvatarAura
		if avatar.IsActive() {
			avatar.UpdateExpires(avatar.ExpiresAt() + more)
			return
		}
		avatar.Activate(sim)
		avatar.UpdateExpires(sim.CurrentTime + more)
	})
}

// Primal Guardian: 10% melee haste and parry for 15 sec once Earthen Avatar or Rock Barrier is over.
func (p *Primalist) registerPrimalGuardian() {
	if !p.Coac.Learned(PrimalGuardianID) {
		return
	}
	a := p.Ability(PrimalGuardianBuffID)
	haste := 1 + a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModMeleeHaste))/100
	parry := a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModParryPercent))
	p.PrimalGuardian = p.RegisterAura(core.Aura{
		Label:    "Primal Guardian",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			p.MultiplyMeleeSpeed(sim, haste)
			p.addParry(parry)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			p.MultiplyMeleeSpeed(sim, 1/haste)
			p.addParry(-parry)
		},
	})
	over := func(_ *core.Aura, sim *core.Simulation) {
		if !p.recastBarrier && sim.CurrentTime < sim.Duration {
			p.PrimalGuardian.Activate(sim)
		}
	}
	p.EarthenAvatarAura.ApplyOnExpire(over)
	if p.RockBarrierAura != nil {
		p.RockBarrierAura.ApplyOnExpire(over)
	}
}

// Quakeformer: casting Wildclaw or a Seismic spell has a 25% chance to bring a charge of Quake back.
func (p *Primalist) registerQuakeformer() {
	if !p.Coac.Learned(QuakeformerID) || p.Quake == nil {
		return
	}
	proc := p.talentProc(QuakeformerID)
	p.passive(core.Aura{
		Label: "Quakeformer",
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if proc.takes(spell) && proc.roll(sim, "Quakeformer") {
				p.quakeCharges.restore(sim)
			}
		},
	})
}

// Earthmaker: each time a Seismic spell or Quake damages an enemy, ticks too, Earthen Avatar is ready a second sooner. The
// Seismic spells' shorter cooldown is a spell modifier.
func (p *Primalist) registerEarthmaker() {
	if !p.Coac.Learned(EarthmakerID) {
		return
	}
	sooner := time.Duration(-p.Ability(EarthmakerCutID).Value(0)) * time.Millisecond
	p.whenDealt(EarthmakerID, "Earthmaker", true, func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
		cutCooldown(sim, p.EarthenAvatar, sooner)
	})
}

// Resources of the Earth: crits bring Replenishment, 5% of maximum mana every 5 sec for 15 sec. The crit chance is in
// Masterwork's effects, and the raid's mana isn't played.
func (p *Primalist) registerResources() {
	if !p.Coac.Learned(ResourcesID) {
		return
	}
	a := p.Ability(ReplenishmentID)
	var mana stats.Stats
	p.Replenishment = p.RegisterAura(core.Aura{
		Label:    "Replenishment",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			mana = stats.Stats{stats.MP5: p.MaxMana() * a.Value(0) / 100}
			p.AddStatsDynamic(sim, mana)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			p.AddStatsDynamic(sim, mana.Multiply(-1))
		},
	})
	p.whenDealt(ResourcesID, "Resources of the Earth", true, func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
		if result.Outcome.Matches(core.OutcomeCrit) {
			p.Replenishment.Activate(sim)
		}
	})
}

// Earthenforged Barrier has the character's spells cost 25% less while Rock Barrier is up, and Fury of the Earthmother has
// the damage of Geode Barrage and Geodes 15% likely to give the barrier a charge and a second more.
func (p *Primalist) registerRockBarrierTalents() {
	if p.RockBarrier == nil {
		return
	}
	if p.Coac.Learned(ForgedBarrierID) {
		a := p.Ability(RockBarrierID)
		less := a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModPowerCostSchoolPct))
		var spells []*core.Spell
		var ratios []float64
		p.RockBarrierAura.ApplyOnGain(func(*core.Aura, *core.Simulation) {
			spells, ratios = p.costRatios(less)
			for i, s := range spells {
				s.CostMultiplier *= ratios[i]
			}
		})
		p.RockBarrierAura.ApplyOnExpire(func(*core.Aura, *core.Simulation) {
			for i, s := range spells {
				s.CostMultiplier /= ratios[i]
			}
		})
	}
	if p.Coac.Learned(EarthmotherFuryID) {
		gen := p.Ability(EarthmotherFuryGenID)
		more := time.Duration(gen.Value(1)) * time.Millisecond
		p.whenDealt(EarthmotherFuryID, "Fury of the Earthmother", false, func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult) {
			if barrier := p.RockBarrierAura; barrier.IsActive() {
				barrier.UpdateExpires(barrier.ExpiresAt() + more)
				barrier.SetStacks(sim, min(barrier.MaxStacks, barrier.GetStacks()+1))
			}
		})
	}
}
