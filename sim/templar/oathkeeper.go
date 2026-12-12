package templar

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Oathkeeper: a tank, whose Oath Breakers leave the Oaths. The sim has nothing attack it, so only its damage
// is played.
type oathkeeper struct {
	dutiful  *core.Aura
	eternal  *core.Aura
	eternity *core.Spell
	faith    *core.Spell
	burst    *core.Spell
}

func (t *Templar) registerOathkeeper() {
	if t.has(dutyCalls) {
		t.dutiful = t.raised(t.buff("Duty Calls", dutyCallsBuff), func() float64 { return t.value(dutyCallsBuff, 0) })
	}
	if t.has(faithGuard) {
		t.faith = t.around(faithGuardHit, 0)
	}
	if t.has(lightkeeper) {
		t.burst = t.around(lightkeeperHit, 0)
	}
}

// registerReckoning is Reckoning, which gives Energy for each enemy struck.
func (t *Templar) registerReckoning(a *coac.Ability) *core.Spell {
	return t.fire(strike{a: a, base: t.rolled(a, 0), each: func(sim *core.Simulation, hit blow) {
		if hit.dealt > 0 {
			t.gainEnergy(sim, t.value(reckoningEnergy, 0))
		}
	}})
}

// registerEternal is Eternal Blessing: more Holy damage, and Oath Breakers strike everyone near.
func (t *Templar) registerEternal(a *coac.Ability) *core.Spell {
	t.eternity = t.around(eternalHit, 2)
	t.eternal = t.buff("Eternal Blessing", a.ID)
	holy := &t.g.PseudoStats.SchoolDamageDealtMultiplier[stats.SchoolIndexHoly]
	mult := 1 + a.Value(0)/100
	t.eternal.ApplyOnGain(func(*core.Aura, *core.Simulation) { *holy *= mult })
	t.eternal.ApplyOnExpire(func(*core.Aura, *core.Simulation) { *holy /= mult })
	config := t.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { t.eternal.Activate(sim) }
	return t.g.RegisterSpell(config)
}

// eternally is what Eternal Blessing adds to an Oath Breaker, with Eternally Devoted's time off the Librams.
func (t *Templar) eternally(sim *core.Simulation, target *core.Unit) {
	if !up(t.eternal) {
		return
	}
	t.eternity.Cast(sim, target)
	if t.has(devoted) {
		t.librarySooner(sim, t.cut(lorescribeCut))
	}
}

// guardFaith is Faith Guard: a line of Holy power from Chastise while a Libram is up.
func (t *Templar) guardFaith(sim *core.Simulation, target *core.Unit) {
	if t.faith != nil && t.reading() {
		t.faith.Cast(sim, target)
	}
}

// lighten is Lightkeeper: a tick bursts around its target now and then. Its data has any tick do so.
func (t *Templar) lighten(sim *core.Simulation, target *core.Unit) {
	if t.rolls(sim, lightkeeper) {
		t.burst.Cast(sim, target)
	}
}
