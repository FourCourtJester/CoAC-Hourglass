package barbarian

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Being Enraged, and Born in Blood. Several buffs are enrages (dispel type 9). While one is up, Smash and
// Berserker Axe can be cast, and the GCD is half a second shorter (Barbaric Rage 804337).
type rage struct {
	// enrages are the buffs that are, enrage Unbridled Rage, the one talents change.
	enrages []*core.Aura
	enrage  *core.Aura
	// The Unbridled Rage spell, whose cooldown talents cut, and when Savage Cadence can lengthen it again.
	enrageCast   *core.Spell
	cadenceAgain time.Duration

	// Born in Blood: its buff, how often it gives Energy, and the action that does.
	blood      *core.Aura
	bloodEvery time.Duration
	// When it ends and how many stacks it has, for the tick that comes as the buff itself goes.
	bloodEnds  time.Duration
	bloodGiven int32
	bloodTick  *core.PendingAction

	// moreCritDamage is what Savage multiplies every crit's bonus by now, less 1.
	moreCritDamage float64

	outrage     *core.Aura
	outrageMore time.Duration
	carnage     *core.Aura
	carnageCast *core.Spell
	vigorCast   *core.Spell
}

// enraged says whether the character is.
func (b *Barbarian) enraged() bool {
	for _, aura := range b.enrages {
		if aura.IsActive() {
			return true
		}
	}
	return false
}

// enraging is a buff of the spell's that's an enrage.
func (b *Barbarian) enraging(label string, id int) *core.Aura {
	aura := b.buff(label, id)
	b.enrages = append(b.enrages, aura)
	return aura
}

// enragedGCD is a spell's GCD while the character is Enraged: half a second less, no less than 1 sec but
// for Berserker Axe's family (OnSpellGlobalCooldown in AscensionBarbarianCompletion.cpp).
func (b *Barbarian) enragedGCD(a *coac.Ability, gcd time.Duration) time.Duration {
	cut := time.Duration(-b.value(barbaricRage, 0)) * time.Millisecond
	least := time.Second
	if a.Affects(familyBarbarian, axeMask) {
		least = 0
	}
	return min(gcd, max(least, time.Duration(a.StartRecoveryTime)*time.Millisecond-cut))
}

func (b *Barbarian) registerRage() {
	b.bloodEvery = time.Second
	if b.has(brutalForm) {
		// A quarter faster (aura_ascension_barbarian_lifecycle::Periodic).
		b.bloodEvery = time.Duration(float64(time.Second) / 1.25)
	}
	b.blood = b.g.RegisterAura(core.Aura{
		Label: "Born in Blood", ActionID: core.ActionID{SpellID: bornInBlood}, Duration: b.duration(bornInBlood), MaxStacks: b.bloodStacks(),
	})
	// With Savage it raises all damage, by as much for each stack.
	if each := b.value(bornInBlood, 2) / 100; each != 0 {
		b.blood.OnStacksChange = func(_ *core.Aura, _ *core.Simulation, from, to int32) {
			b.g.PseudoStats.DamageDealtMultiplier *= (1 + each*float64(to)) / (1 + each*float64(from))
		}
	}
}

// bloodStacks is how many times Born in Blood stacks.
func (b *Barbarian) bloodStacks() int32 {
	n := int32(1)
	if b.has(bloodyFighterHeadhunting) {
		n += int32(b.value(bloodyFighterHeadhunting, 0))
	}
	return n
}

func (b *Barbarian) resetRage() {
	b.bloodTick, b.cadenceAgain, b.outrageMore, b.moreCritDamage = nil, 0, 0, 0
}

// giveBlood gives Born in Blood, or a stack more of it: 3 Energy for each stack, every second. Giving it
// again doesn't move the tick that's coming (Barbarian ADR 0012).
func (b *Barbarian) giveBlood(sim *core.Simulation) {
	stack(sim, b.blood)
	b.bloodEnds, b.bloodGiven = sim.CurrentTime+b.blood.Duration, b.blood.GetStacks()
	if b.bloodTick == nil {
		b.scheduleBlood(sim)
	}
}

func (b *Barbarian) scheduleBlood(sim *core.Simulation) {
	b.bloodTick = scheduled(sim, b.bloodEvery, func(sim *core.Simulation) {
		b.bloodTick = nil
		if sim.CurrentTime > b.bloodEnds {
			return
		}
		if sim.CurrentTime < b.bloodEnds {
			// Before the Energy, which can have the character cast something that gives it again.
			b.scheduleBlood(sim)
		}
		b.gainEnergy(sim, b.value(bornInBlood, 1)*float64(b.bloodGiven))
	})
}

// registerUnbridledRage is Unbridled Rage, and what the talents have it bring.
func (b *Barbarian) registerUnbridledRage(a *coac.Ability) *core.Spell {
	b.enrage = b.enraging("Unbridled Rage", a.ID)
	physical, frost := 1+b.value(a.ID, 0)/100, 1+b.value(a.ID, 2)/100
	armor := 0.0
	if b.has(huntingForSport) {
		armor = armorPenetration(b.value(huntingForSport, 0))
	}
	gift := stats.Stats{stats.ArmorPenetration: armor}
	b.enrage.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
		school := &b.g.PseudoStats.SchoolDamageDealtMultiplier
		school[stats.SchoolIndexPhysical] *= physical
		school[stats.SchoolIndexFrost] *= frost
		b.g.AddStatsDynamic(sim, gift)
		b.critDamage(b.value(savageCrits, 0))
	})
	b.enrage.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
		school := &b.g.PseudoStats.SchoolDamageDealtMultiplier
		school[stats.SchoolIndexPhysical] /= physical
		school[stats.SchoolIndexFrost] /= frost
		b.g.AddStatsDynamic(sim, gift.Multiply(-1))
		b.critDamage(-b.value(savageCrits, 0))
	})
	config := b.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		b.enrage.Activate(sim)
		if b.has(strengthOfGoria) {
			b.giveBlood(sim)
		}
		if b.has(ragingSpirit) {
			b.gainEnergy(sim, b.value(ragingSpiritEnergy, 0))
		}
		if b.has(maximumCarnage) {
			b.whirlAbout(sim, target)
		}
		if b.has(drunkenFrenzy) {
			b.maddenAncestor(sim)
		}
	}
	b.enrageCast = b.register(config, a)
	return b.enrageCast
}

// critDamage raises every crit's bonus by pct (MOD_CRIT_DAMAGE_BONUS), which the server takes as a share of
// the whole hit's double: 10% has a 200% crit deal 210% (Barbarian ADR 0008). It's Savage's, and only with it.
func (b *Barbarian) critDamage(pct float64) {
	if !b.has(savageCrits) {
		return
	}
	old := b.moreCritDamage
	b.moreCritDamage += pct / 100
	for _, auto := range []*core.Spell{b.g.AutoAttacks.MHAuto(), b.g.AutoAttacks.OHAuto(), b.g.AutoAttacks.RangedAuto()} {
		if auto != nil {
			auto.CritMultiplier = 1 + (auto.CritMultiplier-1)*(1+b.moreCritDamage)/(1+old)
		}
	}
}

// deepFury is Deep Fury: a direct Physical hit takes a second off Unbridled Rage's cooldown.
func (b *Barbarian) deepFury(sim *core.Simulation) {
	if b.has(deepFury) {
		sooner(sim, b.enrageCast, time.Second)
	}
}

// cadence is Savage Cadence: a direct crit has Unbridled Rage last half a second more, once a second.
func (b *Barbarian) cadence(sim *core.Simulation) {
	if up(b.enrage) && b.has(savageCadence) && sim.CurrentTime >= b.cadenceAgain {
		b.cadenceAgain = sim.CurrentTime + time.Second
		b.enrage.UpdateExpires(b.enrage.ExpiresAt() + 500*time.Millisecond)
	}
}

// registerOnslaught is Onslaught, an enrage that gives Energy at once and as it lasts.
func (b *Barbarian) registerOnslaught(a *coac.Ability) *core.Spell {
	aura := b.enraging("Onslaught", a.ID)
	every := time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(a.Effect(0).Amplitude))) * time.Millisecond
	config := b.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		aura.Activate(sim)
		b.gainEnergy(sim, a.Value(1))
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: every, NumTicks: int(aura.Duration / every), OnAction: func(sim *core.Simulation) {
			b.gainEnergy(sim, a.Value(0))
		}})
	}
	return b.register(config, a)
}

// registerVigor is Battle Vigor, an enrage for the health it gives. Face Smasher has it back sooner.
func (b *Barbarian) registerVigor(a *coac.Ability) *core.Spell {
	aura := b.enraging("Battle Vigor", a.ID)
	config := b.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { aura.Activate(sim) }
	b.vigorCast = b.register(config, a)
	return b.vigorCast
}

// registerCarnage is Carnage: half the Energy of every spell (costShare). What a kill brings isn't played.
func (b *Barbarian) registerCarnage(a *coac.Ability) *core.Spell {
	b.carnage = b.buff("Carnage", a.ID)
	config := b.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { b.carnage.Activate(sim) }
	b.carnageCast = b.register(config, a)
	return b.carnageCast
}

// registerOutrage is Outrage: haste and crit chance, for longer with each Physical crit.
func (b *Barbarian) registerOutrage(a *coac.Ability) *core.Spell {
	b.outrage = b.hasted(b.buff("Outrage", a.ID), a.Value(2), true)
	crit := critChance(a.Value(0))
	b.outrage.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { b.g.AddStatsDynamic(sim, crit) })
	b.outrage.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { b.g.AddStatsDynamic(sim, crit.Multiply(-1)) })
	config := b.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		b.outrageMore = outrageBudget
		if b.has(bloodthirsty) {
			b.outrageMore *= 2
		}
		b.outrage.Activate(sim)
	}
	return b.register(config, a)
}

// outrageBudget is how much longer than its duration Outrage can last in all, twice that with Bloodthirsty
// (ExtendBudget in AscensionBarbarianEvents.cpp).
const outrageBudget = 10 * time.Second

// extendOutrage is a Physical crit while Outrage is up.
func (b *Barbarian) extendOutrage() {
	if !up(b.outrage) || b.outrageMore <= 0 {
		return
	}
	by := min(b.outrageMore, time.Duration(b.value(outrageExtension, 0))*time.Millisecond)
	b.outrageMore -= by
	b.outrage.UpdateExpires(b.outrage.ExpiresAt() + by)
}

// registerWarband is Warband: Born in Blood every 3 sec. With Rally Behind Me! the first one has no
// cooldown, once every 90 sec.
func (b *Barbarian) registerWarband(a *coac.Ability) *core.Spell {
	aura := b.buff("Warband", a.ID)
	var again time.Duration
	b.g.RegisterResetEffect(func(*core.Simulation) { again = 0 })
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	config := b.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		aura.Activate(sim)
		// Its attribute has it tick at once too (SPELL_ATTR5_EXTRA_INITIAL_PERIOD).
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: every, NumTicks: 1 + int(aura.Duration/every), TickImmediately: true, OnAction: b.giveBlood})
		if b.has(rallyBehindMe) && sim.CurrentTime >= again {
			again = sim.CurrentTime + 90*time.Second
			ready(sim, spell)
		}
	}
	return b.register(config, a)
}
