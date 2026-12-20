package chronomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Chromatic Shard and what feeds it: Anomaly Spikes, Null Orbs, Incarnation of Chaos, Aeon Rend and
// Pure Chaos's Time Loop.

// registerShardStacks is the stack each Anomaly Spike gives: a tenth off Chromatic Shard's cast time,
// and more damage and crit chance with Unearthed Power.
func (c *Chronomancer) registerShardStacks() {
	c.shardStacks = c.buff("Chromatic Shard", shardStacks)
	faster := -c.value(shardStacks, 0) / 100
	c.shardStacks.OnStacksChange = func(_ *core.Aura, _ *core.Simulation, _, now int32) {
		c.shard.CastTimeMultiplier = max(0, 1-faster*float64(now))
	}
}

// registerSpike is Anomaly Spike.
func (c *Chronomancer) registerSpike() {
	a := c.ability(c.spells.Spell(anomalySpike))
	config := triggered(c.hitSpell(a, a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		result := spell.CalcDamage(sim, target, a.Damage(sim, spell, 0, false), spell.OutcomeMagicHitAndCrit)
		c.nullOrb(spell, target, result)
		spell.DealDamage(sim, result)
	}
	c.spike = c.g.RegisterSpell(config)
}

// nullOrb is Null Orbs: a crit deals as much more again as the spell's crit chance, at most twice.
func (c *Chronomancer) nullOrb(spell *core.Spell, target *core.Unit, result *core.SpellResult) {
	if up(c.orbs) && result.DidCrit() {
		result.Damage *= 1 + min(1, max(0, spell.SpellCritChance(target)))
	}
}

// registerChromaticShard is Chromatic Shard: the one the character casts, which spends the stacks and
// puts it on cooldown, and the one Aeon Rend and Time Loop throw, which does neither.
func (c *Chronomancer) registerChromaticShard(a *coac.Ability) {
	strike := triggered(c.hitSpell(a, a))
	strike.ActionID.Tag = 1
	strike.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.landShard(sim, spell, c.throwShard(sim, spell, a, target))
	}
	c.shardStrike = c.g.RegisterSpell(strike)

	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		// The server rolls the hit as the shard leaves, then does the rest before it lands.
		result := c.throwShard(sim, spell, a, target)
		c.castDamaging(sim)
		c.shardStacks.Deactivate(sim)
		if c.freeShard {
			c.freeShard = false
			resetCooldown(sim, spell)
		}
		c.landShard(sim, spell, result)
	}
	c.shard = c.g.RegisterSpell(config)
}

// throwShard rolls a shard's hit with the stacks that are up.
func (c *Chronomancer) throwShard(sim *core.Simulation, spell *core.Spell, a *coac.Ability, target *core.Unit) *core.SpellResult {
	var result *core.SpellResult
	stacks := float64(c.shardStacks.GetStacks())
	crit := stacks * c.value(shardStacks, 2) * core.CritRatingPerCritChance
	spell.BonusCritRating += crit
	with(spell, 1+stacks*c.value(shardStacks, 1)/100, func() {
		result = spell.CalcDamage(sim, target, a.Damage(sim, spell, 0, false), spell.OutcomeMagicHitAndCrit)
		c.nullOrb(spell, target, result)
	})
	spell.BonusCritRating -= crit
	return result
}

// landShard deals a shard's damage. One that lands can strike again with Aeon Rend, and have
// Chromatic Shard ready; its second strike can't.
func (c *Chronomancer) landShard(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
	target, landed := result.Target, result.Damage > 0
	spell.DealDamage(sim, result)
	if !landed || !c.has(aeonRend) || c.rending || !sim.Proc(c.chance(aeonRend), "Aeon Rend") {
		return
	}
	c.rending = true
	c.shardStrike.Cast(sim, target)
	c.rending = false
	resetCooldown(sim, c.shard)
}

// registerIncarnation is Incarnation of Chaos: more damage, and Chromatic Shard ready now and after
// the next one.
func (c *Chronomancer) registerIncarnation(a *coac.Ability) {
	mult := 1 + a.Value(2)/100
	c.incarnate = c.buff("Incarnation of Chaos", a.ID)
	c.incarnate.ApplyOnGain(func(*core.Aura, *core.Simulation) { c.g.PseudoStats.DamageDealtMultiplier *= mult })
	c.incarnate.ApplyOnExpire(func(*core.Aura, *core.Simulation) { c.g.PseudoStats.DamageDealtMultiplier /= mult })
	if c.has(pureChaos) && c.has(chromaticShard) {
		c.registerLoop()
	}
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		c.incarnate.Activate(sim)
		if c.fusion != nil {
			c.fusion.Activate(sim)
		}
		resetCooldown(sim, c.shard)
		c.freeShard = true
	}
	c.incarnation = c.g.RegisterSpell(config)
}

// loop is Pure Chaos's Time Loop: for 3 sec the character can cast nothing but Chromatic Shard, and
// throws one every second, the first at once.
type loop struct {
	aura   *core.Aura
	period time.Duration
	// The shards still to come.
	shots []*core.PendingAction
	// When Pure Chaos can start a loop again.
	ready time.Duration
}

// loopEvery is Pure Chaos's cooldown from the start of a loop, and blastEvery Shifting Chaos's, shared by
// Chromatic Shard and Anomaly Spike (AscensionChronomancerSecondary.cpp).
const (
	loopEvery  = 3 * time.Second
	blastEvery = time.Second
)

// can says whether Pure Chaos can start a loop now: not during one, and not within 3 sec of the last.
func (l *loop) can(sim *core.Simulation) bool {
	return !l.aura.IsActive() && sim.CurrentTime >= l.ready
}

func (c *Chronomancer) registerLoop() {
	s := c.spells.Spell(timeLoop)
	c.loop = &loop{
		aura:   c.buff("Time Loop", timeLoop),
		period: time.Duration(s.Effects()[0].Amplitude) * time.Millisecond,
	}
}

// isShard says whether the spell is the character's Chromatic Shard.
func (c *Chronomancer) isShard(id core.ActionID) bool {
	return c.spells.FirstRank(int(id.SpellID)) == chromaticShard
}

// startLoop puts the character in a Time Loop.
func (c *Chronomancer) startLoop(sim *core.Simulation, target *core.Unit) {
	c.loop.ready = sim.CurrentTime + loopEvery
	c.interruptCast(sim)
	c.loop.aura.Activate(sim)
	for _, shot := range c.loop.shots {
		shot.Cancel(sim)
	}
	c.loop.shots = c.loop.shots[:0]
	for at := time.Duration(0); at <= c.loop.aura.Duration; at += c.loop.period {
		c.loop.shots = append(c.loop.shots, scheduled(sim, at, func(sim *core.Simulation) { c.shardStrike.Cast(sim, target) }))
	}
}

// interruptCast stops the cast the character is at, unless it's a Chromatic Shard
// (chronomancer_time_loop_channel): it costs nothing and puts nothing on cooldown but the GCD.
func (c *Chronomancer) interruptCast(sim *core.Simulation) {
	hc := c.g.Hardcast
	if hc.Expires <= sim.CurrentTime || c.isShard(hc.ActionID) {
		return
	}
	c.g.Hardcast = core.Hardcast{}
	spell := c.g.GetSpell(hc.ActionID)
	if spell == nil {
		return
	}
	began := hc.Expires - spell.CurCast.CastTime
	resetCooldown(sim, spell)
	c.g.SetGCDTimer(sim, max(sim.CurrentTime, began+spell.CurCast.GCD))
}

// keeper is Infinite Keeper's vortexes. An enemy takes the ticks of one at a time, the oldest that's
// still up.
type keeper struct {
	a     *coac.Ability
	spell *core.Spell
	n     int32
	every time.Duration
	// The vortex the enemies are in, by its number, and when it ends.
	holder, opened int
	ends           time.Duration
}

func (k *keeper) reset() { k.holder, k.opened, k.ends = 0, 0, 0 }

func (c *Chronomancer) registerKeeper() {
	a := c.ability(c.spells.Spell(infiniteKeeperVortex))
	n, every, _ := a.Ticks(0)
	config := triggered(c.hitSpell(a, a))
	config.ApplyEffects = nil
	config.DamageMultiplier = a.DamageMultiplier(true)
	c.keeper = &keeper{a: a, spell: c.g.RegisterSpell(config), n: n, every: every}
}

// eruptKeeper opens a vortex on an enemy with the character's Timerend.
func (c *Chronomancer) eruptKeeper(sim *core.Simulation, target *core.Unit) {
	k := c.keeper
	if k == nil || c.timerend == nil || !c.timerend.spell.Dot(target).IsActive() {
		return
	}
	k.spell.SpellMetrics[target.UnitIndex].Casts++
	k.opened++
	self := k.opened
	ends := sim.CurrentTime + time.Duration(k.n)*k.every
	for i := int32(1); i <= k.n; i++ {
		scheduled(sim, time.Duration(i)*k.every, func(sim *core.Simulation) {
			if k.holder != self {
				if k.holder != 0 && sim.CurrentTime <= k.ends {
					return
				}
				k.holder, k.ends = self, ends
			}
			for _, t := range c.enemies(target, k.a.MaxAffectedTargets) {
				// A ground effect reads the caster at each tick.
				c.dealPeriodic(sim, k.spell, t, func() *core.SpellResult {
					return k.spell.CalcPeriodicDamage(sim, t, k.a.Damage(sim, k.spell, 0, true), k.spell.OutcomeAlwaysHit)
				})
			}
		})
	}
}
