package guardian

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Vanguard: the tank's Heavy Blow and Hammer of the Law. What follows a block isn't here, as nothing attacks the
// character.
type vanguard struct {
	// ready is High Guard, knighted Valiant Knight.
	ready    *core.Aura
	knighted *core.Aura
	worthy   *core.Aura
	smashing *core.Aura
	smash    *core.Spell

	hammered *classkit.Rolling
	// guardAgain is when King's Guard can next have Raise Shield ready.
	guardAgain time.Duration
}

func (p *Guardian) registerVanguard() {
	p.OnReset(func() { p.guardAgain, p.enchant, p.volley = 0, nil, nil })
	if p.Has(highGuard) {
		p.ready = p.Buff(highGuardUp)
	}
	if p.Has(valiantKnight) {
		p.knighted = p.Buff(valiantKnightUp)
	}
	if p.Has(bringDown) {
		p.hammered = p.NewRolling(bringDownBleed, p.Value(bringDown, 0)/100*float64(classkit.Length(p.Ability(bringDownBleed))/time.Second))
	}
	if p.Has(paragon) {
		p.worthy = p.Buff(paragonStacks)
		p.smashing = p.Buff(paragonReady)
		p.smashing.MaxStacks = 0
		a := p.Ability(paragonSmash)
		p.smash = p.Turned(classkit.Strike{A: a, Base: p.heavily(a), Targets: func() int { return 0 }, Each: p.heavyHit})
	}
}

// heavily is the damage of Heavy Blow and Paragon Smash, with half the character's defense rating.
func (p *Guardian) heavily(a *coac.Ability) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	return plus(p.Rolled(a, 0), func() float64 { return p.Stat(stats.Defense)*heavyDefense + p.lordly() })
}

// heavyDefense is the share of the character's defense rating in Heavy Blow.
const heavyDefense = 0.5

// lordly is what Shieldlord's Strength adds to Heavy Blow and Hammer of the Law: a fifth of Stamina.
func (p *Guardian) lordly() float64 {
	if !p.Has(shieldlord) {
		return 0
	}
	return float64(int(p.Stat(stats.Stamina) * lordlyShare))
}

const lordlyShare = 0.2

// heavyHit is Bring Down The Hammer!, for a hit of Heavy Blow or Paragon Smash.
func (p *Guardian) heavyHit(sim *core.Simulation, hit classkit.Blow) {
	if p.hammered != nil && hit.Dealt > 0 {
		p.hammered.Add(sim, hit.Target, hit.Dealt)
	}
}

// registerHeavyBlow is Heavy Blow, or Paragon Smash on the same button after ten stacks of Paragon.
func (p *Guardian) registerHeavyBlow(a *coac.Ability) *core.Spell {
	blow := p.Turned(classkit.Strike{A: a, Base: p.heavily(a), Each: p.heavyHit})
	config := p.Utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, button *core.Spell) {
		if classkit.Up(p.smashing) {
			p.smashing.Deactivate(sim)
			classkit.Becomes(sim, target, button, p.smash)
			return
		}
		classkit.Becomes(sim, target, button, blow)
		p.perfect(sim, heavyParagon)
		if classkit.Up(p.ready) {
			p.ready.Deactivate(sim)
			classkit.Ready(sim, button)
			p.opening.Activate(sim)
		}
	}
	return p.Register(config, classkit.Strike{A: a})
}

// heavyParagon is how many stacks of Paragon a Heavy Blow gives.
const heavyParagon = 3

// perfect gives stacks of Paragon. Ten are a Paragon Smash.
func (p *Guardian) perfect(sim *core.Simulation, stacks int) {
	if p.worthy == nil || p.smashing.IsActive() {
		return
	}
	for i := 0; i < stacks; i++ {
		classkit.Stack(sim, p.worthy)
	}
	if p.worthy.GetStacks() >= p.worthy.MaxStacks {
		p.worthy.Deactivate(sim)
		p.smashing.Activate(sim)
	}
}

func (p *Guardian) registerHammer(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: plus(p.Rolled(a, 0), p.lordly)})
}
