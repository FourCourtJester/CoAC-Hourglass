package starcaller

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// Lunar Phase, the class's resource: one every 4 sec while the character knows Lunar Eclipse. Lunar
// Eclipse takes four of them when the next Lunar spell is cast, and gives that spell its Lunar effect.
type phases struct {
	eclipse *core.Aura
	// Every how often a Lunar Phase comes (Celestial Mind's modifier in it), and the next one.
	phaseEvery time.Duration
	phaseTick  *core.PendingAction
}

// eclipsePhases is how many Lunar Phases Lunar Eclipse needs and spends (LunarPhaseThreshold).
const eclipsePhases = 4

func (c *Starcaller) registerPhases() {
	if !c.has(lunarEclipse) {
		return
	}
	driver := c.ability(c.spells.Spell(lunarPhaseDriver))
	c.phaseEvery = time.Duration(driver.Mods.Apply(coac.SpellModActivationTime, float64(driver.Effect(0).Amplitude))) * time.Millisecond
	phase := c.ability(c.spells.Spell(c.g.Resource.Display.SpellID))
	c.g.Resource.Aura.MaxStacks = int32(phase.Mods.Apply(coac.SpellModMaxAuraStacks, eclipsePhases))
	c.eclipse = c.buff("Lunar Eclipse", lunarEclipse)

	a := c.ability(c.spells.Spell(lunarEclipse))
	config := c.utility(a)
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool {
		return !c.eclipse.IsActive() && c.g.Resource.Stacks() >= eclipsePhases
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { c.eclipse.Activate(sim) }
	c.g.RegisterSpell(config)
}

// resetPhases starts the fight with every Lunar Phase, which the driver gives out of combat too.
func (c *Starcaller) resetPhases(sim *core.Simulation) {
	if c.eclipse == nil {
		return
	}
	c.g.Resource.Add(sim, c.g.Resource.Aura.MaxStacks)
	c.phaseTick = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
		Period:   c.phaseEvery,
		OnAction: func(sim *core.Simulation) { c.g.Resource.Add(sim, 1) },
	})
}

// useEclipse spends the Lunar Phases on the Lunar spell being cast, and says whether it gets its Lunar
// effect. A full resource starts its next phase from now, as the server does (SpendLunarPhase).
func (c *Starcaller) useEclipse(sim *core.Simulation) bool {
	if !up(c.eclipse) {
		return false
	}
	full := c.g.Resource.Stacks() >= c.g.Resource.Aura.MaxStacks
	c.eclipse.Deactivate(sim)
	c.g.Resource.Add(sim, -eclipsePhases)
	if full && c.phaseTick != nil {
		c.phaseTick.Cancel(sim)
		c.phaseTick = core.StartPeriodicAction(sim, core.PeriodicActionOptions{
			Period:   c.phaseEvery,
			OnAction: func(sim *core.Simulation) { c.g.Resource.Add(sim, 1) },
		})
	}
	return true
}
