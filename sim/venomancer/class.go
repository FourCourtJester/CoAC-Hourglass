package venomancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// The spells every Venomancer has, its Venoms, and what its casts and hits bring whatever its spec. Each is registered
// when the character has it, so the generic player leaves it alone; its other spells stay the generic player's.
type class struct {
	// blights and weakens are what two of the Venoms bring, and hastes the third, Adrenal Venom.
	blights *classkit.Periodic
	weakens *core.Spell
	hastes  *core.Aura
	// venoms are the Venoms the character has active, two at most.
	venoms []venom

	free *core.Aura
	// curses is Curse of Shadra on each target, and curseCopy what it deals.
	curses core.AuraArray
	copied *core.Spell
	jets   *core.Spell
}

// venom is one of the character's active Venoms: the spell that rolls for it, whether only harmful spells do, and what
// it brings.
type venom struct {
	id      int
	harmful bool
	brings  func(sim *core.Simulation, target *core.Unit)
}

// mostVenoms is how many Venoms can be active at a time.
const mostVenoms = 2

func (p *Venomancer) registerClass() {
	p.blights = p.NewPeriodic(p.Ability(blighted)).Triggered()
	p.blights.Pace = p.weaving
	own := p.blights.Base
	level := venomLevel(p.G.Level)
	p.blights.Base = func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
		return own(sim, spell, target) - (1-level)*p.blights.A.Value(0)
	}
	w := p.Ability(weakened)
	p.weakens = p.Free(classkit.Strike{A: w, Base: p.Rolled(w, 1), Targets: one})
	p.hastes = p.Hasted(p.Buff(adrenaled), classkit.SpeedAll, p.Value(adrenaled, 0))

	for _, v := range []venom{
		{blight, true, func(sim *core.Simulation, target *core.Unit) { p.blights.Apply(sim, target) }},
		{adrenal, false, func(sim *core.Simulation, _ *core.Unit) { classkit.Stack(sim, p.hastes) }},
		{weakening, false, func(sim *core.Simulation, target *core.Unit) { p.weakens.Cast(sim, target) }},
	} {
		if p.Has(v.id) && len(p.venoms) < mostVenoms {
			p.venoms = append(p.venoms, v)
		}
	}
	if p.Has(tome) {
		p.free = p.Buff(tomed)
	}
	if p.Has(avatar) {
		p.curses = p.Debuffs(cursed, nil)
		p.copied = p.Copy(curseCopy)
	}
	if p.Has(weapons) {
		j := p.Ability(weaponsJet)
		p.jets = p.Free(classkit.Strike{A: j, Base: p.Rolled(j, 0), Targets: one})
	}
}

// venomLevel is what the server makes of a Venom's flat damage at the character's level (ScalePeriodicBaseValue).
func venomLevel(level int32) float64 {
	at := float64(level)
	return 0.0267291844060354 + 0.0048541098014737*at + 0.0001859597762293*at*at
}

// builders are how each spell is registered, by its first rank.
func (p *Venomancer) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		bolt: p.registerBolt,
		fang: p.registerFang,

		extraction: p.registerExtraction,
		refresh:    p.registerReplenishment,

		spindle:  p.registerSpindle,
		spindles: p.Nothing,
		hive:     p.registerHive,
		pinch:    p.registerPinch,

		wilt:      p.registerWilt,
		spore:     p.registerSpore,
		mycosis:   p.registerMycosis,
		decay:     p.registerDecay,
		assailant: p.registerAssailant,
		ring:      p.registerRing,
		sepsis:    p.registerSepsis,
		mycelial:  p.registerMycelial,

		bite:       p.registerBite,
		kiss:       p.Nothing, // It comes on Venom Fang's button.
		withering:  p.registerWithering,
		sting:      p.registerSting,
		widowmaker: p.registerWidowmaker,
		rotfang:    p.registerRotfang,
		facemelter: p.registerFacemelter,
		contagion:  p.registerContagion,
		noxious:    p.registerNoxious,
		broodTrap:  p.registerBroodTrap,

		hivebreak: p.registerHivebreak,
		crash:     p.registerCrash,
		rush:      p.registerRush,
		claw:      p.registerClaw,
		venomtip:  p.registerVenomtip,
		expulsion: p.registerExpulsion,
		stinger:   p.registerStinger,
		locust:    p.registerLocust,
		impale:    p.registerImpale,
		catalyst:  p.registerCatalyst,
		molt:      p.registerMolt,
		amulet:    p.registerAmulet,

		// The Venoms and the forms last as long as the fight: the sim starts with them.
		blight: p.Nothing, adrenal: p.Nothing, weakening: p.Nothing, 805731: p.Nothing, 805777: p.Nothing, 630868: p.Nothing,
		630872: p.Nothing, 800841: p.Nothing, 803183: p.Nothing, 804980: p.Nothing, 800912: p.Nothing, weapons: p.Nothing,

		// These heal, guard, carry, hinder or hide.
		800870: p.Nothing, 800901: p.Nothing, 800902: p.Nothing, 800899: p.Nothing, 504342: p.Nothing, 578310: p.Nothing,
		800926: p.Nothing, 520153: p.Nothing, 800905: p.Nothing, 504335: p.Nothing, 504347: p.Nothing, 520307: p.Nothing,
		520681: p.Nothing, 570123: p.Nothing, 572304: p.Nothing, 800848: p.Nothing, 800892: p.Nothing,
		800921: p.Nothing, 803197: p.Nothing, 803212: p.Nothing, 804687: p.Nothing, 804962: p.Nothing, 804963: p.Nothing,
		804970: p.Nothing, 804978: p.Nothing, 805096: p.Nothing, 805097: p.Nothing, 805568: p.Nothing, 805931: p.Nothing,
		806154: p.Nothing, 807759: p.Nothing, 680767: p.Nothing, 808082: p.Nothing,
		504352: p.Nothing, 803185: p.Nothing,

		// The Pheromones last half an hour: the one switched on in the planner stays on.
		707689: p.Nothing, 712459: p.Nothing, 803177: p.Nothing, 680312: p.Nothing, 803651: p.Nothing, 803657: p.Nothing,
	}
}

// registerAmulet is Serpent Lord's Amulet: spell haste, and half the mana costs.
func (p *Venomancer) registerAmulet(a *coac.Ability) *core.Spell {
	buff := p.Hasted(p.Buff(amulet), classkit.SpeedCasts, p.Value(amulet, 0))
	less := p.Value(amulet, 1) / 100
	buff.ApplyOnGain(func(*core.Aura, *core.Simulation) { p.G.PseudoStats.CostMultiplier += less })
	buff.ApplyOnExpire(func(*core.Aura, *core.Simulation) { p.G.PseudoStats.CostMultiplier -= less })
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { buff.Activate(sim) })
}

// The forms that some spells need.
const (
	spiderForm = 800841
	beetleForm = 803183
)

// gate has the spells of a form need that form, and the Brood Marks' the spec that leaves them.
func (p *Venomancer) gate(a *coac.Ability) core.CanCastCondition {
	allowed := true
	switch a.CasterAuraSpell {
	case spiderForm, beetleForm:
		allowed = p.form == a.CasterAuraSpell
	case broodMark:
		allowed = p.Spec == SpecStalking
	}
	return func(*core.Simulation, *core.Unit) bool { return allowed }
}

// costShare is what the buffs on the character leave of a spell's cost.
func (p *Venomancer) costShare(a *coac.Ability) float64 {
	left := 1.0
	if p.Has(expert) {
		left += p.Value(expert, 0) / 100
	}
	if classkit.Up(p.catalyzed) {
		left *= 1 + p.Value(catalyst, 1)/100
	}
	switch {
	case classkit.Up(p.free),
		p.tunneled(a),
		p.is(a, fang) && classkit.Up(p.riddled),
		p.is(a, mycosis) && classkit.Up(p.ringed),
		p.is(a, bite, kiss) && classkit.Up(p.spraying),
		p.is(a, hivebreak) && classkit.Up(p.stung):
		return 0
	case p.is(a, bite) && p.kisses():
		left *= float64(p.Ability(kiss).ManaCost) / float64(a.ManaCost)
	case p.is(a, bite) && p.Has(widowPassive) && classkit.Up(p.hurried):
		left *= 1 + p.Value(widowPassive, 0)/100
	}
	return left
}

// modify is what the buffs on the character make of a spell's cast time.
func (p *Venomancer) modify(a *coac.Ability, cast *core.Cast) {
	if p.is(a, bolt) && classkit.Up(p.cycling) {
		cast.CastTime = scaled(cast.CastTime, 1+p.Value(cycling, 0)/100)
	}
}

// moreDamage is what the target's debuffs and the buffs on the character multiply the damage of one of the class's
// spells by (venomancer_scaling::DamageFactor, and the auras' own).
func (p *Venomancer) moreDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	mult := p.rotDamage(sim, a, target, ticks) * p.broodDamage(sim, a, target, ticks)
	if p.Has(furyShadra) && !classkit.Above(sim, executes) {
		mult *= 1 + p.Value(furyShadra, 0)/100
	}
	if p.is(a, weakened) && p.Has(venomics) {
		mult *= 1 + p.Value(venomics, 0)/100
	}
	if p.tunneled(a) {
		mult *= 1 + p.Value(tunneling, 0)/100
	}
	if p.is(a, hivebreak) && classkit.Up(p.stung) {
		mult *= 1 + p.Value(deadly, 0)/100
	}
	if a.SchoolMask&classkit.Nature != 0 && classkit.On(p.gifts, target) {
		mult *= 1 + p.Value(gifted, 0)/100
	}
	return mult
}

// executes is the share of its health under which a target is dying.
const executes = 0.35

// poisons says whether the server counts the spell as one of the class's poisons.
func (p *Venomancer) poisons(a *coac.Ability) bool {
	return p.is(a, wilt, spore, facemelter, rotfang, withering, sting, venomtip, wicked, blighted)
}

// moreCrit is the crit chance, in percent, that the moment and the target give a spell.
func (p *Venomancer) moreCrit(_ *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	crit := 0.0
	if a.DmgClass == coac.DmgClassMagic && classkit.On(p.potents, target) {
		crit += p.Value(potent, 0)
	}
	if id := p.Rank(dread2, dread1); id != 0 && a.SchoolMask&classkit.Shadow != 0 {
		crit += p.Value(id, 1)
	}
	if p.is(a, kiss) && p.Has(lethality) && p.diseased(target) {
		crit += p.Value(lethality, 0)
	}
	return crit
}

// moreCritDamage is Deadly Kiss', against a poisoned target.
func (p *Venomancer) moreCritDamage(a *coac.Ability, target *core.Unit) float64 {
	if p.Has(deadlyKiss) && p.is(a, bite, kiss, widowmaker) && p.poisoned(target) {
		// It multiplies the whole crit, which is three times its bonus.
		return 3 * p.Value(deadlyKiss, 0) / 100
	}
	if p.Has(rotpriest) && a.DmgClass == coac.DmgClassMagic && a.SchoolMask&classkit.MagicSchools != 0 {
		// Spells only, and not attacks of a magic school.
		return p.Value(rotpriest, 1) / 100
	}
	return 0
}

// afterCast is what a cast of the character's brings once its hits are dealt, and the buffs it used up
// (venomancer_spells::OnSpellCast).
func (p *Venomancer) afterCast(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	if a.ManaCost > 0 || a.ManaCostPercentage > 0 {
		p.UseUp(sim, p.free)
	}
	p.rotted(sim, target, a)
	p.brooded(sim, target, a)
	p.surfaces(sim, a)
	p.shelled(sim, target, a)
	p.taint(sim, target, a)
}

// taint rolls the character's Venoms for a cast.
func (p *Venomancer) taint(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	for _, v := range p.venoms {
		if v.harmful && !harms(a) {
			continue
		}
		chance := p.Chance(v.id)
		if classkit.Up(p.enraged) {
			chance += p.Value(noxious, 0) / 100
		}
		if sim.Proc(chance, p.Spells.Spell(v.id).SpellName) {
			v.brings(sim, target)
			if p.Has(eruption) && p.Rolls(sim, eruption) {
				p.invigorate(sim, p.Value(erupted, 0))
			}
		}
	}
}

// harms says whether the spell is for an enemy.
func harms(a *coac.Ability) bool {
	for _, t := range a.EffectImplicitTargetA {
		if t == targetEnemy || t == targetEnemiesNear || t == targetCone {
			return true
		}
	}
	return false
}

// The implicit targets of the spells that are for an enemy: one, all near a place, and all in front.
const (
	targetEnemy       = 6
	targetEnemiesNear = 53
	targetCone        = 54
)

// registerSpindle is Spindlebind, or the stronger one that Tunneler has with two charges.
func (p *Venomancer) registerSpindle(a *coac.Ability) *core.Spell {
	if !p.Has(tunneler) {
		return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: all})
	}
	h := p.Ability(spindles)
	charges := p.NewCharges(spindleCharges, spindleReturns)
	spell := p.Fire(classkit.Strike{A: h, Cast: a, Base: p.Rolled(h, 0), Targets: all,
		When:   func(*core.Simulation, *core.Unit) bool { return charges.Left() > 0 },
		Before: func(sim *core.Simulation, _ *core.Unit) { charges.Use(sim) }})
	spell.CD, charges.Spell = charges.Cooldown(p.Kit), spell
	return spell
}

// registerHive is Hive Instinct: all the Rage or Energy there can be.
func (p *Venomancer) registerHive(a *coac.Ability) *core.Spell {
	if !p.G.HasEnergyBar() && !p.G.HasRageBar() {
		return p.Nothing(a)
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		if p.G.HasEnergyBar() {
			p.invigorate(sim, p.G.MaxEnergy())
		}
		p.enrage(sim, core.MaxRage)
	})
}

// registerPinch is Pinch, for the Weakening Venom it applies.
func (p *Venomancer) registerPinch(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) { p.weakens.Cast(sim, target) })
}

const (
	// The two charges that Tunneler gives Spindlebind.
	spindleCharges = 2
	spindleReturns = 25 * time.Second
)

// scaled is a time with a share of it left.
func scaled(d time.Duration, share float64) time.Duration { return time.Duration(float64(d) * share) }

// weaving is what's left of the time between the ticks of the spells that Weaver Form has haste speed.
func (p *Venomancer) weaving() float64 {
	if !p.Has(weaverTalent) {
		return 1
	}
	return p.G.CastSpeed
}
