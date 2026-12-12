package pyromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Flameweaving: a healer, of which the sim plays the damage.
type flameweaving struct {
	heart    *core.Aura
	heartHit *core.Spell
}

func (p *Pyromancer) registerFlameweaving() {
	if p.Has(emberheart) {
		p.heart = p.Buff(emberheart)
		p.heartHit = p.Around(emberheartHit, 0)
	}
}

// registerCleansing is Cleansing Flames: 3 sec of channeling that burns five enemies in front four times, with Heat
// for each.
func (p *Pyromancer) registerCleansing(a *coac.Ability) *core.Spell {
	h := p.Ability(cleansingHit)
	burn := p.Free(classkit.Strike{
		A: h, Targets: func() int { return h.MaxAffectedTargets },
		Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return a.Value(1) + p.Power(h, 0, false, spell)
		},
	})
	heat := int32(cleansingHeat)
	if p.Has(unfathomable) {
		heat += unfathomableHeat
	}
	every := time.Duration(a.Effect(1).Amplitude) * time.Millisecond
	config := p.Utility(a)
	// The character casts nothing else while it channels.
	config.Cast.DefaultCast.GCD = classkit.Length(a)
	config.Cast.IgnoreHaste = true
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) {
			burn.Cast(sim, target)
			p.gainHeat(sim, heat)
		})
	}
	return p.Register(config, classkit.Strike{A: a})
}

// cleansingHeat is the Heat of each of Cleansing Flames' ticks, and unfathomableHeat what Unfathomably Hot! adds.
const (
	cleansingHeat    = 10
	unfathomableHeat = 5
)

// registerSunstrider is Sunstrider Array: an Ember every 3 sec.
func (p *Pyromancer) registerSunstrider(a *coac.Ability) *core.Spell {
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) { p.gainEmbers(sim, 1) })
	})
}

// registerEmberheart is Emberheart: Flamecasting at once, and more Fire damage with every direct hit.
func (p *Pyromancer) registerEmberheart(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.gainFlames(sim, 5)
		p.heart.Activate(sim)
	})
}
