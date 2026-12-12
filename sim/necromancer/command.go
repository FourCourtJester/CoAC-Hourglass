package necromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The Necromancer's orders: Command: Undead, Grave March and March of the Dead.

const (
	marchOfTheDead = 707007
	// marchDelay is how long the marching dead take to reach an enemy 30 yards away: they walk, 2.5 yards a second, from
	// in front of the Necromancer until they're at arm's length.
	marchDelay = 10 * time.Second
)

// idle registers a spell that does nothing for the damage, so that a rotation never spends a global cooldown on it.
func (n *necro) idle(id int) {
	n.g.RegisterSpell(core.SpellConfig{
		ActionID:           core.ActionID{SpellID: int32(id)},
		Flags:              core.SpellFlagNoMetrics,
		ProcMask:           core.ProcMaskEmpty,
		ExtraCastCondition: func(*core.Simulation, *core.Unit) bool { return false },
		ApplyEffects:       func(*core.Simulation, *core.Unit, *core.Spell) {},
	})
}

// registerCommands is Command: Undead, each minion's command at once, and Grave March, which orders them to attack. They
// already do, but it costs nothing, and it rolls what any of the Necromancer's spells may bring.
func (ms *minions) registerCommands() {
	g := ms.n.g
	_, spells := coac.SimData()
	if s := spells.Spell(commandUndead); s != nil && ms.n.knows(commandUndead) {
		config := g.SpellConfig(g.AbilityOf(s))
		config.ProcMask = core.ProcMaskEmpty
		config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return ms.commandable() }
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
			for _, m := range ms.all {
				if m.IsEnabled() && m.command != nil {
					m.command.Cast(sim, target)
				}
			}
		}
		g.RegisterSpell(config)
	}
	if s := spells.Spell(graveMarch); s != nil && ms.n.knows(graveMarch) {
		config := g.SpellConfig(g.AbilityOf(s))
		config.ProcMask = core.ProcMaskEmpty
		config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return ms.commandable() }
		config.ApplyEffects = func(*core.Simulation, *core.Unit, *core.Spell) {}
		g.RegisterSpell(config)
	}
}

// registerMarch is March of the Dead: six corpses that walk to the enemy and explode there. One minion stands for them all:
// it deals their damage and, as a minion, brings what minions' damage does.
func (ms *minions) registerMarch() {
	pool := ms.pools[marchOfTheDead]
	if len(pool) == 0 {
		return
	}
	g, m := ms.n.g, pool[0]
	_, spells := coac.SimData()
	a := g.AbilityOf(spells.Spell(marchOfTheDead))
	count := int(a.Value(0))
	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		if !m.IsEnabled() {
			m.Enable(sim, m)
		}
		core.StartDelayedAction(sim, core.DelayedActionOptions{
			DoAt: sim.CurrentTime + marchDelay,
			OnAction: func(sim *core.Simulation) {
				for i := 0; i < count; i++ {
					m.explodes.Cast(sim, target)
				}
			},
		})
	}
	g.RegisterSpell(config)
}
