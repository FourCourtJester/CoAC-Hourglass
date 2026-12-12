package suncleric

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// dawn is Solar Power, and Dawn, which takes all of it: each ability that deals damage or heals uses one of its
// charges, and one a second fulfils the character's Vow. The generic player keeps the Solar Power.
type dawn struct {
	power *core.Aura
	up    *core.Aura
	// charges is how many abilities Dawn is for, and half whether the one that's up can still turn to Sunrise or
	// Sunset, for Piety.
	charges int32
	half    bool
	rise    *core.Aura
	set     *core.Aura
	taught  *core.Aura
	blessed *core.Aura
	// again is when a cast can next fulfil the Vow.
	again time.Duration
	// moment is what the cast being made has from Dawn.
	moment moment
}

// moment is what a cast has from Dawn.
type moment struct {
	// spent is whether it used one of Dawn's charges, so it's worth no Solar Power, and fulfils whether it fulfils
	// the Vow. paid is whether it has brought what that brings, once a cast.
	spent, fulfils, paid bool
	// bounced is whether the Vow of Dawn has bounced for it.
	bounced bool
}

const (
	mostPower   = 20
	dawnCharges = 10
	// learnedCasts is how many casts Learning Light is for.
	learnedCasts = 3
)

func (p *SunCleric) registerDawn() {
	p.power = p.G.Resource.Aura
	p.power.MaxStacks = mostPower
	p.G.Resource.NoGain = func(*core.Simulation) bool { return classkit.Up(p.up) || p.moment.spent }

	a := p.Ability(dawnBuff)
	p.charges = int32(a.Mods.Apply(coac.SpellModCharges, dawnCharges))
	p.up = p.Buff(dawnBuff)
	p.up.MaxStacks = p.charges
	p.up.ApplyOnExpire(func(aura *core.Aura, sim *core.Simulation) {
		// What's left as it runs out is Solar Power again.
		if left := aura.GetStacks(); left > 0 && sim.CurrentTime < sim.Duration {
			p.G.Resource.Add(sim, left)
		}
	})
	p.OnReset(func() { p.again, p.moment, p.half = 0, moment{}, false })

	if p.Has(sunriseOrSet) {
		more := 1.0
		if p.Has(holyFervor) {
			more += p.Value(holyFervor, 0) / 100
		}
		p.rise = p.Raised(p.Buff(sunrise), classkit.Holy, p.Value(sunrise, 0)*more)
		p.set = p.Raised(p.Buff(sunset), classkit.Fire, p.Value(sunset, 1)*more)
		if p.Has(dayCycles) {
			p.cycles()
		}
	}
	if p.Has(learning) {
		p.taught = p.Hasted(p.Buff(learned), classkit.SpeedCasts, p.Value(learned, 0))
		p.taught.MaxStacks = learnedCasts
	}
	if p.Has(nysoni) {
		p.blessed = p.nysonis()
	}
}

// sunsetCrit is the crit chance Sunset gives Fire spells.
func (p *SunCleric) sunsetCrit() float64 {
	more := 1.0
	if p.Has(holyFervor) {
		more += p.Value(holyFervor, 0) / 100
	}
	return p.Value(sunset, 0) * more
}

// nysonis is Nysoni's Blessing: what Dawn gives besides, for each spec. Seraphim's absorbs.
func (p *SunCleric) nysonis() *core.Aura {
	switch p.Spec {
	case SpecPiety:
		return p.Raised(p.Buff(piousFlames), classkit.AllSchools, p.Value(piousFlames, 0))
	case SpecValkyrie:
		return p.Hasted(p.Buff(valkyrsPower), classkit.SpeedMelee, p.Value(valkyrsPower, 2))
	case SpecBlessings:
		return p.Gives(p.Buff(holyBlessing), classkit.CritChance(p.Value(holyBlessing, 0)))
	}
	return nil
}

// registerDawnCast is Dawn, with the 20 Solar Power it takes. Ending one early isn't played.
func (p *SunCleric) registerDawnCast(a *coac.Ability) *core.Spell {
	full := func(*core.Simulation, *core.Unit) bool { return !p.up.IsActive() && p.power.GetStacks() >= mostPower }
	return p.Use(a, full, func(sim *core.Simulation, _ *core.Unit) {
		p.G.Resource.Add(sim, -mostPower)
		p.up.Activate(sim)
		p.up.SetStacks(sim, p.charges)
		p.half = true
		if p.Has(harshLessons) {
			p.Give(sim, p.scorch)
		}
		if p.Has(hegemony) {
			p.shineOn(sim)
		}
		if p.Has(alwaysSunny) {
			for _, id := range []int{radiance, valkyrsCall, sunslam} {
				p.lessen(sim, id, p.Value(sunnyCut, 0))
			}
		}
		if p.blessed != nil {
			p.blessed.Activate(sim)
		}
	})
}

// beforeCast has Dawn do what it does for a cast that deals damage or heals (sun_cleric_spells::OnSpellBeforeEffects).
func (p *SunCleric) beforeCast(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	p.moment = moment{}
	if p.useful(a) {
		p.spend(sim, a)
	}
}

// spend uses a charge of Dawn.
func (p *SunCleric) spend(sim *core.Simulation, a *coac.Ability) {
	p.moment = moment{}
	if !p.up.IsActive() {
		return
	}
	p.moment.spent = true
	if sim.CurrentTime >= p.again {
		p.again = sim.CurrentTime + time.Second
		p.moment.fulfils = true
	}
	if school := a.SchoolMask & (classkit.Holy | classkit.Fire); p.half && p.rise != nil && school != 0 {
		p.half = false
		on, off := p.rise, p.set
		if school == classkit.Fire {
			on, off = p.set, p.rise
		}
		off.Deactivate(sim)
		on.Activate(sim)
		if p.taught != nil {
			p.Give(sim, p.taught)
			p.taught.SetStacks(sim, learnedCasts)
		}
	}
	if p.up.GetStacks() > 1 {
		p.up.RemoveStack(sim)
	} else {
		p.up.SetStacks(sim, 0)
		p.up.Deactivate(sim)
	}
}

// useful says whether a cast of the spell is one Dawn is for: it deals damage. Those that heal aren't played, and Radiant
// Flame's ticks are, each by itself.
func (p *SunCleric) useful(a *coac.Ability) bool {
	return p.gavel(a) || p.is(a, sunflare, sunRay, horusath, glare, radiance, dawnsear, rapture, sunDown, execution,
		justice, sunslam, valkyrsCall, dawnbreak, hammer, solarNova, justicar, blessingAbs)
}

// fulfil is what fulfilling a Vow brings, once for each cast that does (ApplyFulfillmentRewards).
func (p *SunCleric) fulfil(sim *core.Simulation, target *core.Unit) {
	if !p.moment.fulfils || p.moment.paid {
		return
	}
	p.moment.paid = true
	if p.Has(trial) {
		p.sooner(sim, horusath, p.Cut(trialCut, 0))
	}
	classkit.Stack(sim, p.fervors)
	if p.chain != nil {
		p.chain.Cast(sim, target)
	}
}

// registerPendant is Pendant of the Sun: all of Dawn's charges again.
func (p *SunCleric) registerPendant(a *coac.Ability) *core.Spell {
	return p.Use(a, p.dawning, func(sim *core.Simulation, _ *core.Unit) {
		p.up.Activate(sim)
		p.up.SetStacks(sim, p.charges)
	})
}

// dawning asks for Dawn.
func (p *SunCleric) dawning(*core.Simulation, *core.Unit) bool { return p.up.IsActive() }

// registerParagon is Paragon: more of every attribute.
func (p *SunCleric) registerParagon(a *coac.Ability) *core.Spell {
	p.paragon = p.GivesNow(p.Buff(paragon), func() stats.Stats { return p.Attributes(p.Value(paragon, 0) / 100) })
	return p.Use(a, p.dawning, func(sim *core.Simulation, _ *core.Unit) {
		p.paragon.Activate(sim)
		if p.Has(battleCleric) {
			p.sooner(sim, paragon, battleCut)
		}
	})
}

// battleCut is what Battle Cleric takes off Paragon's cooldown.
const battleCut = 4 * time.Minute
