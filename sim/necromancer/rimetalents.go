package necromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Rime's talents that answer commands and the minions' damage, and Army of the North.

const (
	// championEvery is how often Champion of Kel'thuzad has the Champions ready sooner, and by how much.
	championEvery = 5 * time.Second
	// northEvery is how often Army of the North raises a frost giant, and northRunic the Runic Power that comes with it.
	northEvery = 3 * time.Second
	northRunic = 30.0
	// blessingEvery is which Commands bring Ner'zhul's Blessing.
	blessingEvery = 3
	// iceWarrior is what each Skeletal Warrior and Rogue adds to Ice Barrage with Blood and Ice.
	iceWarrior = 0.08
	// dominionEvery is how often Dominion of Frost may come.
	dominionEvery = time.Second
	kirinTorRunic = 10.0
)

// champions are the spells that Champion of Kel'thuzad has ready sooner.
var champions = []int{805049, 807811, 807813}

func (r *Rime) registerTalents() {
	r.registerTundraWarriors()
	r.registerCommandTalents()
	r.registerGiantBones()
	r.registerDominion()
	r.registerDeathAndIce()
	r.registerChampions()
	r.registerHarrowingWinds()
	r.registerArmyOfTheNorth()
	if r.frozenBodies != nil {
		r.whenMinionHits(func(sim *core.Simulation, _ *minion, h hit) {
			if h.crit && !h.swing && h.spell.SpellSchool.Matches(core.SpellSchoolFrost) {
				stack(sim, r.frozenBodies)
			}
		})
	}
}

// registerTundraWarriors is Tundra Warriors: any spell has a 25% chance to give the minions 4% crit for 10 sec, up to three
// times.
func (r *Rime) registerTundraWarriors() {
	if !r.has(tundraWarriors) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(tundraBuff)
	odds, each := r.chanceOf(tundraWarriors), r.g.AbilityOf(s).Value(0)
	buff := r.minions.armyBuff(tundraBuff, "Tundra Warriors", time.Duration(s.DurationMs())*time.Millisecond, int32(s.StackAmount),
		func(b *boons, stacks float64) { b.crit += each * stacks })
	r.whenCast(func(sim *core.Simulation) {
		if sim.Proc(odds, "Tundra Warriors") {
			stack(sim, buff)
		}
	})
}

// registerCommandTalents are what a Command may bring: an Ice Barrage that's ready and instant (Refreshing Chill, likelier
// with Frigid Winds), every third time a Lichfrost that crits (Ner'zhul's Blessing), and Runic Power (Raising the Kirin Tor).
func (r *Rime) registerCommandTalents() {
	if r.has(refreshingChill) && r.iceBarrage != nil {
		odds := r.chanceOf(refreshingChill)
		ready := r.ready(chillReady, isIceBarrage, true, false, nil)
		r.whenCommanded(func(sim *core.Simulation, _ *core.Unit) {
			if sim.Proc(odds, "Refreshing Chill") {
				sooner(sim, r.iceBarrage, core.NeverExpires)
				ready.Activate(sim)
			}
		})
	}
	if r.has(nerzhulsBlessing) {
		ready := r.ready(blessingReady, isLichfrost, false, false, func(spell *core.Spell, on bool) {
			if on {
				spell.BonusCritRating += 100 * core.CritRatingPerCritChance
			} else {
				spell.BonusCritRating -= 100 * core.CritRatingPerCritChance
			}
		})
		commands := 0
		r.g.RegisterResetEffect(func(*core.Simulation) { commands = 0 })
		r.whenCommanded(func(sim *core.Simulation, _ *core.Unit) {
			if commands++; commands%blessingEvery == 0 {
				ready.Activate(sim)
			}
		})
	}
	if r.has(raisingKirinTor) {
		odds := r.chanceOf(raisingKirinTor)
		r.rpMetricsFor(raisingKirinTor)
		r.whenCommanded(func(sim *core.Simulation, _ *core.Unit) {
			if sim.Proc(odds, "Raising the Kirin Tor") {
				r.gainRP(sim, raisingKirinTor, kirinTorRunic)
			}
		})
	}
}

// registerGiantBones is Giant Bones: Unholy Frenzy raises a Rotting Frost Giant for as long as it lasts.
func (r *Rime) registerGiantBones() {
	if !r.has(giantBonesTalent) {
		return
	}
	r.whenFrenzied(func(sim *core.Simulation) { r.minions.raise(sim, giantBones, 1, r.minions.frenzyLasts) })
}

// registerDominion is Dominion of Frost: a minion's crit has Unholy Frenzy ready 3 sec sooner, once a second.
func (r *Rime) registerDominion() {
	if !r.has(dominionOfFrost) {
		return
	}
	by, frenzy := r.milliseconds(dominionSooner, 0), r.spellOf(unholyFrenzy)
	next := time.Duration(0)
	r.g.RegisterResetEffect(func(*core.Simulation) { next = 0 })
	r.whenMinionHits(func(sim *core.Simulation, _ *minion, h hit) {
		if h.crit && sim.CurrentTime >= next {
			next = sim.CurrentTime + dominionEvery
			sooner(sim, frenzy, by)
		}
	})
}

// registerDeathAndIce is Death and Ice: 10% crit for the minions while a Skeletal Mage is up.
func (r *Rime) registerDeathAndIce() {
	if !r.has(deathAndIce) {
		return
	}
	_, spells := coac.SimData()
	crit := r.g.AbilityOf(spells.Spell(deathAndIceCrit)).Value(1)
	r.every(mightEvery, func() float64 {
		if r.minions.up(skeletalMage) > 0 {
			return crit
		}
		return 0
	}, func(sim *core.Simulation, was, now float64) {
		r.minions.change(sim, func(b *boons) { b.crit += now - was })
	})
}

// barrageMore is what Blood and Ice has Ice Barrage deal: 8% more for each Skeletal Warrior and Rogue.
func (r *Rime) barrageMore() float64 {
	if !r.has(bloodAndIce) {
		return 1
	}
	return 1 + iceWarrior*float64(r.minions.up(greaterWarrior, skeletalRogue))
}

// registerChampions is Champion of Kel'thuzad: in Lich Form, the Champions are ready twice as fast.
func (r *Rime) registerChampions() {
	if !r.has(championOf) || !r.knows(lichForm) {
		return
	}
	r.g.RegisterResetEffect(func(sim *core.Simulation) {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: championEvery, OnAction: func(sim *core.Simulation) {
			for _, id := range champions {
				sooner(sim, r.g.GetSpell(core.ActionID{SpellID: int32(id)}), championEvery)
			}
		}})
	})
}

// registerHarrowingWinds is Harrowing Winds: Glacial Impact deals half its damage again to the enemies near its target, which
// nothing raises. Each of them it strikes may bring Soulfreeze, as any Frost damage may.
func (r *Rime) registerHarrowingWinds() {
	if !r.has(harrowingWinds) || r.glacialImpact == nil {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(harrowingHit)
	a, share := r.g.AbilityOf(s), r.g.AbilityOf(spells.Spell(harrowingWinds)).Value(0)/100
	splash := r.derive(r.g.RegisterSpell(core.SpellConfig{
		ActionID: a.ActionID(), SpellSchool: a.School(), ProcMask: core.ProcMaskProc,
		Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagIgnoreModifiers,
		DamageMultiplier: 1, ThreatMultiplier: 1,
	}))
	r.whenHit(func(sim *core.Simulation, h hit) {
		if h.spell != r.glacialImpact {
			return
		}
		for _, enemy := range among(sim, h.target, s.MaxAffectedTargets+1)[1:] {
			splash.CalcAndDealDamage(sim, enemy, h.damage*share, splash.OutcomeAlwaysHit)
		}
	})
}

// registerArmyOfTheNorth is Army of the North: for 15 sec, a Rotting Frost Giant and 30 Runic Power as it's cast and every 3
// sec, and all of the minions' swings and spells that hit crit.
func (r *Rime) registerArmyOfTheNorth() {
	if !r.knows(armyOfTheNorth) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(armyOfTheNorth)
	a := r.g.AbilityOf(s)
	lasts := time.Duration(s.DurationMs()) * time.Millisecond
	crit := a.Value(2)
	buff := r.minions.armyBuff(armyOfTheNorth, "Army of the North", lasts, 1, func(b *boons, stacks float64) { b.crit += crit * stacks })
	r.rpMetricsFor(armyOfTheNorth)
	config := r.g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		buff.Activate(sim)
		buff.SetStacks(sim, 1)
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: northEvery, NumTicks: int(lasts/northEvery) + 1, TickImmediately: true,
			OnAction: func(sim *core.Simulation) {
				r.minions.raise(sim, northGiants, 1, 0)
				r.gainRP(sim, armyOfTheNorth, northRunic)
			},
		})
	}
	r.g.RegisterSpell(config)
}
