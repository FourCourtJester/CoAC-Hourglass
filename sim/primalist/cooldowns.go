package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Grovekeeper's cast talents, and Running on Instinct, which Primal Rush gives.
const (
	GroveGuardianID      = 503721
	GroveGuardianGroveID = 504824 // The grove's enemy aura: Nature damage every 5 sec and a root.
	AncientOfWarID       = 504222
	RunningOnInstinctID  = 300744
	// Running on Instinct's buff. Masterwork's data doesn't have it; the server script and the
	// conformance scenario give 5% Wildclaw and Seismic damage for 20 sec.
	RunningOnInstinctBuffID = 572029
	ProtectiveRoarID        = 802782

	groveGuardianScaling   = 0.45 // 504824's tooltip and the server script: 45% of attack power.
	groveGuardianLasts     = 20 * time.Second
	runningOnInstinctPct   = 5
	runningOnInstinctLasts = 20 * time.Second
)

// The cast talents' spells and auras, nil for one the character doesn't have.
type cooldowns struct {
	GroveGuardian      *core.Spell
	GroveGuardianGrove *core.Spell
	AncientOfWar       *core.Spell
	AncientOfWarAura   *core.Aura
	RunningOnInstinct  *core.Aura
	ProtectiveRoar     *core.Spell
}

func (p *Primalist) registerCooldowns() {
	p.registerGroveGuardian()
	p.registerAncientOfWar()
	p.registerRunningOnInstinct()
	p.registerProtectiveRoar()
}

// Grove Guardian: 125 mana and a GCD to mark the ground as a grove for 20 sec. Its tooltip says
// enemies inside take 504 (+45% of attack power) Nature damage every 5 sec. In the 12/5 dummy log
// they took it once a grove, 20.0 sec after each cast, as the grove ended: 4 ticks for 5 casts
// (none for the first), 1,224 to 1,459, no crits. The grove's aura (504824) was put back on the
// dummy about every half second, which starts its 5 sec over each time. The sim plays what the
// log has: one tick at 20 sec, which can't miss or crit, as Earthquake's ticks. Its root and its
// heal and speed for allies aren't played.
func (p *Primalist) registerGroveGuardian() {
	if !p.Coac.Learned(GroveGuardianID) {
		return
	}
	a, grove := p.Ability(GroveGuardianID), p.Ability(GroveGuardianGroveID)
	i := grove.EffectIndex(coac.EffectPersistentAreaAura, coac.AuraPeriodicDamage)

	config := p.SpellConfig(grove)
	config.Flags |= core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.DamageMultiplier = grove.DamageMultiplier(true)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		damage := grove.Roll(sim, i) + groveGuardianScaling*spell.MeleeAttackPower()
		for _, enemy := range enemies(sim, target, 0) {
			spell.CalcAndDealPeriodicDamage(sim, enemy, damage, spell.OutcomeAlwaysHit)
		}
	}
	p.GroveGuardianGrove = p.RegisterSpell(config)

	config = p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		core.StartDelayedAction(sim, core.DelayedActionOptions{
			DoAt: sim.CurrentTime + groveGuardianLasts,
			OnAction: func(sim *core.Simulation) {
				p.GroveGuardianGrove.Cast(sim, target)
			},
		})
	}
	p.GroveGuardian = p.RegisterSpell(config)
}

// Ancient of War: off the GCD's 150 sec cooldown, she turns into an Ancient of War for 20 sec. The
// party, her included, gets 20% crit (AuraModCritPct). Its effect 1 adds 30 to Hammer of Life's
// heal (20% to 50%); since live-2026-12-19.2 the Hammer's damage, its own effect, stays at 30%.
// The heal's size and the 30% slower movement aren't played.
func (p *Primalist) registerAncientOfWar() {
	if !p.Coac.Learned(AncientOfWarID) {
		return
	}
	a := p.Ability(AncientOfWarID)
	var crit float64
	for _, e := range a.Effects() {
		if e.Aura == coac.AuraModCritPct { // A party area aura (35), not one on her alone.
			crit = float64(e.Value()) * core.CritRatingPerCritChance
		}
	}

	p.AncientOfWarAura = p.RegisterAura(core.Aura{
		Label:    "Ancient of War",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			p.AddStatsDynamic(sim, stats.Stats{stats.MeleeCrit: crit, stats.SpellCrit: crit})
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			p.AddStatsDynamic(sim, stats.Stats{stats.MeleeCrit: -crit, stats.SpellCrit: -crit})
		},
	})

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		p.AncientOfWarAura.Activate(sim)
	}
	p.AncientOfWar = p.RegisterSpell(config)
}

// Running on Instinct: Primal Rush heals up to 5 allies it passes through (301203), and each one
// gives her Running on Instinct (572029): 5% more Wildclaw and Seismic damage for 20 sec. The
// tooltip says it stacks to 5, but the 12/5 dummy log has no stack past the first, even when Rush
// passed through 5 Spirits of Life: the sim gives one stack a Rush, which assumes allies in its
// path. It takes Wildclaw's main hand, Seismic Spike, Seismic Wave and Seismic Crash's ticks (the
// conformance scenario's spells; Seismic Tremor and Seismic Smash aren't in the sim).
func (p *Primalist) registerRunningOnInstinct() {
	if !p.Coac.Learned(RunningOnInstinctID) || p.PrimalRush == nil {
		return
	}
	var affected []*core.Spell
	for _, s := range []*core.Spell{p.Wildclaw, p.SeismicSpike, p.SeismicWave, p.SeismicCrash} {
		if s != nil {
			affected = append(affected, s)
		}
	}
	mul := 1 + runningOnInstinctPct/100.0
	p.RunningOnInstinct = p.RegisterAura(core.Aura{
		Label:    "Running on Instinct",
		ActionID: core.ActionID{SpellID: RunningOnInstinctBuffID},
		Duration: runningOnInstinctLasts,
		OnGain: func(_ *core.Aura, _ *core.Simulation) {
			for _, s := range affected {
				s.DamageMultiplier *= mul
			}
		},
		OnExpire: func(_ *core.Aura, _ *core.Simulation) {
			for _, s := range affected {
				s.DamageMultiplier /= mul
			}
		},
	})
	p.passive(core.Aura{
		Label: "Running on Instinct Talent",
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if spell == p.PrimalRush {
				p.RunningOnInstinct.Activate(sim)
			}
		},
	})
}

// Protective Roar: 20 Rage and a GCD on a 120 sec cooldown, and 10% maximum health for the party
// for 12 sec, which the sim doesn't play.
func (p *Primalist) registerProtectiveRoar() {
	if !p.Coac.Learned(ProtectiveRoarID) {
		return
	}
	a := p.Ability(ProtectiveRoarID)
	rage, rageGain := p.NewRageMetrics(a.ActionID()), rageValue(a)

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		p.AddRage(sim, rageGain, rage)
	}
	p.ProtectiveRoar = p.RegisterSpell(config)
}
