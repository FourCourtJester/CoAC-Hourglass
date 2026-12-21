package chronomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Artificer: wand attacks that build Echo Fragments, and the Distortion and Continuum spells that
// spend them (AscensionChronomancerTime.cpp, AscensionChronomancerTalents.cpp). The fragments
// themselves are the class's custom resource (coac.Resource): what each cast gains and spends is in
// its tables.
type artificer struct {
	wandOfTime, wandStrike *core.Spell
	shatter                *core.Spell
	cannon                 *core.Spell
	core                   *core.Spell
	bonusHit               *core.Spell
	splitting              *core.Spell
	explosion              *core.Spell
	arcTicks               *periodic
	// The fragments the Decomposition and Arc Collision being cast consume.
	consumed float64

	continuums map[int]*continuum

	discoveries *core.Aura
	// The wand cast in flight found three stacks of Discovery, and its first hit strikes again.
	empowered bool

	clockedIn   *core.Aura
	shatterUp   *core.Aura
	engineered  *core.Aura
	refill      *manaOverTime
	elders      core.AuraArray
	sensitivity core.AuraArray
	threads     core.AuraArray
	// The wand attacks Crystal Cannon has still to launch at each target.
	salvos [][]*core.PendingAction

	archaeologyMana *core.ResourceMetrics
}

// continuum is one of the Continuum spells' buffs. Only one is up at a time.
type continuum struct {
	aura *core.Aura
	// How long it was put up for, which nothing extends it beyond, and when it ends.
	full time.Duration
	ends time.Duration
}

func (c *Chronomancer) registerArtificer() {
	g := c.g
	c.continuums = map[int]*continuum{}
	c.salvos = make([][]*core.PendingAction, len(g.Env.AllUnits))
	if c.has(echoFragments) {
		// The resource table's gains look for the talent's aura.
		core.MakePermanent(g.RegisterAura(core.Aura{Label: "Echo Fragments (talent)", ActionID: core.ActionID{SpellID: echoFragments}}))
	}
	if c.has(discovery) {
		c.discoveries = c.buff("Discovery", discoveryStacks)
		c.registerDiscoveryHit()
	}
	if c.has(crystalCannon) || c.has(wandMastery) {
		c.registerCrystalCannon()
	}
	if c.has(clockedInTalent) {
		c.clockedIn = c.buff("Clocked In", clockedIn)
	}
	if c.has(elderWandTalent) {
		c.elders = c.targetAuras("Elder Wand", elderWand, func(*core.Unit, *core.Aura) {})
	}
	if c.has(magicSensitivity1) {
		c.sensitivity = c.targetAuras("Magic Sensitivity", magicSensitivity, func(t *core.Unit, aura *core.Aura) {
			c.damageTaken(t, aura, c.value(magicSensitivity, 0))
		})
	}
	if c.has(threadsOfEternity) {
		c.registerThreads()
	}
	if c.has(reverseEngineer) {
		c.engineered = c.hasteBuff("Reverse Engineering", reverseHaste, c.value(reverseHaste, 0), true)
		c.refill = c.newManaOverTime(replenishment)
	}
}

func (c *Chronomancer) resetArtificer() {
	c.empowered, c.consumed = false, 0
	for i := range c.salvos {
		c.salvos[i] = nil
	}
	for _, cont := range c.continuums {
		cont.full, cont.ends = 0, 0
	}
	if c.refill != nil {
		c.refill.next = nil
	}
}

// fragments is how many Echo Fragments the character has.
func (c *Chronomancer) fragments() float64 { return float64(c.g.Resource.Stacks()) }

// wandDamage is a roll of the ranged weapon's normalized damage, with ranged attack power.
func (c *Chronomancer) wandDamage(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
	if !c.g.HasRangedWeapon() {
		return 0
	}
	return c.g.AutoAttacks.Ranged().CalculateNormalizedWeaponDamage(sim, spell.RangedAttackPower(target))
}

// wandTargets are the enemies a wand attack strikes: its target, and with Flux Emitter up, or
// Splitting Time for Crystal Cannon, the next ones (SPELLMOD_JUMP_TARGETS on spells with no jump of
// their own, so the target counts among them).
func (c *Chronomancer) wandTargets(target *core.Unit, splits bool) []*core.Unit {
	n := 0
	if c.continuumUp(fluxEmitter) {
		n += int(c.value(fluxEmitter, 0))
	}
	if splits && c.has(splittingTime) {
		n += int(c.value(splittingTime, 0))
		if !c.continuumUp(fluxEmitter) {
			n++
		}
	}
	return c.enemies(target, max(1, n))
}

// wandVolley strikes each of the targets with a wand attack: share of the weapon's damage and flat on
// top, less for each one after the first.
func (c *Chronomancer) wandVolley(sim *core.Simulation, spell *core.Spell, a *coac.Ability, targets []*core.Unit, share float64, flat func() float64) {
	mult := 1.0
	for _, t := range targets {
		with(spell, mult, func() {
			spell.CalcAndDealDamage(sim, t, c.wandDamage(sim, spell, t)*share+flat(), spell.OutcomeRangedHitAndCrit)
		})
		mult *= a.EffectDamageMultiplier[0]
	}
}

// wandOfTimeSP is what the Arcane damage on top of Wand of Time's wand attack (its effect 1) has of
// spell power: the BonusMultiplier the server gives it since live-2026-12-20.
const wandOfTimeSP = 3.0 / 3.5

// registerWandOfTime is Wand of Time. It always crits the undead and demons.
func (c *Chronomancer) registerWandOfTime(a *coac.Ability) {
	sp := wandOfTimeSP * levelPenalty(c.spells.Spell(a.ID), a.Level)
	config := c.hitSpell(a, a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.castDamaging(sim)
		c.castWand(sim)
		if c.has(timeIsACircle) {
			c.extendContinuum(sim, 0, c.value(circleExtension, 0))
		}
		sure := 0.0
		if target.MobType == proto.MobType_MobTypeUndead || target.MobType == proto.MobType_MobTypeDemon {
			sure = 1000 * core.CritRatingPerCritChance
		}
		spell.BonusCritRating += sure
		mult := 1.0
		if c.threads != nil && c.threads.Get(target).IsActive() {
			mult += c.value(threadOfEternity, 1) / 100
		}
		with(spell, mult, func() {
			c.wandVolley(sim, spell, a, c.wandTargets(target, false), 1, func() float64 {
				return a.Value(0) + a.Roll(sim, 1) + sp*spell.SpellPower()
			})
		})
		spell.BonusCritRating -= sure
	}
	c.wandOfTime = c.g.RegisterSpell(config)
}

// registerArtificersWand is Artificer's Wand: two wand attacks, as it's cast and a hasted second
// later. The cast itself can't miss.
func (c *Chronomancer) registerArtificersWand(a *coac.Ability) {
	hit := c.ability(c.spells.Spell(artificersHit))
	flat := a.Value(0)
	strike := triggered(c.hitSpell(hit, hit))
	strike.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		mult := 1.0
		if c.elders != nil {
			mult += c.value(elderWand, 0) / 100 * float64(c.elders.Get(target).GetStacks())
		}
		with(spell, mult, func() {
			spell.CalcAndDealDamage(sim, target, c.wandDamage(sim, spell, target)+flat, spell.OutcomeRangedHitAndCrit)
		})
	}
	c.wandStrike = c.g.RegisterSpell(strike)
	if c.has(splittingTime) {
		c.registerSplittingStrike()
	}

	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		c.castWand(sim)
		c.resonate(sim)
		targets := c.wandTargets(target, false)
		second := c.hasted(every)
		for _, t := range targets {
			c.wandStrike.Cast(sim, t)
		}
		scheduled(sim, second, func(sim *core.Simulation) {
			for _, t := range targets {
				c.wandStrike.Cast(sim, t)
			}
		})
	}
	cast := c.g.RegisterSpell(config)
	if c.clockedIn != nil {
		c.clockedIn.ApplyOnGain(func(*core.Aura, *core.Simulation) { cast.CastTimeMultiplier = 0 })
		c.clockedIn.ApplyOnExpire(func(*core.Aura, *core.Simulation) { cast.CastTimeMultiplier = 1 })
	}
}

// castWand is what casting Wand of Time or Artificer's Wand gives: a stack of Discovery, which gives
// mana with Archaeology. A cast with three already strikes again as it hits.
func (c *Chronomancer) castWand(sim *core.Simulation) {
	if c.discoveries == nil {
		return
	}
	c.empowered = c.discoveries.GetStacks() >= discoveryEmpowers
	stack(sim, c.discoveries)
	if c.has(archaeology) {
		c.g.AddMana(sim, c.value(discoveryStacks, 2)/100*c.g.BaseMana, c.archaeologyMana)
	}
}

// discoveryEmpowers is the stacks of Discovery that have the next wand cast strike again.
const discoveryEmpowers = 3

// registerDiscoveryHit is Discovery's strike. It's of the magic class, so the server has it swing the
// main hand weapon, not the wand, and gives it the three terms its tooltip shows.
func (c *Chronomancer) registerDiscoveryHit() {
	a := c.ability(c.spells.Spell(discoveryHit))
	c.archaeologyMana = c.g.NewManaMetrics(core.ActionID{SpellID: archaeology})
	config := triggered(c.hitSpell(a, a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		base := a.Value(0) + 0.212*spell.SpellPower() + 0.25*c.g.GetStat(stats.Spirit) + 0.1*spell.RangedAttackPower(target)
		if c.g.HasMHWeapon() {
			base += c.g.AutoAttacks.MH().CalculateNormalizedWeaponDamage(sim, spell.MeleeAttackPower())
		}
		spell.CalcAndDealDamage(sim, target, base, spell.OutcomeMagicHitAndCrit)
	}
	c.bonusHit = c.g.RegisterSpell(config)
}

// registerSplittingStrike is the burst Splitting Time has a hit of Artificer's Wand set off since
// live-2026-12-20, at the chance of its Auto Shot passive's. A spell of the magic class, so it swings
// the main hand weapon (Spell::Spell's attack type), with no spell or attack power on top: (the weapon
// + the flat) × 75%, as Spell::EffectWeaponDmg has it.
func (c *Chronomancer) registerSplittingStrike() {
	a := c.ability(c.spells.Spell(splittingStrike))
	share := a.Value(1) / 100
	config := triggered(c.hitSpell(a, a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		base := a.Value(0)
		if c.g.HasMHWeapon() {
			base += c.g.AutoAttacks.MH().CalculateNormalizedWeaponDamage(sim, spell.MeleeAttackPower())
		}
		spell.CalcAndDealDamage(sim, target, base*share, spell.OutcomeMagicHitAndCrit)
	}
	c.splitting = c.g.RegisterSpell(config)
}

// registerShatterEcho is Shatter Echo: 90% of the wand's damage and more, raised by each fragment it
// consumes. The server has the percent leave the rest alone (AscensionFlatAfterWeaponPercent), and
// since live-2026-12-20 adds up the percent damage modifiers on the chain (Player::ApplySpellMod) in
// place of multiplying them: its talents', the fragments', Conduction Burst's, Pulse Driver's and the
// Thread of Eternity's.
func (c *Chronomancer) registerShatterEcho(a *coac.Ability) {
	const sp = 0.3
	share := a.Value(1) / 100
	base := 1.0
	for _, m := range a.Mods {
		if m.Op == coac.SpellModDamage && m.Pct {
			base += m.Value / 100
		}
	}
	config := c.hitSpell(a, a)
	config.DamageMultiplier = base
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.castDamaging(sim)
		bonus := c.value(echoFragment, 2) / 100 * c.fragments()
		if c.anyContinuumUp() && c.has(conductionBurst) {
			bonus += c.value(conductionBurst, 0) / 100
		}
		if c.continuumUp(singularityCore) && c.has(pulseDriver) {
			bonus += c.value(pulseDriver, 1) / 100
		}
		if up(c.shatterUp) {
			bonus += threadShatterBonus - 1
			c.shatterUp.Deactivate(sim)
		}
		if c.has(cheatingTime) {
			c.extendContinuum(sim, fluxEmitter, c.value(cheatingExtension, 0))
		}
		with(spell, (base+bonus)/base, func() {
			c.wandVolley(sim, spell, a, c.wandTargets(target, false), share, func() float64 { return a.Value(0) + sp*spell.SpellPower() })
		})
	}
	c.shatter = c.g.RegisterSpell(config)
}

// registerArcCollision is Arc Collision on its target and the enemies near it: longer for each
// fragment it consumes.
func (c *Chronomancer) registerArcCollision(a *coac.Ability) {
	p := c.newPeriodic(a)
	base := p.length()
	p.length = func() time.Duration {
		return base + time.Duration(c.value(arcDuration, 0)*c.consumed)*time.Millisecond
	}
	p.bursting(func() bool { return false })
	config := c.hitSpell(a, a)
	config.Dot = p.dot(nil)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.castDamaging(sim)
		c.consumed = c.fragments()
		for _, t := range c.enemies(target, 1+a.MaxAffectedTargets) {
			if c.lands(sim, t, spell) {
				p.apply(sim, t)
			}
		}
	}
	p.spell = c.g.RegisterSpell(config)
	c.arcTicks = p
}

// registerContinuum is one of the Continuum spells: its buff lasts longer for each fragment, and ends
// the one that was up. then runs as it goes up.
func (c *Chronomancer) registerContinuum(a *coac.Ability, id int, then func(*core.Simulation, *continuum)) {
	cont := &continuum{aura: c.buff(a.SpellName, a.ID)}
	c.continuums[id] = cont
	base := length(a)
	config := c.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		for _, other := range c.continuums {
			if other != cont {
				other.aura.Deactivate(sim)
			}
		}
		cont.full = base + time.Duration(c.value(echoFragment, 1)*c.fragments())*time.Millisecond
		cont.ends = sim.CurrentTime + cont.full
		cont.aura.Duration = cont.full
		cont.aura.Activate(sim)
		if then != nil {
			then(sim, cont)
		}
	}
	c.g.RegisterSpell(config)
}

func (c *Chronomancer) continuumUp(id int) bool {
	cont := c.continuums[id]
	return cont != nil && cont.aura.IsActive()
}

func (c *Chronomancer) anyContinuumUp() bool {
	for _, cont := range c.continuums {
		if cont.aura.IsActive() {
			return true
		}
	}
	return false
}

// extendContinuum has the Continuum buff that's up (or only the one of that ID, when it's not 0) last
// ms longer, no longer than it was put up for.
func (c *Chronomancer) extendContinuum(sim *core.Simulation, id int, ms float64) {
	for key, cont := range c.continuums {
		if !cont.aura.IsActive() || id != 0 && key != id {
			continue
		}
		cont.ends = min(sim.CurrentTime+cont.full, cont.ends+time.Duration(ms)*time.Millisecond)
		cont.aura.UpdateExpires(cont.ends)
	}
}

// registerSingularityCore is Singularity Core: wand attacks strike again for half the wand's damage
// and the flat. Since live-2026-12-20 the server gives the strike no spell or ranged attack power, and
// the percent takes the flat too (Spell::EffectWeaponDmg).
func (c *Chronomancer) registerSingularityCore(a *coac.Ability) {
	hit := c.ability(c.spells.Spell(singularityHit))
	share := hit.Value(1) / 100
	config := triggered(c.hitSpell(hit, hit))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, (c.wandDamage(sim, spell, target)+hit.Value(0))*share, spell.OutcomeRangedHitAndCrit)
	}
	c.core = c.g.RegisterSpell(config)
	c.registerContinuum(a, singularityCore, nil)
}

// registerParadoxCannon is Paradox Cannon: an Echo Fragment every 2.5 sec.
func (c *Chronomancer) registerParadoxCannon(a *coac.Ability) {
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	var next *core.PendingAction
	c.registerContinuum(a, paradoxCannon, func(sim *core.Simulation, cont *continuum) {
		if next != nil {
			next.Cancel(sim)
		}
		var tick func(*core.Simulation)
		tick = func(sim *core.Simulation) {
			next = nil
			if sim.CurrentTime > cont.ends || !cont.aura.IsActive() && sim.CurrentTime != cont.ends {
				return
			}
			c.g.Resource.Add(sim, 1)
			next = scheduled(sim, every, tick)
		}
		next = scheduled(sim, every, tick)
	})
}

// registerCrystalCannon is the wand attack Crystal Cannon launches.
func (c *Chronomancer) registerCrystalCannon() {
	a := c.ability(c.spells.Spell(crystalCannonHit))
	config := triggered(c.hitSpell(a, a))
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		c.wandVolley(sim, spell, a, c.wandTargets(target, true), 1, func() float64 { return 0 })
	}
	c.cannon = c.g.RegisterSpell(config)
}

// launchCannon has Crystal Cannon launch two wand attacks at the target, half a second apart.
// Unleashed again, it starts over.
func (c *Chronomancer) launchCannon(sim *core.Simulation, target *core.Unit) {
	const every, attacks = 500 * time.Millisecond, 2
	c.resonate(sim)
	salvo := &c.salvos[target.UnitIndex]
	for _, shot := range *salvo {
		shot.Cancel(sim)
	}
	*salvo = nil
	for i := time.Duration(1); i <= attacks; i++ {
		*salvo = append(*salvo, scheduled(sim, i*every, func(sim *core.Simulation) { c.cannon.Cast(sim, target) }))
	}
}

// resonate is Resonance: Artificer's Wand and Crystal Cannon can take a second off Hasten.
func (c *Chronomancer) resonate(sim *core.Simulation) {
	if c.has(resonance) && sim.Proc(c.chance(resonance), "Resonance") {
		cut := time.Duration(-c.value(resonanceCut, 0)) * time.Millisecond
		cooldowns(sim, c.hastenCast, func(left time.Duration) time.Duration { return left - cut })
	}
}

// threadShatterBonus is what a Thread of Eternity consumed under Paradox Cannon adds to the next
// Shatter Echo's percent damage (as 1 + the bonus), and threadCores how many strikes of Singularity
// Core one under it brings. The sim's data has neither spell.
const (
	threadShatterBonus = 1.25
	threadCores        = 3
	threadShare        = 0.5
)

// registerThreads is Thread of Eternity: Discordance's mark, for Wand of Time to consume.
func (c *Chronomancer) registerThreads() {
	c.threads = c.targetAuras("Thread of Eternity", threadOfEternity, func(*core.Unit, *core.Aura) {})
	c.shatterUp = c.g.RegisterAura(core.Aura{
		Label:    "Paradox Cannon (Thread of Eternity)",
		ActionID: core.ActionID{SpellID: threadShatter},
		Duration: 6 * time.Second,
	})
	c.explosion = c.g.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: threadExplosion},
		SpellSchool:      core.SpellSchoolArcane,
		ProcMask:         core.ProcMaskSpellDamage | core.ProcMaskSuppressedProc,
		Flags:            core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists | core.SpellFlagNoOnDamageDealt | core.SpellFlagNoOnCastComplete,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
	})
}

// consumeThread is what Wand of Time does to a target with a Thread of Eternity, by the Continuum
// spell that's up. With none, the thread stays.
func (c *Chronomancer) consumeThread(sim *core.Simulation, target *core.Unit, amount float64) {
	if c.threads == nil || !c.threads.Get(target).IsActive() {
		return
	}
	switch {
	case c.continuumUp(singularityCore):
		for i := 0; i < threadCores; i++ {
			c.core.Cast(sim, target)
		}
	case c.continuumUp(fluxEmitter):
		resolvedHit(sim, c.explosion, amount*threadShare, c.enemies(target, 0)...)
	case c.continuumUp(paradoxCannon):
		c.shatterUp.Activate(sim)
	default:
		return
	}
	c.threads.Get(target).Deactivate(sim)
}

// artificerProcs are what damage procs with Artificer's talents.
func (c *Chronomancer) artificerProcs(sim *core.Simulation, spell *core.Spell, target *core.Unit, amount float64, crit, isPeriodic bool) {
	if isPeriodic {
		if c.engineered != nil && sim.Proc(c.chance(reverseEngineer), "Reverse Engineering") {
			c.engineered.Activate(sim)
			c.refill.start(sim)
		}
		return
	}
	switch spell {
	case c.discordance:
		c.discordanceProcs(sim, target)
		return
	case c.wandOfTime, c.wandStrike, c.shatter, c.cannon:
	default:
		return
	}
	// The wand attacks.
	if c.elders != nil && sim.Proc(c.chance(elderWandTalent), "Elder Wand") {
		stack(sim, c.elders.Get(target))
	}
	if c.core != nil && c.continuumUp(singularityCore) && spell != c.cannon && (spell != c.shatter || c.has(pulseDriver)) {
		c.core.Cast(sim, target)
	}
	if c.has(wandMastery) && (spell == c.wandOfTime || spell == c.shatter) {
		chance := c.chance(wandMastery)
		if c.continuumUp(paradoxCannon) {
			chance += c.value(paradoxCannon, 1) / 100
		}
		if sim.Proc(chance, "Wand Mastery") {
			c.launchCannon(sim, target)
		}
	}
	switch spell {
	case c.shatter:
		if crit && c.sensitivity != nil {
			c.sensitivity.Get(target).Activate(sim)
		}
	case c.wandOfTime, c.wandStrike:
		if c.empowered {
			c.empowered = false
			c.discoveries.Deactivate(sim)
			c.bonusHit.Cast(sim, target)
		}
		if spell == c.wandStrike {
			if c.splitting != nil && sim.Proc(c.chance(splittingPassive), "Splitting Time") {
				c.splitting.Cast(sim, target)
			}
			if up(c.clockedIn) {
				c.clockedIn.Deactivate(sim)
				c.g.Resource.Add(sim, 1)
			}
			return
		}
		if c.has(convergence) && sim.Proc(c.chance(convergence), "Temporal Convergence") {
			resetCooldown(sim, spell)
		}
		c.consumeThread(sim, target, amount)
	}
}

// discordanceProcs are what Discordance's damage brings on each enemy it hits.
func (c *Chronomancer) discordanceProcs(sim *core.Simulation, target *core.Unit) {
	if c.clockedIn != nil {
		c.clockedIn.Activate(sim)
	}
	if c.has(crystalCannon) {
		c.launchCannon(sim, target)
	}
	if c.threads != nil {
		c.threads.Get(target).Activate(sim)
	}
}

// manaOverTime is a buff that gives a share of maximum mana every few seconds. Given again, it starts
// its wait over, as every periodic aura but a damaging one does.
type manaOverTime struct {
	c       *Chronomancer
	share   float64
	every   time.Duration
	ticks   int
	next    *core.PendingAction
	metrics *core.ResourceMetrics
}

func (c *Chronomancer) newManaOverTime(id int) *manaOverTime {
	s := c.spells.Spell(id)
	e := s.Effects()[0]
	return &manaOverTime{
		c: c, share: float64(e.Value()) / 100,
		every:   time.Duration(e.Amplitude) * time.Millisecond,
		ticks:   s.DurationMs() / e.Amplitude,
		metrics: c.g.NewManaMetrics(core.ActionID{SpellID: int32(id)}),
	}
}

func (m *manaOverTime) start(sim *core.Simulation) {
	if m.next != nil {
		m.next.Cancel(sim)
	}
	left := m.ticks
	var tick func(*core.Simulation)
	tick = func(sim *core.Simulation) {
		m.c.g.AddMana(sim, m.share*m.c.g.MaxMana(), m.metrics)
		m.next = nil
		if left--; left > 0 {
			m.next = scheduled(sim, m.every, tick)
		}
	}
	m.next = scheduled(sim, m.every, tick)
}
