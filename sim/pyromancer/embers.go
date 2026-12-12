package pyromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Heat, Embers and Flamecasting (Resource and Flames in AscensionPyromancer.cpp). Spells and crits make Heat,
// and a hundred of it is an Ember, of which there are five at most. The strongest spells take one.

type embers struct {
	heat, ember *core.Aura
	// flames is Flamecasting. spent is true when a spell uses it up, rather than its time.
	flames *core.Aura
	spent  bool
	// When Black Magic can cut cooldowns again.
	magicAgain time.Duration

	superheat *core.Aura
	brimstone *core.Aura
}

// mostEmbers is how many Embers there can be, and heatOfEmber the Heat that makes one.
const (
	mostEmbers  = 5
	heatOfEmber = 100
)

func (p *Pyromancer) registerEmbers() {
	p.ember = p.G.RegisterAura(core.Aura{
		Label: "Ember", ActionID: core.ActionID{SpellID: emberAura}, Duration: core.NeverExpires, MaxStacks: mostEmbers,
	})

	// The generic player keeps the Heat, by the server's rules for each spell. There's room for what one spell
	// makes beyond a hundred, which stays as Heat.
	p.heat = p.G.Resource.Aura
	p.heat.MaxStacks = 2*heatOfEmber - 1
	p.heat.OnStacksChange = func(aura *core.Aura, sim *core.Simulation, from, to int32) {
		if to <= from {
			return
		}
		p.heated(sim)
		if to >= heatOfEmber {
			aura.SetStacks(sim, to-heatOfEmber)
			p.gainEmbers(sim, 1)
		}
	}

	p.flames = p.Hasted(p.Buff(flamecasting), classkit.SpeedCasts, p.Value(flamecasting, 1))
	p.flames.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
		if !p.spent {
			p.sizzle(sim)
		}
		p.spent = false
	})
	p.OnReset(func() { p.magicAgain, p.spent = 0, false })

	if p.Has(superheated) {
		p.superheat = p.Raised(p.Buff(superheatedBuff), classkit.MagicSchools, p.Value(superheatedBuff, 0))
	}
	if p.Has(brimstone) {
		p.brimstone = p.Buff(brimstoneBuff)
	}
}

// gainHeat gives the character Heat.
func (p *Pyromancer) gainHeat(sim *core.Simulation, amount int32) { p.G.Resource.Add(sim, amount) }

// heated is what generating Heat brings.
func (p *Pyromancer) heated(sim *core.Simulation) {
	if p.Rolls(sim, flamecastingTalent) {
		p.gainFlames(sim, 1)
	}
	if p.Has(blackMagic) && sim.CurrentTime >= p.magicAgain {
		p.magicAgain = sim.CurrentTime + time.Second
		for _, id := range []int{invocation, malygos} {
			shareOfCooldown(sim, p.Casts[id], p.Value(blackMagicCut, 0)/100)
		}
	}
}

// gainEmbers gives the character Embers. Each brings its talents, even one there's no room for.
func (p *Pyromancer) gainEmbers(sim *core.Simulation, n int) {
	p.ember.Activate(sim)
	p.ember.SetStacks(sim, p.ember.GetStacks()+int32(n))
	for i := 0; i < n; i++ {
		p.superheats(sim)
		classkit.Stack(sim, p.brimstone)
	}
}

// superheats rolls Superheated, for an Ember gained or spent.
func (p *Pyromancer) superheats(sim *core.Simulation) {
	if p.Rolls(sim, superheated) {
		p.superheat.Activate(sim)
	}
}

// spendEmber takes an Ember, and brings what consuming one does.
func (p *Pyromancer) spendEmber(sim *core.Simulation) {
	if !p.ember.IsActive() {
		return
	}
	p.ember.RemoveStack(sim)

	p.superheats(sim)
	if p.Has(rapidTalent) {
		for _, id := range []int{lavaShard, pillar} {
			shareOfCooldown(sim, p.Casts[id], p.Value(rapidCut, 0)/100)
		}
	}
	classkit.Stack(sim, p.crits)
	if p.Has(shazzrah) {
		p.restore(sim, p.Value(shazzrahMana, 0)/100*p.G.MaxMana())
	}
	if p.Rolls(sim, draconicRage) {
		for _, t := range p.G.Env.Encounter.TargetUnits {
			if p.blaze.Up(t) {
				p.wrath.Cast(sim, t)
			}
		}
	}
	if classkit.Up(p.fired) && sim.Proc(p.Chance(firedUp), "Fired Up!") {
		p.gainEmbers(sim, 1)
	}
	if p.Rolls(sim, deathwing) {
		classkit.Ready(sim, p.Casts[maw])
		classkit.Ready(sim, p.Casts[firefall])
		p.legacy.Activate(sim)
	}
}

// gainFlames gives stacks of Flamecasting, which more of it doesn't make last longer.
func (p *Pyromancer) gainFlames(sim *core.Simulation, n int32) {
	if !p.flames.IsActive() {
		p.flames.Activate(sim)
	}
	p.flames.SetStacks(sim, p.flames.GetStacks()+n)
}

// takeFlames uses Flamecasting up, and returns how many stacks there were.
func (p *Pyromancer) takeFlames(sim *core.Simulation) float64 {
	stacks := classkit.Stacks(p.flames)
	if stacks > 0 {
		p.spent = true
		p.flames.Deactivate(sim)
	}
	return stacks
}

// spender says whether the spell takes an Ember (AscensionPyromancer::Spender).
func (p *Pyromancer) spender(a *coac.Ability) bool {
	return p.is(a, explode, echo, neltharion, blaze, emberTouch, pyroclasm, ignis, ignisHit, roaringPyre, phoenixDive, firestorm, firestormHit)
}

// costsEmber says whether a cast of the spell needs and takes an Ember.
func costsEmber(a *coac.Ability) bool { return a.CasterAuraSpell == emberAura }
