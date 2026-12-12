package tinker

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// guns is the augmentation of the character's gun, which every ranged hit brings (AscensionTinkerAugmentations.cpp).
// Demolition has Tracer Augmentation, or Explosive Augmentation without that talent, and the others Piercing.
type guns struct {
	piercings, explosions *core.Spell
	// marks are Tracer Augmentation's on each target, which go off all at once as their time ends.
	marks *classkit.Periodic
	// explodeAt is when Explosive Augmentation can come again.
	explodeAt time.Duration
}

// explodeEvery is the time between two of Explosive Augmentation's.
const explodeEvery = time.Second

// pierces says whether the gun has Piercing Augmentation.
func (p *Tinker) pierces() bool { return p.Spec != SpecDemolition }

func (p *Tinker) registerGuns() {
	p.OnReset(func() { p.explodeAt = 0 })
	switch {
	case p.pierces():
		h := p.Ability(piercingHit)
		p.piercings = p.Free(classkit.Strike{A: h, Base: p.base(h, 0), Targets: one})
	case p.Has(tracerTalent):
		a := p.Ability(tracer)
		p.marks = p.NewPeriodic(a)
		// All it deals comes at the end of its time, which Rocket Barrage makes longer.
		p.marks.Pace = func() float64 {
			return float64(classkit.Length(a)-time.Millisecond) / float64(time.Duration(a.Effect(p.marks.Effect).Amplitude)*time.Millisecond)
		}
		p.marks.Triggered()
	default:
		h := p.Ability(explosiveHit)
		p.explosions = p.Free(classkit.Strike{A: h, Base: p.base(h, 0), Targets: all})
	}
}

// augmented is what the gun's augmentation makes of a ranged hit.
func (p *Tinker) augmented(sim *core.Simulation, target *core.Unit) {
	switch {
	case p.aether:
		p.apart(func() { p.aethers.Cast(sim, target) })
	case p.piercings != nil:
		p.apart(func() { p.piercings.Cast(sim, target) })
	case p.marks != nil:
		p.mark(sim, target)
	case p.explosions != nil && sim.CurrentTime >= p.explodeAt:
		p.explodeAt = sim.CurrentTime + explodeEvery
		p.apart(func() { p.explosions.Cast(sim, target) })
	}
}

// mark is one more of Tracer Augmentation's marks: they don't last any longer for it.
func (p *Tinker) mark(sim *core.Simulation, target *core.Unit) {
	if p.marks == nil {
		return
	}
	left, _ := p.marks.Left(sim, target)
	p.marks.Apply(sim, target)
	if left > 0 {
		p.marks.LastFor(sim, target, left)
	}
}

// isShot says whether the damage is a ranged attack's, an Auto Shot's or a spell's.
func isShot(a *coac.Ability) bool { return a == nil || a.DmgClass == coac.DmgClassRanged }
