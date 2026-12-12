package witchhunter

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// traps are the traps and the caltrops. A trap goes off a second after it's put down, under the enemy: a Witch Hunter
// that fights from afar needs Trap Launcher to put it there.
type traps struct {
	launching *core.Aura
	// trapped and doomed are what Shadow Trap and Death Trap leave on their target.
	trapped, doomed *classkit.Periodic
	scourge         *core.Spell
	spikes          *core.Spell
	// rearmed is Rearmament, which leaves traps without a cooldown.
	rearmed *core.Aura
}

const (
	// trapTime is how long a trap takes to go off.
	trapTime = time.Second
	// caltropCount is how many caltrops Caltrops throws. A raid boss is big enough to stand on them all.
	caltropCount = 12
)

func (p *WitchHunter) registerTraps() {
	p.launching = p.Buff(launcher)
	p.trapped = p.NewPeriodic(p.Ability(shadowTrapped)).Triggered()
	p.doomed = p.NewPeriodic(p.Ability(deathTrapHit)).Triggered()
	h := p.Ability(scourgeHit)
	p.scourge = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: all})
	c := p.Ability(caltropHit)
	p.spikes = p.Free(classkit.Strike{A: c, Base: p.Rolled(c, 0), Targets: all})
}

// trap is a trap that does what it does once it goes off.
func (p *WitchHunter) trap(a *coac.Ability, when core.CanCastCondition, off func(sim *core.Simulation, target *core.Unit)) *core.Spell {
	return p.Use(a, func(sim *core.Simulation, target *core.Unit) bool {
		return (!p.ranged() || p.launching.IsActive()) && (when == nil || when(sim, target))
	}, func(sim *core.Simulation, target *core.Unit) {
		classkit.After(sim, trapTime, func(sim *core.Simulation) { off(sim, target) })
	})
}

// registerShadowTrap is Shadow Trap, on every enemy near the one that sets it off, five at most.
func (p *WitchHunter) registerShadowTrap(a *coac.Ability) *core.Spell {
	return p.trap(a, nil, func(sim *core.Simulation, target *core.Unit) {
		for _, enemy := range p.Enemies(target, trapEnemies) {
			p.trapped.Apply(sim, enemy)
		}
	})
}

// trapEnemies is how many enemies Shadow Trap reaches.
const trapEnemies = 5

func (p *WitchHunter) registerDeathTrap(a *coac.Ability) *core.Spell {
	return p.trap(a, nil, p.doomed.Apply)
}

// registerScourgeTrap is Scourge Trap, which only a demon or an undead sets off.
func (p *WitchHunter) registerScourgeTrap(a *coac.Ability) *core.Spell {
	return p.trap(a, func(_ *core.Simulation, target *core.Unit) bool { return unholy(target) },
		func(sim *core.Simulation, target *core.Unit) { p.scourge.Cast(sim, target) })
}

// registerLauncher is Trap Launcher.
func (p *WitchHunter) registerLauncher(a *coac.Ability) *core.Spell {
	if !p.ranged() {
		return p.Nothing(a)
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.launching.Activate(sim) })
}

// registerCaltrops is Caltrops, each of which goes off under the enemies it's thrown at.
func (p *WitchHunter) registerCaltrops(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		for i := 0; i < caltropCount; i++ {
			p.spikes.Cast(sim, target)
		}
	})
}

// registerRearmament is Rearmament: every trap and Decimate ready again.
func (p *WitchHunter) registerRearmament(a *coac.Ability) *core.Spell {
	p.rearmed = p.Buff(rearm)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.rearmed.Activate(sim)
		p.refill(sim)
		if spell := p.Casts[decimate]; spell != nil {
			classkit.Ready(sim, spell)
		}
	})
}

// refill has every trap be ready again.
func (p *WitchHunter) refill(sim *core.Simulation) {
	for _, id := range []int{shadowTrap, shadowTrapLaunch, deathTrap, deathTrapLaunch, scourgeTrap, scourgeLaunch} {
		if spell := p.Casts[id]; spell != nil {
			classkit.Ready(sim, spell)
		}
	}
}
