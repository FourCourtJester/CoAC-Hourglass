package witchhunter

import (
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// hounds are the Shadowhound, which is there all along, the Lesser Shadow Hounds (AscensionWitchHunterSummons.cpp), and
// Houndmaster's own shots.
type hounds struct {
	pack []*hound
	// The hounds' bite, the same past all armor, their leap's strikes, Shadow Rage and Rampaging Hounds' blow.
	bites, rends, leaps, rages, cleaves *core.Spell
	// tuned is what Houndmaster's tuning aura, on its hounds, multiplies what they deal by.
	tuned float64
	// ragedSelf is Shadow Rage on the character, and defended Defender of Darkshire.
	ragedSelf, defended, decimated *core.Aura
	// smells is Scent of Magic on the Shadowhound.
	smells *core.Aura
	self   *core.Spell

	crowing *classkit.Periodic
	flocks  *core.Spell
	worry   *core.Aura
	worried time.Duration

	// drawn is what a crit readies Quickdraw with, and darkness the Darkslayer it makes instant.
	drawn, darkness *core.Aura
	// loaded counts toward Sixfold Shot, whose shots are six. held is what was left of Quickdraw's cooldown.
	loaded *core.Aura
	six    *core.Spell
	held   time.Duration
	// quickened is the Rage of Deadeye, and most how often Shadow Rage stacks and long how long it lasts. kennelStays and
	// masterStays are how long the hounds of Kennel Master and of Houndmaster stay.
	quickened                      *coac.Ability
	most                           int
	long, kennelStays, masterStays time.Duration
}

// hound is one of them.
type hound struct {
	lesser bool
	ends   time.Duration
	// leap counts its leaps: one that was coming is off once another has been made.
	leap int
	// rage is how much Shadow Rage it has, until rageEnds.
	rage     int
	rageEnds time.Duration
}

// raged is how much Shadow Rage the hound has now.
func (h *hound) raged(sim *core.Simulation) float64 {
	if sim.CurrentTime >= h.rageEnds {
		return 0
	}
	return float64(h.rage)
}

const (
	houndSwing = 2 * time.Second
	// leapEvery is how often a hound leaps by itself, and leapScent how often with Scent of Magic.
	leapEvery = 20 * time.Second
	leapScent = 10 * time.Second
	landsIn   = 500 * time.Millisecond
	// A hound's bite is so much for each of the character's levels, and shares of its attack power and spell power.
	biteLevel, biteRAP, biteSP       = 3.0, 0.22, 0.39
	lesserLevel, lesserRAP, lesserSP = 0.6, 0.046, 0.08
	// The two strikes of a leap: what the server makes of the spell's own damage, and the share of attack power. A
	// lesser hound's are weaker.
	leapOwn, leapRAP, leapLesser = 315.0 / 225, 0.55, 0.30
	// masterEach is what Houndmaster adds to them for each level.
	masterEach = 2.0
	// rageRAP is the share of attack power in Shadow Rage.
	rageRAP = 0.15
	// sheetCrit is the crit chance a hound has of its own, which the character's takes the place of.
	sheetCrit = 5.0
)

func (p *WitchHunter) registerHounds() {
	p.quickened = p.Ability(deadeyeRage)
	p.most, p.long = max(1, int(p.Ability(raging).Mods.Apply(coac.SpellModMaxAuraStacks, 1))), p.Duration(raging)
	p.kennelStays, p.masterStays = p.Duration(kennelHound), p.Duration(houndOfMaster)
	p.OnReset(func() { p.pack, p.held, p.worried = nil, 0, 0 })
	p.bites = p.Creature(whistle, 1, core.SpellSchoolPhysical)
	p.rends = p.Creature(whistle, 2, core.SpellSchoolPhysical)
	p.rends.Flags |= core.SpellFlagIgnoreResists
	p.leaps = p.Creature(houndStrike, 1, core.SpellSchoolShadow)
	p.rages = p.Creature(rageHit, 1, core.SpellSchoolShadow)
	// The blow is what the bite dealt, so nothing of the hound's or of the enemy's counts again.
	p.cleaves = p.Creature(cleaveHit, 1, core.SpellSchoolPhysical)
	p.cleaves.Flags |= core.SpellFlagIgnoreResists | core.SpellFlagIgnoreTargetModifiers
	p.tuned = 1
	if p.Spec == SpecHoundmaster {
		p.tuned += p.Value(summonTuning, 0) / 100
	}
	if p.Has(coordinated) {
		p.ragedSelf = p.Buff(ragingSelf)
		h := p.Ability(rageHit)
		p.self = p.Free(classkit.Strike{A: h, Targets: one, Base: func(*core.Simulation, *core.Spell, *core.Unit) float64 {
			return p.Value(ragingSelf, 2)*classkit.Stacks(p.ragedSelf) + rageRAP*p.RAP()
		}})
		// Shadow Rage can't miss.
		p.self.BonusHitRating += 100 * core.MeleeHitRatingPerHitChance
	}
	if p.Has(defender) {
		p.defended = p.Buff(defending)
	}
	if p.Has(scent) {
		p.smells = p.Buff(scented)
	}
	p.crowing = p.NewPeriodic(p.Ability(crows)).Triggered()
	if p.Has(anguish) {
		p.worry = p.Buff(anguished)
	}
	if p.Has(darkhunter) {
		p.darkness = p.Buff(darkhunting)
	}
	p.drawn = p.BuffNamed("Quickdraw", quickReady)
	if p.Has(sixfold) {
		p.loaded = p.Buff(sixfoldStacks)
		h := p.Ability(sixfoldHit)
		weapon := p.Weapon(h, false)
		p.six = p.Free(classkit.Strike{A: h, Base: weapon, Targets: one})
	}
}

// kennel has the Shadowhound fight as the fight starts.
func (p *WitchHunter) kennel(sim *core.Simulation) {
	if p.Spec == SpecHoundmaster {
		p.hunt(sim, &hound{ends: sim.Duration + time.Hour})
	}
}

// hunt has the hound bite and leap until its time is over.
func (p *WitchHunter) hunt(sim *core.Simulation, h *hound) {
	p.pack = slices.DeleteFunc(p.pack, func(old *hound) bool { return old.ends <= sim.CurrentTime })
	p.pack = append(p.pack, h)
	var bite func(*core.Simulation)
	bite = func(sim *core.Simulation) {
		if sim.CurrentTime >= h.ends {
			return
		}
		p.bite(sim, h)
		classkit.After(sim, p.houndPace(sim, h), bite)
	}
	classkit.After(sim, p.houndPace(sim, h), bite)
	p.prowl(sim, h, leapEvery)
}

// loose has so many Lesser Shadow Hounds fight for so long.
func (p *WitchHunter) loose(sim *core.Simulation, n int, long time.Duration) {
	for i := 0; i < n; i++ {
		p.hunt(sim, &hound{lesser: true, ends: sim.CurrentTime + long})
	}
}

// houndPace is the time between a hound's bites.
func (p *WitchHunter) houndPace(sim *core.Simulation, h *hound) time.Duration {
	speed := 1.0
	if classkit.Up(p.decimated) {
		speed *= 1 + p.Value(decimate, 2)/100
	}
	if classkit.Up(p.defended) {
		speed *= 1 + p.Value(defending, 0)/100
	}
	speed *= 1 + p.Value(raging, 1)/100*h.raged(sim)
	return time.Duration(float64(houndSwing) / speed)
}

// sure is what the character gives a hound's blows that can't miss or be dodged: Shadow Rage and Rampaging Hounds'.
func (p *WitchHunter) sure(shadow bool) classkit.Handled {
	h := p.handled(shadow)
	h.Hit, h.Expertise = 1, 1
	return h
}

// handled is what the character gives a hound's blows (witch_hunter_scaling::OnBeforeRollMeleeOutcomeAgainst).
func (p *WitchHunter) handled(shadow bool) classkit.Handled {
	h := classkit.Handled{
		Crit:      max(0, p.Stat(stats.MeleeCrit)/core.CritRatingPerCritChance-sheetCrit) / 100,
		Hit:       p.Stat(stats.MeleeHit) / core.MeleeHitRatingPerHitChance / 100,
		Expertise: p.Stat(stats.Expertise) / core.ExpertisePerQuarterPercentReduction / 400,
	}
	if p.Has(houndfeeder) {
		h.Crit += p.Value(houndfeeder, 1) / 100
	}
	if shadow && p.Has(devil) {
		h.CritDamage = p.Value(devil, 2) / 100
	}
	return h
}

// power is the spell power a hound counts.
func (p *WitchHunter) power() float64 { return p.leaps.SpellPower() }

// strong is what raises what a hound deals: Houndmaster's tuning, Decimate, and Dark Ranger for Shadow.
func (p *WitchHunter) strong(shadow bool) float64 {
	mult := p.tuned
	if classkit.Up(p.decimated) {
		mult *= 1 + p.Value(decimate, 0)/100
	}
	if id := p.Rank(darkRanger2, darkRanger1); shadow && id != 0 {
		mult *= 1 + p.Value(id, 1)/100
	}
	return mult
}

// bite is one of a hound's bites, and Shadow Rage's damage with half of them. With Rampaging Hounds a blow of what
// the bite dealt, or half of a crit, strikes one more enemy (aura_ascension_witch_hunter_event, 570726).
func (p *WitchHunter) bite(sim *core.Simulation, h *hound) {
	level := float64(p.G.Level)
	dealt := level*biteLevel + p.RAP()*biteRAP + p.power()*biteSP
	if h.lesser {
		dealt = level*lesserLevel + p.RAP()*lesserRAP + p.power()*lesserSP
	}
	dealt *= (0.9 + 0.2*sim.RandomFloat("Hound's bite")) * p.strong(false)
	spell := p.bites
	if classkit.Up(p.decimated) {
		spell = p.rends
	}
	reach := 1
	if p.Has(rampaging) {
		reach++
	}
	for i, enemy := range p.Enemies(p.G.CurrentTarget, reach) {
		if i == 0 {
			result := p.handled(false).Swing(sim, spell, enemy, dealt)
			if !result.Landed() {
				return
			}
			dealt = result.Damage
			if result.DidCrit() {
				dealt /= 2
			}
		} else {
			p.sure(false).Strike(sim, p.cleaves, enemy, dealt)
		}
		if rage := h.raged(sim); rage > 0 && sim.Proc(p.Chance(raging), "Shadow Rage") {
			p.sure(true).Strike(sim, p.rages, enemy, (p.Value(raging, 2)*rage+rageRAP*p.RAP())*p.strong(true))
		}
	}
}

// prowl has the hound leap by itself after a while, unless it's leapt before.
func (p *WitchHunter) prowl(sim *core.Simulation, h *hound, in time.Duration) {
	h.leap++
	mine := h.leap
	classkit.After(sim, in, func(sim *core.Simulation) {
		if h.leap == mine {
			p.pounce(sim, h, p.G.CurrentTarget, false)
		}
	})
}

// pounce has the hound leap: two strikes as it lands, and Feast of Talons when the character called it.
func (p *WitchHunter) pounce(sim *core.Simulation, h *hound, target *core.Unit, called bool) {
	if sim.CurrentTime >= h.ends {
		return
	}
	next := leapEvery
	if !h.lesser && classkit.Up(p.smells) {
		next = leapScent
		p.smells.Deactivate(sim)
	}
	p.prowl(sim, h, next)
	classkit.After(sim, landsIn, func(sim *core.Simulation) {
		dealt := p.Value(houndStrike, 1)*leapOwn + p.RAP()*leapRAP
		if p.Has(houndmaster) {
			dealt += float64(p.G.Level) * masterEach
		}
		if h.lesser {
			dealt *= leapLesser
		}
		dealt *= p.strong(true)
		for i := 0; i < 2; i++ {
			p.handled(true).Strike(sim, p.leaps, target, dealt)
		}
		if called && p.Has(talons) {
			for _, enemy := range p.Enemies(target, 0) {
				p.crowing.Apply(sim, enemy)
			}
		}
	})
}

// enrageHounds is Shadow Rage on every hound there.
func (p *WitchHunter) enrageHounds(sim *core.Simulation) {
	if !p.Has(shadowRage) {
		return
	}
	for _, h := range p.pack {
		h.rage = min(int(h.raged(sim))+1, p.most)
		h.rageEnds = sim.CurrentTime + p.long
	}
}

const (
	// unleashed hounds come two at a time, and kennelOne and kennelTwo are Kennel Master's chances of one more.
	kennelOne = 0.25
	kennelTwo = 0.50
)

// registerUnleash is Unleash the Hounds.
func (p *WitchHunter) registerUnleash(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.loose(sim, int(a.Value(0)), classkit.Length(a))
		classkit.Stack(sim, p.ragedSelf)
		chance := 0.0
		switch p.Rank(kennel2, kennel1) {
		case kennel2:
			chance = kennelTwo
		case kennel1:
			chance = kennelOne
		}
		if chance > 0 && sim.Proc(chance, "Kennel Master") {
			p.loose(sim, 1, p.kennelStays)
		}
	})
}

// registerCall is Houndmaster's Call: every hound leaps at the target, and with Houndmaster one more comes first.
func (p *WitchHunter) registerCall(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		if p.Has(houndmaster) {
			p.loose(sim, 1, p.masterStays)
		}
		for _, h := range p.pack {
			p.pounce(sim, h, target, true)
		}
	})
}

// registerDecimate is Decimate, for the hounds.
func (p *WitchHunter) registerDecimate(a *coac.Ability) *core.Spell {
	p.decimated = p.Buff(decimate)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.decimated.Activate(sim) })
}

// registerFlock is Darkflock: a blow to every enemy in front every two seconds, or twice as fast with Anguish.
func (p *WitchHunter) registerFlock(a *coac.Ability) *core.Spell {
	h := p.Ability(flockHit)
	p.flocks = p.Free(classkit.Strike{A: h, Base: p.Rolled(a, 0), Targets: all})
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	times := int(classkit.Length(a) / every)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		pace := every
		if p.UseUp(sim, p.worry) {
			pace = time.Duration(float64(pace) * (1 + p.Value(anguished, 0)/100))
		}
		classkit.Every(sim, pace, times, false, func(sim *core.Simulation) {
			p.flocks.Cast(sim, target)
			if p.Has(talons) && len(p.Enemies(target, 0)) >= talonEnemies {
				for _, enemy := range p.Enemies(target, 0) {
					p.crowing.Apply(sim, enemy)
				}
			}
		})
	})
}

// talonEnemies is how many enemies Darkflock has to strike for Feast of Talons.
const talonEnemies = 5

// registerRepulse is Repulse, whose push a raid boss shrugs off.
func (p *WitchHunter) registerRepulse(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: all})
}

// sixReady says whether Quickdraw's button is Sixfold Shot.
func (p *WitchHunter) sixReady() bool {
	return p.loaded != nil && classkit.Stacks(p.loaded) >= sixBolts
}

const (
	// sixBolts is how many Darkslayers and Shadowblasts load Sixfold Shot.
	sixBolts = 5
	sixShots = 6
)

// load counts a bolt toward Sixfold Shot, which comes whatever is left of Quickdraw's cooldown.
func (p *WitchHunter) load(sim *core.Simulation) {
	if p.loaded == nil {
		return
	}
	was := p.sixReady()
	classkit.Stack(sim, p.loaded)
	if button := p.Casts[quickdraw]; button != nil && !was && p.sixReady() {
		p.held = classkit.ReadyAt(button)
		classkit.Ready(sim, button)
	}
}

// registerQuickdraw is Quickdraw, after a crit, or Sixfold Shot in its place.
func (p *WitchHunter) registerQuickdraw(a *coac.Ability) *core.Spell {
	button := p.Fire(classkit.Strike{A: a, Base: p.with(a, 1), Targets: one,
		When: func(*core.Simulation, *core.Unit) bool { return p.sixReady() || p.drawn.IsActive() },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Landed {
				p.darkRage(sim)
			}
		},
		Done: func(sim *core.Simulation, _ *core.Unit) {
			p.drawn.Deactivate(sim)
			p.Give(sim, p.darkness)
		}})
	if p.loaded == nil {
		return button
	}
	p.loaded.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
		if p.held > sim.CurrentTime {
			button.CD.Set(p.held)
		}
	})
	a6 := p.Ability(sixfoldShot)
	long := classkit.Length(a6)
	every := time.Duration(a6.Mods.Apply(coac.SpellModActivationTime, float64(a6.Effect(0).Amplitude))) * time.Millisecond
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if !p.sixReady() {
			plain(sim, target, spell)
			return
		}
		p.loaded.Deactivate(sim)
		if p.held <= sim.CurrentTime {
			classkit.Ready(sim, button)
		}
		p.G.WaitUntil(sim, sim.CurrentTime+max(long, core.GCDDefault))
		classkit.Every(sim, every, sixShots, true, func(sim *core.Simulation) {
			p.six.Cast(sim, target)
			p.enrage(sim, p.Value(sixfoldGain, 0))
			p.restore(sim, p.Value(sixfoldGain, 1))
		})
	}
	return button
}
