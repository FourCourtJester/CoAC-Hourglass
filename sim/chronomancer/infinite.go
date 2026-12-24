package chronomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Infinite: its spells and what its damage procs (AscensionChronomancerSecondary.cpp and
// AscensionChronomancerTalents.cpp).
type infinite struct {
	// Infinite Power's cut of what's left of a cooldown, 0 without it.
	cut float64

	timerend, melt     *periodic
	shard, shardStrike *core.Spell
	spike              *core.Spell
	blast, replica     *core.Spell
	incarnation        *core.Spell

	shardStacks   *core.Aura
	chronological *core.Aura
	paradox       *core.Aura
	gift          *core.Aura
	eternity      *core.Aura
	orbs          *core.Aura
	incarnate     *core.Aura
	fusion        *core.Aura
	// Aeon Rend is striking again.
	rending bool
	// Incarnation of Chaos's free Chromatic Shard is still to come.
	freeShard bool
	// When Shifting Chaos can splash again.
	blastReady time.Duration

	meltedMinds core.AuraArray // Mind Melt
	nothing     core.AuraArray // Time Means Nothing
	erosion     core.AuraArray // Magic Erosion
	// When the next stack of Mind Melt comes from Melt Reality, by target.
	melting []*core.PendingAction
	// How much more periodic damage the target takes for each stack of Mind Melt (End of Time).
	perMelt float64

	keeper *keeper
	loop   *loop
}

// registerInfinite registers the auras Infinite's spells read and the spells its procs cast, for the
// talents the character has.
func (c *Chronomancer) registerInfinite() {
	g := c.g
	if c.has(infinitePower) {
		c.cut = c.value(infinitePowerCut, 0) / 100
	}
	if c.has(chromaticShard) {
		c.registerShardStacks()
	}
	if c.rank(anomalySpikes2, anomalySpikes1) != 0 {
		c.registerSpike()
	}
	if c.has(shiftingChaos) {
		c.blast = c.copySpell(shiftingChaosBlast)
	}
	if c.has(hourglassOfEternity) {
		c.eternity = c.hasteBuff("Hourglass of Eternity", hourglassHaste, c.value(hourglassHaste, 0), false)
	}
	if c.has(giftOfTheTimeways) {
		c.gift = c.buff("Gift of the Timeways", giftHaste)
	}
	if c.has(nullOrbsTalent) {
		c.orbs = c.buff("Null Orbs", nullOrbs)
	}
	if c.has(chaosFusion) {
		c.fusion = c.buff("Chaos Fusion", chaosFusionBuff)
	}
	if c.has(paradoxTalent) {
		c.registerParadox()
	}
	if c.has(chronological) {
		c.registerChronological()
	}
	if c.has(timeMeansNothing) {
		taken := 1 + c.value(timeMeansNothingHit, 0)/100
		c.nothing = c.targetAuras("Time Means Nothing", timeMeansNothingHit, func(t *core.Unit, aura *core.Aura) {
			aura.OnGain = func(*core.Aura, *core.Simulation) { magicTaken(t, taken) }
			aura.OnExpire = func(*core.Aura, *core.Simulation) { magicTaken(t, 1/taken) }
		})
	}
	if c.has(magicErosionTalent) {
		hit := c.value(magicErosion, 0) * core.SpellHitRatingPerHitChance
		c.erosion = c.targetAuras("Magic Erosion", magicErosion, func(t *core.Unit, aura *core.Aura) {
			aura.OnGain = func(*core.Aura, *core.Simulation) { t.PseudoStats.BonusSpellHitRatingTaken += hit }
			aura.OnExpire = func(*core.Aura, *core.Simulation) { t.PseudoStats.BonusSpellHitRatingTaken -= hit }
		})
	}
	if c.has(mindMeltTalent) {
		// Without the talent, Melt Reality's Mind Melt lasts no time at all.
		c.perMelt = c.value(mindMelt, 0) / 100
		c.meltedMinds = c.targetAuras("Mind Melt", mindMelt, func(*core.Unit, *core.Aura) {})
	}
	c.melting = make([]*core.PendingAction, len(g.Env.AllUnits))
	if c.has(infiniteKeeper) {
		c.registerKeeper()
	}
}

func (c *Chronomancer) resetInfinite() {
	c.freeShard = false
	c.blastReady = 0
	clear(c.melting)
	if c.keeper != nil {
		c.keeper.reset()
	}
	if c.loop != nil {
		c.loop.shots = nil
		c.loop.ready = 0
	}
}

// magicTaken multiplies the damage of every school of magic the target takes.
func magicTaken(t *core.Unit, mult float64) {
	for i := stats.SchoolIndexArcane; i <= stats.SchoolIndexShadow; i++ {
		if i != stats.SchoolIndexPhysical {
			t.PseudoStats.SchoolDamageTakenMultiplier[i] *= mult
		}
	}
}

// dealPeriodic deals a tick, raised by the target's stacks of Mind Melt with End of Time. What the tick
// procs isn't raised.
func (c *Chronomancer) dealPeriodic(sim *core.Simulation, spell *core.Spell, target *core.Unit, calc func() *core.SpellResult) {
	mult := 1.0
	if c.meltedMinds != nil {
		mult += c.perMelt * float64(c.meltedMinds.Get(target).GetStacks())
	}
	table := c.g.AttackTables[target.UnitIndex]
	table.DamageTakenMultiplier *= mult
	result := calc()
	table.DamageTakenMultiplier /= mult
	spell.DealPeriodicDamage(sim, result)
}

// empower is Infinite Power: casting a damage spell takes a tenth off what's left of Timerend's,
// Chromatic Shard's and Melt Reality's cooldowns, its own fresh one too.
func (c *Chronomancer) empower(sim *core.Simulation) {
	if c.cut == 0 {
		return
	}
	for _, spell := range []*core.Spell{c.timerend.cast(), c.shard, c.melt.cast()} {
		cooldowns(sim, spell, func(left time.Duration) time.Duration { return time.Duration(float64(left) * (1 - c.cut)) })
	}
}

// cast is the spell that applies the damage over time, nil for none.
func (p *periodic) cast() *core.Spell {
	if p == nil {
		return nil
	}
	return p.spell
}

// registerTimerend is Timerend: haste gives it more ticks, not a shorter debuff.
func (c *Chronomancer) registerTimerend(a *coac.Ability) {
	c.timerend = c.newPeriodic(a)
	c.timerend.steady()
	config := c.hitSpell(a, a)
	config.Dot = c.timerend.dot(nil)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.castDamaging(sim)
		if c.lands(sim, target, spell) {
			c.timerend.apply(sim, target)
		}
	}
	c.timerend.spell = c.g.RegisterSpell(config)
}

// registerMeltReality is Melt Reality: haste gives it more ticks, not a shorter debuff. It has no
// cooldown with Chaos Fusion, and deals more while Incarnation of Chaos is up with Chaotic Time.
func (c *Chronomancer) registerMeltReality(a *coac.Ability) {
	c.melt = c.newPeriodic(a)
	c.melt.steady()
	c.replica = c.copySpell(meltCopy)
	incarnate := 1.0
	if c.has(chaoticTime) {
		incarnate += c.value(chaoticTime, 0) / 100
	}
	config := c.hitSpell(a, a)
	config.Dot = c.melt.dot(func() float64 {
		if up(c.incarnate) {
			return incarnate
		}
		return 1
	})
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if up(c.fusion) {
			resetCooldown(sim, spell)
		}
		c.castDamaging(sim)
		if !c.lands(sim, target, spell) {
			return
		}
		c.melt.apply(sim, target)
		if c.meltedMinds != nil {
			c.meltMind(sim, target)
		}
		// What the cast brings the character itself.
		if c.paradox != nil {
			c.paradox.Activate(sim)
		}
		if c.gift != nil {
			c.gift.Activate(sim)
		}
	}
	c.melt.spell = c.g.RegisterSpell(config)
}

// meltMind has the target's Melt Reality add a stack of Mind Melt at its unhasted pace, from a full
// period after it's applied, again or for the first time.
func (c *Chronomancer) meltMind(sim *core.Simulation, target *core.Unit) {
	if next := c.melting[target.UnitIndex]; next != nil {
		next.Cancel(sim)
	}
	ends := c.melt.on[target.UnitIndex].ends
	var add func(*core.Simulation)
	add = func(sim *core.Simulation) {
		stack(sim, c.meltedMinds.Get(target))
		c.melting[target.UnitIndex] = nil
		if sim.CurrentTime+c.melt.period <= ends {
			c.melting[target.UnitIndex] = scheduled(sim, c.melt.period, add)
		}
	}
	c.melting[target.UnitIndex] = scheduled(sim, c.melt.period, add)
}

// registerParadox is Paradox: the next Unmake is instant and free.
func (c *Chronomancer) registerParadox() {
	c.paradox = c.buff("Paradox", paradox)
	var cast, cost float64
	c.paradox.ApplyOnGain(func(*core.Aura, *core.Simulation) {
		cast, cost = c.unmake.CastTimeMultiplier, c.unmake.CostMultiplier
		c.unmake.CastTimeMultiplier, c.unmake.CostMultiplier = 0, 0
	})
	c.paradox.ApplyOnExpire(func(*core.Aura, *core.Simulation) {
		c.unmake.CastTimeMultiplier, c.unmake.CostMultiplier = cast, cost
	})
}

// registerChronological is Chronological: every 20 sec, the next Discordance within 10 sec is
// instant.
func (c *Chronomancer) registerChronological() {
	c.chronological = c.buff("Chronological", chronologicalBuff)
	c.chronological.ApplyOnGain(func(*core.Aura, *core.Simulation) { c.discordance.CastTimeMultiplier = 0 })
	c.chronological.ApplyOnExpire(func(*core.Aura, *core.Simulation) { c.discordance.CastTimeMultiplier = 1 })
	period := time.Duration(c.spells.Spell(chronological).Effects()[0].Amplitude) * time.Millisecond
	core.MakePermanent(c.g.RegisterAura(core.Aura{
		Label: "Chronological (talent)",
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period:   period,
				OnAction: func(sim *core.Simulation) { c.chronological.Activate(sim) },
			})
		},
	}))
}

// infiniteProcs are what damage procs with Infinite's talents. A triggered hit, one the character
// didn't cast itself, procs only what the server's spell_proc rows let it.
func (c *Chronomancer) infiniteProcs(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64, crit, isPeriodic bool) {
	if isPeriodic {
		c.replicate(sim, target, amount)
		c.periodicProcs(sim, target, crit)
	}
	// An Anomaly Spike counts as one the character cast (SPELL_ATTR3_NOT_A_PROC).
	isCast := spell == c.spike || !spell.ProcMask.Matches(core.ProcMaskSuppressedProc)
	if c.loop != nil && c.loop.can(sim) && up(c.incarnate) && (isPeriodic || isCast) && sim.Proc(c.chance(pureChaos), "Pure Chaos") {
		c.startLoop(sim, target)
	}
	switch spell {
	case c.spike:
		if c.shardStacks != nil {
			stack(sim, c.shardStacks)
		}
	case c.shard, c.shardStrike:
		// Time Loop's shards and Aeon Rend's count too (spell_proc 572357's TRIGGERED_CAN_PROC, since live-2026-12-22).
		if c.nothing != nil {
			c.nothing.Get(target).Activate(sim)
		}
	default:
		return
	}
	// Once a second at most, for Chromatic Shard and Anomaly Spike together.
	if c.blast != nil && amount > 0 && sim.CurrentTime >= c.blastReady {
		c.blastReady = sim.CurrentTime + blastEvery
		resolvedHit(sim, c.blast, amount*c.value(shiftingChaos, 0)/100, c.enemies(target, c.spells.Spell(shiftingChaosBlast).MaxAffectedTargets)...)
	}
}

// periodicProcs are what periodic damage procs.
func (c *Chronomancer) periodicProcs(sim *core.Simulation, target *core.Unit, crit bool) {
	if c.spike != nil && sim.Proc(c.chance(c.rank(anomalySpikes2, anomalySpikes1)), "Anomaly Spikes") {
		c.spike.Cast(sim, target)
	}
	if c.eternity != nil && sim.Proc(c.chance(hourglassOfEternity), "Hourglass of Eternity") {
		c.eternity.Activate(sim)
	}
	if c.orbs != nil && crit && sim.Proc(c.chance(nullOrbsTalent), "Null Orbs") {
		c.orbs.Activate(sim)
	}
	if c.has(chaoticTime) {
		cut := time.Duration(-c.value(chaoticTimeCut, 0)) * time.Millisecond
		cooldowns(sim, c.incarnation, func(left time.Duration) time.Duration { return left - cut })
	}
}

// replicate is Melt Reality's other effect: a share of the periodic damage its target takes from the
// character, dealt to the enemies near it.
func (c *Chronomancer) replicate(sim *core.Simulation, target *core.Unit, amount float64) {
	if c.melt == nil || !c.melt.spell.Dot(target).IsActive() {
		return
	}
	others := c.enemies(target, c.spells.Spell(meltCopy).MaxAffectedTargets)[1:]
	if len(others) == 0 {
		return
	}
	// Not its modified value: Chaotic Time's modifier names the copy in the spell data, which the server
	// moves to Incarnation of Chaos (ApplyChaoticTimeMaskContract).
	share := float64(c.spells.Spell(meltCopyShare).Effects()[0].Value())
	if up(c.incarnate) && c.has(chaoticTime) {
		share += c.value(chaoticTime, 1)
	}
	resolvedHit(sim, c.replica, amount*share/100, others...)
}
