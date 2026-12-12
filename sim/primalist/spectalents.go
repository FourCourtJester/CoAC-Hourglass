package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Wildwalker's proc talents (spec 59), and the spells and auras they cast.
const (
	PulverizeID         = 301087
	PulverizeAreaID     = 500945 // The Smash's area part, cast again on a crit.
	TornToShredsID      = 500294
	TornToShredsDotID   = 560313
	LacerationsID       = 560286
	LacerationsDebuff   = 560288
	TremorsID           = 574323
	TremorsFreeCastID   = 562312 // The next Seismic spell costs nothing.
	RipsAndTearsID      = 800141
	RipsAndTearsRageID  = 521233
	RipsAndTearsFocusID = 521231
	SharpenedClawsID    = 504226
	SharpenedClawsBuff  = 504225
	TotemicEchoesID     = 500937
	TotemicEchoMarkID   = 547213
	WildCarnageID       = 503717
	WildCarnageBuffID   = 800041
	PrimalWeaponsID     = 537218
	PrimalMightID       = 704098
	PrimalMightClawID   = 563262 // Primal Might's +25% Wildclaw damage.
	BestialMightID      = 801242
	TalonfuryID         = 806070
	RushOfTheHuntID     = 300691
	PrimalRageID        = 300690
	EarthshakerID       = 300698

	talonfuryCharges = 2 // 806070's spell_proc Charges.
)

// The spec talents' spells and auras, nil for one the character doesn't have.
type specProcs struct {
	PulverizeArea  *core.Spell
	TornToShreds   *core.Spell
	Lacerations    core.AuraArray
	TremorsFree    *core.Aura
	SharpenedClaws *core.Aura
	TotemicEcho    *core.Spell
	TotemicMark    core.AuraArray
	WildCarnage    *core.Aura
	PrimalMight    *core.Aura
	Talonfury      *core.Aura

	// Wild Carnage's extra Wildclaw targets, and what each jump leaves of the damage.
	wildCarnageJumps int
	wildCarnageJump  float64
	// Rush of the Hunt's bonus against a bleeding target, 0 without it.
	rushOfTheHunt float64
	// lacerated is what Lacerations multiplies the target's bleeds by.
	lacerated float64
	// ripped is what each tick of periodic damage brings with Rips and Tears, nil without it.
	ripped func(*core.Simulation)
	// Primal Might's Wildclaw bonus, 1 without it.
	primalMightClaw float64

	// What the Spirit Beast's talents and the Boons' give the character (beasttalents.go).
	PrimalShred, BringMeTheirBones        *core.Spell
	MishasRageHit, TotemWarriorHit        *core.Spell
	MishasRage, LeokksFury, EmpoweredBear *core.Aura
	// smashed are run with the primary target's result of each Totemic Smash, cast or echoed.
	smashed []func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult)
}

func (p *Primalist) registerSpecTalents() {
	p.primalMightClaw = 1
	p.registerPulverize()
	p.registerTornToShreds()
	p.registerLacerations()
	p.registerTremors()
	p.registerRipsAndTears()
	p.registerSharpenedClaws()
	p.registerTotemicEchoes()
	p.registerWildCarnage()
	p.registerPrimalWeapons()
	p.registerRushOfTheHunt()
	p.registerPrimalRage()
}

// bleedBonus is what Rush of the Hunt multiplies a Wildclaw or Rylak's Bite on target by: more
// while it bleeds, from Torn to Shreds or from the Spirit Beast.
func (p *Primalist) bleedBonus(target *core.Unit) float64 {
	if p.rushOfTheHunt == 0 || !p.bleeding(target) {
		return 1
	}
	return 1 + p.rushOfTheHunt
}

// bleeding says whether a bleed is on the target: Torn to Shreds, or one of the Spirit Beast's.
func (p *Primalist) bleeding(target *core.Unit) bool {
	bleeds := []*core.Spell{p.TornToShreds}
	if p.beast != nil {
		bleeds = append(bleeds, p.beast.shred, p.beast.bleed)
	}
	for _, bleed := range bleeds {
		if bleed != nil && bleed.Dot(target).IsActive() {
			return true
		}
	}
	return false
}

// bleedTaken is what Lacerations, while it's on the target, multiplies its bleeds by.
func (p *Primalist) bleedTaken(target *core.Unit) float64 {
	if p.Lacerations == nil || !p.Lacerations.Get(target).IsActive() {
		return 1
	}
	return p.lacerated
}

// triggered makes a spell's config that of a spell another casts: no cost, cooldown or GCD, and
// nothing procs from it but the rows that let triggered spells proc.
func triggered(config *core.SpellConfig) {
	config.ProcMask |= core.ProcMaskSuppressedProc
	config.Flags = config.Flags&^core.SpellFlagAPL | core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.ManaCost = core.ManaCostOptions{}
	config.RageCost = core.RageCostOptions{}
}

// Pulverize: a Totemic Smash, cast or echoed, that crits its primary target casts the Smash's area
// part again (500945) at the target, a new roll of the Smash's effect 1 and the area spell's attack
// power, on up to 5 enemies (AscensionPrimalistPulverize.cpp). Elemental Berserker's +30% is on
// 500945's mask.
func (p *Primalist) registerPulverize() {
	if !p.Coac.Learned(PulverizeID) || p.TotemicSmash == nil {
		return
	}
	smash, area := p.Ability(TotemicSmashID), p.Ability(PulverizeAreaID)
	si := smash.EffectIndex(coac.EffectSchoolDamage, 0)
	sp, ap := area.Coefficients(0, false)

	config := p.SpellConfig(area)
	triggered(&config)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		base := smash.Roll(sim, si)
		for _, enemy := range enemies(sim, target, area.Targets(0)) {
			damage := base + sp*spell.SpellPower() + ap*spell.MeleeAttackPower()
			spell.CalcAndDealDamage(sim, enemy, damage, spell.OutcomeMeleeSpecialHitAndCrit)
		}
	}
	p.PulverizeArea = p.RegisterSpell(config)

	p.smashed = append(p.smashed, func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
		if result.Outcome.Matches(core.OutcomeCrit) && result.Damage > 0 {
			p.PulverizeArea.Cast(sim, result.Target)
		}
	})
}

// Torn to Shreds: a Rylak's Bite or Totemic Smash hit, Pulverize's and the echo's included, bleeds
// the target (560313) for 12 sec: a tick every 3 sec of a quarter of the effect's value (the
// server's script spreads it over the ticks) and 1.125% of attack power, for each of up to 2 stacks.
// A new hit adds a stack and starts the bleed over. Bleeds ignore armor and don't crit.
func (p *Primalist) registerTornToShreds() {
	if !p.Coac.Learned(TornToShredsID) {
		return
	}
	proc := p.talentProc(TornToShredsID)
	a := p.Ability(TornToShredsDotID)
	n, period, atApply := a.Ticks(0)
	base := a.Value(0) / float64(n)
	_, ap := a.Coefficients(0, true)

	config := p.SpellConfig(a)
	triggered(&config)
	config.DamageMultiplier = a.DamageMultiplier(true)
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Torn to Shreds", MaxStacks: int32(a.StackAmount)},
		NumberOfTicks: n,
		TickLength:    period,
		OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, _ bool) {
			dot.SnapshotBaseDamage = base + ap*dot.Spell.MeleeAttackPower()
			dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(dot.Spell.Unit.AttackTables[target.UnitIndex])
		},
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			perStack := dot.SnapshotBaseDamage
			dot.SnapshotBaseDamage *= float64(dot.Aura.GetStacks())
			dot.SnapshotBaseDamage *= p.bleedTaken(target)
			dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			dot.SnapshotBaseDamage = perStack
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		dot := spell.Dot(target)
		stacks := int32(1)
		if dot.IsActive() {
			stacks = min(dot.Aura.MaxStacks, dot.Aura.GetStacks()+1)
		}
		dot.ApplyOrReset(sim)
		dot.Aura.SetStacks(sim, stacks)
		if atApply {
			dot.TickOnce(sim)
		}
	}
	p.TornToShreds = p.RegisterSpell(config)

	p.passive(core.Aura{
		Label: "Torn to Shreds Talent",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Landed() && proc.takes(spell) && proc.roll(sim, "Torn to Shreds") {
				p.TornToShreds.Cast(sim, result.Target)
			}
		},
	})
}

// Lacerations: a melee crit, auto attack or spell, puts Lacerations (560288) on the target for
// 15 sec: 30% more bleed damage taken, which Torn to Shreds' ticks read.
func (p *Primalist) registerLacerations() {
	if !p.Coac.Learned(LacerationsID) {
		return
	}
	proc := p.talentProc(LacerationsID)
	_, data := coac.SimData()
	debuff := data.Spell(LacerationsDebuff)
	p.lacerated = 1 + auraValue(debuff, coac.AuraModMechanicDamageTakenPercent)/100

	p.Lacerations = p.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label:    "Lacerations",
			ActionID: core.ActionID{SpellID: LacerationsDebuff},
			Duration: time.Duration(debuff.DurationMs()) * time.Millisecond,
		})
	})
	p.passive(core.Aura{
		Label: "Lacerations Talent",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Outcome.Matches(core.OutcomeCrit) && spell.ProcMask.Matches(core.ProcMaskMelee) &&
				proc.takes(spell) && proc.roll(sim, "Lacerations") {
				p.Lacerations.Get(result.Target).Activate(sim)
			}
		},
	})
}

// Tremors: periodic damage, a bleed's included, has a 10% chance to reset the cooldowns of Seismic
// Crash and Seismic Spike (680445, 681380) and make the next Seismic spell within 10 sec free
// (562312, one charge).
func (p *Primalist) registerTremors() {
	if !p.Coac.Learned(TremorsID) {
		return
	}
	proc := p.talentProc(TremorsID)
	_, data := coac.SimData()
	free := data.Spell(TremorsFreeCastID)
	var mask [3]uint32
	for _, e := range free.Effects() {
		if e.Aura == coac.AuraAddPctModifier {
			mask = e.ClassMask
		}
	}
	affected := &procSpells{spells: p.procCandidates, family: free.SpellFamilyName, mask: mask}
	var freed []*core.Spell

	p.TremorsFree = p.RegisterAura(core.Aura{
		Label:    "Tremors",
		ActionID: core.ActionID{SpellID: TremorsFreeCastID},
		Duration: time.Duration(free.DurationMs()) * time.Millisecond,
		OnGain: func(_ *core.Aura, _ *core.Simulation) {
			freed = freed[:0]
			for _, s := range p.procCandidates() {
				if s != nil && affected.has(s) {
					s.CostMultiplier -= 1
					freed = append(freed, s)
				}
			}
		},
		OnExpire: func(_ *core.Aura, _ *core.Simulation) {
			for _, s := range freed {
				s.CostMultiplier += 1
			}
		},
		OnCastComplete: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if affected.has(spell) {
				aura.Deactivate(sim)
			}
		},
	})
	p.passive(core.Aura{
		Label: "Tremors Talent",
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || !proc.takes(spell) || !proc.roll(sim, "Tremors") {
				return
			}
			for _, s := range []*core.Spell{p.SeismicCrash, p.SeismicSpike} {
				if s == nil {
					continue
				}
				if s.CD.Timer != nil {
					s.CD.Reset()
				}
				if s.SharedCD.Timer != nil {
					s.SharedCD.Reset()
				}
			}
			p.TremorsFree.Activate(sim)
		},
	})
}

// Rips and Tears: each tick of periodic damage, the Spirit Beast's too, gives 2 Rage (521233), and the beast 5 Focus
// (521231).
func (p *Primalist) registerRipsAndTears() {
	if !p.Coac.Learned(RipsAndTearsID) {
		return
	}
	a := p.Ability(RipsAndTearsRageID)
	rage, metrics := rageValue(a), p.NewRageMetrics(a.ActionID())
	focus := p.Ability(RipsAndTearsFocusID).Value(0)
	p.ripped = func(sim *core.Simulation) {
		p.AddRage(sim, rage, metrics)
		p.beast.gainFocus(sim, focus)
	}
	p.passive(core.Aura{
		Label: "Rips and Tears",
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 {
				p.ripped(sim)
			}
		},
	})
}

// Sharpened Claws: a direct damage crit, auto attacks included, gives a stack of Sharpened Claws
// (504225) for 10 sec: 5% of the target's armor ignored a stack, up to 3. The server adds the
// percent to armor penetration's, so the sim gives the rating for it. The Spirit Beast gets a stack too
// (572125).
func (p *Primalist) registerSharpenedClaws() {
	if !p.Coac.Learned(SharpenedClawsID) {
		return
	}
	proc := p.talentProc(SharpenedClawsID)
	_, data := coac.SimData()
	buff := data.Spell(SharpenedClawsBuff)
	arp := auraValue(buff, coac.AuraModArmorPenetrationPct) * core.ArmorPenPerPercentArmor

	p.SharpenedClaws = p.RegisterAura(core.Aura{
		Label:     "Sharpened Claws",
		ActionID:  core.ActionID{SpellID: SharpenedClawsBuff},
		Duration:  time.Duration(buff.DurationMs()) * time.Millisecond,
		MaxStacks: int32(buff.StackAmount),
		OnStacksChange: func(_ *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
			p.AddStatDynamic(sim, stats.ArmorPenetration, arp*float64(newStacks-oldStacks))
		},
	})
	p.passive(core.Aura{
		Label: "Sharpened Claws Talent",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Outcome.Matches(core.OutcomeCrit) || !proc.takes(spell) || !proc.roll(sim, "Sharpened Claws") {
				return
			}
			p.SharpenedClaws.Activate(sim)
			p.SharpenedClaws.AddStack(sim)
			p.beast.sharpen(sim)
		},
	})
}

// Totemic Echoes: a Totemic Smash that hits its primary target marks it (547213) for 2 sec; then
// the Smash is cast again at it, fully triggered (AscensionPrimalistTotemicEchoes.cpp). The echo is
// a triggered spell, which the talent's row doesn't take, so it doesn't echo.
func (p *Primalist) registerTotemicEchoes() {
	if !p.Coac.Learned(TotemicEchoesID) || p.TotemicSmash == nil {
		return
	}
	proc := p.talentProc(TotemicEchoesID)
	_, data := coac.SimData()
	mark := data.Spell(TotemicEchoMarkID)

	config := p.SpellConfig(p.Ability(TotemicSmashID))
	config.ActionID = config.ActionID.WithTag(1)
	triggered(&config)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.smashHit(sim, target, spell)
	}
	p.TotemicEcho = p.RegisterSpell(config)

	p.TotemicMark = p.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label:    "Totemic Echoes",
			ActionID: core.ActionID{SpellID: TotemicEchoMarkID},
			Duration: time.Duration(mark.DurationMs()) * time.Millisecond,
			OnExpire: func(aura *core.Aura, sim *core.Simulation) {
				if sim.CurrentTime < sim.Duration {
					p.TotemicEcho.Cast(sim, aura.Unit)
				}
			},
		})
	})
	p.smashed = append(p.smashed, func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if result.Landed() && proc.takes(spell) && proc.roll(sim, "Totemic Echoes") {
			p.TotemicMark.Get(result.Target).Activate(sim)
		}
	})
}

// Wild Carnage: a Seismic Spike that hits gives Wild Carnage (800041) for 6 sec: Wildclaw's main
// hand strike jumps to 4 more enemies (the server's script makes the buff's +3 a +4), each jump
// doing 15% less. The off hand strike hits the primary target alone.
func (p *Primalist) registerWildCarnage() {
	if !p.Coac.Learned(WildCarnageID) || p.Wildclaw == nil {
		return
	}
	proc := p.talentProc(WildCarnageID)
	_, data := coac.SimData()
	buff := data.Spell(WildCarnageBuffID)
	p.wildCarnageJumps = int(auraValue(buff, coac.AuraAddFlatModifier))
	p.wildCarnageJump = 1 + auraValue(buff, coac.AuraAddPctModifier)/100

	p.WildCarnage = p.RegisterAura(core.Aura{
		Label:    "Wild Carnage",
		ActionID: core.ActionID{SpellID: WildCarnageBuffID},
		Duration: time.Duration(buff.DurationMs()) * time.Millisecond,
	})
	p.passive(core.Aura{
		Label: "Wild Carnage Talent",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Landed() && proc.takes(spell) && proc.roll(sim, "Wild Carnage") {
				p.WildCarnage.Activate(sim)
			}
		},
	})
}

// Primal Weapons: with a two-handed main hand, Primal Might (704098): +10% attack power, 3 Rage
// every 5 sec, and +25% Wildclaw damage (563262). With a one-handed main hand, Bestial Might
// (801242): a Physical crit, ticks included, gives Talonfury (806070), +10% melee haste for 8 sec
// or the next 2 auto attacks that land (AscensionPrimalistWeapons.cpp). Bestial Might's +5% (its
// effect 1) is a dummy effect, so the server doesn't apply it. The Spirit Beast gets its own (806071).
func (p *Primalist) registerPrimalWeapons() {
	if !p.Coac.Learned(PrimalWeaponsID) {
		return
	}
	mh := p.GetMHWeapon()
	if mh == nil {
		return
	}
	switch mh.HandType {
	case proto.HandType_HandTypeTwoHand:
		p.registerPrimalMight()
	case proto.HandType_HandTypeOneHand, proto.HandType_HandTypeMainHand:
		p.registerBestialMight()
	}
}

func (p *Primalist) registerPrimalMight() {
	_, data := coac.SimData()
	might := data.Spell(PrimalMightID)
	ap := 1 + auraValue(might, coac.AuraModAttackPowerPct)/100
	var rage float64
	var period time.Duration
	for _, e := range might.Effects() {
		if e.Aura == coac.AuraPeriodicEnergize {
			rage, period = float64(e.Value())/10, time.Duration(e.Amplitude)*time.Millisecond
		}
	}
	metrics := p.NewRageMetrics(core.ActionID{SpellID: PrimalMightID})
	p.primalMightClaw = 1 + auraValue(data.Spell(PrimalMightClawID), coac.AuraAddPctModifier)/100
	dep := p.NewDynamicMultiplyStat(stats.AttackPower, ap)

	p.PrimalMight = p.RegisterAura(core.Aura{
		Label:    "Primal Might",
		ActionID: core.ActionID{SpellID: PrimalMightID},
		Duration: core.NeverExpires,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			p.EnableDynamicStatDep(sim, dep)
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period: period,
				OnAction: func(sim *core.Simulation) {
					if aura.IsActive() {
						p.AddRage(sim, rage, metrics)
					}
				},
			})
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			p.DisableDynamicStatDep(sim, dep)
		},
	})
	core.MakePermanent(p.PrimalMight)
}

func (p *Primalist) registerBestialMight() {
	proc := p.talentProc(BestialMightID)
	_, data := coac.SimData()
	buff := data.Spell(TalonfuryID)
	haste := 1 + auraValue(buff, coac.AuraModMeleeHaste)/100
	charges := 0

	p.Talonfury = p.RegisterAura(core.Aura{
		Label:    "Talonfury",
		ActionID: core.ActionID{SpellID: TalonfuryID},
		Duration: time.Duration(buff.DurationMs()) * time.Millisecond,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			p.MultiplyMeleeSpeed(sim, haste)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			p.MultiplyMeleeSpeed(sim, 1/haste)
		},
	})
	crit := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if !result.Outcome.Matches(core.OutcomeCrit) || result.Damage <= 0 ||
			spell.SpellSchool != core.SpellSchoolPhysical || !proc.takes(spell) || !proc.roll(sim, "Bestial Might") {
			return
		}
		p.Talonfury.Activate(sim)
		charges = talonfuryCharges
		p.beast.talon(sim)
	}
	p.passive(core.Aura{
		Label: "Bestial Might",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			// The buff the hit finds up spends a charge before the hit can give a new one.
			if p.Talonfury.IsActive() && result.Landed() && spell.ProcMask.Matches(core.ProcMaskMeleeWhiteHit) {
				if charges--; charges <= 0 {
					p.Talonfury.Deactivate(sim)
				}
			}
			crit(sim, spell, result)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			crit(sim, spell, result)
		},
	})
}

// Rush of the Hunt: Wildclaw's main hand strike and Rylak's Bite do 15% more damage to a bleeding
// target.
func (p *Primalist) registerRushOfTheHunt() {
	if !p.Coac.Learned(RushOfTheHuntID) {
		return
	}
	p.rushOfTheHunt = p.Ability(RushOfTheHuntID).Value(0) / 100
}

// Primal Rage: casting Totemic Smash gives back a charge of Rylak's Bite (520048, Restore Spell
// Charges). Its row is at the cast, once a cast, and doesn't take the echo, a triggered spell.
func (p *Primalist) registerPrimalRage() {
	if !p.Coac.Learned(PrimalRageID) || p.TotemicSmash == nil || p.RylaksBite == nil {
		return
	}
	proc := p.talentProc(PrimalRageID)
	p.passive(core.Aura{
		Label: "Primal Rage",
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if proc.takes(spell) && proc.roll(sim, "Primal Rage") {
				p.rylaksBiteCharges.restore(sim)
			}
		},
	})
}
