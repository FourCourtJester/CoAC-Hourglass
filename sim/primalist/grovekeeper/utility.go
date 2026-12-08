package grovekeeper

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The ability talents that do little or no damage of their own: they're built so a rotation can
// cast them, with their costs, cooldowns and what they do to her damage and resources. The talents'
// spell modifiers reach them as they reach any other spell (Ability's Mods).
const (
	StoneGripID             = 800145
	BoulderDashID           = 500692
	BoulderDashPulseID      = 500693
	SacredGroveID           = 800180
	SacredGroveRecoveryID   = 800179 // A share of the missing health, mana and Rage, every 2 sec.
	SacredGroveBlessingID   = 800186 // The grove's buff that triggers it.
	BearskinID              = 800094
	EarthmothersBindingID   = 805107
	PrimalConvergenceID     = 800181
	ProtectorOfTheGroveID   = 504198
	ProtectorOfTheGroveCDID = 504199 // Its cooldown cuts.
)

type utility struct {
	StoneGrip             *core.Spell
	BoulderDash           *core.Spell
	BoulderDashPulse      *core.Spell
	SacredGrove           *core.Spell
	Bearskin              *core.Spell
	EarthmothersBinding   *core.Spell
	PrimalConvergence     *core.Spell
	PrimalConvergenceAura *core.Aura
	// The Boon effects Primal Convergence can't change mid-fight.
	PrimalConvergenceUnmodeled []coac.TalentEffect
}

func (g *Grovekeeper) registerUtility() {
	g.StoneGrip = g.registerCostOnly(StoneGripID)
	g.Bearskin = g.registerCostOnly(BearskinID)
	g.EarthmothersBinding = g.registerCostOnly(EarthmothersBindingID)
	g.registerBoulderDash()
	g.registerSacredGrove()
	g.registerPrimalConvergence()
	g.registerProtectorOfTheGrove()
}

// registerCostOnly builds a talent's spell that does nothing the sim measures: Stone Grip (crowd
// control: the server takes its regeneration off and makes it a sap), Bearskin (damage taken and
// crowd control immunity) and Earthmother's Binding (a heal and a share of an ally's damage taken).
// Casting one spends its mana, GCD and cooldown.
func (g *Grovekeeper) registerCostOnly(id int) *core.Spell {
	if !g.Coac.Learned(id) {
		return nil
	}
	config := g.SpellConfig(g.Ability(id))
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(*core.Simulation, *core.Unit, *core.Spell) {}
	return g.RegisterSpell(config)
}

// Boulder Dash: she rolls for 10 sec, hitting the enemies she passes every 0.5 sec for 1 (+100% of
// spell power, +50% of attack power) Physical damage (500693, a melee spell), 21 times with the tick
// at apply. While it's up the server fails every cast she makes (primalist_boulder_cast_lock) and
// she's pacified, so the sim plays it as a channel: no casts, no auto attacks. It assumes every
// pulse reaches every enemy. The pulse isn't a proc (the server marks it NOT_A_PROC).
func (g *Grovekeeper) registerBoulderDash() {
	if !g.Coac.Learned(BoulderDashID) {
		return
	}
	a, pulse := g.Ability(BoulderDashID), g.Ability(BoulderDashPulseID)
	trigger := a.EffectIndex(coac.EffectApplyAura, coac.AuraPeriodicTriggerSpell)
	n, period, atApply := a.Ticks(trigger)

	config := g.SpellConfig(pulse)
	config.ProcMask = core.ProcMaskMeleeMHSpecial | core.ProcMaskSuppressedProc
	config.Flags = core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.CritMultiplier = g.DefaultMeleeCritMultiplier()
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, enemy := range enemies(sim, target, 0) {
			spell.CalcAndDealDamage(sim, enemy, pulse.Damage(sim, spell, 0, false), spell.OutcomeMeleeSpecialHitAndCrit)
		}
	}
	g.BoulderDashPulse = g.RegisterSpell(config)

	var target *core.Unit
	config = g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.Flags |= core.SpellFlagChanneled
	config.Dot = core.DotConfig{
		IsAOE: true,
		Aura: core.Aura{
			Label: "Boulder Dash",
			OnGain: func(_ *core.Aura, sim *core.Simulation) {
				g.AutoAttacks.CancelAutoSwing(sim)
			},
			OnExpire: func(_ *core.Aura, sim *core.Simulation) {
				g.AutoAttacks.EnableAutoSwing(sim)
			},
		},
		NumberOfTicks: n,
		TickLength:    period,
		OnTick: func(sim *core.Simulation, _ *core.Unit, _ *core.Dot) {
			g.BoulderDashPulse.Cast(sim, target)
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, t *core.Unit, spell *core.Spell) {
		target = t
		dot := spell.AOEDot()
		dot.Apply(sim)
		if atApply {
			g.BoulderDashPulse.Cast(sim, target)
		}
		g.WaitUntil(sim, dot.ExpiresAt())
	}
	g.BoulderDash = g.RegisterSpell(config)
}

// Sacred Grove: a grove for 16 sec that blesses up to 5 allies in it (800186): every 2 sec each gets
// 3% of their missing health, mana and Rage (800179, the server's
// spell_ascension_sacred_grove_recovery: the missing share, rounded down). The sim gives her the
// mana and Rage, 8 times, and assumes she stands in it. The heal and 25% healing taken aren't played.
func (g *Grovekeeper) registerSacredGrove() {
	if !g.Coac.Learned(SacredGroveID) {
		return
	}
	a := g.Ability(SacredGroveID)
	_, data := coac.SimData()
	blessing, recovery := data.Spell(SacredGroveBlessingID), data.Spell(SacredGroveRecoveryID)
	var period time.Duration
	for _, e := range blessing.Effects() {
		if e.Aura == coac.AuraPeriodicTriggerSpell {
			period = time.Duration(e.Amplitude) * time.Millisecond
		}
	}
	var manaPct, ragePct float64
	for _, e := range recovery.Effects() {
		if e.Type != coac.EffectEnergizePct {
			continue
		}
		switch e.Misc {
		case 0:
			manaPct = float64(e.Value())
		case 1:
			ragePct = float64(e.Value())
		}
	}
	ticks := int(blessing.DurationMs()) / int(period/time.Millisecond)
	manaMetrics := g.NewManaMetrics(core.ActionID{SpellID: SacredGroveRecoveryID})
	rageMetrics := g.NewRageMetrics(core.ActionID{SpellID: SacredGroveRecoveryID})

	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period:   period,
			NumTicks: ticks,
			OnAction: func(sim *core.Simulation) {
				if g.HasManaBar() {
					if mana := float64(int(g.MaxMana()-g.CurrentMana()) * int(manaPct) / 100); mana > 0 {
						g.AddMana(sim, mana, manaMetrics)
					}
				}
				// The server counts Rage in tenths.
				if rage := float64(int((core.MaxRage-g.CurrentRage())*10)*int(ragePct)/100) / 10; rage > 0 {
					g.AddRage(sim, rage, rageMetrics)
				}
			},
		})
	}
	g.SacredGrove = g.RegisterSpell(config)
}

// Primal Convergence: for 30 sec her Boons give twice as much (effect 0: 100% more to the spells of
// its class mask, the Boons; the server adds it to each Boon effect's amount,
// AscensionPrimalistBoons.cpp). The sim doubles the Boons she has up, as Masterwork applies them:
// their stats and haste, Boon of the Bear's Rage from damage and Boon of the Hawk's cost cut. A Boon
// effect it can't change is kept in PrimalConvergenceUnmodeled.
func (g *Grovekeeper) registerPrimalConvergence() {
	if !g.Coac.Learned(PrimalConvergenceID) {
		return
	}
	a := g.Ability(PrimalConvergenceID)
	boost := a.Effect(0)
	pct := a.Value(0)

	var boons []*coac.ClassBuff
	boon := map[*coac.ClassBuff]bool{}
	_, data := coac.SimData()
	for _, b := range g.Coac.ClassBuffs {
		if s := data.Spell(b.Spell); s != nil && s.Affects(a.SpellFamilyName, boost.ClassMask) {
			boons = append(boons, b)
			boon[b] = true
		}
	}
	scale := g.Coac.NewBuffScale(&g.Character, boons, pct)
	g.PrimalConvergenceUnmodeled = scale.Unmodeled

	// What the Boons' Rage from damage and cost auras gain.
	var rage float64
	costs := map[int]float64{} // School mask to the cost percent it gains.
	for _, e := range g.Coac.PassiveEffects(data) {
		if !boon[e.Buff] {
			continue
		}
		switch e.Aura {
		case coac.AuraModRageFromDamageDealt:
			rage += coac.ScaledValue(e.Value, pct) - e.Value
		case coac.AuraModPowerCostSchoolPct:
			costs[e.Misc] += coac.ScaledValue(e.Value, pct) - e.Value
		}
	}
	var costed []*core.Spell
	var ratios []float64

	g.PrimalConvergenceAura = g.RegisterAura(core.Aura{
		Label:    "Primal Convergence",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.DurationMs()) * time.Millisecond,
		// After every spell is built.
		OnInit: func(_ *core.Aura, _ *core.Simulation) {
			if len(costs) == 0 {
				return
			}
			for _, spell := range g.Spellbook {
				s := data.Spell(int(spell.ActionID.SpellID))
				if spell.Cost == nil || s == nil {
					continue
				}
				first := s.SchoolMask & -s.SchoolMask
				if first == 0 {
					first = 1
				}
				var gain float64
				for misc, v := range costs {
					if misc&first != 0 {
						gain += v
					}
				}
				if gain == 0 {
					continue
				}
				base := g.CostMultiplier(s.SchoolMask)
				costed = append(costed, spell)
				ratios = append(ratios, max(0, base+gain/100)/base)
			}
		},
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			scale.Apply(sim, true)
			g.AddRageFromDamageDealt(rage)
			for i, spell := range costed {
				spell.CostMultiplier *= ratios[i]
			}
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			scale.Apply(sim, false)
			g.AddRageFromDamageDealt(-rage)
			for i, spell := range costed {
				spell.CostMultiplier /= ratios[i]
			}
		},
	})

	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		g.PrimalConvergenceAura.Activate(sim)
	}
	g.PrimalConvergence = g.RegisterSpell(config)
}

// Protector of the Grove: her direct damage (not periodic, not Boulder Dash's pulses) takes 1 sec
// off the cooldowns of Boulder Dash, Primal Convergence and Bearskin (504199; the server uses
// effect 0's value for all three, spell_ascension_protector_of_the_grove).
func (g *Grovekeeper) registerProtectorOfTheGrove() {
	if !g.Coac.Learned(ProtectorOfTheGroveID) {
		return
	}
	proc := g.talentProc(ProtectorOfTheGroveID)
	_, data := coac.SimData()
	cuts := data.Spell(ProtectorOfTheGroveCDID).Effects()
	if len(cuts) == 0 {
		return
	}
	reduction := -time.Duration(cuts[0].Value()) * time.Millisecond
	var timers []*core.Timer
	for _, e := range cuts {
		for _, s := range []*core.Spell{g.BoulderDash, g.PrimalConvergence, g.Bearskin} {
			if s == nil || firstRankOf(s) != e.Misc {
				continue
			}
			for _, t := range []*core.Timer{s.CD.Timer, s.SharedCD.Timer} {
				if t != nil {
					timers = append(timers, t)
				}
			}
		}
	}
	if len(timers) == 0 {
		return
	}

	g.passive(core.Aura{
		Label:    "Protector of the Grove",
		ActionID: core.ActionID{SpellID: ProtectorOfTheGroveID},
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || result.Damage <= 0 || spell == g.BoulderDashPulse || !proc.takes(spell) ||
				!proc.roll(sim, "Protector of the Grove") {
				return
			}
			for _, t := range timers {
				t.Set(max(sim.CurrentTime, t.ReadyAt()-reduction))
			}
		},
	})
}
