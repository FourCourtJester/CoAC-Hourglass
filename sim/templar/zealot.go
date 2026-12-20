package templar

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Zealot: two weapons, and the off hand's Zealotry after nearly everything (AscensionTemplar.cpp,
// AscensionTemplarEvents.cpp).
type zealot struct {
	offHand *core.Spell
	// fury is Divine Fury, in Vindication's place while furious is up, which counted brings about.
	fury    *core.Spell
	counted *core.Aura
	furious *core.Aura
	cracked core.AuraArray

	penance   core.AuraArray
	delivered *core.Spell
	mightily  *core.Aura
	// finest is Heaven's Finest, and finestPace the Energy it brings at its most.
	finest     *core.Aura
	finestPace *core.Aura
	creed      *core.Aura
	zealously  *core.Aura
}

func (t *Templar) registerZealot() {
	if t.g.HasOHWeapon() {
		t.registerZealotry()
	}
	if t.has(ironPenance) {
		t.penance = t.targetAuras("Iron Penance", ironPenanceDebuff, nil)
	}
	if t.has(deliverance) {
		t.delivered = t.copySpell(deliveranceHit)
	}
	if t.has(mightOfAggramar) {
		t.mightily = t.buff("Might of Aggramar", aggramarStacks)
	}
	if t.has(heavensFinest) {
		t.finest = t.buff("Heaven's Finest", finestStacks)
		t.finestPace = t.buff("The Finest of Heaven", finestEnergy)
		pace := 1 + t.value(finestEnergy, 0)/100
		t.finestPace.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
			t.g.ResetEnergyTick(sim)
			t.g.EnergyTickMultiplier *= pace
		})
		t.finestPace.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
			t.g.ResetEnergyTick(sim)
			t.g.EnergyTickMultiplier /= pace
		})
	}
	if t.has(unbrokenCreed) {
		t.creed = t.buff("Unbroken Creed", creedStacks)
	}
}

// registerZealotry is Zealotry, a Holy strike with the off hand's weapon. Being Holy, it's spared the half
// that an off hand's damage loses (Spell::EffectWeaponDmg takes no total percent for it); the scripts have
// Bursting Impact raise it all the same.
func (t *Templar) registerZealotry() {
	burst := 1.0
	if t.has(burstingImpact) {
		burst += t.value(burstingImpact, 0) / 100
		t.g.AutoAttacks.OHConfig().DamageMultiplier *= burst
	}
	a := t.ability(zealotry)
	t.offHand = t.free(strike{
		a: a,
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return weaponHit(a, t.g.AutoAttacks.OH().CalculateNormalizedWeaponDamage(sim, spell.MeleeAttackPower()), 0) * burst
		},
		each: func(sim *core.Simulation, hit blow) {
			if hit.dealt > 0 {
				t.zealotryHit(sim, hit.target)
			}
		},
		done: func(sim *core.Simulation, _ *core.Unit) {
			if t.chain.IsActive() {
				stack(sim, t.triggered)
			}
		},
	})
	t.offHand.ProcMask = core.ProcMaskMeleeOHSpecial
	if t.has(divineFuryTalent) {
		t.counted = t.buff("Divine Fury Count", divineFuryCount)
		t.furious = t.buff("Divine Fury", divineFuryReady)
	}
}

// zeal triggers Zealotry on the target, with Blade Sermon's chance to do so twice if sermon.
func (t *Templar) zeal(sim *core.Simulation, target *core.Unit, sermon bool) {
	if t.offHand == nil {
		return
	}
	t.offHand.Cast(sim, target)
	if id := t.rank(bladeSermon2, bladeSermon1); sermon && id != 0 && t.rolls(sim, id) {
		t.zeal(sim, target, false)
	}
}

// zealotryHit is what a hit of Zealotry brings.
func (t *Templar) zealotryHit(sim *core.Simulation, target *core.Unit) {
	if t.counted != nil {
		stack(sim, t.counted)
		if t.counted.GetStacks() >= t.counted.MaxStacks {
			t.counted.Deactivate(sim)
			t.furious.Activate(sim)
		}
	}
	if t.penance != nil {
		stack(sim, t.penance.Get(target))
	}
	if t.rolls(sim, paladinTraining) {
		t.g.AutoAttacks.MHAuto().Cast(sim, target)
	}
}

// zealous is Oath: Vindication: an ability's hit, or the tick of its damage over time (since
// live-2026-12-19.2), triggers Zealotry now and then.
func (t *Templar) zealous(sim *core.Simulation, target *core.Unit) {
	if oaths := t.stacks(oathVindication); oaths > 0 && sim.Proc(t.whole(oathVindication, 0)/100*oaths, "Oath: Vindication") {
		t.zeal(sim, target, true)
	}
}

// deliver is Deliverance: a crit of Vindication, Righteous Lunge or Divine Fury deals more Physical damage.
func (t *Templar) deliver(sim *core.Simulation, hit blow) {
	if t.delivered != nil && hit.crit {
		copyHit(sim, t.delivered, hit.target, hit.dealt*t.value(deliverance, 0)/100)
	}
}

// registerVindication is Vindication, which triggers Zealotry. Once Zealotry has struck ten times, the button
// is Divine Fury: free, on every enemy near, and wearing their armor down. Zealotry keeps counting while it
// is, and ten more have it again (since live-2026-12-19.2).
func (t *Templar) registerVindication(a *coac.Ability) *core.Spell {
	s := strike{
		a:    a,
		base: t.rolled(a, 0),
		each: func(sim *core.Simulation, hit blow) {
			if hit.dealt > 0 {
				t.deliver(sim, hit)
				t.zeal(sim, hit.target, true)
			}
		},
		cost: func() float64 {
			if up(t.furious) {
				return 0
			}
			return 1
		},
	}
	if t.has(divineFuryTalent) {
		t.registerFury()
	}
	config := t.hitSpell(a)
	config.ExtraCastCondition = t.gate(s)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if up(t.furious) {
			t.becomes(sim, target, spell, t.fury)
			return
		}
		oaths := t.chain.GetStacks()
		t.strike(sim, target, spell, s, true)
		t.cast(sim, target, a, oaths)
	}
	return t.register(config, s)
}

func (t *Templar) registerFury() {
	each := t.value(divineFuryArmor, 0) / 100
	t.cracked = t.targetAuras("Divine Fury", divineFuryArmor, func(u *core.Unit, aura *core.Aura) {
		aura.OnStacksChange = func(_ *core.Aura, _ *core.Simulation, from, to int32) {
			u.PseudoStats.ArmorMultiplier *= (1 + each*float64(to)) / (1 + each*float64(from))
		}
	})
	a := t.ability(divineFury)
	t.fury = t.turned(strike{
		a:       a,
		targets: func() int { return 0 },
		base:    t.rolled(a, 0),
		each: func(sim *core.Simulation, hit blow) {
			if hit.dealt > 0 {
				t.deliver(sim, hit)
				t.zeal(sim, hit.target, true)
				stack(sim, t.cracked.Get(hit.target))
			}
		},
		done: func(sim *core.Simulation, _ *core.Unit) {
			t.furious.Deactivate(sim)
		},
	})
}

// registerUpheaval is Righteous Upheaval, on up to five enemies.
func (t *Templar) registerUpheaval(a *coac.Ability) *core.Spell {
	return t.fire(strike{a: a, targets: func() int { return a.MaxAffectedTargets }, base: t.rolled(a, 0)})
}

// registerZealLibram is Libram of Zeal: melee haste, and an ability's hits have Righteous Upheaval back
// sooner.
func (t *Templar) registerZealLibram(a *coac.Ability) *core.Spell {
	t.zealously = t.hasted(t.buff(a.SpellName, a.ID), a.Value(1))
	return t.read(a, t.zealously)
}

// registerGolganneth is Force of Golganneth: Holy damage around the character at once and every second, with
// Zealotry for each enemy struck.
func (t *Templar) registerGolganneth(a *coac.Ability) *core.Spell {
	h := t.ability(golgannethHit)
	pulse := t.free(strike{
		a: h, targets: func() int { return h.MaxAffectedTargets }, base: t.rolled(h, 0),
		each: func(sim *core.Simulation, hit blow) {
			if hit.landed {
				t.zeal(sim, hit.target, false)
			}
		},
	})
	every := time.Duration(a.Effect(2).Amplitude) * time.Millisecond
	config := t.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: every, NumTicks: 1 + int(length(a)/every), TickImmediately: true,
			OnAction: func(sim *core.Simulation) { pulse.Cast(sim, target) },
		})
	}
	return t.register(config, strike{a: a})
}

// registerNorgannon is Norgannon's Wrath: a leap, then a blast a second and a half later that no resistance
// lessens.
func (t *Templar) registerNorgannon(a *coac.Ability) *core.Spell {
	h := t.ability(norgannonHit)
	blast := t.free(strike{a: h, targets: func() int { return h.MaxAffectedTargets }, base: t.rolled(h, 0)})
	blast.Flags |= core.SpellFlagIgnoreResists
	config := t.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		scheduled(sim, time.Duration(a.Value(1))*time.Millisecond, func(sim *core.Simulation) { blast.Cast(sim, target) })
	}
	return t.register(config, strike{a: a})
}

// able is what the hit of an ability brings a Zealot.
func (t *Templar) able(sim *core.Simulation, a *coac.Ability) {
	if up(t.zealously) {
		sooner(sim, t.casts[upheaval], t.cut(zealLibramCut))
	}
	t.landed(sim, a)
}

// landed is what an ability brings a Zealot as it lands, with damage or, for Condemn and Blade of Faith, none
// (since live-2026-12-19.2): Heaven's Finest and Unbroken Creed.
func (t *Templar) landed(sim *core.Simulation, a *coac.Ability) {
	if t.finest != nil {
		t.ascend(sim)
	}
	if t.creed != nil && !t.breaker(a) && a.ID != divineFury {
		stack(sim, t.creed)
	}
}

// ascend is a stack of Heaven's Finest, each with its full duration again (since live-2026-12-19.2). At its
// most it doubles the pace of Energy, for a while that more of it doesn't make longer.
func (t *Templar) ascend(sim *core.Simulation) {
	stack(sim, t.finest)
	if t.finest.GetStacks() >= t.finest.MaxStacks && !t.finestPace.IsActive() {
		t.finestPace.Activate(sim)
	}
}

// spendCreed uses Unbroken Creed up: an auto attack for each stack.
func (t *Templar) spendCreed(sim *core.Simulation) {
	swings := int(t.creed.GetStacks())
	t.creed.Deactivate(sim)
	for i := 0; i < swings; i++ {
		t.g.AutoAttacks.MHAuto().Cast(sim, t.g.CurrentTarget)
	}
}

// condemnZealously is Condemnation: damage of Condemn, Holy Cleave and Blade of Faith triggers Zealotry now
// and then.
func (t *Templar) condemnZealously(sim *core.Simulation, target *core.Unit) {
	if t.rolls(sim, condemnZealotry) {
		t.proc(func() { t.zeal(sim, target, true) })
	}
}

// mighty is Might of Aggramar: a melee hit speeds up Condemn and Blade of Faith now and then.
func (t *Templar) mighty(sim *core.Simulation) {
	if t.rolls(sim, mightOfAggramar) {
		stack(sim, t.mightily)
	}
}

// tickPace is what Might of Aggramar leaves of the time between ticks.
func (t *Templar) tickPace() float64 {
	if t.mightily == nil {
		return 1
	}
	return 1 + t.value(aggramarStacks, 0)/100*stacksOf(t.mightily)
}

// whiteHit is what an auto attack's hit brings: Devotion of Khaz'goroth has the Librams back sooner, Libram
// of Consecration by its first effect and the others by its second (since live-2026-12-19.2).
func (t *Templar) whiteHit(sim *core.Simulation) {
	if !t.has(devotion) {
		return
	}
	sooner(sim, t.casts[consecration], t.cut(devotionCut))
	others := time.Duration(-t.value(devotionCut, 1)) * time.Millisecond
	for _, id := range []int{tenacity, gracesLibram, zealLibram, fervor} {
		sooner(sim, t.casts[id], others)
	}
}

// chakraEnergy is the Energy Chakra of Power gives for a melee hit.
func chakraEnergy(crit bool) float64 {
	if crit {
		return 3
	}
	return 1
}
