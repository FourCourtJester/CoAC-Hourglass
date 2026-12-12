package witchdoctor

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// stalking is Shadowstalker, the Witch Doctor's stealth, which can be cast in a fight too, and Mirage, which hides the
// character as well. Attacks end both. While either is up, Voodoo Hunger grows for the next Malefic Arrow
// (AscensionWitchDoctorAuras.cpp).
type stalking struct {
	stalks, mirages *classkit.Stealth
	hunger          *core.Aura
	stalkMana       *core.ResourceMetrics
}

// hungerEvery is how often Voodoo Hunger grows.
const hungerEvery = 500 * time.Millisecond

func (p *WitchDoctor) registerStalking() {
	p.stalks = p.NewStealth(p.Buff(shadowstalker)).EndsWithAttacks()
	p.mirages = p.NewStealth(p.Buff(mirage)).EndsWithAttacks()
	p.stalkMana = p.G.NewManaMetrics(core.ActionID{SpellID: shadowstalker})
	if !p.Has(voodooHunger) {
		return
	}
	p.hunger = p.Buff(hungry)
	for _, stealth := range []*classkit.Stealth{p.stalks, p.mirages} {
		stealth := stealth
		var grows *core.PendingAction
		stealth.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
			grows = classkit.Every(sim, hungerEvery, 0, false, func(sim *core.Simulation) { classkit.Stack(sim, p.hunger) })
		})
		stealth.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { grows.Cancel(sim) })
	}
}

// stalkingFromStart begins the fight in Shadowstalker when the player has the character do so. It was cast just long
// enough before for every stack of Voodoo Hunger, and has cost its mana.
func (p *WitchDoctor) stalkingFromStart(sim *core.Simulation) {
	spell := p.Casts[shadowstalker]
	if spell == nil || !p.stalks.Begin(sim) {
		return
	}
	waited := hungerEvery * time.Duration(p.Spells.Spell(hungry).StackAmount)
	p.stalks.UpdateExpires(p.Duration(shadowstalker) - waited)
	spell.CD.Set(spell.CD.Duration - waited)
	p.G.SpendMana(sim, spell.DefaultCast.Cost, p.stalkMana)
	if p.hunger != nil {
		p.hunger.Activate(sim)
		p.hunger.SetStacks(sim, p.hunger.MaxStacks)
	}
}

// registerShadowstalker is Shadowstalker.
func (p *WitchDoctor) registerShadowstalker(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.stalks.Activate(sim) })
}

// starving is what Voodoo Hunger multiplies Malefic Arrow's damage by.
func (p *WitchDoctor) starving() float64 {
	return 1 + p.Value(hungry, 0)/100*classkit.Stacks(p.hunger)
}
