package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The rest of the Primalist's talents and the Grovekeeper's: the ones the saved builds don't take.
// Each is built only for a character that learns it.
const (
	PrimalFuryID         = 504193
	RageRollingID        = 561191
	RageRollingRageID    = 521230 // 50 Rage.
	RockBarrierID        = 503630
	RockBarrierGeodeID   = 804002 // The Geode each charge of the barrier launches.
	BramblepatchID       = 806415
	BramblepatchGroundID = 807120 // Her own patch's aura: Grove Tender's cooldown cut.
	KeeperOfTheGroveID   = 706137
	GroveTenderID        = 706148
	PrimalTotemID        = 504229
	PrimalTotemAuraID    = 806694 // The totem's aura: 20% primary stats.
	AncientOfLoreID      = 805105
	WildheartID          = 803980
	WildheartRecoveryID  = 810040 // A share of the missing health, mana and Rage, every 3 sec.
	ThornsID             = 504732
	ThornsDotID          = 504784
	FlourishingGrowthID  = 805442
	PrimalAwakeningID    = 807560
	DreamslipID          = 805867

	// Rock Barrier's charges. Masterwork's data has no charges; the tooltip says 2 charges and a
	// 20 sec recharge.
	rockBarrierCharges  = 2
	rockBarrierRecharge = 20 * time.Second

	spellAttr3NotAProc = 0x10000
)

type untaken struct {
	RockBarrier       *core.Spell
	RockBarrierAura   *core.Aura
	RockBarrierGeode  *core.Spell
	Bramblepatch      *core.Spell
	BramblepatchAura  *core.Aura
	PrimalTotem       *core.Spell
	PrimalTotemAura   *core.Aura
	AncientOfLore     *core.Spell
	AncientOfLoreAura *core.Aura
	Wildheart         *core.Spell
	ThornsDot         *core.Spell
	FlourishingGrowth *core.Spell
	PrimalAwakening   *core.Spell
	Dreamslip         *core.Spell
}

func (p *Primalist) registerUntaken() {
	p.Dreamslip = p.registerCostOnly(DreamslipID)
	p.registerPrimalFury()
	p.registerRageRolling()
	p.registerRockBarrier()
	p.registerBramblepatch()
	p.registerPrimalTotem()
	p.registerAncientOfLore()
	p.registerWildheart()
	p.registerThorns()
	p.registerFlourishingGrowth()
	p.registerPrimalAwakening()
}

// Primal Fury: 4 Rage every 5 sec (a PERIODIC_ENERGIZE of Rage, in tenths), from the start.
func (p *Primalist) registerPrimalFury() {
	if !p.Coac.Learned(PrimalFuryID) {
		return
	}
	_, data := coac.SimData()
	var rage float64
	var period time.Duration
	for _, e := range data.Spell(PrimalFuryID).Effects() {
		if e.Aura == coac.AuraPeriodicEnergize && e.Misc == 1 {
			rage, period = float64(e.Value())/10, time.Duration(e.Amplitude)*time.Millisecond
		}
	}
	if rage <= 0 || period <= 0 {
		return
	}
	metrics := p.NewRageMetrics(core.ActionID{SpellID: PrimalFuryID})
	p.RegisterResetEffect(func(sim *core.Simulation) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: period,
			OnAction: func(sim *core.Simulation) {
				p.AddRage(sim, rage, metrics)
			},
		})
	})
}

// Rage Rolling: a cast of Boulder Dash (its row's family mask, on the cast) gives 50 Rage (521230).
func (p *Primalist) registerRageRolling() {
	if !p.Coac.Learned(RageRollingID) {
		return
	}
	proc := p.talentProc(RageRollingID)
	gain := p.Ability(RageRollingRageID)
	metrics, rage := p.NewRageMetrics(gain.ActionID()), rageValue(gain)
	p.passive(core.Aura{
		Label:    "Rage Rolling",
		ActionID: core.ActionID{SpellID: RageRollingID},
		OnCastComplete: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell) {
			if proc.takes(spell) && proc.roll(sim, "Rage Rolling") {
				p.AddRage(sim, rage, metrics)
			}
		},
	})
}

// registerGeode builds the Geode (804002) that Rock Barrier, Mountain Avatar's talents and Primal Shaman's Mask launch, once.
func (p *Primalist) registerGeode() {
	if p.RockBarrierGeode != nil {
		return
	}
	geode := p.Ability(RockBarrierGeodeID)
	geodeRage := p.NewRageMetrics(core.ActionID{SpellID: RockBarrierGeodeID})
	rage := geode.Value(1) / 10

	config := p.SpellConfig(geode)
	config.Flags = core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.ManaCost = core.ManaCostOptions{}
	if geode.AttributesEx3&spellAttr3NotAProc == 0 {
		config.ProcMask |= core.ProcMaskSuppressedProc
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if spell.CalcAndDealDamage(sim, target, geode.Damage(sim, spell, 0, false), spell.OutcomeMagicHitAndCrit).Landed() {
			p.AddRage(sim, rage, geodeRage)
		}
	}
	p.RockBarrierGeode = p.RegisterSpell(config)
}

// Rock Barrier: 15% of base mana and a 1.5 sec GCD for 10 sec of armor, 100 plus 3 times her
// Stamina (primalist_barrier_scaling), that lasts 10 hits. Each hit she takes while it's up (any
// damage) uses a charge and launches a Geode (804002) at the attacker: Physical damage of the magic
// class (+34.9% of spell power, +8.5% of attack power) and 5 Rage (804099, effect 1's value in
// tenths). It's NOT_A_PROC, so it procs the talents as her own spells do. The spell has 2 charges
// and a 20 sec recharge (the tooltip; the sim counts them itself). The Geodes need an enemy that
// attacks her: the target dummy doesn't.
func (p *Primalist) registerRockBarrier() {
	if !p.Coac.Learned(RockBarrierID) {
		return
	}
	a := p.Ability(RockBarrierID)
	p.registerGeode()

	var armorBase float64
	for _, e := range a.Effects() {
		if e.Aura == coac.AuraModResistance && e.Misc&1 != 0 {
			armorBase = a.Value(e.Index)
		}
	}
	hits := max(1, a.ProcCharges)
	var armor float64
	p.RockBarrierAura = p.RegisterAura(core.Aura{
		Label:     "Rock Barrier",
		ActionID:  a.ActionID(),
		Duration:  time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond,
		MaxStacks: int32(hits),
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			aura.SetStacks(sim, int32(hits))
			armor = armorBase + 3*p.GetStat(stats.Stamina)
			p.AddStatsDynamic(sim, stats.Stats{stats.Armor: armor})
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			p.AddStatsDynamic(sim, stats.Stats{stats.Armor: -armor})
		},
		OnSpellHitTaken: func(aura *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage <= 0 || spell.Unit == &p.Unit {
				return
			}
			p.RockBarrierGeode.Cast(sim, spell.Unit)
			aura.RemoveStack(sim)
			if aura.GetStacks() == 0 {
				aura.Deactivate(sim)
			}
		},
	})

	charges, rechargeAt := rockBarrierCharges, time.Duration(0)
	refresh := func(sim *core.Simulation) {
		for charges < rockBarrierCharges && sim.CurrentTime >= rechargeAt {
			charges++
			rechargeAt += rockBarrierRecharge
		}
	}
	p.RegisterResetEffect(func(*core.Simulation) {
		charges, rechargeAt = rockBarrierCharges, 0
	})

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = func(sim *core.Simulation, _ *core.Unit) bool {
		refresh(sim)
		return charges > 0
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		refresh(sim)
		if charges == rockBarrierCharges {
			rechargeAt = sim.CurrentTime + rockBarrierRecharge
		}
		charges--
		p.recastBarrier = true
		p.RockBarrierAura.Deactivate(sim)
		p.recastBarrier = false
		p.RockBarrierAura.Activate(sim)
	}
	p.RockBarrier = p.RegisterSpell(config)
}

// Bramblepatch: 50 mana and 18% of base mana, off the GCD, on a 120 sec cooldown (90 with Keeper of
// the Grove's modifier) for a patch that lasts 12 sec (24 with Grove Tender's). It does no damage.
// With Grove Tender, her own patch (807120, which the server lets supply Grove Tender's cooldown
// modifier only to its caster) cuts the cooldowns of her Seismic spells by 80% (807120 effect 1's
// value, Grove Tender's family mask with the server's added Seismic Crash flag): the cooldowns
// they start while it's up. The sim assumes she stays in it.
func (p *Primalist) registerBramblepatch() {
	if !p.Coac.Learned(BramblepatchID) {
		return
	}
	a := p.Ability(BramblepatchID)
	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		if p.BramblepatchAura != nil {
			p.BramblepatchAura.Activate(sim)
		}
	}
	p.Bramblepatch = p.RegisterSpell(config)

	if !p.Coac.Learned(GroveTenderID) {
		return
	}
	_, data := coac.SimData()
	tender := data.Spell(GroveTenderID)
	var family int
	var mask [3]uint32
	for _, e := range tender.Effects() {
		if e.Aura == coac.AuraAddPctModifier && e.Misc == coac.SpellModCooldown {
			family, mask = tender.SpellFamilyName, e.ClassMask
		}
	}
	ground := p.Ability(BramblepatchGroundID)
	var pct float64
	for _, e := range ground.Effects() {
		if e.Aura == coac.AuraAddFlatModifier && e.Value() < 0 {
			pct = float64(e.Value())
		}
	}
	if mask == ([3]uint32{}) || pct == 0 {
		return
	}
	mult := max(0, 1+pct/100)
	type saved struct {
		cd       *core.Cooldown
		duration time.Duration
	}
	var cooldowns []*core.Cooldown
	var held []saved

	p.BramblepatchAura = p.RegisterAura(core.Aura{
		Label:    "Bramblepatch",
		ActionID: ground.ActionID(),
		Duration: time.Duration(ground.Mods.Apply(coac.SpellModDuration, float64(ground.DurationMs()))) * time.Millisecond,
		// After every spell is built.
		OnInit: func(_ *core.Aura, _ *core.Simulation) {
			for _, spell := range p.Spellbook {
				s := data.Spell(int(spell.ActionID.SpellID))
				if s == nil || !s.Affects(family, mask) {
					continue
				}
				for _, cd := range []*core.Cooldown{&spell.CD, &spell.SharedCD} {
					if cd.Timer != nil && cd.Duration > 0 {
						cooldowns = append(cooldowns, cd)
					}
				}
			}
		},
		OnGain: func(_ *core.Aura, _ *core.Simulation) {
			held = held[:0]
			for _, cd := range cooldowns {
				held = append(held, saved{cd, cd.Duration})
				cd.Duration = time.Duration(float64(cd.Duration) * mult)
			}
		},
		OnExpire: func(_ *core.Aura, _ *core.Simulation) {
			for _, h := range held {
				h.cd.Duration = h.duration
			}
		},
	})
}

// statsAura is an aura that multiplies her Strength, Agility, Stamina, Intellect and Spirit by
// 1+pct/100 (MOD_TOTAL_STAT_PERCENTAGE, misc -1: all stats), with onGain and onExpire as well.
func (p *Primalist) statsAura(aura core.Aura, pct float64) *core.Aura {
	var deps []*stats.StatDependency
	for _, s := range []stats.Stat{stats.Strength, stats.Agility, stats.Stamina, stats.Intellect, stats.Spirit} {
		deps = append(deps, p.NewDynamicMultiplyStat(s, 1+pct/100))
	}
	onGain, onExpire := aura.OnGain, aura.OnExpire
	aura.OnGain = func(a *core.Aura, sim *core.Simulation) {
		for _, d := range deps {
			p.EnableDynamicStatDep(sim, d)
		}
		if onGain != nil {
			onGain(a, sim)
		}
	}
	aura.OnExpire = func(a *core.Aura, sim *core.Simulation) {
		for _, d := range deps {
			p.DisableDynamicStatDep(sim, d)
		}
		if onExpire != nil {
			onExpire(a, sim)
		}
	}
	return p.RegisterAura(aura)
}

// Primal Totem: 20 Rage, off the GCD, on a 600 sec cooldown, for a totem that gives the party 20%
// more primary stats for 15 sec (806694's aura). The sim assumes she stays in its 40 yards.
func (p *Primalist) registerPrimalTotem() {
	if !p.Coac.Learned(PrimalTotemID) {
		return
	}
	a := p.Ability(PrimalTotemID)
	_, data := coac.SimData()
	p.PrimalTotemAura = p.statsAura(core.Aura{
		Label:    "Primal Totem",
		ActionID: core.ActionID{SpellID: PrimalTotemAuraID},
		Duration: time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond,
	}, auraValue(data.Spell(PrimalTotemAuraID), coac.AuraModTotalStatPercentage))

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		p.PrimalTotemAura.Activate(sim)
	}
	p.PrimalTotem = p.RegisterSpell(config)
}

// costRatios are the spells whose cost a MOD_POWER_COST_SCHOOL_PCT of pct (on every school) changes,
// and what their cost multipliers are multiplied by: the server adds the auras' percents up by the
// spell's first school.
func (p *Primalist) costRatios(pct float64) ([]*core.Spell, []float64) {
	_, data := coac.SimData()
	var spells []*core.Spell
	var ratios []float64
	for _, spell := range p.Spellbook {
		s := data.Spell(int(spell.ActionID.SpellID))
		if spell.Cost == nil || s == nil {
			continue
		}
		base := p.CostMultiplier(s.SchoolMask)
		spells = append(spells, spell)
		ratios = append(ratios, max(0, base+pct/100)/base)
	}
	return spells, ratios
}

// Ancient of Lore: a 1.25 sec GCD on a 150 sec cooldown to turn into an Ancient of Lore for 20 sec:
// 20% more stats (effect 1), and her party's costs, hers included, 30% lower (effect 0's party
// aura). The 30% slower movement isn't played.
func (p *Primalist) registerAncientOfLore() {
	if !p.Coac.Learned(AncientOfLoreID) {
		return
	}
	a := p.Ability(AncientOfLoreID)
	var cost, stat float64
	for _, e := range a.Effects() {
		switch e.Aura {
		case coac.AuraModPowerCostSchoolPct:
			cost = float64(e.Value())
		case coac.AuraModTotalStatPercentage:
			stat = float64(e.Value())
		}
	}
	var costed []*core.Spell
	var ratios []float64
	p.AncientOfLoreAura = p.statsAura(core.Aura{
		Label:    "Ancient of Lore",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond,
		OnInit: func(_ *core.Aura, _ *core.Simulation) {
			if cost != 0 {
				costed, ratios = p.costRatios(cost)
			}
		},
		OnGain: func(_ *core.Aura, _ *core.Simulation) {
			for i, spell := range costed {
				spell.CostMultiplier *= ratios[i]
			}
		},
		OnExpire: func(_ *core.Aura, _ *core.Simulation) {
			for i, spell := range costed {
				spell.CostMultiplier /= ratios[i]
			}
		},
	}, stat)

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		p.AncientOfLoreAura.Activate(sim)
	}
	p.AncientOfLore = p.RegisterSpell(config)
}

// restoreMissing gives her manaPct of her missing mana and ragePct of her missing Rage, each
// rounded down as the server does (it counts Rage in tenths).
func (p *Primalist) restoreMissing(sim *core.Simulation, manaPct, ragePct float64, mana, rage *core.ResourceMetrics) {
	if p.HasManaBar() && manaPct > 0 {
		if gain := float64(int(p.MaxMana()-p.CurrentMana()) * int(manaPct) / 100); gain > 0 {
			p.AddMana(sim, gain, mana)
		}
	}
	if ragePct > 0 {
		if gain := float64(int((core.MaxRage-p.CurrentRage())*10)*int(ragePct)/100) / 10; gain > 0 {
			p.AddRage(sim, gain, rage)
		}
	}
}

// dealsDamage says whether a spell deals damage, itself or through the spells it triggers: the
// spells Wildheart's cut leaves alone (AscensionPrimalistWildheart.cpp's DealsDamage).
func dealsDamage(data *coac.SpellData, s *coac.Spell, visited map[int]bool) bool {
	if s == nil || visited[s.ID] {
		return false
	}
	visited[s.ID] = true
	for _, e := range s.Effects() {
		switch e.Type {
		case coac.EffectSchoolDamage, coac.EffectWeaponDamage, coac.EffectWeaponDamageNoschool,
			coac.EffectNormalizedWeaponDmg, coac.EffectWeaponPercentDamage, coac.EffectHealthLeech,
			coac.EffectPowerBurn, coac.EffectInstakill:
			return true
		}
		switch e.Aura {
		case coac.AuraPeriodicDamage, coac.AuraPeriodicDamagePercent, coac.AuraPeriodicLeech, coac.AuraPowerBurn:
			return true
		}
		if e.Trigger == 0 {
			continue
		}
		switch {
		case e.Type == coac.EffectTriggerSpell, e.Type == coac.EffectTriggerSpellWithValue,
			e.Type == coac.EffectTriggerMissile, e.Type == coac.EffectTriggerMissileSpellWithValue,
			e.Type == coac.EffectForceCast, e.Type == coac.EffectForceCastWithValue,
			e.Aura == coac.AuraPeriodicTriggerSpell, e.Aura == coac.AuraPeriodicTriggerSpellWithValue:
			if dealsDamage(data, data.Spell(e.Trigger), visited) {
				return true
			}
		}
	}
	return false
}

// Wildheart: 100 mana and 15% of base mana, off the GCD, on a 300 sec cooldown, for 15 sec. Every
// 1.5 sec, at once too, it takes 5% of the time left off the cooldowns of her spells that deal no
// damage, itself or through the spells they trigger (the server's aura script: every spell on
// cooldown but Wildheart). Every 3 sec, at once too, it gives her 5% of her missing mana and Rage
// (810040, the server's spell_ascension_wildheart_recovery); the health isn't played. A cooldown
// a damaging spell shares isn't cut.
func (p *Primalist) registerWildheart() {
	if !p.Coac.Learned(WildheartID) {
		return
	}
	a := p.Ability(WildheartID)
	_, data := coac.SimData()
	var cutPct, manaPct, ragePct float64
	var cutAt, restoreAt int
	cutAt, restoreAt = -1, -1
	for _, e := range a.Effects() {
		if e.Aura != coac.AuraPeriodicTriggerSpell {
			continue
		}
		if e.Trigger == WildheartRecoveryID {
			restoreAt = e.Index
			for _, r := range data.Spell(WildheartRecoveryID).Effects() {
				if r.Type != coac.EffectEnergizePct {
					continue
				}
				switch r.Misc {
				case 0:
					manaPct = float64(r.Value())
				case 1:
					ragePct = float64(r.Value())
				}
			}
		} else {
			cutAt = e.Index
			cutPct = float64(max(0, min(e.Value(), 100))) / 100
		}
	}
	manaMetrics := p.NewManaMetrics(core.ActionID{SpellID: WildheartRecoveryID})
	rageMetrics := p.NewRageMetrics(core.ActionID{SpellID: WildheartRecoveryID})

	var timers []*core.Timer
	built := false
	buildTimers := func(self *core.Spell) {
		built = true
		damaging := map[*core.Timer]bool{}
		var cut []*core.Timer
		for _, spell := range p.Spellbook {
			s := data.Spell(int(spell.ActionID.SpellID))
			if s == nil {
				continue
			}
			deals := dealsDamage(data, s, map[int]bool{})
			for _, t := range []*core.Timer{spell.CD.Timer, spell.SharedCD.Timer} {
				if t == nil {
					continue
				}
				if deals {
					damaging[t] = true
				} else if spell != self {
					cut = append(cut, t)
				}
			}
		}
		seen := map[*core.Timer]bool{}
		for _, t := range cut {
			if !damaging[t] && !seen[t] && t != self.CD.Timer {
				seen[t] = true
				timers = append(timers, t)
			}
		}
	}

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		if !built {
			buildTimers(spell)
		}
		if cutAt >= 0 && cutPct > 0 {
			n, period, atApply := a.Ticks(cutAt)
			if atApply {
				n++
			}
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:          period,
				NumTicks:        int(n),
				TickImmediately: atApply,
				OnAction: func(sim *core.Simulation) {
					for _, t := range timers {
						if left := t.ReadyAt() - sim.CurrentTime; left > 0 {
							t.Set(t.ReadyAt() - time.Duration(float64(left)*cutPct))
						}
					}
				},
			})
		}
		if restoreAt >= 0 {
			n, period, atApply := a.Ticks(restoreAt)
			if atApply {
				n++
			}
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:          period,
				NumTicks:        int(n),
				TickImmediately: atApply,
				OnAction: func(sim *core.Simulation) {
					p.restoreMissing(sim, manaPct, ragePct, manaMetrics, rageMetrics)
				},
			})
		}
	}
	p.Wildheart = p.RegisterSpell(config)
}

// Thorns: Physical damage she deals or takes (direct or periodic, a hit or a crit, triggered
// spells included) has a 10% chance to put Thorns (504784) on the enemy: 44 Nature damage every
// sec for 6 sec, refreshed by another proc. Its root, which the server's 40% proc on direct damage
// taken can end, isn't played: the sim assumes the boss can't be rooted, so the damage runs on.
func (p *Primalist) registerThorns() {
	if !p.Coac.Learned(ThornsID) {
		return
	}
	proc := p.talentProc(ThornsID)
	a := p.Ability(ThornsDotID)
	i := a.EffectIndex(coac.EffectApplyAura, coac.AuraPeriodicDamage)
	n, period, atApply := a.Ticks(i)

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskSuppressedProc
	config.Flags = core.SpellFlagNoOnCastComplete
	config.Cast = core.CastConfig{}
	config.ManaCost = core.ManaCostOptions{}
	config.DamageMultiplier = a.DamageMultiplier(true)
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Thorns"},
		NumberOfTicks: n,
		TickLength:    period,
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			dot.Spell.CalcAndDealPeriodicDamage(sim, target, a.Damage(sim, dot.Spell, i, true), dot.OutcomeTick)
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		dot := spell.Dot(target)
		dot.Apply(sim)
		if atApply {
			dot.TickOnce(sim)
		}
	}
	p.ThornsDot = p.RegisterSpell(config)

	school := core.SpellSchoolPhysical
	if proc.row.SchoolMask != 0 && proc.row.SchoolMask&1 == 0 {
		return // Only the Physical row is built.
	}
	try := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, enemy *core.Unit) {
		if spell == p.ThornsDot || !spell.SpellSchool.Matches(school) || !result.Landed() || result.Damage <= 0 ||
			enemy == nil || enemy.Type != core.EnemyUnit || !proc.takes(spell) || !proc.roll(sim, "Thorns") {
			return
		}
		p.ThornsDot.Cast(sim, enemy)
	}
	p.passive(core.Aura{
		Label:    "Thorns Talent",
		ActionID: core.ActionID{SpellID: ThornsID},
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			try(sim, spell, result, result.Target)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			try(sim, spell, result, result.Target)
		},
		OnSpellHitTaken: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			try(sim, spell, result, spell.Unit)
		},
		OnPeriodicDamageTaken: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			try(sim, spell, result, spell.Unit)
		},
	})
}

// Flourishing Growth: 20% of base mana and a 1.25 sec GCD, on a 10 sec cooldown, for attack power
// and spell power for 20 sec (the ascension flat power auras, 344 and 345). The data gives 165 at
// level 60; the tooltip still says 95.
func (p *Primalist) registerFlourishingGrowth() {
	if !p.Coac.Learned(FlourishingGrowthID) {
		return
	}
	a := p.Ability(FlourishingGrowthID)
	var bonus stats.Stats
	for _, e := range a.Effects() {
		switch e.Aura {
		case coac.AuraAscensionModAttackPowerFlat:
			bonus[stats.AttackPower] += a.Value(e.Index)
		case coac.AuraAscensionModSpellPowerFlat:
			bonus[stats.SpellPower] += a.Value(e.Index)
		}
	}
	aura := p.NewTemporaryStatsAura("Flourishing Growth", a.ActionID(), bonus,
		time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs())))*time.Millisecond)

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		aura.Activate(sim)
	}
	p.FlourishingGrowth = p.RegisterSpell(config)
}

// Primal Awakening: 26% of base mana, off the GCD, on a 300 sec cooldown, for 30% cast speed and
// 30% melee haste for 20 sec. Worn Out (804457), which keeps it from being cast on her again for
// 5 min, lasts as long as the cooldown.
func (p *Primalist) registerPrimalAwakening() {
	if !p.Coac.Learned(PrimalAwakeningID) {
		return
	}
	a := p.Ability(PrimalAwakeningID)
	melee, cast := 1.0, 1.0
	for _, e := range a.Effects() {
		switch e.Aura {
		case coac.AuraModMeleeRangedHaste:
			melee = coac.HasteFactor(a.Value(e.Index))
		case coac.AuraModCastingSpeedNotStack:
			cast = coac.HasteFactor(a.Value(e.Index))
		}
	}
	aura := p.RegisterAura(core.Aura{
		Label:    "Primal Awakening",
		ActionID: a.ActionID(),
		Duration: time.Duration(a.Mods.Apply(coac.SpellModDuration, float64(a.DurationMs()))) * time.Millisecond,
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			p.MultiplyMeleeSpeed(sim, melee)
			p.MultiplyCastSpeed(cast)
		},
		OnExpire: func(_ *core.Aura, sim *core.Simulation) {
			p.MultiplyMeleeSpeed(sim, 1/melee)
			p.MultiplyCastSpeed(1 / cast)
		},
	})

	config := p.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		aura.Activate(sim)
	}
	p.PrimalAwakening = p.RegisterSpell(config)
}
