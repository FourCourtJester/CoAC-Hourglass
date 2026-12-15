package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Wildwalker's talents that the Spirit Beast plays a part in (AscensionPrimalistTalents.cpp, ...Bones.cpp, ...RexxarMight.cpp,
// ...RylaksBlessing.cpp, ...SpiritualFrenzy.cpp and ...Boons.cpp), and the two that need a Boon.
const (
	BoonOfTheBearID = 500939
	BoonOfTheHawkID = 500943
	BoonOfTheLionID = 504856

	PrimalShredID       = 500940
	PrimalShredBleedID  = 504684
	BonesID             = 806552
	BonesDamageID       = 806553
	BonesStacksID       = 806554
	SpiritualFrenzyID   = 707367
	SpiritualFrenzyBuff = 707369
	SpiritualFrenzyHit  = 707370
	BestialWrathID      = 803347
	BestialWrathFocus   = 803348
	BestialWrathMana    = 803350
	BestialWrathDebuff  = 572047
	RylaksBlessingID    = 802595
	RylaksBlessingBuff  = 802596
	RexxarsMightID      = 806559
	RexxarsMightReady   = 806561
	RexxarsMightBleed   = 806562
	LegacyOfRexxarID    = 800184
	MishasRageID        = 504227
	MishasRageHitID     = 560975
	LeokksFuryID        = 560974
	FuryOfTheWildID     = 801234
	TalonfuryPetID      = 806071
	SharpenedClawsPetID = 572125

	TotemWarriorID    = 704099
	TotemWarriorHitID = 555732
	EmpoweredBoonsID  = 706340
	EmpoweredBearID   = 523524
	EmpoweredHawkID   = 523526
	EmpoweredLionID   = 505220
)

const (
	// What the server's scripts and its proc table add to the data.
	shredPower  = 0.05 // of the owner's attack power, each tick of Primal Shred
	rexxarPower = 0.15 // and of Rexxar's Might
	bonesMost   = 5
	mishaEvery  = time.Second
	boonOnBeast = 0.5
)

// beastTalents are the beast's auras and spells from its owner's talents, nil without them.
type beastTalents struct {
	shred, bones, bleed, misha             *core.Spell
	blessed, ready, raging, hasted, cleave *core.Aura
	sharpened, talonfury, frenzied         *core.Aura
	marks, gnawed, exposed                 core.AuraArray

	talonCharges int
	nextMisha    time.Duration
	// hits are run with each of the beast's hits and ticks that deal damage.
	hits []func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, periodic bool)
}

func (b *beast) resetTalents() {
	b.talonCharges, b.nextMisha = 0, 0
}

// ownerHit is run with each of the Wildwalker's own hits and ticks that deal damage.
type ownerHit func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult)

// registerBeastTalents registers what the talents have the beast do, once its owner's spells are there.
func (p *Primalist) registerBeastTalents() {
	p.registerTotemWarrior()
	p.registerEmpoweredBoons()
	b := p.beast
	if b == nil {
		return
	}
	var own []ownerHit
	for _, register := range []func() ownerHit{b.registerBestialWrath, b.registerBlessing, b.registerRexxarsMight, b.registerLegacy} {
		if hit := register(); hit != nil {
			own = append(own, hit)
		}
	}
	b.registerShred()
	b.registerBones()
	b.registerOwnerBuffs()
	b.registerFuryOfTheWild()
	if p.ripped != nil {
		b.hits = append(b.hits, func(sim *core.Simulation, _ *core.Spell, _ *core.SpellResult, periodic bool) {
			if periodic {
				p.ripped(sim)
			}
		})
	}

	hear := func(unit *core.Unit, periodic bool, run func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, periodic bool)) func(*core.Aura, *core.Simulation, *core.Spell, *core.SpellResult) {
		return func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 && result.Target != unit {
				run(sim, spell, result, periodic)
			}
		}
	}
	if len(own) > 0 {
		run := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, _ bool) {
			for _, hit := range own {
				hit(sim, spell, result)
			}
		}
		p.passive(core.Aura{Label: "Spirit Beast Talents", OnSpellHitDealt: hear(&p.Unit, false, run), OnPeriodicDamageDealt: hear(&p.Unit, true, run)})
	}
	run := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, periodic bool) {
		for _, hit := range b.hits {
			hit(sim, spell, result, periodic)
		}
	}
	core.MakePermanent(b.RegisterAura(core.Aura{Label: "Spirit Beast Hits", OnSpellHitDealt: hear(&b.Unit, false, run), OnPeriodicDamageDealt: hear(&b.Unit, true, run)}))
}

// buff registers one of the beast's buffs, for as long and in as many stacks as its data says.
func (b *beast) buff(id int, label string, change func(sim *core.Simulation, from, to float64)) *core.Aura {
	_, data := coac.SimData()
	s := data.Spell(id)
	aura := core.Aura{
		Label: label, ActionID: core.ActionID{SpellID: int32(id)},
		Duration: time.Duration(s.DurationMs()) * time.Millisecond, MaxStacks: int32(max(1, s.StackAmount)),
	}
	if change != nil {
		aura.OnStacksChange = func(_ *core.Aura, sim *core.Simulation, from, to int32) { change(sim, float64(from), float64(to)) }
	}
	return b.RegisterAura(aura)
}

// stackUp starts the aura over with one more stack. A nil one is a talent the character doesn't have.
func stackUp(sim *core.Simulation, aura *core.Aura) {
	if aura != nil {
		aura.Activate(sim)
		aura.AddStack(sim)
	}
}

// registerBleed registers a bleed of the beast's: value a tick and a share of its owner's attack power, which ignores armor
// and, with crits, crits at the chance the beast has as it starts.
func (b *beast) registerBleed(id int, label string, power float64, crits bool) *core.Spell {
	p := b.p
	a := p.Ability(id)
	n, period, atOnce := a.Ticks(0)
	value := a.Value(0)
	return b.ability(id, core.SpellConfig{
		Flags:            core.SpellFlagIgnoreResists,
		DamageMultiplier: a.DamageMultiplier(true),
		Dot: core.DotConfig{
			Aura: core.Aura{Label: label}, NumberOfTicks: n, TickLength: period,
			OnSnapshot: func(_ *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
				table := b.AttackTables[target.UnitIndex]
				dot.SnapshotBaseDamage = value + power*p.GetStat(stats.AttackPower)
				dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(table)
				dot.SnapshotCritChance = dot.Spell.PhysicalCritChance(table)
			},
			OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
				outcome := dot.OutcomeTick
				if crits {
					outcome = dot.OutcomeSnapshotCrit
				}
				base := dot.SnapshotBaseDamage
				dot.SnapshotBaseDamage *= p.bleedTaken(target)
				dot.CalcAndDealPeriodicSnapshotDamage(sim, target, outcome)
				dot.SnapshotBaseDamage = base
			},
		},
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			if !spell.CalcAndDealOutcome(sim, target, spell.OutcomeMeleeSpecialHit).Landed() {
				return
			}
			dot := spell.Dot(target)
			dot.ApplyOrRefresh(sim)
			if atOnce {
				dot.TickOnce(sim)
			}
		},
	})
}

// registerFrenzy is Spiritual Frenzy, which Primal Shred gives the beast for 21 sec. Each of its swings
// that deals damage has it strike (707370) the enemy swung at and the nearest others, up to the
// strike's 3, for the swing's damage before armor, its crit's if it crit
// (aura_ascension_spiritual_frenzy_pet). Each strike then takes the damage done and taken, armor,
// and its own roll to hit and crit.
func (b *beast) registerFrenzy() {
	_, data := coac.SimData()
	most := int(data.Spell(SpiritualFrenzyHit).MaxAffectedTargets)
	b.frenzied = b.buff(SpiritualFrenzyBuff, "Spiritual Frenzy", nil)
	var base float64
	strike := b.ability(SpiritualFrenzyHit, core.SpellConfig{
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, base, spell.OutcomeMeleeSpecialHitAndCrit)
		},
	})
	b.hits = append(b.hits, func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, periodic bool) {
		if periodic || !b.frenzied.IsActive() || !spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) ||
			result.Damage <= 0 || result.ResistanceMultiplier <= 0 {
			return
		}
		base = result.PreOutcomeDamage / result.ResistanceMultiplier
		if result.DidCrit() {
			base *= spell.CritMultiplier
		}
		for _, enemy := range enemies(sim, result.Target, most) {
			strike.Cast(sim, enemy)
		}
	})
}

// registerShred is Primal Shred, for which the beast has up to five enemies bleed: a tick at once and one every 3 sec for 21
// sec. With Spiritual Frenzy its swings strike as well, for as long (registerFrenzy).
func (b *beast) registerShred() {
	p := b.p
	if !p.Coac.Learned(PrimalShredID) {
		return
	}
	b.shred = b.registerBleed(PrimalShredBleedID, "Primal Shred", shredPower, true)
	if p.Coac.Learned(SpiritualFrenzyID) {
		b.registerFrenzy()
	}

	a := p.Ability(PrimalShredID)
	most := p.Ability(PrimalShredBleedID).MaxAffectedTargets
	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		if b.frenzied != nil {
			b.frenzied.Activate(sim)
		}
		for _, enemy := range enemies(sim, target, most) {
			b.shred.Cast(sim, enemy)
		}
	}
	p.PrimalShred = p.RegisterSpell(config)
}

// registerBones is Bring Me Their Bones: for 15 sec, each of the beast's abilities' hits and ticks on the marked enemy adds
// a stack, and the fifth uses them up for a strike that ignores armor.
func (b *beast) registerBones() {
	p := b.p
	if !p.Coac.Learned(BonesID) {
		return
	}
	_, data := coac.SimData()
	damage := p.Ability(BonesDamageID)
	_, power := damage.Coefficients(0, false)
	// The server's script takes away what the hit gains per level, and has it ignore armor.
	value := flatValue(damage, 0)
	b.bones = b.ability(BonesDamageID, core.SpellConfig{
		Flags: core.SpellFlagIgnoreResists,
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, value+power*spell.MeleeAttackPower(), spell.OutcomeMeleeSpecialHitAndCrit)
		},
	})
	mark := func(id int, label string, stacks int32) core.AuraArray {
		return p.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			return target.GetOrRegisterAura(core.Aura{
				Label: label, ActionID: core.ActionID{SpellID: int32(id)}, MaxStacks: stacks,
				Duration: time.Duration(data.Spell(id).DurationMs()) * time.Millisecond,
			})
		})
	}
	b.marks, b.gnawed = mark(BonesID, "Bring Me Their Bones", 0), mark(BonesStacksID, "Bring Me Their Bones Stacks", bonesMost)
	b.hits = append(b.hits, func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, _ bool) {
		if spell == b.bones || spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) || !b.marks.Get(result.Target).IsActive() {
			return
		}
		stacks := b.gnawed.Get(result.Target)
		stackUp(sim, stacks)
		if stacks.GetStacks() == bonesMost {
			stacks.Deactivate(sim)
			b.bones.Cast(sim, result.Target)
		}
	})

	config := p.SpellConfig(p.Ability(BonesID))
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		b.gnawed.Get(target).Deactivate(sim)
		b.marks.Get(target).Activate(sim)
	}
	p.BringMeTheirBones = p.RegisterSpell(config)
}

// registerBestialWrath is Bestial Wrath: the Wildwalker's crits give the beast Focus, and the beast's give the Wildwalker
// mana and have the enemy take 4% more Physical damage for 10 sec.
func (b *beast) registerBestialWrath() ownerHit {
	p := b.p
	if !p.Coac.Learned(BestialWrathID) {
		return nil
	}
	_, data := coac.SimData()
	exposes := data.Spell(BestialWrathDebuff)
	taken := 1 + auraValue(exposes, coac.AuraModDamagePercentTaken)/100
	lasts := time.Duration(exposes.DurationMs()) * time.Millisecond
	back := p.Ability(BestialWrathMana).Value(0) / 100
	mana := p.NewManaMetrics(core.ActionID{SpellID: BestialWrathMana})
	b.exposed = p.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label: "Bestial Wrath", ActionID: core.ActionID{SpellID: BestialWrathDebuff}, Duration: lasts,
			OnGain: func(aura *core.Aura, _ *core.Simulation) {
				aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical] *= taken
			},
			OnExpire: func(aura *core.Aura, _ *core.Simulation) {
				aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical] /= taken
			},
		})
	})
	b.hits = append(b.hits, func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult, _ bool) {
		if result.DidCrit() {
			p.AddMana(sim, p.MaxMana()*back, mana)
			b.exposed.Get(result.Target).Activate(sim)
		}
	})
	focus := p.Ability(BestialWrathFocus).Value(0)
	return func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
		if result.DidCrit() {
			b.gainFocus(sim, focus)
		}
	}
}

// registerBlessing is Rylak's Blessing: each Rylak's Bite gives the beast 2% damage and crit for 10 sec, twice at most.
func (b *beast) registerBlessing() ownerHit {
	p := b.p
	if !p.Coac.Learned(RylaksBlessingID) {
		return nil
	}
	a := p.Ability(RylaksBlessingBuff)
	damage, crit := a.Value(0)/100, a.Value(1)*core.CritRatingPerCritChance
	b.blessed = b.buff(RylaksBlessingBuff, "Rylak's Blessing", func(sim *core.Simulation, from, to float64) {
		b.PseudoStats.DamageDealtMultiplier *= (1 + damage*to) / (1 + damage*from)
		b.AddStatDynamic(sim, stats.MeleeCrit, crit*(to-from))
	})
	return func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult) {
		if spell == p.RylaksBite {
			stackUp(sim, b.blessed)
		}
	}
}

// registerRexxarsMight is Rexxar's Might: a Physical crit has the beast's next hit within 2 sec leave a bleed.
func (b *beast) registerRexxarsMight() ownerHit {
	if !b.p.Coac.Learned(RexxarsMightID) {
		return nil
	}
	b.bleed = b.registerBleed(RexxarsMightBleed, "Rexxar's Might", rexxarPower, false)
	b.ready = b.buff(RexxarsMightReady, "Rexxar's Might Ready", nil)
	b.hits = append(b.hits, func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, periodic bool) {
		if !periodic && b.ready.IsActive() {
			b.ready.Deactivate(sim)
			b.bleed.Cast(sim, result.Target)
		}
	})
	return func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if result.DidCrit() && spell.SpellSchool.Matches(core.SpellSchoolPhysical) {
			b.ready.Activate(sim)
		}
	}
}

// registerLegacy is Legacy of Rexxar. A crit of Primal Shred gives the Wildwalker and the beast Misha's Rage for 12 sec, which
// has their swings strike again, once a second, and one of Rylak's Bite gives them Leokk's Fury, melee haste in stacks.
// Wildclaw's give them speed, which isn't played.
func (b *beast) registerLegacy() ownerHit {
	p := b.p
	if !p.Coac.Learned(LegacyOfRexxarID) {
		return nil
	}
	hit := p.Ability(MishasRageHitID)
	_, power := hit.Coefficients(0, false)
	strike := func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, hit.Roll(sim, 0)+power*spell.MeleeAttackPower(), spell.OutcomeMeleeSpecialHitAndCrit)
	}
	b.misha = b.ability(MishasRageHitID, core.SpellConfig{ApplyEffects: strike})
	config := p.SpellConfig(hit)
	triggered(&config)
	config.ApplyEffects = strike
	p.MishasRageHit = p.RegisterSpell(config)

	_, data := coac.SimData()
	rage := core.Aura{Label: "Misha's Rage", ActionID: core.ActionID{SpellID: MishasRageID}, Duration: time.Duration(data.Spell(MishasRageID).DurationMs()) * time.Millisecond}
	b.raging, p.MishasRage = b.RegisterAura(rage), p.RegisterAura(rage)

	fury := data.Spell(LeokksFuryID)
	each := auraValue(fury, coac.AuraModMeleeHaste) / 100
	b.hasted = b.buff(LeokksFuryID, "Leokk's Fury", func(sim *core.Simulation, from, to float64) {
		b.MultiplyMeleeSpeed(sim, (1+each*to)/(1+each*from))
	})
	p.LeokksFury = p.RegisterAura(core.Aura{
		Label: "Leokk's Fury", ActionID: core.ActionID{SpellID: LeokksFuryID},
		Duration: time.Duration(fury.DurationMs()) * time.Millisecond, MaxStacks: int32(fury.StackAmount),
		OnStacksChange: func(_ *core.Aura, sim *core.Simulation, from, to int32) {
			p.MultiplyMeleeSpeed(sim, (1+each*float64(to))/(1+each*float64(from)))
		},
	})

	b.hits = append(b.hits, func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, _ bool) {
		if spell == b.shred && result.DidCrit() {
			b.raging.Activate(sim)
			p.MishasRage.Activate(sim)
		}
		if b.raging.IsActive() && sim.CurrentTime >= b.nextMisha && spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) {
			b.nextMisha = sim.CurrentTime + mishaEvery
			b.misha.Cast(sim, result.Target)
		}
	})
	next := time.Duration(0)
	p.RegisterResetEffect(func(*core.Simulation) { next = 0 })
	return func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if spell == p.RylaksBite && result.DidCrit() {
			stackUp(sim, b.hasted)
			stackUp(sim, p.LeokksFury)
		}
		if p.MishasRage.IsActive() && sim.CurrentTime >= next && spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) {
			next = sim.CurrentTime + mishaEvery
			p.MishasRageHit.Cast(sim, result.Target)
		}
	}
}

// registerOwnerBuffs are the beast's halves of its owner's Sharpened Claws, Talonfury and Savage Frenzy.
func (b *beast) registerOwnerBuffs() {
	p := b.p
	_, data := coac.SimData()
	if p.Coac.Learned(SharpenedClawsID) {
		each := auraValue(data.Spell(SharpenedClawsPetID), coac.AuraModArmorPenetrationPct) * core.ArmorPenPerPercentArmor
		b.sharpened = b.buff(SharpenedClawsPetID, "Sharpened Claws", func(sim *core.Simulation, from, to float64) {
			b.AddStatDynamic(sim, stats.ArmorPenetration, each*(to-from))
		})
	}
	if p.Talonfury != nil {
		haste := 1 + auraValue(data.Spell(TalonfuryPetID), coac.AuraModMeleeHaste)/100
		b.talonfury = b.buff(TalonfuryPetID, "Talonfury", nil)
		b.talonfury.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { b.MultiplyMeleeSpeed(sim, haste) })
		b.talonfury.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { b.MultiplyMeleeSpeed(sim, 1/haste) })
		b.hits = append(b.hits, func(sim *core.Simulation, spell *core.Spell, _ *core.SpellResult, _ bool) {
			if b.talonfury.IsActive() && spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) {
				if b.talonCharges--; b.talonCharges <= 0 {
					b.talonfury.Deactivate(sim)
				}
			}
		})
	}
	if p.SavageFrenzyAura != nil {
		a := p.Ability(SavageFrenzyID)
		damage := 1 + a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModDamagePercentDone))/100
		haste := 1 + a.Value(a.EffectIndex(coac.EffectApplyAura, coac.AuraModMeleeRangedHaste))/100
		p.SavageFrenzyAura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
			b.PseudoStats.DamageDealtMultiplier *= damage
			b.MultiplyMeleeSpeed(sim, haste)
		})
		p.SavageFrenzyAura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
			b.PseudoStats.DamageDealtMultiplier /= damage
			b.MultiplyMeleeSpeed(sim, 1/haste)
		})
	}
}

// sharpen and talon give the beast a stack of Sharpened Claws, and Talonfury, as its owner gets them.
func (b *beast) sharpen(sim *core.Simulation) {
	if b != nil {
		stackUp(sim, b.sharpened)
	}
}

func (b *beast) talon(sim *core.Simulation) {
	if b != nil && b.talonfury != nil {
		b.talonfury.Activate(sim)
		b.talonCharges = talonfuryCharges
	}
}

// registerFuryOfTheWild is Fury of the Wild: the beast has half of its owner's Boon, and as much more as Primal Convergence
// gives. Boon of the Bear's attack power and haste are all that the Boons do for its damage.
func (b *beast) registerFuryOfTheWild() {
	power, haste, ok := b.p.boonOfTheBear()
	if !ok || !b.p.Coac.Learned(FuryOfTheWildID) {
		return
	}
	power, haste = power*boonOnBeast/100, haste*boonOnBeast/100
	b.MultiplyStat(stats.AttackPower, 1+power)
	b.PseudoStats.MeleeSpeedMultiplier *= 1 + haste
	if convergence := b.p.PrimalConvergenceAura; convergence != nil {
		more := b.NewDynamicMultiplyStat(stats.AttackPower, (1+2*power)/(1+power))
		faster := (1 + 2*haste) / (1 + haste)
		convergence.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
			b.EnableDynamicStatDep(sim, more)
			b.MultiplyMeleeSpeed(sim, faster)
		})
		convergence.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
			b.DisableDynamicStatDep(sim, more)
			b.MultiplyMeleeSpeed(sim, 1/faster)
		})
	}
}

// registerTotemWarrior is Totem Warrior: with Boon of the Bear, each of Wildclaw's hits, the off hand's too, strikes again
// for 40% of its damage, which nothing raises and which can't crit.
func (p *Primalist) registerTotemWarrior() {
	_, _, bear := p.boonOfTheBear()
	if !bear || !p.Coac.Learned(TotemWarriorID) {
		return
	}
	share := p.Ability(TotemWarriorID).Value(0) / 100
	config := p.SpellConfig(p.Ability(TotemWarriorHitID))
	triggered(&config)
	config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists
	config.DamageMultiplier = 1
	p.TotemWarriorHit = p.RegisterSpell(config)
	p.passive(core.Aura{
		Label: "Totem Warrior",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 && (spell == p.Wildclaw || spell == p.WildclawOffhand) {
				p.TotemWarriorHit.SpellMetrics[result.Target.UnitIndex].Casts++
				p.TotemWarriorHit.CalcAndDealDamage(sim, result.Target, result.Damage*share, p.TotemWarriorHit.OutcomeAlwaysHit)
			}
		},
	})
}

// registerEmpoweredBoons is Empowered Boons: Totemic Smash makes more of the Boon that's up. The Bear's has Wildclaw and
// Rylak's Bite deal 10% more for 8 sec, the Hawk's gives 15% of the missing mana, and the Lion's gives the beast 50 Focus.
func (p *Primalist) registerEmpoweredBoons() {
	if !p.Coac.Learned(EmpoweredBoonsID) || p.TotemicSmash == nil {
		return
	}
	var empower func(sim *core.Simulation)
	for _, boon := range p.Coac.ClassBuffs {
		switch boon.ID {
		case BoonOfTheBearID:
			more := p.Ability(EmpoweredBearID)
			mult := 1 + more.Value(0)/100
			p.EmpoweredBear = p.RegisterAura(core.Aura{
				Label: "Empowered Boon of the Bear", ActionID: more.ActionID(), Duration: time.Duration(more.DurationMs()) * time.Millisecond,
				OnGain:   func(*core.Aura, *core.Simulation) { p.scaleStrikes(mult) },
				OnExpire: func(*core.Aura, *core.Simulation) { p.scaleStrikes(1 / mult) },
			})
			empower = func(sim *core.Simulation) { p.EmpoweredBear.Activate(sim) }
		case BoonOfTheHawkID:
			back := p.Ability(EmpoweredHawkID).Value(0) / 100
			metrics := p.NewManaMetrics(core.ActionID{SpellID: EmpoweredHawkID})
			empower = func(sim *core.Simulation) { p.AddMana(sim, (p.MaxMana()-p.CurrentMana())*back, metrics) }
		case BoonOfTheLionID:
			focus := p.Ability(EmpoweredLionID).Value(0)
			empower = func(sim *core.Simulation) { p.beast.gainFocus(sim, focus) }
		}
	}
	if empower == nil {
		return
	}
	p.passive(core.Aura{
		Label: "Empowered Boons",
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if spell == p.TotemicSmash {
				empower(sim)
			}
		},
	})
}

// scaleStrikes multiplies the damage of Wildclaw, with both weapons, and Rylak's Bite.
func (p *Primalist) scaleStrikes(by float64) {
	for _, spell := range []*core.Spell{p.Wildclaw, p.WildclawOffhand, p.RylaksBite} {
		if spell != nil {
			spell.DamageMultiplier *= by
		}
	}
}
