package suncleric

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// vows are the Vows: what each hit brings on top, and Solar Power for it. A Sun Cleric has sworn one at a time: the
// one switched on in the planner as the fight begins, else the spec's, and those the rotation changes to.
type vows struct {
	sworn map[int]*core.Aura

	shared  *core.Spell
	bounced *core.Spell
	// burning is Vow of the Eclipse's burn on each target, and burns what it deals a tick, which every hit adds to.
	burning core.AuraArray
	burns   map[*core.Unit]float64
	burn    *core.Spell
	marked  *core.Spell

	// What a fulfilled Vow of the Valkyr strikes with.
	mainSwing, offSwing *core.Spell
}

var everyVow = [...]int{vowOfRadiance, vowOfDawn, vowOfGrace, vowOfEclipse, vowOfLight, vowOfValkyr}

const (
	// dawnsShare is what each enemy Vow of Dawn bounces to takes of the last one's.
	dawnsShare = 0.90
	// eclipseEvery is how often Vow of the Eclipse's burn deals its damage, and eclipseTicks how many times.
	eclipseEvery = 3 * time.Second
	eclipseTicks = 6
	// graceEvery is how often Vow of Grace gives gracePower Solar Power.
	graceEvery = 2 * time.Second
	gracePower = 2
)

func (p *SunCleric) registerVows() {
	p.sworn = map[int]*core.Aura{}
	for _, id := range everyVow {
		if p.Ability(id) == nil {
			continue
		}
		aura := p.Buff(id)
		aura.Duration = core.NeverExpires
		p.sworn[id] = aura
	}
	p.shared = p.Copy(radianceCopy)
	p.bounced = p.Copy(dawnBounce)
	p.burn = p.Copy(eclipseBurn)
	p.marked = p.Copy(eclipseCopy)
	p.burns = map[*core.Unit]float64{}
	p.burning = p.Debuffs(eclipseBurn, func(target *core.Unit, aura *core.Aura) {
		aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
			p.burns[target] = 0
			classkit.Every(sim, eclipseEvery, eclipseTicks, false, func(sim *core.Simulation) {
				classkit.CopyHit(sim, p.burn, target, p.burns[target])
			})
		})
	})
	if grace := p.sworn[vowOfGrace]; grace != nil {
		var more *core.PendingAction
		grace.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
			more = classkit.Every(sim, graceEvery, 0, false, func(sim *core.Simulation) { p.gain(sim, gracePower) })
		})
		grace.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { more.Cancel(sim) })
	}
	if valkyr := p.sworn[vowOfValkyr]; valkyr != nil {
		p.swingsDeal(valkyr, p.Value(vowOfValkyr, 1))
		p.mainSwing, p.offSwing = p.extraSwings()
	}
}

// extraSwings are the attacks with each hand that a fulfilled Vow of the Valkyr has an ability bring.
func (p *SunCleric) extraSwings() (main, off *core.Spell) {
	m, o := p.Ability(valkyrMain), p.Ability(valkyrOff)
	return p.Free(classkit.Strike{A: m, Base: p.MainStrike(m, nil, nil)}), p.Free(classkit.Strike{A: o, Base: p.OffStrike(o, nil, nil)})
}

// swingsDeal has auto attacks deal pct more while the aura is up.
func (p *SunCleric) swingsDeal(aura *core.Aura, pct float64) {
	scale := func(by float64) {
		for _, swing := range []*core.Spell{p.G.AutoAttacks.MHAuto(), p.G.AutoAttacks.OHAuto()} {
			if swing != nil {
				swing.DamageMultiplier *= by
			}
		}
	}
	aura.ApplyOnGain(func(*core.Aura, *core.Simulation) { scale(1 + pct/100) })
	aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) { scale(1 / (1 + pct/100)) })
}

// firstVow is the Vow the fight begins with.
func (p *SunCleric) firstVow() int {
	for _, id := range everyVow {
		if p.Kept(id) {
			return id
		}
	}
	if p.Spec == SpecValkyrie && p.sworn[vowOfValkyr] != nil {
		return vowOfValkyr
	}
	return vowOfRadiance
}

// swear takes the Vow, for any other.
func (p *SunCleric) swear(sim *core.Simulation, id int) {
	for other, aura := range p.sworn {
		if other != id {
			aura.Deactivate(sim)
		}
	}
	if aura := p.sworn[id]; aura != nil {
		aura.Activate(sim)
	}
}

// vowed says whether the character has sworn the Vow.
func (p *SunCleric) vowed(id int) bool { return classkit.Up(p.sworn[id]) }

func (p *SunCleric) registerVow(a *coac.Ability) *core.Spell {
	return p.Use(a, func(*core.Simulation, *core.Unit) bool { return !p.vowed(a.ID) },
		func(sim *core.Simulation, _ *core.Unit) { p.swear(sim, a.ID) })
}

// gain gives Solar Power, none of it while Dawn is up or for a cast that used it.
func (p *SunCleric) gain(sim *core.Simulation, n int32) {
	if !p.up.IsActive() && !p.moment.spent && !p.moment.gained {
		p.moment.gained = p.moment.wave
		p.G.Resource.Add(sim, n)
	}
}

// vow is what the Vow brings for a hit of an ability's, or of an auto attack's, which has none
// (aura_ascension_sun_cleric_event::Proc). Only Vow of the Valkyr is for auto attacks, and only for melee.
func (p *SunCleric) vow(sim *core.Simulation, a *coac.Ability, target *core.Unit, dealt float64) {
	if p.vowed(vowOfValkyr) {
		p.valkyr(sim, a, target)
		return
	}
	if a == nil || p.vowed(vowOfLight) {
		return
	}
	p.fulfil(sim, target)
	fulfilled := p.moment.fulfils
	switch {
	case p.vowed(vowOfRadiance):
		p.gain(sim, 2)
		share := p.Value(vowOfRadiance, 1) / 100
		if fulfilled {
			share *= 2
		}
		classkit.CopyHit(sim, p.shared, target, dealt*share)
		// Its copy counts as Holy and Fire for Duality of Light.
		if dealt*share > 0 {
			p.dual(sim, classkit.Holy|classkit.Fire)
		}
	case p.vowed(vowOfDawn):
		p.gain(sim, 1)
		// Sunslam's blows chain instead.
		if !p.is(a, sunslamHit) {
			p.bounce(sim, target, dealt, fulfilled)
		}
	case p.vowed(vowOfGrace):
		p.restoreMissing(sim, p.Value(graceShare, 0))
		p.restore(sim, p.Value(graceMana, 0))
	case p.vowed(vowOfEclipse):
		p.gain(sim, 1)
		p.darken(sim, target, dealt, fulfilled)
	}
}

// bounce is Vow of Dawn: the hit strikes others near, a tenth less each, once a cast.
func (p *SunCleric) bounce(sim *core.Simulation, target *core.Unit, dealt float64, fulfilled bool) {
	if p.moment.bounced {
		return
	}
	p.moment.bounced = true
	most := int(p.Value(bounces, 0))
	if fulfilled {
		most *= 2
	}
	for _, other := range p.Enemies(target, 1+most)[1:] {
		dealt *= dawnsShare
		classkit.CopyHit(sim, p.bounced, other, dealt)
	}
}

// chained is how many more enemies Vow of Dawn has Sunslam, and each of its blows, strike (803492): twice as many
// while Dawn is up.
func (p *SunCleric) chained() int {
	if !p.vowed(vowOfDawn) {
		return 0
	}
	n := int(p.Value(bounces, 0))
	if p.up.IsActive() {
		n *= 2
	}
	return n
}

// swornOut says whether the character has sworn a Vow that its own hits fulfil, which Vow of Light's aren't.
func (p *SunCleric) swornOut() bool {
	for _, id := range []int{vowOfRadiance, vowOfDawn, vowOfGrace, vowOfEclipse, vowOfValkyr} {
		if p.vowed(id) {
			return true
		}
	}
	return false
}

// darken is Vow of the Eclipse: the hit burns on, with every other since the burn began, and a fulfilled one strikes a
// burning target again.
func (p *SunCleric) darken(sim *core.Simulation, target *core.Unit, dealt float64, fulfilled bool) {
	mark := p.burning.Get(target)
	burning := mark.IsActive()
	if !burning {
		mark.Activate(sim)
	}
	p.burns[target] += dealt * p.Value(vowOfEclipse, 0) / 100
	if !fulfilled || !burning {
		return
	}
	classkit.CopyHit(sim, p.marked, target, dealt*p.Value(eclipseMore, 1)/100)
}

// valkyr is Vow of the Valkyr: Solar Power for an auto attack, and for a melee ability that fulfils it an attack with
// each hand, once a cast.
func (p *SunCleric) valkyr(sim *core.Simulation, a *coac.Ability, target *core.Unit) {
	if a == nil {
		p.gain(sim, 1)
		return
	}
	if a.DmgClass != coac.DmgClassMelee || p.is(a, valkyrMain, valkyrOff) || !p.moment.fulfils || p.moment.paid {
		return
	}
	p.fulfil(sim, target)
	// They are attacks of their own, which bring what any does.
	p.apart(func() { p.StrikeBoth(sim, target, p.mainSwing, p.offSwing) })
}
