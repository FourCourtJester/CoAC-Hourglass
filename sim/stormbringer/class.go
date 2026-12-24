package stormbringer

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// class is what both specs have.
type class struct {
	charged   *core.Aura
	shocks    *core.Spell
	storms    *classkit.Periodic
	body      *core.Aura
	bodyHits  *core.Spell
	bodyAt    time.Duration
	eyeTicks  *core.Spell
	eyeBlasts *core.Spell

	ascended   *core.Aura
	ascendedAt time.Duration
	king       *core.Aura
	raging     *core.Aura
	fists      *core.Spell
	chasing    *core.Aura
	pressure   *core.Aura
	// Every Pressure, by its spell: only one is up at a time. The fight starts in the one switched on
	// in the planner (startPressure), 0 for none.
	pressures     map[int]*core.Aura
	startPressure int
}

const (
	// shockTicking is the time between the two ticks of Shock's damage over time.
	shockTicking = 500 * time.Millisecond
	// bodyEvery and ascendedEvery are the least time between two hits of Body of Lightning, and between two gains of
	// Static from Storm Ascendance (their spell_proc rows).
	bodyEvery     = 100 * time.Millisecond
	ascendedEvery = time.Second

	// The shares of spell power the server's test runs measured, where the sim's data has none.
	eyeTickPower     = 0.4146
	eyeBlastPower    = 0.6304
	thunderFistPower = 0.4613
)

func (p *Stormbringer) registerClass() {
	p.OnReset(func() { p.bodyAt, p.ascendedAt = never, never })

	p.charged = p.Hasted(p.Buff(charge), classkit.SpeedCasts, p.Value(charge, 2))
	p.shocks = p.Copy(shockTicks)
	p.eyeTicks = p.Free(p.powered(eyeTick, 0, eyeTickPower))
	blast := p.powered(eyeBlast, 1, eyeBlastPower)
	blast.Each = func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed && p.shaken != nil {
			p.shaken.Get(hit.Target).Activate(sim)
		}
	}
	p.eyeBlasts = p.Free(blast)

	p.body = p.Buff(bodyOfLightning)
	p.bodyHits = p.Around(bodyHit, 0)
	// Its enemies are easier to hit for anyone's spells within 20 yards.
	p.pressure = p.Gives(p.Buff(atmospheric), stats.Stats{stats.SpellHit: p.Value(atmospheric, 0) * core.SpellHitRatingPerHitChance})
	// The others slow, lengthen crowd control or steady the party: nothing against a raid boss.
	p.pressures = map[int]*core.Aura{atmospheric: p.pressure}
	for _, id := range []int{barometric, crushing, stabilizing} {
		p.pressures[id] = p.Buff(id)
	}
	for _, b := range p.G.Coac.ClassBuffs {
		if p.pressures[b.ID] != nil && p.Has(b.ID) {
			p.startPressure = b.ID
		}
	}

	if p.Has(ascendance) {
		p.ascended = p.Raised(p.Buff(ascendance), classkit.MagicSchools, p.Value(ascendance, 1))
	}
	if p.Has(thunderKing) {
		p.king = p.Buff(thunderKing)
		p.fists = p.Free(p.powered(thunderFist, 0, thunderFistPower))
		p.raging = p.Hasted(p.Buff(ragingStorm), classkit.SpeedCasts, p.Value(ragingStorm, 0))
		endsRagingStorm(p.king, p.raging)
	}
	if p.Has(stormChaser) {
		p.chasing = p.Buff(stormChasing)
	}
}

// endsRagingStorm has Thunder King take Raging Storm with it as it ends (spell_linked_spell -804591, since
// live-2026-12-22).
func endsRagingStorm(king, raging *core.Aura) {
	king.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { raging.Deactivate(sim) })
}

// powered is a strike of the spell's effect i with that share of spell power.
func (p *Stormbringer) powered(id, i int, share float64) classkit.Strike {
	a := p.Ability(id)
	return classkit.Strike{A: a, Base: powered(a, i, share)}
}

// builders are how each spell is registered, by its first rank.
func (p *Stormbringer) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		callLightning:   p.registerCallLightning,
		shock:           p.registerShock,
		discharge:       p.registerDischarge,
		electrocute:     p.registerElectrocute,
		conjureStorm:    p.registerConjureStorm,
		bodyOfLightning: p.registerBodyOfLightning,
		eyeOfTheStorm:   p.registerEyeOfTheStorm,
		atmospheric:     p.registerAtmospheric,
		charge:          p.registerCharge,
		ascendance:      p.registerAscendance,
		thunderKing:     p.registerThunderKing,

		armOfThorim:      p.registerArmOfThorim,
		forkedLightning:  p.registerForkedLightning,
		volt:             p.registerVolt,
		lightningCage:    p.registerLightningCage,
		rideTheLightning: p.registerRideTheLightning,

		aeroblast:       p.registerAeroblast,
		updraft:         p.registerUpdraft,
		gale:            p.registerGale,
		kissOfTheClouds: p.registerKiss,
		unshackle:       p.registerUnshackle,
		skyfall:         p.registerSkyfall,
		nimbus:          p.registerNimbus,

		// The planner switches on the Calls and Aegises that count, and a Pressure that adds nothing against a raid
		// boss.
		barometric: p.Nothing, crushing: p.Nothing, stabilizing: p.Nothing,
		575843: p.Nothing, 578311: p.Nothing, 804018: p.Nothing, 680316: p.Nothing, 680334: p.Nothing, 680282: p.Nothing,
		578316: p.Nothing, 575846: p.Nothing, 680291: p.Nothing,
		// These guard, heal, carry, hinder or scout, or take what a raid boss doesn't have.
		500038: p.Nothing, 707044: p.Nothing, 804763: p.Nothing, 531512: p.Nothing, 500932: p.Nothing,
		705669: p.Nothing, 526362: p.Nothing, 707365: p.Nothing, 654545: p.Nothing, 500923: p.Nothing,
		804724: p.Nothing, 572303: p.Nothing, 806223: p.Nothing, 807849: p.Nothing, 574356: p.Nothing,
		801838: p.Nothing, 705661: p.Nothing, exhale: p.Nothing, 804833: p.Nothing, 806100: p.Nothing,
		pullingWindsurf: p.Nothing, 520087: p.Nothing, 504401: p.Nothing, 704201: p.Nothing, 804019: p.Nothing,
	}
}

// registerCallLightning is Call Lightning, whose damage Flux Arc spreads.
func (p *Stormbringer) registerCallLightning(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{
		A: a, Base: p.Rolled(a, 0), Targets: p.kingsTargets, Nth: chained(a),
		Each: func(sim *core.Simulation, hit classkit.Blow) { p.arcs(sim, hit) },
	})
}

// kingTargets is how many enemies Call Lightning, Aeroblast and Torrential Wrath strike during Thunder King. Its text has
// three more, but the server counts the target among the three (Spell::SelectImplicitChainTargets).
const kingTargets = 3

// kingsTargets is how many enemies the spells that Thunder King spreads strike now.
func (p *Stormbringer) kingsTargets() int {
	if classkit.Up(p.king) {
		return kingTargets
	}
	return 1
}

// chained is what the spell leaves of its damage on the nth enemy it jumps to.
func chained(a *coac.Ability) func(int) float64 {
	return func(n int) float64 { return math.Pow(a.EffectDamageMultiplier[0], float64(n)) }
}

// registerShock is Shock: its hit, two ticks of a share of it that nothing changes, and Static.
func (p *Stormbringer) registerShock(a *coac.Ability) *core.Spell {
	// Voltaic Bursts raises the share.
	share := p.Value(shockShare, 0) / 100
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed {
			return
		}
		p.gains(sim, shockGain)
		if each := hit.Dealt * share; each > 0 {
			classkit.Every(sim, shockTicking, 2, false, func(sim *core.Simulation) {
				classkit.CopyHit(sim, p.shocks, hit.Target, each)
			})
		}
	}})
}

// shockGain is the Static a Shock that lands brings.
const shockGain = 20

// registerDischarge is Discharge: Static for mana, and a hit on those near.
func (p *Stormbringer) registerDischarge(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Done: func(sim *core.Simulation, _ *core.Unit) {
		p.restores(sim, p.Value(a.ID, 1))
	}})
}

// registerElectrocute is Electrocute, for a target below 35% of its health or with Electrocutioner.
func (p *Stormbringer) registerElectrocute(a *coac.Ability) *core.Spell {
	s := classkit.Strike{A: a, Base: p.Rolled(a, 0), When: func(sim *core.Simulation, _ *core.Unit) bool {
		return classkit.Up(p.ready) || !classkit.Above(sim, 0.35)
	}}
	p.electrocutes = p.Free(s)
	return p.Fire(s)
}

// registerConjureStorm is Conjure Storm: a hit, then ticks on the ground. A second one by the same character adds
// nothing while the first is there, so it only has it last longer.
func (p *Stormbringer) registerConjureStorm(a *coac.Ability) *core.Spell {
	p.storms = p.NewPeriodic(a)
	return p.Afflict(p.storms, classkit.Strike{Base: p.Rolled(a, 0)})
}

// registerBodyOfLightning is Body of Lightning on the character itself: mana, and a hit with all the damage it deals.
func (p *Stormbringer) registerBodyOfLightning(a *coac.Ability) *core.Spell {
	each := p.Value(a.ID, 1)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.body.Activate(sim)
		p.restores(sim, p.Value(a.ID, 2))
		classkit.Every(sim, time.Second, int(p.body.Duration/time.Second), false, func(sim *core.Simulation) { p.restores(sim, each) })
	})
}

// registerEyeOfTheStorm is Eye of the Storm: four hits, a second apart, with a bigger one at the end.
func (p *Stormbringer) registerEyeOfTheStorm(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		if !classkit.Lands(sim, target, p.Casts[eyeOfTheStorm], a) {
			return
		}
		ticks := int(classkit.Length(a) / time.Second)
		classkit.Every(sim, time.Second, ticks, false, func(sim *core.Simulation) { p.eyeTicks.Cast(sim, target) })
		classkit.After(sim, classkit.Length(a), func(sim *core.Simulation) { p.eyeBlasts.Cast(sim, target) })
	})
}

// registerAtmospheric is Atmospheric Pressure, which the character stands near enough to the target for. It's cast
// only while no Pressure is up: one switched on in the planner is up from the start, and stays.
func (p *Stormbringer) registerAtmospheric(a *coac.Ability) *core.Spell {
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return !p.pressureUp() }, func(sim *core.Simulation, _ *core.Unit) {
		p.pressure.Activate(sim)
	})
}

// pressureUp says whether any Pressure is up.
func (p *Stormbringer) pressureUp() bool {
	for _, aura := range p.pressures {
		if aura.IsActive() {
			return true
		}
	}
	return false
}

// registerCharge is Charge: Static, and haste for the next spell with a cast time.
func (p *Stormbringer) registerCharge(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.charged.Activate(sim) })
}

// registerAscendance is Storm Ascendance, with Lord of Lightning.
func (p *Stormbringer) registerAscendance(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.ascended.Activate(sim)
		if p.lords != nil {
			p.lords.Activate(sim)
		}
	})
}

// registerThunderKing is Thunder King: 5 Static a second while it's up.
func (p *Stormbringer) registerThunderKing(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.king.Activate(sim)
		classkit.Every(sim, time.Second, int(p.king.Duration/time.Second), false, func(sim *core.Simulation) { p.gains(sim, fiveStatic) })
	})
}

// fiveStatic is what Thunder King and Eye of the Tornado bring each time, and tenStatic what several talents do.
const (
	fiveStatic = 5
	tenStatic  = 10
)

// modify is what Static and the buffs on the character make of a spell's cast.
func (p *Stormbringer) modify(a *coac.Ability, cast *core.Cast) {
	if p.is(a, armOfThorim) {
		cast.CastTime += p.gathersStatic()
	}
	if classkit.Up(p.chasing) && p.Masks(stormChasing, 0, a) {
		cast.CastTime = time.Duration(float64(cast.CastTime) * (1 + p.Value(stormChasing, 0)/100*classkit.Stacks(p.chasing)))
	}
}

// moreDamage is what the moment multiplies the damage of one of the class's spells by.
func (p *Stormbringer) moreDamage(_ *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	mult := 1.0
	if classkit.On(p.shaken, target) {
		mult *= 1 + p.Value(stormRooted, 2)/100
	}
	if ticks {
		return mult
	}
	mult *= p.lightningMore(a)
	if classkit.Up(p.empowered) && p.is(a, gale) {
		mult *= 1 + p.Value(auratGale, 0)/100
	}
	return mult
}

// moreCrit is the crit chance, in percent, that the target's debuffs give a spell.
func (p *Stormbringer) moreCrit(_ *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	crit := 0.0
	if classkit.On(p.sparkles, target) {
		crit += p.Value(sparked, 0)
	}
	if p.volts.Up(target) && p.Masks(volt, 1, a) {
		crit += p.Value(volt, 1)
	}
	return crit
}

// afterCast is what a cast brings once it has landed.
func (p *Stormbringer) afterCast(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	if spell := p.Casts[p.First(a)]; spell != nil && spell.CurCast.CastTime > 0 {
		p.charged.Deactivate(sim)
	}
	if p.Has(conjurationMastery) && p.is(a, conjureStorm, updraft) {
		p.refunds(sim, tenStatic)
	}
	if p.Has(titanstorm) && p.is(a, callLightning, electrocute) {
		classkit.Sooner(sim, p.Casts[armOfThorim], p.Cut(titanstormCut, 0))
		classkit.Sooner(sim, p.Casts[lightningCage], p.Cut(titanstormCut, 1))
	}
	p.windCast(sim, a)
}
