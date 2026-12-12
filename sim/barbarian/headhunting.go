package barbarian

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Headhunting: thrown spears and axes, and bleeds (AscensionBarbarianAbilities.cpp,
// AscensionBarbarianEvents.cpp).
type headhunting struct {
	spears []*core.Spell
	// axes is You Want Axe?, an enrage whose stacks are the cheaper casts left.
	axes     *core.Aura
	axeCast  charges
	axeBlow  *core.Spell
	axeArmor core.AuraArray

	guts      *periodic
	spilled   *core.Spell
	puncture  *periodic
	entrails  *core.Aura
	shards    *rolling
	legacy    *core.Spell
	berserker *core.Aura
	// fervor is how much likelier Berserker Throw has become while Berserker is up.
	fervor *core.Aura
	flung  *core.Spell

	rapidNext *core.Aura
	rapid     *core.Spell
	leapt     *core.Spell
}

// axeMask is the family of Berserker Axe and Spite, word by word.
var axeMask = [3]uint32{0, 0x80000, 0}

// spear says whether the spell is a Spear to the talents: Headhunter's, Barbed, Impaling and Maiming Spear,
// and Javelin Toss (Spear in AscensionBarbarianCompletion.h).
func spear(a *coac.Ability) bool { return a.Affects(familyBarbarian, [3]uint32{0x1400, 0x104, 0}) }

func (b *Barbarian) registerHeadhunting() {
	if b.has(youWantAxe) {
		b.axes = b.g.RegisterAura(core.Aura{
			Label: "You Want Axe?", ActionID: core.ActionID{SpellID: wantAxeBuff}, Duration: b.duration(wantAxeBuff), MaxStacks: wantAxeCasts,
		})
		b.enrages = append(b.enrages, b.axes)
	}
	if b.has(punctureWounds) {
		// The server's script adds the ranged attack power, which the data doesn't have.
		b.puncture = b.newPeriodic(b.ability(punctureWound), 0, punctureShare).triggered()
	}
	if b.has(entrails) {
		b.entrails = b.buff("Entrails", entrailsBuff)
		each := b.value(entrailsBuff, 0) / 100
		deps := make([]*stats.StatDependency, b.entrails.MaxStacks+1)
		for i := range deps {
			deps[i] = b.g.NewDynamicMultiplyStat(stats.Agility, 1+each*float64(i))
		}
		b.entrails.OnStacksChange = func(_ *core.Aura, sim *core.Simulation, from, to int32) {
			if from > 0 {
				b.g.DisableDynamicStatDep(sim, deps[from])
			}
			if to > 0 {
				b.g.EnableDynamicStatDep(sim, deps[to])
			}
		}
	}
	if b.has(spearShards) {
		b.shards = b.newRolling(shardsBleed, 1, true)
	}
	if b.has(legacyOfTheAmani) {
		config := triggered(b.hitSpell(b.ability(legacySpear)))
		config.DamageMultiplier = 1
		config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists
		b.legacy = b.g.RegisterSpell(config)
	}
	if b.has(berserkerTalent) {
		b.berserker = b.buff("Berserker", berserkerBuff)
		b.fervor = b.buff("Berserker (chance)", fervorBuff)
		h := b.ability(berserkerThrow)
		b.flung = b.free(strike{a: h, base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
			return weaponHit(h, b.thrown(sim, spell, t), 0, 1)
		}})
	}
	if b.has(gurubashiTechnique) {
		b.rapidNext = b.buff("Gurubashi Technique", rapidReady)
		h := b.ability(rapidHit)
		b.rapid = b.free(strike{a: h, base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
			return weaponHit(h, b.thrown(sim, spell, t), b.tosser(), 1)
		}})
	}
}

const (
	// punctureShare is the share of ranged attack power in each tick of Puncture Wounds, and wantAxeCasts how
	// many casts You Want Axe? makes cheaper (both AscensionBarbarianCompletion.cpp).
	punctureShare = 0.055
	wantAxeCasts  = 3
)

func (b *Barbarian) resetHeadhunting() { b.axeCast.reset() }

// chained is how many enemies a thrown spell of the family hits: Axe Twirling's more, and one more again
// with Time To Kill! (both in the JUMP_TARGETS modifiers).
func (b *Barbarian) chained(a *coac.Ability) func() int {
	return func() int {
		if !b.has(axeTwirling) || !b.masks(axeTwirling, 0, a) {
			return 1
		}
		return 1 + int(b.value(axeTwirling, 0))
	}
}

// bled is what a tick of a bleed brings: Entrails' Agility.
func (b *Barbarian) bled(sim *core.Simulation) {
	if b.entrails != nil {
		stack(sim, b.entrails)
	}
}

// hurled is what each ranged spell that hits brings while Berserker is up, cast or triggered: a Berserker
// Throw now and then, likelier each time.
func (b *Barbarian) hurled(sim *core.Simulation, t *core.Unit) {
	if !up(b.berserker) {
		return
	}
	chance := 0.20
	if b.fervor.IsActive() {
		chance += b.value(fervorBuff, 0) / 100 * float64(b.fervor.GetStacks())
	}
	if sim.Proc(chance, "Berserker Throw") {
		b.flung.Cast(sim, t)
	}
	stack(sim, b.fervor)
}

// rangedCrit is what a crit of a ranged hit brings an Enraged Barbarian: Berserker, when it isn't up.
func (b *Barbarian) rangedCrit(sim *core.Simulation) {
	if b.berserker != nil && b.enraged() && !b.berserker.IsActive() {
		b.berserker.Activate(sim)
	}
}

// asSpear is the strike with what every Spear brings: the bleed of a crit, Legacy of the Amani and You Want
// Axe?. Throw Weapon is none, but Javelin Toss is.
func (b *Barbarian) asSpear(s strike) strike {
	if !spear(s.a) {
		return s
	}
	each, before := s.each, s.before
	s.before = func(sim *core.Simulation, t *core.Unit) {
		if b.axes != nil && b.enraged() {
			b.axes.Activate(sim)
			b.axes.SetStacks(sim, wantAxeCasts)
			b.axeCast.fill(sim)
		}
		if before != nil {
			before(sim, t)
		}
	}
	s.each = func(sim *core.Simulation, t *core.Unit, crit bool, dealt float64) {
		if crit && b.puncture != nil {
			b.puncture.spell.Cast(sim, t)
		}
		if b.legacy != nil && sim.Proc(b.chance(legacyOfTheAmani), "Legacy of the Amani") {
			copyHit(sim, b.legacy, t, dealt*b.value(legacyOfTheAmani, 0)/100)
			b.hurled(sim, t)
		}
		if each != nil {
			each(sim, t, crit, dealt)
		}
	}
	return s
}

// registerSpear is Barbed Spear or Maiming Spear. They and the other Spears share a cooldown, through their
// category. Barbed Spear's crits bring Born in Blood with Furious Berserker.
func (b *Barbarian) registerSpear(a *coac.Ability) *core.Spell {
	first := b.spells.FirstRank(a.ID)
	s := strike{a: a, base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
		return weaponHit(a, b.thrown(sim, spell, t), 0, 1)
	}}
	if first == barbedSpear && b.has(furiousBerserker) {
		s.each = func(sim *core.Simulation, _ *core.Unit, crit bool, _ float64) {
			if crit {
				b.giveBlood(sim)
			}
		}
	}
	return b.hurls(b.fire(b.asSpear(s)))
}

// hurls keeps the spell as a Spear, whose cooldown Spear Thrower resets.
func (b *Barbarian) hurls(spell *core.Spell) *core.Spell {
	b.spears = append(b.spears, spell)
	return spell
}

// registerHeadhuntersSpear is Headhunter's Spear, free, which gives Energy back for a hit. From afar Giant
// Tosser doubles it, but its talent is Brutality's, who throws from melee reach.
func (b *Barbarian) registerHeadhuntersSpear(a *coac.Ability) *core.Spell {
	return b.hurls(b.fire(b.asSpear(strike{
		a: a,
		base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
			return weaponHit(a, b.thrown(sim, spell, t), 0, 1)
		},
		each: func(sim *core.Simulation, _ *core.Unit, _ bool, _ float64) {
			b.gainEnergy(sim, b.value(headhunterEnergy, 1)/100*b.maxEnergy)
		},
	})))
}

// registerImpaling is Impaling Spear, on every enemy in its line, a tenth less for each one before, which
// then shatters among those near where it lands.
func (b *Barbarian) registerImpaling(a *coac.Ability) *core.Spell {
	h := b.ability(shatteredSpear)
	shatter := b.free(strike{
		a:       h,
		targets: func() int { return 0 },
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 {
			return h.Roll(sim, 1) + shatterShare*b.rap()
		},
		each: func(sim *core.Simulation, t *core.Unit, _ bool, dealt float64) { b.shards.add(sim, t, dealt) },
	})
	return b.hurls(b.fire(b.asSpear(strike{
		a:       a,
		targets: func() int { return 0 },
		nth:     func(n int) float64 { return max(0.1, 1-0.1*float64(n)) },
		base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
			return weaponHit(a, b.thrown(sim, spell, t), 0, 1)
		},
		done: func(sim *core.Simulation, t *core.Unit, _ int) { shatter.Cast(sim, t) },
	})))
}

// shatterShare is the share of ranged attack power in the shattered spear (ModifySpellEffectBaseValue).
const shatterShare = 0.15

// tosser is the Agility that Power Tosser adds to Throw Weapon.
func (b *Barbarian) tosser() float64 {
	if b.has(powerTosser) {
		return 0.2 * b.g.GetStat(stats.Agility)
	}
	return 0
}

// registerThrow is Throw Weapon, or Javelin Toss with Sen'jin's Guidance, which is a Spear too. A cast can
// ready the Spears (Spear Thrower) and have the next one be Rapid Throw (Gurubashi Technique), which its
// button casts at once and for free.
func (b *Barbarian) registerThrow(a *coac.Ability) *core.Spell {
	button := a
	crit := 0.0
	if b.has(senjinsGuidance) {
		a = b.ability(javelinToss)
		crit = b.value(senjinsGuidance, 0)
	}
	config := b.hitSpell(a)
	config.ActionID = button.ActionID()
	s := b.asSpear(strike{
		a: a, targets: b.chained(a),
		base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
			return weaponHit(a, b.thrown(sim, spell, t), b.tosser(), 1)
		},
		crit: func(*core.Simulation, *core.Unit) float64 { return crit },
	})
	config.ExtraCastCondition = b.gate(s)
	if b.afar() {
		// Javelin Toss has no least range, but Headhunting is never too close for either.
		config.ExtraCastCondition = nil
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if up(b.rapidNext) {
			b.rapidNext.Deactivate(sim)
			b.throwRapidly(sim, target)
			return
		}
		b.strike(sim, target, spell, s, true)
		if b.has(spearThrower) && sim.Proc(spearThrowerChance, "Spear Thrower") {
			for _, spear := range b.spears {
				ready(sim, spear)
			}
		}
		if b.rapidNext != nil && sim.Proc(b.chance(gurubashiTechnique), "Gurubashi Technique") {
			b.rapidNext.Activate(sim)
		}
	}
	spell := b.register(config, a)
	b.rapidButton(spell)
	return spell
}

// rapidButton has the Throw Weapon button be Rapid Throw's while Gurubashi Technique is up: no cast time and
// no cost.
func (b *Barbarian) rapidButton(spell *core.Spell) {
	if b.rapidNext == nil {
		return
	}
	if cost, ok := spell.Cost.(*energyCost); ok {
		share := cost.share
		cost.share = func() float64 {
			if b.rapidNext.IsActive() {
				return 0
			}
			return share()
		}
	}
	cast := spell.DefaultCast.CastTime
	b.rapidNext.ApplyOnGain(func(*core.Aura, *core.Simulation) { spell.DefaultCast.CastTime = 0 })
	b.rapidNext.ApplyOnExpire(func(*core.Aura, *core.Simulation) { spell.DefaultCast.CastTime = cast })
}

// throwRapidly is Rapid Throw: three throws in a second and a half, and Born in Blood.
func (b *Barbarian) throwRapidly(sim *core.Simulation, target *core.Unit) {
	a := b.ability(rapidThrow)
	b.giveBlood(sim)
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: every, NumTicks: 3, TickImmediately: true, OnAction: func(sim *core.Simulation) {
		b.rapid.Cast(sim, target)
	}})
}

// spearThrowerChance is Spear Thrower's chance (HandleAscensionBarbarianCast).
const spearThrowerChance = 0.30

// registerAxe is Berserker Axe: two axes at once, each with less armor for its target, for an Enraged
// Barbarian. It has three charges.
func (b *Barbarian) registerAxe(a *coac.Ability) *core.Spell {
	h := b.ability(axeHit)
	_, ap := h.Coefficients(0, false)
	b.axeArmor = b.armorCut("Berserker Axe", axeDebuff)
	b.axeBlow = b.free(strike{
		a:       h,
		targets: b.chained(a),
		base:    func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*b.rap() },
		each:    func(sim *core.Simulation, t *core.Unit, _ bool, _ float64) { stack(sim, b.axeArmor.Get(t)) },
	})

	config := b.hitSpell(a)
	config.ExtraCastCondition = b.gate(strike{a: a})
	config.Cast.CD = core.Cooldown{Timer: b.g.NewTimer(), Duration: axeRecharge}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		b.axeCast.use(sim)
		if up(b.axes) && b.axes.GetStacks() > 0 {
			// Its third cheaper cast ends You Want Axe?, and the enrage it is (its three charges).
			b.axes.RemoveStack(sim)
		}
		b.axeBlow.Cast(sim, target)
		b.axeBlow.Cast(sim, target)
	}
	b.axeCast = charges{spell: b.register(config, a), max: 3, recharge: axeRecharge}
	return b.axeCast.spell
}

// axeRecharge is how long a charge of Berserker Axe takes to come back (from its text: the server reads
// charges from the client's files).
const axeRecharge = 8 * time.Second

// registerGutspiller is Gutspiller, a bleed that also spills the target's guts every 6 sec. While it's on a
// target the character's abilities ignore some of its armor (Guts Splatter).
func (b *Barbarian) registerGutspiller(a *coac.Ability) *core.Spell {
	h := b.ability(gutsSpilled)
	_, ap := h.Coefficients(0, false)
	b.spilled = b.free(strike{
		a:    h,
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 1) + ap*b.rap() },
		each: func(sim *core.Simulation, t *core.Unit, crit bool, _ float64) {
			if b.has(toTheBone) {
				stack(sim, b.broken.Get(t))
				if crit {
					stack(sim, b.broken.Get(t))
				}
			}
			b.bled(sim)
		},
	})
	p := b.newPeriodic(a, 0, 0)
	// The level 10 passive Headhunter has it crit (706432).
	p.crits = b.has(headhunter)
	spills := a.Effect(1).Amplitude / a.Effect(0).Amplitude
	p.onTick = func(sim *core.Simulation, t *core.Unit, n int) {
		if n%spills == 0 {
			b.spilled.Cast(sim, t)
		}
	}
	b.guts = p
	config := b.hitSpell(a)
	config.Dot = p.debuff()
	config.ExtraCastCondition = b.gate(strike{a: a})
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		for _, t := range b.enemies(target, b.chained(a)()) {
			if lands(sim, t, spell) {
				p.apply(sim, t)
			}
		}
	}
	p.spell = b.register(config, a)
	return p.spell
}

// registerRush is Berserker Rush: a charge that leaps back out again. Raid bosses can't be rooted.
func (b *Barbarian) registerRush(a *coac.Ability) *core.Spell {
	return b.fire(strike{
		a:    a,
		base: func(*core.Simulation, *core.Spell, *core.Unit) float64 { return a.Value(1) + rushShare*b.rap() },
		before: func(sim *core.Simulation, _ *core.Unit) {
			if b.has(vengeanceForZuljin) {
				b.giveBlood(sim)
			}
		},
	})
}

// rushShare is the share of ranged attack power in Berserker Rush (BERSERKER_RUSH_RAP_COEFFICIENT).
const rushShare = 0.35

// registerSpite is Spite: three throws, a fifth of a second apart, then a leap back.
func (b *Barbarian) registerSpite(a *coac.Ability) *core.Spell {
	h := b.ability(spiteHit)
	blow := b.free(strike{
		a: h,
		base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
			return weaponHit(h, b.thrown(sim, spell, t), 0, 1)
		},
	})
	config := b.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: time.Duration(a.Effect(1).Amplitude) * time.Millisecond, NumTicks: 3,
			OnAction: func(sim *core.Simulation) { blow.Cast(sim, target) },
		})
	}
	return b.register(config, a)
}
