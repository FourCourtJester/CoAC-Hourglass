package templar

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Librams: buffs for a while, of which one is up at a time, and the talents that ask for one.

// registerLibram is a Libram that guards or heals. A rotation can have it for the talents that ask for one.
func (t *Templar) registerLibram(a *coac.Ability) *core.Spell {
	return t.read(a, t.buff(a.SpellName, a.ID))
}

// read registers the Libram: its aura takes the place of any other Libram's, and the talents that bless
// those who read one do.
func (t *Templar) read(a *coac.Ability, aura *core.Aura) *core.Spell {
	t.librams[t.first(a)] = aura
	config := t.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		for _, other := range t.librams {
			if other != aura {
				other.Deactivate(sim)
			}
		}
		aura.Activate(sim)
		for _, blessing := range []*core.Aura{t.sanctified, t.blessed} {
			if blessing != nil {
				blessing.Activate(sim)
			}
		}
	}
	return t.g.RegisterSpell(config)
}

// registerConsecration is Libram of Consecration: each hit of an ability or of Zealotry strikes the target
// and four others.
func (t *Templar) registerConsecration(a *coac.Ability) *core.Spell {
	h := t.ability(consecrationHit)
	others := int(t.whole(a.ID, 1))
	t.consecrated = t.free(strike{a: h, targets: func() int { return 1 + others }, base: t.rolled(h, 0)})
	return t.read(a, t.buff(a.SpellName, a.ID))
}

// registerFervor is Libram of Fervor: spell power from Agility and attack power from Intellect.
func (t *Templar) registerFervor(a *coac.Ability) *core.Spell {
	return t.read(a, t.gives(t.buff(a.SpellName, a.ID), func() stats.Stats {
		return stats.Stats{
			stats.AttackPower: a.Value(0) / 100 * t.g.GetStat(stats.Intellect),
			stats.SpellPower:  a.Value(1) / 100 * t.g.GetStat(stats.Agility),
		}
	}))
}

// reading says whether a Libram is up.
func (t *Templar) reading() bool {
	for _, aura := range t.librams {
		if aura.IsActive() {
			return true
		}
	}
	return false
}

// librarySooner takes time off the cooldowns of the Librams (ReduceLibrams).
func (t *Templar) librarySooner(sim *core.Simulation, by time.Duration) {
	for id := range t.librams {
		sooner(sim, t.casts[id], by)
	}
}
