package necromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// What the Necromancer's talents give all their minions (SPELL_EFFECT_ASCENSION_APPLY_AURA_TO_SUMMONS), those raised later too.

// boons are what a minion has from talents, as shares and, for crit, a chance in percent.
type boons struct {
	damage, frost, speed float64
	crit                 float64
}

// noBoons is a minion with none.
var noBoons = boons{damage: 1, frost: 1, speed: 1}

// with is both minions' boons together.
func (b boons) with(o boons) boons {
	return boons{damage: b.damage * o.damage, frost: b.frost * o.frost, speed: b.speed * o.speed, crit: b.crit + o.crit}
}

// armyPeriod is how often the server works out again what its minions take from the Necromancer (Scale).
const armyPeriod = time.Second

// change changes what all the minions have.
func (ms *minions) change(sim *core.Simulation, how func(*boons)) {
	how(&ms.boons)
	ms.syncAll(sim)
}

// syncAll gives the minions up what they have coming.
func (ms *minions) syncAll(sim *core.Simulation) {
	for _, m := range ms.all {
		if m.IsEnabled() {
			m.sync(sim)
		}
	}
}

// sync gives the minion what all of them have, its own, and the Necromancer's haste: a minion attacks as fast as they cast.
// Haste rating comes with the stats it inherits.
func (m *minion) sync(sim *core.Simulation) {
	if !m.IsEnabled() {
		// It has them once it's raised.
		return
	}
	want := m.ms.boons.with(m.own)
	want.speed *= m.ms.n.g.PseudoStats.CastSpeedMultiplier
	was := m.given
	if want == was {
		return
	}
	m.given = want
	m.PseudoStats.DamageDealtMultiplier *= want.damage / was.damage
	m.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexFrost] *= want.frost / was.frost
	if by := (want.crit - was.crit) * core.CritRatingPerCritChance; by != 0 {
		m.AddStatsDynamic(sim, stats.Stats{stats.MeleeCrit: by, stats.SpellCrit: by})
	}
	if want.speed != was.speed {
		m.MultiplyAttackSpeed(sim, want.speed/was.speed)
	}
}

// musters starts the fight with the minions' boons as they are before any buff, and works them out again every second.
func (ms *minions) musters() {
	steady := noBoons
	_, spells := coac.SimData()
	if id := ms.n.rankOf(crownsCall2, crownsCall1); id != 0 {
		steady.frost *= 1 + ms.n.g.AbilityOf(spells.Spell(id)).Value(0)/100
	}
	ms.n.g.RegisterResetEffect(func(sim *core.Simulation) {
		ms.boons = steady
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: armyPeriod, OnAction: ms.syncAll})
	})
}

// armyBuff registers a buff of the Necromancer's that changes what their minions have by each of its stacks.
func (ms *minions) armyBuff(id int, label string, duration time.Duration, stacks int32, each func(b *boons, stacks float64)) *core.Aura {
	// What the buff gives now, so that a change of stacks replaces it.
	apply := func(sim *core.Simulation, from, to int32) {
		ms.change(sim, func(b *boons) {
			was, now := noBoons, noBoons
			each(&was, float64(from))
			each(&now, float64(to))
			b.damage *= now.damage / was.damage
			b.frost *= now.frost / was.frost
			b.speed *= now.speed / was.speed
			b.crit += now.crit - was.crit
		})
	}
	return ms.n.g.RegisterAura(core.Aura{
		Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: duration, MaxStacks: max(1, stacks),
		OnStacksChange: func(_ *core.Aura, sim *core.Simulation, from, to int32) { apply(sim, from, to) },
	})
}

// stack gives the buff one more stack, up to its most, and starts it over.
func stack(sim *core.Simulation, aura *core.Aura) {
	aura.Activate(sim)
	aura.SetStacks(sim, min(aura.MaxStacks, aura.GetStacks()+1))
}

// enrage registers a buff on each of the minions of the entries (all of them for none) that changes what it alone has.
func (ms *minions) enrage(id int, label string, duration time.Duration, gives func(b *boons), entries ...int) map[*minion]*core.Aura {
	out := map[*minion]*core.Aura{}
	for _, m := range ms.all {
		if !m.is(entries...) {
			continue
		}
		m := m
		share := noBoons
		gives(&share)
		less := boons{damage: 1 / share.damage, frost: 1 / share.frost, speed: 1 / share.speed, crit: -share.crit}
		out[m] = m.RegisterAura(core.Aura{
			Label: label, ActionID: core.ActionID{SpellID: int32(id)}, Duration: duration,
			OnGain: func(_ *core.Aura, sim *core.Simulation) {
				m.own = m.own.with(share)
				m.sync(sim)
			},
			OnExpire: func(_ *core.Aura, sim *core.Simulation) {
				m.own = m.own.with(less)
				m.sync(sim)
			},
		})
	}
	return out
}

// is says whether the minion is one of the entries, any for none.
func (m *minion) is(entries ...int) bool {
	for _, entry := range entries {
		if m.summon.entry == entry {
			return true
		}
	}
	return len(entries) == 0
}

// up is how many minions of the entries are up.
func (ms *minions) up(entries ...int) int {
	count := 0
	for _, m := range ms.all {
		if m.IsEnabled() && !m.kind.stationary && m.is(entries...) {
			count++
		}
	}
	return count
}

// raise puts up the minions of a summon that a talent brings, for its own time or, if not 0, for lasts. It returns how many
// there was room for.
func (ms *minions) raise(sim *core.Simulation, spell, count int, lasts time.Duration) int {
	raised := 0
	for _, m := range ms.pools[spell] {
		if raised == count {
			break
		}
		if m.IsEnabled() {
			continue
		}
		if m.kind.fuse > 0 {
			// It's gone a moment after it explodes.
			lasts = m.kind.fuse + 100*time.Millisecond
		} else if lasts == 0 {
			lasts = ms.duration(m.summon)
		}
		m.EnableWithTimeout(sim, m, lasts)
		raised++
	}
	return raised
}

// registerPierced is what Command: Skeletal Warriors leaves on an enemy: 10% less armor, twice at most, for 15 sec.
func (ms *minions) registerPierced() {
	_, spells := coac.SimData()
	s := spells.Spell(pierced)
	a := ms.n.g.AbilityOf(s)
	less := a.Value(0) / 100
	ms.pierced = ms.n.g.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
		return target.GetOrRegisterAura(core.Aura{
			Label: "Pierced", ActionID: core.ActionID{SpellID: pierced},
			Duration:  time.Duration(s.DurationMs()) * time.Millisecond,
			MaxStacks: int32(max(1, s.StackAmount)),
			OnStacksChange: func(aura *core.Aura, _ *core.Simulation, from, to int32) {
				aura.Unit.PseudoStats.ArmorMultiplier *= (1 + less*float64(to)) / (1 + less*float64(from))
			},
		})
	})
}
