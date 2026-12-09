package grovekeeper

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

	ancientOfWarHammer float64 // Hammer of Life's share's multiplier in Ancient of War.
}

func (g *Grovekeeper) registerCooldowns() {
	g.registerGroveGuardian()
	g.registerAncientOfWar()
	g.registerRunningOnInstinct()
	g.registerProtectiveRoar()
}

// Grove Guardian: 125 mana and a GCD to mark the ground as a grove for 20 sec. Its tooltip says
// enemies inside take 504 (+45% of attack power) Nature damage every 5 sec. In the 12/5 dummy log
// they took it once a grove, 20.0 sec after each cast, as the grove ended: 4 ticks for 5 casts
// (none for the first), 1,224 to 1,459, no crits. The grove's aura (504824) was put back on the
// dummy about every half second, which starts its 5 sec over each time. The sim plays what the
// log has: one tick at 20 sec, which can't miss or crit, as Earthquake's ticks. Its root and its
// heal and speed for allies aren't played.
func (g *Grovekeeper) registerGroveGuardian() {
	if !g.Coac.Learned(GroveGuardianID) {
		return
	}
	a, grove := g.Ability(GroveGuardianID), g.Ability(GroveGuardianGroveID)
	i := grove.EffectIndex(coac.EffectPersistentAreaAura, coac.AuraPeriodicDamage)

	config := g.SpellConfig(grove)
	config.Flags |= core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.DamageMultiplier = grove.DamageMultiplier(true)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		damage := grove.Roll(sim, i) + groveGuardianScaling*spell.MeleeAttackPower()
		for _, enemy := range enemies(sim, target, 0) {
			spell.CalcAndDealPeriodicDamage(sim, enemy, damage, spell.OutcomeAlwaysHit)
		}
	}
	g.GroveGuardianGrove = g.RegisterSpell(config)

	config = g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		core.StartDelayedAction(sim, core.DelayedActionOptions{
			DoAt: sim.CurrentTime + groveGuardianLasts,
			OnAction: func(sim *core.Simulation) {
				g.GroveGuardianGrove.Cast(sim, target)
			},
		})
	}
	g.GroveGuardian = g.RegisterSpell(config)
}

// Ancient of War: off the GCD's 150 sec cooldown, she turns into an Ancient of War for 20 sec. The
// party, her included, gets 20% crit (AuraModCritPct), and Hammer of Life's share is 30% higher:
// effect 1's flat modifier of Hammer of Life's value, which primalist_ancient_war_metadata makes a
// percent (20% to 26%, the conformance scenario). The 30% slower movement isn't played.
func (g *Grovekeeper) registerAncientOfWar() {
	if !g.Coac.Learned(AncientOfWarID) {
		return
	}
	a := g.Ability(AncientOfWarID)
	var crit float64
	for _, e := range a.Effects() {
		switch e.Aura {
		case coac.AuraModCritPct: // A party area aura (35), not one on her alone.
			crit = float64(e.Value()) * core.CritRatingPerCritChance
		case coac.AuraAddFlatModifier:
			g.ancientOfWarHammer = 1 + float64(e.Value())/100
		}
	}

	g.AncientOfWarAura = g.RegisterAura(core.Aura{
		Label:    "Ancient of War",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			g.AddStatsDynamic(sim, stats.Stats{stats.MeleeCrit: crit, stats.SpellCrit: crit})
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			g.AddStatsDynamic(sim, stats.Stats{stats.MeleeCrit: -crit, stats.SpellCrit: -crit})
		},
	})

	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		g.AncientOfWarAura.Activate(sim)
	}
	g.AncientOfWar = g.RegisterSpell(config)
}

// hammerOfLifeShare is the part of a hit Hammer of Life deals again: more in Ancient of War.
func (g *Grovekeeper) hammerOfLifeShare(share float64) float64 {
	if g.AncientOfWarAura != nil && g.AncientOfWarAura.IsActive() {
		return share * g.ancientOfWarHammer
	}
	return share
}

// Running on Instinct: Primal Rush heals up to 5 allies it passes through (301203), and each one
// gives her Running on Instinct (572029): 5% more Wildclaw and Seismic damage for 20 sec. The
// tooltip says it stacks to 5, but the 12/5 dummy log has no stack past the first, even when Rush
// passed through 5 Spirits of Life: the sim gives one stack a Rush, which assumes allies in its
// path. It takes Wildclaw's main hand, Seismic Spike, Seismic Wave and Seismic Crash's ticks (the
// conformance scenario's spells; Seismic Tremor and Seismic Smash aren't in the sim).
func (g *Grovekeeper) registerRunningOnInstinct() {
	if !g.Coac.Learned(RunningOnInstinctID) || g.PrimalRush == nil {
		return
	}
	var affected []*core.Spell
	for _, s := range []*core.Spell{g.Wildclaw, g.SeismicSpike, g.SeismicWave, g.SeismicCrash} {
		if s != nil {
			affected = append(affected, s)
		}
	}
	mul := 1 + runningOnInstinctPct/100.0
	g.RunningOnInstinct = g.RegisterAura(core.Aura{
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
	g.passive(core.Aura{
		Label: "Running on Instinct Talent",
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if spell == g.PrimalRush {
				g.RunningOnInstinct.Activate(sim)
			}
		},
	})
}

// Protective Roar: 20 Rage and a GCD on a 120 sec cooldown, and 10% maximum health for the party
// for 12 sec, which the sim doesn't play.
func (g *Grovekeeper) registerProtectiveRoar() {
	if !g.Coac.Learned(ProtectiveRoarID) {
		return
	}
	a := g.Ability(ProtectiveRoarID)
	rage, rageGain := g.NewRageMetrics(a.ActionID()), rageValue(a)

	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		g.AddRage(sim, rageGain, rage)
	}
	g.ProtectiveRoar = g.RegisterSpell(config)
}
