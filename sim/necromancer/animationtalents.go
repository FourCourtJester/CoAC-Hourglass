package necromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Animation's talents that answer commands and the minions' damage (AscensionNecromancerAbilities.cpp, ...Events.cpp and
// ...Auras.cpp).

// What the server has of a minion's Stamina, from its measurements: what it has by itself, what a Life Force's worth of it
// takes of the Necromancer's, and what the Necromancer's counts more there (LegacyOwnerStamina).
const (
	minionStamina      = 20.0
	staminaPerForce    = 0.2714
	ownerStaminaLegacy = 15.0
	// mightEvery is how often Sepulchral Might and Scourge Disciple are worked out again.
	mightEvery = 500 * time.Millisecond
	// archerHaste is what each Skeletal Archer gives with Scourge Disciple, in percent.
	archerHaste = 5.0
	// underkingMost is how many stacks of Underking bring a Greater Zombie.
	underkingMost = 10
	// ghoulsEvery is how often Army of the Dead looks for its one Abomination.
	ghoulsEvery = 2 * time.Second
	// diabolicalLasts is how long the server has Diabolical's stacks last, not the data's 30 sec.
	diabolicalLasts = 20 * time.Second
)

func (an *Animation) registerTalents() {
	an.registerBoneKing()
	an.registerDeadlyBond()
	an.registerForbiddenTechnique()
	an.registerUnderking()
	an.registerMindlessFury()
	an.registerSepulchralMight()
	an.registerScourgeDisciple()
	an.registerGhoulMastery()
	an.registerArmyOfTheDead()
	an.registerUnrelentingArmy()
	an.registerBoneClub()
	an.registerChomp()
	an.registerFetidMark()
	an.registerPlagueHorde()
	an.registerDiabolical()
}

// registerBoneKing is Bone King: a Command has a 15% chance to make the next Lichfrost or Blight free and instant.
func (an *Animation) registerBoneKing() {
	if !an.has(boneKing) {
		return
	}
	odds := an.chanceOf(boneKing)
	ready := an.ready(boneKingReady, func(s *coac.Spell) bool { return isLichfrost(s) || isBlight(s) }, true, true, nil)
	an.whenCommanded(func(sim *core.Simulation, _ *core.Unit) {
		if sim.Proc(odds, "Bone King") {
			ready.Activate(sim)
		}
	})
}

// registerDeadlyBond is Deadly Bond: a Command has a 30% chance to make the next one within 6 sec free.
func (an *Animation) registerDeadlyBond() {
	if !an.has(deadlyBond) {
		return
	}
	odds := an.chanceOf(deadlyBond)
	ready := an.ready(deadlyBondReady, isCommand, false, true, nil)
	an.whenCommanded(func(sim *core.Simulation, _ *core.Unit) {
		if sim.Proc(odds, "Deadly Bond") {
			ready.Activate(sim)
		}
	})
}

// animates are the buttons that Forbidden Technique has ready sooner: every summon that isn't a Raise.
func (an *Animation) animateSpells() []*core.Spell {
	var out []*core.Spell
	_, spells := coac.SimData()
	for _, sm := range an.minions.known {
		if s := spells.Spell(sm.cast); len(sm.when) == 0 && !isRaise(s) {
			if spell := an.g.GetSpell(core.ActionID{SpellID: int32(sm.cast)}); spell != nil {
				out = append(out, spell)
			}
		}
	}
	return out
}

// registerForbiddenTechnique is Forbidden Technique: a Command has the Animates ready a second sooner.
func (an *Animation) registerForbiddenTechnique() {
	if !an.has(forbidden) {
		return
	}
	by, animates := an.milliseconds(forbiddenSooner, 1), an.animateSpells()
	an.whenCommanded(func(sim *core.Simulation, _ *core.Unit) {
		for _, spell := range animates {
			sooner(sim, spell, by)
		}
	})
}

// registerUnderking is Underking: the tenth Command in a row, none 20 sec after the last, has a Bone Wraith, Tomb King or
// Plaguefather ready 15 sec sooner, whichever the dice pick, and raises a Greater Zombie.
func (an *Animation) registerUnderking() {
	if !an.has(underking) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(underkingStacks)
	by := an.milliseconds(underkingSooner, 0)
	stacks := an.g.RegisterAura(core.Aura{
		Label: "Underking", ActionID: core.ActionID{SpellID: underkingStacks},
		Duration: time.Duration(s.DurationMs()) * time.Millisecond, MaxStacks: underkingMost,
	})
	var great []*core.Spell
	for _, id := range []int{805032, 805044, 805048} {
		if spell := an.g.GetSpell(core.ActionID{SpellID: int32(id)}); spell != nil && an.knows(id) {
			great = append(great, spell)
		}
	}
	an.whenCommanded(func(sim *core.Simulation, _ *core.Unit) {
		stack(sim, stacks)
		if stacks.GetStacks() < underkingMost {
			return
		}
		stacks.Deactivate(sim)
		if len(great) > 0 {
			sooner(sim, great[int(sim.RandomFloat("Underking")*float64(len(great)))], by)
		}
		an.minions.raise(sim, greaterZombies, 1, 0)
	})
}

// registerMindlessFury is Mindless Fury: an Animate or a Command gives haste for 10 sec, up to five times. The text says 1%,
// and the server's data has 1% for attacks and 10% for casts.
func (an *Animation) registerMindlessFury() {
	if !an.has(mindlessFury) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(mindlessFuryBuff)
	a := an.g.AbilityOf(s)
	haste := an.haste(mindlessFuryBuff, "Mindless Fury", time.Duration(s.DurationMs())*time.Millisecond, int32(s.StackAmount), a.Value(1), a.Value(0))
	an.whenAnimated(func(sim *core.Simulation) { stack(sim, haste) })
}

// registerSepulchralMight is Sepulchral Might: spell power from the Raised minions' Stamina.
func (an *Animation) registerSepulchralMight() {
	id := an.rankOf(sepulchralMight2, sepulchralMight1)
	if id == 0 {
		return
	}
	_, spells := coac.SimData()
	share := an.g.AbilityOf(spells.Spell(id)).Value(0) / 100
	an.every(mightEvery, func() float64 {
		stamina := 0.0
		for _, m := range an.minions.all {
			if m.IsEnabled() && m.summon.cost > 0 {
				stamina += minionStamina + (an.g.GetStat(stats.Stamina)+ownerStaminaLegacy)*staminaPerForce*float64(m.summon.cost)
			}
		}
		return float64(int(stamina * share))
	}, func(sim *core.Simulation, was, now float64) { an.g.AddStatDynamic(sim, stats.SpellPower, now-was) })
}

// registerScourgeDisciple is Scourge Disciple: 5% spell haste for each Skeletal Archer up.
func (an *Animation) registerScourgeDisciple() {
	if !an.has(scourgeDisciple) {
		return
	}
	an.every(mightEvery, func() float64 { return 1 + archerHaste/100*float64(an.minions.up(skeletalArcher)) },
		func(_ *core.Simulation, was, now float64) { an.g.MultiplyCastSpeed(now / max(was, 1)) })
}

// every works a value out again at each period, from the start of the fight, and has change put it in the last one's place. The
// first has 0 there.
func (n *necro) every(period time.Duration, value func() float64, change func(sim *core.Simulation, was, now float64)) {
	n.g.RegisterResetEffect(func(sim *core.Simulation) {
		was := 0.0
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: period, TickImmediately: true, OnAction: func(sim *core.Simulation) {
			if now := value(); now != was {
				change(sim, was, now)
				was = now
			}
		}})
	})
}

// registerGhoulMastery is Ghoul Mastery: a Ghoul's damage has a 15% chance to turn it into a Frenzied Ghoul, 40% faster for 10
// sec.
func (an *Animation) registerGhoulMastery() {
	if !an.has(ghoulMastery) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(frenziedGhoul)
	odds, faster := an.chanceOf(ghoulMastery), 1+an.g.AbilityOf(s).Value(1)/100
	frenzied := an.minions.enrage(frenziedGhoul, "Frenzied Ghoul", time.Duration(s.DurationMs())*time.Millisecond,
		func(b *boons) { b.speed *= faster }, ghoul)
	an.whenMinionHits(func(sim *core.Simulation, m *minion, _ hit) {
		if aura := frenzied[m]; aura != nil && sim.Proc(odds, "Ghoul Mastery") {
			aura.Activate(sim)
		}
	})
}

// registerArmyOfTheDead is Army of the Dead: the Ghouls have 10% crit and haste while just one Abomination is up.
func (an *Animation) registerArmyOfTheDead() {
	if !an.has(armyOfTheDead) {
		return
	}
	_, spells := coac.SimData()
	a := an.g.AbilityOf(spells.Spell(armyOfTheDeadBuff))
	led := an.minions.enrage(armyOfTheDeadBuff, "Army of the Dead", core.NeverExpires, func(b *boons) {
		b.speed *= 1 + a.Value(0)/100
		b.crit += a.Value(1)
	}, ghoul)
	an.g.RegisterResetEffect(func(sim *core.Simulation) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: ghoulsEvery, OnAction: func(sim *core.Simulation) {
			one := an.minions.up(abomination) == 1
			for m, aura := range led {
				if one && m.IsEnabled() {
					aura.Activate(sim)
				} else {
					aura.Deactivate(sim)
				}
			}
		}})
	})
}

// registerUnrelentingArmy is Unrelenting Army: Harvest Plague's ticks have a 20% or 40% chance to raise a zombie for 15 sec.
func (an *Animation) registerUnrelentingArmy() {
	id := an.rankOf(unrelentingArmy2, unrelentingArmy1)
	if id == 0 {
		return
	}
	_, spells := coac.SimData()
	odds := an.chanceOf(id)
	an.whenHit(func(sim *core.Simulation, h hit) {
		if s := spells.Spell(int(h.spell.ActionID.SpellID)); h.dot && s != nil && s.SpellName == "Harvest Plague" && sim.Proc(odds, "Unrelenting Army") {
			an.minions.raise(sim, harvestZombies, 1, 0)
		}
	})
}

// registerBoneClub is Depravity's Bone Club: a minion's swing that crits has a 50% chance to deal 40% of its damage again as
// Shadow damage, which nothing raises.
func (an *Animation) registerBoneClub() {
	if !an.has(depravity) {
		return
	}
	_, spells := coac.SimData()
	odds, share := an.chanceOf(depravity), an.g.AbilityOf(spells.Spell(depravity)).Value(1)/100
	an.whenMinionHits(func(sim *core.Simulation, m *minion, h hit) {
		if h.crit && h.swing && sim.Proc(odds, "Depravity") {
			m.copy(sim, boneClub, h.target, h.damage*share)
		}
	})
}

// registerChomp is Chomp: each crit of an Abomination or a Decaying Colossus bites for Physical damage.
func (an *Animation) registerChomp() {
	if !an.has(chomp) {
		return
	}
	an.whenMinionHits(func(sim *core.Simulation, m *minion, h hit) {
		if h.crit && m.is(abomination, colossus) {
			m.derived(chompHit, 1).Cast(sim, h.target)
		}
	})
}

// registerFetidMark is Fetid Mark: the Necromancer's Shadow damage has the enemy take 1% more from Skeletal Warriors for 10
// sec, up to ten times.
func (an *Animation) registerFetidMark() {
	if !an.has(fetidMark) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(fetidMarkDebuff)
	each := an.g.AbilityOf(s).Value(0) / 100
	marks := an.g.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label: "Fetid Mark", ActionID: core.ActionID{SpellID: fetidMarkDebuff},
			Duration: time.Duration(s.DurationMs()) * time.Millisecond, MaxStacks: int32(s.StackAmount),
		})
	})
	warriors := map[*core.Unit]bool{}
	for _, m := range an.minions.all {
		if m.is(greaterWarrior) {
			warriors[&m.Unit] = true
		}
	}
	for _, target := range an.g.Env.Encounter.TargetUnits {
		mark := marks.Get(target)
		target.AddDynamicDamageTakenModifier(func(_ *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if warriors[spell.Unit] && mark.IsActive() {
				result.Damage *= 1 + each*float64(mark.GetStacks())
			}
		})
	}
	an.whenHit(func(sim *core.Simulation, h hit) {
		if h.spell.SpellSchool.Matches(core.SpellSchoolShadow) {
			stack(sim, marks.Get(h.target))
		}
	})
}

// registerPlagueHorde is Plague Horde: a minion's damage has a 10% chance to give it 10% crit for 5 sec and have it spread
// Zombie Plague. A cast rolls once, however many it hits; swings and ticks roll for each (since live-2026-12-20).
func (an *Animation) registerPlagueHorde() {
	if !an.has(plagueHorde) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(plagueHordeBuff)
	odds, crit := an.chanceOf(plagueHorde), an.g.AbilityOf(s).Value(0)
	horde := an.minions.enrage(plagueHordeBuff, "Plague Horde", time.Duration(s.DurationMs())*time.Millisecond, func(b *boons) { b.crit += crit })
	an.whenMinionHits(func(sim *core.Simulation, m *minion, h hit) {
		if !h.swing && !h.dot {
			if m.rolled == h.spell && m.rolledAt == sim.CurrentTime {
				return
			}
			m.rolled, m.rolledAt = h.spell, sim.CurrentTime
		}
		if !sim.Proc(odds, "Plague Horde") {
			return
		}
		horde[m].Activate(sim)
		m.emits.Cast(sim, h.target)
	})
}

// registerDiabolical is Diabolical: each spell gives a stack, up to 15, and Crypt Swarm deals 10% more for each, using one up
// with every hit.
func (an *Animation) registerDiabolical() {
	if !an.has(diabolical) || an.swarmHit == nil {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(diabolicalStacks)
	each := an.g.AbilityOf(s).Value(0) / 100
	stacks := an.g.RegisterAura(core.Aura{
		Label: "Diabolical", ActionID: core.ActionID{SpellID: diabolicalStacks},
		Duration: diabolicalLasts, MaxStacks: int32(s.StackAmount),
		OnStacksChange: func(_ *core.Aura, _ *core.Simulation, from, to int32) {
			an.swarmHit.DamageMultiplier *= (1 + each*float64(to)) / (1 + each*float64(from))
		},
	})
	an.whenCast(func(sim *core.Simulation) { stack(sim, stacks) })
	an.whenHit(func(sim *core.Simulation, h hit) {
		if h.spell == an.swarmHit && stacks.IsActive() {
			stacks.RemoveStack(sim)
			if stacks.GetStacks() == 0 {
				stacks.Deactivate(sim)
			}
		}
	})
}
