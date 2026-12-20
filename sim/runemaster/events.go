package runemaster

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// What the character's damage brings (AscensionRunemasterTalentProcs.cpp). Only swings and spells it casts itself bring
// something, and three spells the server counts as if it did: each weapon's hit of Runic Brand, Hurricane's strikes and
// Runic Obliteration's missiles.

// damageEvent is some damage of the character's: an ability's, or a swing's, which has none.
type damageEvent struct {
	a        *coac.Ability
	target   *core.Unit
	dealt    float64
	crit     bool
	periodic bool
	// own says whether the damage is of a spell the character cast itself, or counts as if it were.
	own bool
	// hand is the weapon the damage is of, for the engravings.
	hand hand
}

// hand is the weapon some damage is of (HandOfDamage, AscensionRunemasterBrand.cpp): the off hand's swings and hits,
// the ranged weapon's, the main hand's swings and any spell that strikes with a weapon, and no hand for other spells.
type hand int

const (
	mainHand hand = iota
	offHand
	rangedHand
	noHand
)

// handOf is the weapon a hit is of.
func (p *Runemaster) handOf(spell *core.Spell, a *coac.Ability) hand {
	switch {
	case spell.ProcMask.Matches(core.ProcMaskMeleeOH) || a != nil && p.is(a, brandHit) && p.offBrand:
		return offHand
	case spell.ProcMask.Matches(core.ProcMaskRanged):
		return rangedHand
	case a == nil || strikesWithWeapon(a):
		return mainHand
	}
	return noHand
}

// strikesWithWeapon says whether a spell deals its weapon's damage (StrikesWithWeapon).
func strikesWithWeapon(a *coac.Ability) bool {
	for _, e := range a.Effects() {
		switch e.Type {
		case coac.EffectWeaponDamage, coac.EffectWeaponDamageNoschool, coac.EffectNormalizedWeaponDmg,
			coac.EffectWeaponPercentDamage:
			return true
		}
	}
	return false
}

func (p *Runemaster) registerEvents() {
	core.MakePermanent(p.G.RegisterAura(core.Aura{
		Label: "Runemaster",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			a, swing := p.Data(spell), spell.ProcMask.Matches(core.ProcMaskWhiteHit)
			if swing {
				p.event(sim, damageEvent{target: result.Target, dealt: result.Damage, crit: result.DidCrit(), own: true,
					hand: p.handOf(spell, nil)})
			} else if a != nil {
				own := p.ByHand(spell) || p.is(a, brandHit, hurricaneHit, oblivionHit)
				p.event(sim, damageEvent{a: a, target: result.Target, dealt: result.Damage, crit: result.DidCrit(), own: own,
					hand: p.handOf(spell, a)})
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if a := p.Data(spell); a != nil {
				p.event(sim, damageEvent{a: a, target: result.Target, dealt: result.Damage, crit: result.DidCrit(), periodic: true})
			}
		},
	}))
}

// event is what any damage of the character's brings.
func (p *Runemaster) event(sim *core.Simulation, e damageEvent) {
	if e.dealt <= 0 {
		return
	}
	p.gathers(e.target, e.dealt)
	if e.periodic {
		p.ticked(sim, e)
		return
	}
	if e.a != nil {
		p.takes(sim, e.target, e.dealt, e.a.SchoolMask)
		if p.is(e.a, earthHit) {
			p.quakes(sim, e)
		}
	}
	if !e.own {
		return
	}

	p.chills(sim, e)
	p.harvest(sim, e)
	p.rolls(sim, e)
	if p.Rolls(sim, powerGlyphs) {
		p.restore(sim, p.G.MaxMana()*p.Value(glyphMana, 0)/100)
	}
	if p.Rolls(sim, runeslinger) {
		p.slinged.Activate(sim)
	}
	if e.a == nil {
		p.swung(sim)
	}
	if classkit.Up(p.codices) {
		classkit.Spend(sim, p.codices)
	}
	p.leaves(sim)
}

// swung is what a swing of the character's brings besides.
func (p *Runemaster) swung(sim *core.Simulation) {
	if p.Rolls(sim, leystone) {
		mana := p.Value(leystoneMana, 0)
		if p.tattoo(tattooWater) {
			mana *= p.pct(leystone, 1)
		}
		p.restore(sim, mana)
	}
	if classkit.Up(p.fistsUp) {
		classkit.Stack(sim, p.earthens)
	}
}

// ticked is what a tick of the character's brings. Damage over time counts for what copies any damage.
func (p *Runemaster) ticked(sim *core.Simulation, e damageEvent) {
	p.chills(sim, e)
	p.harvest(sim, e)
	if e.crit && p.frosts != nil && p.is(e.a, hoarfrost) {
		p.Give(sim, p.frosts)
	}
}
