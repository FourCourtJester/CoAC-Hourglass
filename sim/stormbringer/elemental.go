package stormbringer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// elemental is Wind's Air Elemental (AscensionStormbringerPet.cpp). It stands at range and casts Windpelt over and over.
// It's a pet of no class the server gives its owner's stats to: no spell power, crit or hit of the character's reaches
// it, whatever Windpelt's tooltip says, but the character's spell modifiers do.
type elemental struct {
	pelts, strikes, draftTicks *core.Spell

	// On the Air Elemental: Invigoration, Unshackle, Gift of Air, Comforting Winds and Skyfall's mark.
	vigor, unshackled, gift, hastened, falling *core.Aura

	// peltDamage is Windpelt's own, with the character's modifiers.
	peltDamage float64
	// draft is the Updraft it casts, and draftEvery the time between its ticks.
	draft      *coac.Ability
	draftEvery time.Duration
	// draftEnds is when its Updraft does, and draftEach what a tick of it deals.
	draftEnds time.Duration
	draftEach float64
	drafting  *core.PendingAction
}

func (p *Stormbringer) registerElemental() {
	if !p.Has(airElemental) {
		return
	}
	p.OnReset(func() { p.draftEnds, p.drafting = 0, nil })
	p.pelts = p.Creature(windpelt, 1, core.SpellSchoolNature)
	p.strikes = p.Creature(skyfallHit, 1, core.SpellSchoolArcane)
	p.draftTicks = p.Creature(firstUpdraft, 1, core.SpellSchoolNature)

	p.peltDamage = p.Value(windpelt, 0) * p.Ability(windpelt).DamageMultiplier(false)
	p.draft = p.Ability(firstUpdraft)
	p.draftEvery = time.Duration(p.draft.Mods.Apply(coac.SpellModActivationTime, float64(p.draft.Effect(0).Amplitude))) * time.Millisecond
	p.vigor = p.Buff(invigorated)
	p.unshackled = p.Buff(unshackle)
	p.falling = p.Buff(skyfallReady)
	if p.Has(giftOfAir) {
		p.gift = p.Buff(gifted)
	}
	if p.Has(comfortingWinds) {
		p.hastened = p.BuffNamed("Comforting Winds (Air Elemental)", comforted)
	}
}

// elementalFights has the Air Elemental cast from the start of the fight.
func (p *Stormbringer) elementalFights(sim *core.Simulation) {
	if p.pelts == nil {
		return
	}
	cast := time.Duration(p.Ability(windpelt).CastTimeMs()) * time.Millisecond
	var pelt func(*core.Simulation)
	pelt = func(sim *core.Simulation) {
		if dealt := p.elementalHits(sim, p.pelts, p.G.CurrentTarget, p.peltDamage*p.elementalMore()); dealt {
			p.elementalDealt(sim, p.G.CurrentTarget)
		}
		classkit.After(sim, time.Duration(float64(cast)/p.elementalHaste()), pelt)
	}
	classkit.After(sim, time.Duration(float64(cast)/p.elementalHaste()), pelt)
}

// elementalHits has one of the Air Elemental's spells hit the target, and says whether it landed.
func (p *Stormbringer) elementalHits(sim *core.Simulation, spell *core.Spell, target *core.Unit, dealt float64) bool {
	landed, _ := classkit.Handled{}.Bolt(sim, spell, target, dealt)
	return landed
}

// elementalMore is what the Air Elemental's buffs multiply its damage by.
func (p *Stormbringer) elementalMore() float64 {
	mult := 1 + p.Value(invigorated, 0)/100*classkit.Stacks(p.vigor)
	if classkit.Up(p.unshackled) {
		mult *= 1 + p.Value(unshackle, 1)/100
	}
	if classkit.Up(p.gift) {
		mult *= 1 + p.Value(gifted, 1)/100
	}
	return mult
}

// elementalHaste is what they speed its casts by.
func (p *Stormbringer) elementalHaste() float64 {
	haste := 1.0
	if classkit.Up(p.unshackled) {
		haste *= 1 + p.Value(unshackle, 2)/100
	}
	if classkit.Up(p.gift) {
		haste *= 1 + p.Value(gifted, 0)/100
	}
	return haste * (1 + p.Value(comforted, 0)/100*classkit.Stacks(p.hastened))
}

// invigorates gives the Air Elemental a stack of Invigoration, which keeps the time the first one had
// (spell_ascension_air_invigoration_duration).
func (p *Stormbringer) invigorates(sim *core.Simulation) {
	if p.vigor == nil {
		return
	}
	if !p.vigor.IsActive() {
		p.vigor.Activate(sim)
	}
	p.vigor.AddStack(sim)
}

// comforts speeds the Air Elemental as the character deals damage (Comforting Winds).
func (p *Stormbringer) comforts(sim *core.Simulation) {
	classkit.Stack(sim, p.hastened)
}

// elementalDealt is what any damage of the Air Elemental's brings, its Updraft's ticks too.
func (p *Stormbringer) elementalDealt(sim *core.Simulation, target *core.Unit) {
	p.invigorates(sim)
	if p.Has(stormBond) {
		p.gains(sim, bondGain)
	}
	classkit.Stack(sim, p.soothed)
	if p.falling.IsActive() {
		p.falling.Deactivate(sim)
		power := p.Value(skyfallHit, 0) + p.G.GetStat(stats.SpellPower)
		if p.elementalHits(sim, p.strikes, target, power*p.elementalMore()) {
			p.elementalDealt(sim, target)
		}
	}
	if p.empowered != nil && sim.Proc(p.Chance(auratChance), "Aurat Scripts") {
		p.empowered.Activate(sim)
	}
}

// bondGain is the Static each of its hits brings with Storm Bond.
const bondGain = 2

// elementalDraft has the Air Elemental cast its own Updraft, of the first rank and with none of the character's spell
// power. One that's still there only lasts longer.
func (p *Stormbringer) elementalDraft(sim *core.Simulation, target *core.Unit) {
	p.draftEach = p.draft.Value(0) * p.draft.DamageMultiplier(true) * p.elementalMore()
	p.draftEnds = sim.CurrentTime + classkit.Length(p.draft)
	if p.drafting != nil {
		return
	}
	// Its first tick comes at once.
	p.draftTick(sim, target)
}

func (p *Stormbringer) draftTick(sim *core.Simulation, target *core.Unit) {
	p.drafting = nil
	if sim.CurrentTime > p.draftEnds {
		return
	}
	classkit.CopyHit(sim, p.draftTicks, target, p.draftEach)
	p.elementalDealt(sim, target)
	p.drafting = classkit.After(sim, p.draftEvery, func(sim *core.Simulation) { p.draftTick(sim, target) })
}
