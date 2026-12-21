package runemaster

import (
	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// The Weapon Engravings: one on each weapon, for an hour. Each one rolls on every direct hit of the character's, a swing,
// a spell it casts, one that another spell or a talent casts and a copy alike, whichever weapon it is on
// (RunemasterEngravingRollsForDamageHand in AscensionRunemasterBrand.cpp). Damage over time rolls none, nor do the
// engravings' own hits and Genesis's release. The same engraving on both weapons rolls once.

// engravings are what the weapons have.
type engravings struct {
	// hands are the engravings on each weapon, by the spell that engraves, 0 for none, and marks the character's auras
	// of them, for a rotation to ask about.
	hands [2]int
	marks map[int]*core.Aura
	// hastes is the haste of Air, and casts that of spells, one stack for each weapon with it.
	hastes, casts *core.Aura

	ices, earths, arcanes *core.Spell
	airs, moments         *core.Spell
	momentums             core.AuraArray

	// brands are the Firebrands on each target, branded their debuff, and burns what they explode with.
	brands  map[*core.Unit]int
	branded core.AuraArray
	burns   *core.Spell
	burn    *coac.Ability
}

const (
	// mostBrands is how many times Firebrand stacks.
	mostBrands = 100
	// expansiveMost is how many enemies Expansive Engraver has Earth rise over.
	expansiveMost = 5
)

// engravingIDs are the spells that engrave, with the aura each gives.
var engravingIDs = map[int]int{
	engraveFire: fireRune, engraveWater: 653214, engraveEarth: earthRune, engraveAir: airRune, engraveIce: iceRune, engraveArcane: arcaneRune,
}

// carried are the engravings each spec has on its weapons before a fight: those that deal the most. A rotation can cast
// others in their place.
var carried = map[int][2]int{
	SpecEngravement: {engraveIce, engraveAir},
	SpecGlyphic:     {engraveIce, engraveFire},
	SpecRiftblade:   {engraveAir, engraveIce},
}

func (p *Runemaster) registerEngravings() {
	p.marks = map[int]*core.Aura{}
	for id, rune := range engravingIDs {
		p.marks[id] = p.Buff(rune)
		p.marks[id].Duration = core.NeverExpires
	}
	p.hastes = p.Hasted(p.BuffNamed("Air Engraving's haste", airHaste), classkit.SpeedAttacks, p.Value(airHaste, 2))
	p.casts = p.G.GetOrRegisterAura(core.Aura{Label: "Air Engraving's casts", Duration: core.NeverExpires, MaxStacks: 2})
	p.Hasted(p.casts, classkit.SpeedCasts, p.Value(airRune, 2))

	ice, earth, arcane := p.Ability(iceHit), p.Ability(earthHit), p.Ability(arcaneHit)
	p.ices = p.Free(classkit.Strike{A: ice, Base: p.runed(ice), Targets: one, Crit: p.chilled, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 {
			classkit.Stack(sim, p.momentums.Get(hit.Target))
		}
		p.engraved(sim, hit)
	}})
	p.earths = p.Free(classkit.Strike{A: earth, Base: p.runed(earth), Targets: all, Nth: p.rising, Each: p.engraved})
	p.arcanes = p.Free(classkit.Strike{A: arcane, Base: p.runed(arcane), Targets: one, Each: p.engraved})
	p.airs, p.moments = p.copyOf(airCopy), p.copyOf(momentumCopy)
	p.momentums = p.Debuffs(momentum, nil)

	p.brands = map[*core.Unit]int{}
	p.OnReset(func() { clear(p.brands) })
	p.branded = p.Debuffs(firebrand, func(_ *core.Unit, aura *core.Aura) { aura.MaxStacks, aura.Duration = mostBrands, core.NeverExpires })
	p.burn = p.Ability(firebrand)
	config := classkit.Triggered(p.HitSpell(p.burn))
	p.burns = p.G.RegisterSpell(config)
}

// engrave puts the spec's engravings on its weapons.
func (p *Runemaster) engrave(sim *core.Simulation) {
	p.hands = [2]int{}
	with := carried[p.Spec]
	p.engraves(sim, 0, with[0])
	if p.G.HasOHWeapon() {
		p.engraves(sim, 1, with[1])
	}
}

// engraves puts an engraving on one of the weapons, in place of the one it has.
func (p *Runemaster) engraves(sim *core.Simulation, hand, id int) {
	p.hands[hand] = id
	for engraving, aura := range p.marks {
		if on := p.on(engraving) > 0; on && !aura.IsActive() {
			aura.Activate(sim)
		} else if !on && aura.IsActive() {
			aura.Deactivate(sim)
		}
	}
	airs := p.on(engraveAir)
	if airs == 0 {
		p.hastes.Deactivate(sim)
		p.casts.Deactivate(sim)
		return
	}
	p.hastes.Activate(sim)
	p.casts.Activate(sim)
	p.casts.SetStacks(sim, int32(airs))
}

// on is how many of the weapons have the engraving.
func (p *Runemaster) on(id int) int {
	n := 0
	for _, has := range p.hands {
		if has == id {
			n++
		}
	}
	return n
}

// registerEngraving is a Weapon Engraving: on the main hand the first time in a fight, then on each weapon in turn. One
// the character has already isn't cast again.
func (p *Runemaster) registerEngraving(a *coac.Ability) *core.Spell {
	id := p.First(a)
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return p.on(id) == 0 }, func(sim *core.Simulation, _ *core.Unit) {
		hand := 0
		if p.turn && p.G.HasOHWeapon() {
			hand = 1
		}
		p.turn = !p.turn
		p.engraves(sim, hand, id)
	})
}

// runed is the damage of an engraving's hit. Ignis raises its own part of it.
func (p *Runemaster) runed(a *coac.Ability) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, 0)*p.ignites() + p.Power(a, 0, false, spell)
	}
}

// ignites is what Ignis multiplies the engravings' own damage by.
func (p *Runemaster) ignites() float64 {
	if classkit.Up(p.ignition) {
		return p.pct(ignited, 0)
	}
	return 1
}

// chilled is the crit chance that Expansive Engraver gives Ice against a target with Firebrand.
func (p *Runemaster) chilled(_ *core.Simulation, target *core.Unit) float64 {
	if p.Has(expansive) && p.brands[target] > 0 {
		return p.Value(expansive, 2)
	}
	return 0
}

// rising is what Expansive Engraver has Earth deal to each enemy in turn while Air is engraved.
func (p *Runemaster) rising(n int) float64 {
	if p.Has(expansive) && p.on(engraveAir) > 0 {
		return 1 + 0.10*float64(min(n+1, expansiveMost))
	}
	return 1
}

// odds is the chance of an engraving, 0 to 1, with what the moment adds.
func (p *Runemaster) odds(id int) float64 {
	pct := p.Chance(engravingIDs[id]) * 100
	if classkit.Up(p.zeniths) {
		pct += p.Value(zenith, 0)
	}
	if classkit.Up(p.uncovers) {
		pct += p.Value(uncovering, 0)
	}
	switch id {
	case engraveFire:
		if p.Has(expansive) && p.on(engraveAir) > 0 {
			pct += p.Value(expansive, 0)
		}
		if p.Has(burnedEtching) {
			pct += p.Value(burning, 1)
		}
	case engraveEarth:
		pct += p.Value(earthenFists, 1) * classkit.Stacks(p.earthens)
	}
	return pct / 100
}

// rolls rolls each of the weapons' engravings on a direct hit. The same one on both weapons rolls once.
func (p *Runemaster) rolls(sim *core.Simulation, e damageEvent) {
	if e.a != nil && p.is(e.a, firebrand, iceHit, earthHit, arcaneHit, airCopy, converged, genesisRelease) {
		return
	}
	for hand, id := range p.hands {
		if id == 0 || hand == 1 && id == p.hands[0] || !sim.Proc(p.odds(id), "Weapon Engraving") {
			continue
		}
		if id == engraveAir {
			p.gusts(sim, e)
		} else {
			p.unleash(sim, e.target, id)
		}
	}
}

// unleashes sets off the weapons' engravings without a roll, but for Air's and Earth's
// (TriggerRunemasterWeaponEngravings).
func (p *Runemaster) unleashes(sim *core.Simulation, target *core.Unit) {
	for hand, id := range p.hands {
		if hand == 0 || id != p.hands[0] {
			if id != engraveAir && id != engraveEarth {
				p.unleash(sim, target, id)
			}
		}
	}
}

// unleash is what an engraving does to the target. Water's takes mana that raid bosses don't have.
func (p *Runemaster) unleash(sim *core.Simulation, target *core.Unit, id int) {
	switch id {
	case engraveFire:
		p.brandish(sim, target)
	case engraveIce:
		p.ices.Cast(sim, target)
	case engraveEarth:
		p.earths.Cast(sim, target)
	case engraveArcane:
		p.arcanes.Cast(sim, target)
	}
}

// gusts is Air: a share of the hit again, on two more enemies with Wind Surge.
func (p *Runemaster) gusts(sim *core.Simulation, e damageEvent) {
	share := p.Value(airRune, 0)
	if p.Has(expansive) && classkit.On(p.momentums, e.target) {
		share = max(share, p.Value(expansive, 1))
	}
	most := 1
	if p.Has(windSurge) {
		most = int(p.Value(windSurge, 0))
	}
	for _, enemy := range p.Enemies(e.target, most) {
		p.copies(sim, p.airs, enemy, e.dealt*min(share, 100)/100*p.airMore())
		p.engraved(sim, classkit.Blow{Target: enemy, Landed: true, Dealt: e.dealt})
	}
	p.gusty(sim)
}

// airMore is what Air's copy takes of the modifiers, which the server lets it have: Forbidden Engraving's and Ignis's,
// which add, then Runelord's (IsAffectedBySpellMod in SpellInfo.cpp). Sigilist's buff isn't modeled.
func (p *Runemaster) airMore() float64 {
	all := 1.0
	if p.Has(forbidden) {
		all += p.Value(forbidden, 0) / 100
	}
	if classkit.Up(p.ignition) {
		all += p.Value(ignited, 0) / 100
	}
	if classkit.Up(p.lords) {
		all *= p.pct(runelordBuff, 0)
	}
	return all
}

// brandish is one more Firebrand on the target. They explode together, the time of the first one after it.
func (p *Runemaster) brandish(sim *core.Simulation, target *core.Unit) {
	aura := p.branded.Get(target)
	if p.brands[target] == 0 {
		classkit.After(sim, classkit.Length(p.burn), func(sim *core.Simulation) { p.explodes(sim, target) })
		p.converges(sim, target)
	}
	p.brands[target] = min(p.brands[target]+1, mostBrands)
	aura.Activate(sim)
	aura.SetStacks(sim, int32(p.brands[target]))
}

// explodes deals the target's Firebrands: damage over time that comes in one tick, at its end, and crits with the
// spell crit chance (CalcPeriodicCritChance).
func (p *Runemaster) explodes(sim *core.Simulation, target *core.Unit) {
	n := p.brands[target]
	p.brands[target] = 0
	p.branded.Get(target).Deactivate(sim)
	each := p.burn.Roll(sim, 0)*p.ignites() + p.Power(p.burn, 0, true, p.burns)
	ticks := p.burn.DamageMultiplier(true) / p.burn.DamageMultiplier(false) * p.moreDamage(sim, p.burn, target, true)
	p.burns.SpellMetrics[target.UnitIndex].Casts++
	crit := p.moreCrit(sim, p.burn, target) * core.CritRatingPerCritChance
	crits := p.burns.CritMultiplier
	p.burns.CritMultiplier = p.CritMultiplier(p.burn, target, crits)
	p.burns.BonusCritRating += crit
	result := p.burns.CalcDamage(sim, target, each*float64(n)*ticks, p.burns.OutcomeMagicCrit)
	p.burns.BonusCritRating -= crit
	p.burns.CritMultiplier = crits
	dealt := result.Damage
	p.burns.DealDamage(sim, result)
	p.event(sim, damageEvent{a: p.burn, target: target, dealt: dealt, crit: result.DidCrit(), periodic: true})
}

// engraved is what a hit of an engraving brings, whichever it is.
func (p *Runemaster) engraved(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt > 0 {
		p.converges(sim, hit.Target)
	}
}

// converges is Convergence's blast on the target of one of its next ten engravings.
func (p *Runemaster) converges(sim *core.Simulation, target *core.Unit) {
	if classkit.Up(p.converging) {
		classkit.Spend(sim, p.converging)
		p.blasts.Cast(sim, target)
	}
}

// chills is Icebound Momentum: one percent of the damage again for each stack, which can crit by itself.
func (p *Runemaster) chills(sim *core.Simulation, e damageEvent) {
	stacks := classkit.Stacks(p.momentums.Get(e.target))
	if stacks == 0 {
		return
	}
	amount := e.dealt * p.Value(momentum, 0) / 100 * stacks
	chance := p.moments.SpellCritChance(e.target) + p.chilled(sim, e.target)/100
	if sim.RandomFloat("Icebound Momentum") < chance {
		amount *= 1.5
	}
	p.copies(sim, p.moments, e.target, amount)
}
