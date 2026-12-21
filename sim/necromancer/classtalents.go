package necromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The class tree's talents that answer damage and casts, for every spec.

// studyGiant is how much more Study of Death does for a hit of an Abomination or a Decaying Colossus.
const (
	studyGiant = time.Second
	// foulEvery is how often Foul Invocation's cloud strikes.
	foulEvery = 2 * time.Second
)

// registerClassTalents registers the class tree's talents, which any spec may have.
func (n *necro) registerClassTalents() {
	n.registerOverwhelmingForce()
	n.registerTears()
	n.registerStudyOfDeath()
	n.registerFrostRunes()
	n.registerFoulInvocation()
	n.registerPutridSummoner()
	n.registerReliquary()
}

// registerOverwhelmingForce is Overwhelming Force: the minions' damage has a 5% chance to give 2 Runic Power and 2% of
// maximum mana.
func (n *necro) registerOverwhelmingForce() {
	if !n.has(overwhelmingForce) {
		return
	}
	_, spells := coac.SimData()
	a, odds := n.g.AbilityOf(spells.Spell(overwhelmingGives)), n.chanceOf(overwhelmingForce)
	mana := n.g.NewManaMetrics(a.ActionID())
	n.rpMetricsFor(overwhelmingGives)
	n.whenMinionHits(func(sim *core.Simulation, _ *minion, _ hit) {
		if sim.Proc(odds, "Overwhelming Force") {
			n.g.AddMana(sim, n.g.MaxMana()*a.Value(0)/100, mana)
			n.gainRP(sim, overwhelmingGives, a.Value(1)/10)
		}
	})
}

// registerTears is Tears of Lordaeron: a direct crit gives 3% of maximum mana and 9% of maximum Runic Power, and a periodic
// one 1% of maximum mana.
func (n *necro) registerTears() {
	if !n.has(tearsOfLordaeron) {
		return
	}
	_, spells := coac.SimData()
	direct, periodic := n.g.AbilityOf(spells.Spell(tearsDirect)), n.g.AbilityOf(spells.Spell(tearsPeriodic))
	mana := n.g.NewManaMetrics(direct.ActionID())
	n.rpMetricsFor(tearsDirect)
	n.whenHit(func(sim *core.Simulation, h hit) {
		if !h.crit {
			return
		}
		if h.dot {
			n.g.AddMana(sim, n.g.MaxMana()*periodic.Value(0)/100, mana)
			return
		}
		n.g.AddMana(sim, n.g.MaxMana()*direct.Value(1)/100, mana)
		n.gainRP(sim, tearsDirect, n.g.MaxRunicPower()*direct.Value(0)/100)
	})
}

// registerStudyOfDeath is Study of Death: Unholy Frenzy raises five Greater Zombies, and each of the minions' Physical and
// Frost hits has a chance, its 302597's ProcChance (35%), to have it ready sooner: a second more for an Abomination's or
// a Decaying Colossus' hit (since live-2026-12-20).
func (n *necro) registerStudyOfDeath() {
	if !n.has(studyOfDeath) {
		return
	}
	_, spells := coac.SimData()
	zombies := int(n.g.AbilityOf(spells.Spell(studyZombies)).Value(0))
	by := n.milliseconds(studySooner, 0)
	chance := n.chanceOf(studySooner)
	frenzy := n.spellOf(unholyFrenzy)
	n.whenFrenzied(func(sim *core.Simulation) { n.minions.raise(sim, greaterZombies, zombies, 0) })
	n.whenMinionHits(func(sim *core.Simulation, m *minion, h hit) {
		if !h.spell.SpellSchool.Matches(core.SpellSchoolPhysical|core.SpellSchoolFrost) ||
			sim.RandomFloat("Study of Death") >= chance {
			return
		}
		if e := m.summon.entry; e == abomination || e == colossus {
			sooner(sim, frenzy, by+studyGiant)
			return
		}
		sooner(sim, frenzy, by)
	})
}

// registerFrostRunes is Frost Runes: the Necromancer's magic damage has a 5% chance to give 10% haste for 12 sec.
func (n *necro) registerFrostRunes() {
	if !n.has(frostRunes) {
		return
	}
	_, spells := coac.SimData()
	s := spells.Spell(frostRunesBuff)
	a, odds := n.g.AbilityOf(s), n.chanceOf(frostRunes)
	haste := n.haste(frostRunesBuff, "Frost Runes", time.Duration(s.DurationMs())*time.Millisecond, 1, a.Value(0), a.Value(1))
	n.whenHit(func(sim *core.Simulation, h hit) {
		if !h.swing && !h.spell.SpellSchool.Matches(core.SpellSchoolPhysical) && sim.Proc(odds, "Frost Runes") {
			haste.Activate(sim)
			haste.SetStacks(sim, 1)
		}
	})
}

// haste registers a buff of the Necromancer's that gives casts and attacks each a percent of haste for every stack. The
// minions attack as fast as the Necromancer casts, from the next time the server works that out.
func (n *necro) haste(id int, label string, duration time.Duration, stacks int32, casts, attacks float64) *core.Aura {
	return n.g.RegisterAura(core.Aura{
		Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: duration, MaxStacks: stacks,
		OnStacksChange: func(_ *core.Aura, sim *core.Simulation, from, to int32) {
			n.g.MultiplyCastSpeed((1 + casts/100*float64(to)) / (1 + casts/100*float64(from)))
			if attacks != 0 {
				n.g.MultiplyAttackSpeed(sim, (1+attacks/100*float64(to))/(1+attacks/100*float64(from)))
			}
		},
	})
}

// registerFoulInvocation is Foul Invocation: for 20 sec, the Necromancer and each minion spread a cloud that strikes the
// enemies every 2 sec, and the minions deal 15% more. The Stamina isn't played.
func (n *necro) registerFoulInvocation() {
	_, spells := coac.SimData()
	s := spells.Spell(foulInvocation)
	if s == nil || !n.knows(foulInvocation) {
		return
	}
	a, cloud := n.g.AbilityOf(s), n.g.AbilityOf(spells.Spell(foulCloud))
	config := n.hitSpell(cloud)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, spell *core.Spell) {
		for _, enemy := range sim.Encounter.TargetUnits {
			spell.CalcAndDealDamage(sim, enemy, cloud.Roll(sim, 0), spell.OutcomeMagicHitAndCrit)
		}
	}
	own := n.g.RegisterSpell(config)
	more := a.Value(2) / 100
	lasts := time.Duration(s.DurationMs()) * time.Millisecond
	buff := n.minions.armyBuff(foulInvocation, "Foul Invocation", lasts, 1, func(b *boons, stacks float64) { b.damage *= 1 + more*stacks })

	button := n.g.SpellConfig(a)
	button.ProcMask = core.ProcMaskEmpty
	button.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		buff.Activate(sim)
		buff.SetStacks(sim, 1)
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period: foulEvery, NumTicks: int(lasts / foulEvery), TickImmediately: true,
			OnAction: func(sim *core.Simulation) {
				own.Cast(sim, n.g.CurrentTarget)
				for _, m := range n.minions.all {
					if m.IsEnabled() && !m.kind.stationary && m.cloud != nil {
						m.cloud.Cast(sim, n.g.CurrentTarget)
					}
				}
			},
		})
	}
	n.g.RegisterSpell(button)
}

// registerPutridSummoner is Putrid Summoner: crit against Humanoids while the minions are in Undead: Assault. The other
// stances' boons are for threat and for being hit.
func (n *necro) registerPutridSummoner() {
	if !n.has(putridSummoner) || n.stance != undeadAssault {
		return
	}
	for _, target := range n.g.Env.Encounter.TargetUnits {
		if target.MobType != proto.MobType_MobTypeHumanoid {
			// The sim has no crit against one enemy and not another.
			return
		}
	}
	_, spells := coac.SimData()
	crit := n.g.AbilityOf(spells.Spell(putridSummoner)).Value(0) * core.CritRatingPerCritChance
	n.g.AddStats(stats.Stats{stats.SpellCrit: crit, stats.MeleeCrit: crit})
}

// registerReliquary is the Frozen Reliquary that the Necromancer makes before the fight: used once, it gives 30% of the
// missing mana.
func (n *necro) registerReliquary() {
	_, spells := coac.SimData()
	s := spells.Spell(reliquary)
	if s == nil || !n.has(createReliquary) {
		return
	}
	a := n.g.AbilityOf(s)
	mana := n.g.NewManaMetrics(a.ActionID())
	used := false
	n.g.RegisterResetEffect(func(*core.Simulation) { used = false })
	config := n.g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return !used }
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		used = true
		n.g.AddMana(sim, (n.g.MaxMana()-n.g.CurrentMana())*a.Value(0)/100, mana)
	}
	n.g.RegisterSpell(config)
}
