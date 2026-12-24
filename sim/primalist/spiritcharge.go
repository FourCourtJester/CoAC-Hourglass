package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// The Spirit Charge build: the ability, the talents that cast Lesser Spirit Charge, and Verdant
// Chase. Spiritual Warrior (504220) needs no code: its CRITICAL_CHANCE modifier (+25%) is on the
// family flag both Spirit Charges have, and SpellConfig applies it as any spell's crit modifiers.
const (
	SpiritChargeID      = 800144
	SpiritualWarriorID  = 504220
	EternallyChosenID   = 802888
	SpiritsOfLifeID     = 572826 // Eternally Chosen's summon: 2 Spirits of Life, each casting Lesser Spirit Charge.
	VerdantChaseID      = 560305
	VerdantChaseCDRID   = 560306             // Every 2.5 sec: 5% off the time left on Spirit Charge's and Primal Rush's cooldowns.
	lifeSpiritStrikeID  = PrimordialSpiritID // What a Spirit of Life's own swing is listed as.
	lesserSpiritsMaxPer = 2                  // Spirits of Life's summon count, clamped to 1-2 by the server.
)

// Spirit Charge: she sends a spirit charging to an ally (16% of base mana, 30 sec category
// cooldown), healing it and dealing Nature damage (+20% of spell power, +20% of attack power,
// spell_bonus_data) to up to 5 enemies within 5 yards of it. The sim assumes the ally is in melee
// with the target, and plays the heal for the talents that proc from healing.
func (p *Primalist) registerSpiritCharge() {
	if !p.Coac.Learned(SpiritChargeID) {
		return
	}
	a := p.Ability(SpiritChargeID)
	i := a.EffectIndex(coac.EffectSchoolDamage, 0)

	config := p.SpellConfig(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.heal(sim, healEvent{spellID: SpiritChargeID, critChance: spell.SpellCritChance(&p.Unit)})
		for _, enemy := range enemies(sim, target, a.Targets(i)) {
			spell.CalcAndDealDamage(sim, enemy, a.Damage(sim, spell, i, false), spell.OutcomeMagicHitAndCrit)
		}
	}
	p.SpiritCharge = p.RegisterSpell(config)
}

// Lesser Spirit Charge (572830), the Spirit of Life's spell, built for Primordial Earth and
// Eternally Chosen. A spirit casts it with her as its original caster, so the charge is hers: it
// rolls her spell hit and takes her damage modifiers. Since live-2026-12-19.2 it can't crit
// (primalist_life_spirit_metadata sets SPELL_ATTR2_CANT_CRIT), so Spiritual Warrior's crit doesn't
// reach it.
// Its damage is effect 2's value plus 20% of her Nature spell power and attack power, which
// primalist_life_spirit_scaling adds to the base. It hits up to 5 enemies near the ally it charges,
// whom the sim assumes is in melee. It's triggered, so it procs nothing. Its heal isn't played. The
// spirit casts it fully triggered (TRIGGERED_FULL_MASK), so it costs her no mana and has no
// cooldown: each spirit is a new creature.
const lesserSpiritChargeScaling = 0.2

func (p *Primalist) registerLesserSpiritCharge() {
	if !p.Coac.Learned(PrimordialEarthID) && !p.Coac.Learned(EternallyChosenID) {
		return
	}
	a := p.Ability(LesserSpiritChargeID)
	damage := a.EffectIndex(coac.EffectSchoolDamage, 0)

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskSuppressedProc
	config.Flags = core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.ManaCost = core.ManaCostOptions{}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, enemy := range enemies(sim, target, a.Targets(damage)) {
			amount := a.Roll(sim, damage) + lesserSpiritChargeScaling*(spell.SpellPower()+spell.MeleeAttackPower())
			spell.CalcAndDealDamage(sim, enemy, amount, spell.OutcomeMagicHit)
		}
	}
	p.LesserSpiritCharge = p.RegisterSpell(config)

	p.lifeSpiritStrike = p.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: lifeSpiritStrikeID},
		SpellSchool:      core.SpellSchoolPhysical,
		ProcMask:         core.ProcMaskEmpty,
		Flags:            core.SpellFlagIgnoreAttackerModifiers | core.SpellFlagNoOnDamageDealt | core.SpellFlagNoOnCastComplete | core.SpellFlagMeleeMetrics,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
		CritMultiplier:   2,
		ApplyEffects:     func(*core.Simulation, *core.Unit, *core.Spell) {},
	})
}

// spiritOfLife summons one: it casts Lesser Spirit Charge, and swings at her target once in its 5 sec
// (npc_ascension_spirit_of_life, since live-2026-12-22). The swing is a level 60 creature's, with nothing of
// hers: a two-second weapon and attack power (Creature::CalculateMinMaxDamage).
func (p *Primalist) spiritOfLife(sim *core.Simulation, target *core.Unit) {
	p.LesserSpiritCharge.Cast(sim, target)
	weapon := classkit.CreatureDamage * (1 + 0.5*sim.RandomFloat("Spirit of Life"))
	classkit.CreatureHit(sim, p.lifeSpiritStrike, target, 2*(weapon+classkit.CreatureAttackPower/14))
}

// Eternally Chosen: a cast of Spirit Charge or Primal Rush (its row's family mask; any outcome)
// summons 2 Spirits of Life (572826), each casting Lesser Spirit Charge and swinging once. Its row's 1.5 sec
// cooldown keeps it to one proc in that time. Spirits of Life's other effect, 5 sec off Primal
// Rush's cooldown, is prevented by the server (IgnoreLegacyCooldown), so the sim doesn't play it.
func (p *Primalist) registerEternallyChosen() {
	if !p.Coac.Learned(EternallyChosenID) {
		return
	}
	proc := p.talentProc(EternallyChosenID)
	_, data := coac.SimData()
	spirits := 1
	for _, e := range data.Spell(SpiritsOfLifeID).Effects() {
		if e.Type == coac.EffectSummon {
			spirits = max(1, min(e.Value(), lesserSpiritsMaxPer))
		}
	}
	icd := core.Cooldown{Timer: p.NewTimer(), Duration: time.Duration(proc.row.Cooldown) * time.Millisecond}

	p.passive(core.Aura{
		Label:    "Eternally Chosen",
		ActionID: core.ActionID{SpellID: EternallyChosenID},
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if !proc.takes(spell) || !icd.IsReady(sim) || !proc.roll(sim, "Eternally Chosen") {
				return
			}
			icd.Use(sim)
			for n := 0; n < spirits; n++ {
				p.spiritOfLife(sim, p.CurrentTarget)
			}
		},
	})
}

// Verdant Chase: every 2.5 sec, 560306 takes 5% of the time left off the cooldowns of Spirit
// Charge and Primal Rush (AscensionPrimalistVerdantChase.cpp: each effect's value, as a percent of
// the spell's cooldown delay, for the spells of the first rank its misc value names).
func (p *Primalist) registerVerdantChase() {
	if !p.Coac.Learned(VerdantChaseID) {
		return
	}
	_, data := coac.SimData()
	var period time.Duration
	for _, e := range data.Spell(VerdantChaseID).Effects() {
		if e.Aura == coac.AuraPeriodicTriggerSpell {
			period = time.Duration(e.Amplitude) * time.Millisecond
		}
	}
	type cut struct {
		timers []*core.Timer
		pct    float64
	}
	var cuts []cut
	for _, e := range data.Spell(VerdantChaseCDRID).Effects() {
		if e.Type != coac.EffectAscensionModifyCooldownPct {
			continue
		}
		for _, s := range []*core.Spell{p.SpiritCharge, p.PrimalRush} {
			if s == nil || firstRankOf(s) != e.Misc {
				continue
			}
			c := cut{pct: float64(max(0, min(e.Value(), 100))) / 100}
			for _, t := range []*core.Timer{s.CD.Timer, s.SharedCD.Timer} {
				if t != nil {
					c.timers = append(c.timers, t)
				}
			}
			cuts = append(cuts, c)
		}
	}
	if period <= 0 || len(cuts) == 0 {
		return
	}
	p.RegisterResetEffect(func(sim *core.Simulation) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: period,
			OnAction: func(sim *core.Simulation) {
				for _, c := range cuts {
					for _, t := range c.timers {
						if left := t.ReadyAt() - sim.CurrentTime; left > 0 {
							t.Set(t.ReadyAt() - time.Duration(float64(left)*c.pct))
						}
					}
				}
			},
		})
	})
}
