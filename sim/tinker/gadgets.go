package tinker

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// gadgets are what a rotation has to choose to use: Aether Augmentation in the place of the gun's own, the Shrapnel Mines
// of Gazlowe's Wisdom, the Nanobot Swarm and Combat Symbiosis (AscensionTinkerAugmentations.cpp, ...Auras.cpp,
// ...Summons.cpp and ...CombatSymbiosis.cpp).
type gadgets struct {
	// aether is whether the gun has Aether Augmentation, and aethers its damage.
	aether  bool
	aethers *core.Spell
	// shots counts the Scrap Shots towards Innate Brilliance, and brilliant is the buff.
	shots     int
	brilliant *core.Aura

	// mines are when each Shrapnel Mine under the target goes, and shrapnel their explosion.
	mines    []time.Duration
	shrapnel *core.Spell

	bots     *core.Spell
	swarming *core.PendingAction

	symbiosis *core.Aura
	// symbiotic is how many more attacks Combat Symbiosis lasts.
	symbiotic int
}

const (
	// brilliantShots is how many Scrap Shots Innate Brilliance takes.
	brilliantShots = 4
	// minesEach is how many Shrapnel Mines a Sticky Bomb leaves, and minesLast how long they lie there.
	minesEach = 2
	minesLast = time.Minute
	// symbioticAttacks is how many attacks Combat Symbiosis lasts at most.
	symbioticAttacks = 20
)

func (p *Tinker) registerGadgets() {
	p.OnReset(func() {
		p.aether, p.shots, p.mines, p.swarming, p.symbiotic = false, 0, p.mines[:0], nil, 0
	})
	h := p.Ability(aetherHit)
	p.aethers = p.Free(classkit.Strike{A: h, Base: p.base(h, 0), Targets: one})
	if p.Has(innateBrilliance) {
		p.brilliant = p.Buff(brilliance)
	}
	if p.Has(gazlowe) {
		m := p.Ability(shrapnelBlast)
		p.shrapnel = p.Free(classkit.Strike{A: m, Base: p.base(m, 0), Targets: func() int { return m.MaxAffectedTargets }})
		p.Casts[detonation] = p.registerDetonation(p.Ability(detonation))
	}
}

// registerAether is Aether Augmentation, which takes the place of the gun's own for the rest of the fight.
func (p *Tinker) registerAether(a *coac.Ability) *core.Spell {
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return !p.aether }, func(sim *core.Simulation, _ *core.Unit) {
		p.aether = true
		if p.pierces() {
			p.G.AddStatDynamic(sim, stats.ArmorPenetration, -p.Value(piercingPassive, 0)*core.ArmorPenPerPercentArmor)
		} else if p.Has(augmentor) {
			p.G.MultiplyRangedSpeed(sim, 1+p.Value(augmentor, 0)/100)
		}
	})
}

// shines counts a Scrap Shot for Innate Brilliance, which the next one after it uses up.
func (p *Tinker) shines(sim *core.Simulation) {
	if p.brilliant == nil || !p.aether {
		return
	}
	p.UseUp(sim, p.brilliant)
	if p.shots++; p.shots >= brilliantShots {
		p.shots = 0
		p.Give(sim, p.brilliant)
	}
}

// lays leaves the Shrapnel Mines of a Sticky Bomb that went off.
func (p *Tinker) lays(sim *core.Simulation) {
	if p.shrapnel == nil {
		return
	}
	for i := 0; i < minesEach; i++ {
		p.mines = append(p.mines, sim.CurrentTime+minesLast)
	}
}

// lying is how many mines there still are.
func (p *Tinker) lying(sim *core.Simulation) int {
	n := 0
	for _, until := range p.mines {
		if until > sim.CurrentTime {
			n++
		}
	}
	return n
}

// registerDetonation is Remote Detonation, which the server teaches with the mines: all of them at once.
func (p *Tinker) registerDetonation(a *coac.Ability) *core.Spell {
	return p.Use(a, func(sim *core.Simulation, _ *core.Unit) bool { return p.lying(sim) > 0 }, func(sim *core.Simulation, target *core.Unit) {
		n := p.lying(sim)
		p.mines = p.mines[:0]
		for i := 0; i < n; i++ {
			p.shrapnel.Cast(sim, target)
		}
	})
}

// registerNanobots is the Nanobot Swarm on an ally who stands by the boss, as a tank does: its damage to the enemies near,
// every few seconds. A new one takes the last one's place.
func (p *Tinker) registerNanobots(a *coac.Ability) *core.Spell {
	h := p.Ability(nanobotHit)
	p.bots = p.Free(classkit.Strike{A: h, Targets: all, Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, 0) + p.Power(h, 0, false, spell)
	}})
	up := p.Buff(a.ID)
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return !up.IsActive() }, func(sim *core.Simulation, target *core.Unit) {
		up.Activate(sim)
		p.swarming = classkit.Every(sim, every, int(up.Duration/every), false, func(sim *core.Simulation) {
			p.apart(func() { p.bots.Cast(sim, target) })
		})
	})
}

// registerSymbiosis is Combat Symbiosis, which the character has on itself: haste, for so many attacks.
func (p *Tinker) registerSymbiosis(a *coac.Ability) *core.Spell {
	p.symbiosis = p.Hasted(p.Buff(a.ID), classkit.SpeedAll, a.Value(0))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.symbiotic = symbioticAttacks
		p.symbiosis.Activate(sim)
	})
}

// attacks is one of the attacks that Combat Symbiosis lasts for.
func (p *Tinker) attacks(sim *core.Simulation) {
	if !classkit.Up(p.symbiosis) {
		return
	}
	if p.symbiotic--; p.symbiotic <= 0 {
		p.symbiosis.Deactivate(sim)
	}
}
