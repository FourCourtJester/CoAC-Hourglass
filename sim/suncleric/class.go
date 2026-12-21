package suncleric

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The spells every Sun Cleric has, and what its casts and hits bring whatever its spec. Each is registered when the
// character has it, so the generic player leaves it alone; its other spells stay the generic player's.
type class struct {
	paragon *core.Aura
	// falling is Dawnfall, in whose light every enemy stands.
	falling *core.Aura
	// shining is Radiance, until shines.
	shining *core.Aura
	shines  time.Duration
	burst   *core.Spell

	flares *core.Spell
	// zoned is whether a Solar Flare is one of a place's, which brings no Vow.
	zoned bool
	// hoped is Sun's Hope, on the target.
	hoped core.AuraArray
	// drawn is Replenishment.
	drawn *core.Aura
}

func (p *SunCleric) registerClass() {
	p.OnReset(func() { p.shines, p.zoned = 0, false })
	p.falling = p.Buff(dawnfall)
	p.swingsDeal(p.falling, p.Value(dawnfall, 0))
	if p.Has(sunsHope) {
		p.hoped = p.Debuffs(hopeMark, nil)
	}
	if p.Has(pious) || p.Has(sunsGift) {
		p.drawn = p.Buff(replenishment)
		p.GivesNow(p.drawn, func() stats.Stats {
			return stats.Stats{stats.MP5: p.G.MaxMana() * p.Value(replenishment, 0) / 100}
		})
	}
	f := p.Ability(solarFlare)
	p.flares = p.Free(classkit.Strike{A: f, Base: p.Rolled(f, 1), Targets: func() int { return 1 }, Each: p.flared})

	h := p.Ability(radianceHit)
	p.burst = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 1), Targets: func() int { return h.MaxAffectedTargets }})
	p.shining = p.Buff(radiance)
	p.shining.Duration = core.NeverExpires
}

// replenishment is the mana that Pious and Sun's Gift bring.
const replenishment = 1257670

// builders are how each spell is registered, by its first rank.
func (p *SunCleric) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		dawnCast:      p.registerDawnCast,
		paragon:       p.registerParagon,
		vowOfRadiance: p.registerVow,
		vowOfDawn:     p.registerVow,
		vowOfGrace:    p.registerVow,
		vowOfEclipse:  p.registerVow,
		vowOfLight:    p.registerVow,
		vowOfValkyr:   p.registerVow,
		sunflare:      p.registerSunflare,
		horusath:      p.registerHorusath,
		gavelOfLight:  p.registerGavel,
		gavelOfGrace:  p.registerGavel,
		gavelOfWrath:  p.registerGavel,
		dawnfall:      p.registerDawnfall,
		radiance:      p.registerRadiance,
		glare:         p.registerGlare,
		conquest:      p.registerConquest,
		newDay:        p.registerNewDay,

		dawnsear: p.registerDawnsear,
		flame:    p.registerFlame,
		rapture:  p.registerRapture,
		concord:  p.registerConcord,
		sunDown:  p.registerSunDown,

		execution:   p.registerExecution,
		justice:     p.registerJustice,
		sunslam:     p.registerSunslam,
		champion:    p.registerChampion,
		valkyrsCall: p.registerCall,
		pendant:     p.registerPendant,
		sunstorm:    p.registerSunstorm,
		retribution: p.registerRetribution,

		dawnbreak: p.registerDawnbreak,
		hammer:    p.registerHammer,
		solarNova: p.registerNova,
		justicar:  p.registerJusticar,

		blessingAbs: p.registerAbsolution,

		// These heal, guard, carry or hinder. Raid bosses are immune to Judgement Day, and nothing attacks the
		// character.
		judgementDay: p.Nothing, chosen: p.Nothing, illumination: p.Nothing, shine: p.Nothing, cascade: p.Nothing,
		sanctify: p.Nothing, injunction: p.Nothing, chains: p.Nothing, rayOfIllum: p.Nothing, solarPrayer: p.Nothing,
		sunStride: p.Nothing, circle: p.Nothing, blessingAnshe: p.Nothing, revivify: p.Nothing, rejuvenating: p.Nothing,
		solInvictus: p.Nothing, ascension: p.Nothing, revelation: p.Nothing, resplendence: p.Nothing, sunGate: p.Nothing,
		sunwell: p.Nothing, bulwark: p.Nothing, calm: p.Nothing, scroll: p.Nothing, bless: p.Nothing,
		blessingRet: p.Nothing, blessingPur: p.Nothing, blessingTri: p.Nothing, daybreak: p.Nothing, mercy: p.Nothing,
		invigoration: p.Nothing, holyForm: p.Nothing,

		// The Devotions last half an hour: the ones switched on in the planner stay on.
		devotionDawn: p.Nothing, devotionEmperors: p.Nothing, devotionGrace: p.Nothing, devotionRadiance: p.Nothing,
		greaterDawn: p.Nothing, greaterEmperors: p.Nothing, greaterGrace: p.Nothing, greaterRadiance: p.Nothing,
	}
}

// gate is what a spell asks for besides its cost and cooldown.
func (p *SunCleric) gate(a *coac.Ability) core.CanCastCondition {
	switch {
	case p.is(a, sunslam):
		return p.dawning
	case p.is(a, concord):
		return func(*core.Simulation, *core.Unit) bool { return classkit.Up(p.rise) || classkit.Up(p.set) }
	}
	return nil
}

// costShare is what the buffs on the character leave of a spell's mana.
func (p *SunCleric) costShare(a *coac.Ability) float64 {
	left := 1.0
	if p.vowed(vowOfGrace) && p.up.IsActive() {
		left *= graceCost
	}
	switch {
	case p.is(a, flame) && classkit.Up(p.scorch):
		return 0
	case p.is(a, sunflare) && classkit.Up(p.ready):
		left *= p.rayCost
	}
	return left
}

// graceCost is what Vow of Grace leaves of a spell's mana while Dawn is up.
const graceCost = 0.50

// modify is what the buffs on the character leave of a spell's cast time.
func (p *SunCleric) modify(a *coac.Ability, cast *core.Cast) {
	defer func() { p.instant = cast.CastTime == 0 }()
	switch {
	case p.is(a, dawnsear):
		if classkit.Up(p.spear) {
			cast.CastTime = 0
		} else if p.Has(conduit) && p.up.IsActive() {
			cast.CastTime = time.Duration(float64(cast.CastTime) * (1 + p.Value(conduit, 0)/100))
		}
	case p.is(a, sunflare) && classkit.Up(p.ready):
		// Sun Ray takes no time, and no global cooldown either.
		cast.CastTime, cast.GCD = 0, 0
	case p.is(a, glare) && p.Has(fortuitous):
		// The character stays above 80% health.
		cast.CastTime = 0
	case p.is(a, flame):
		// The character casts nothing else while it channels.
		every, times := p.flameTicks(a)
		cast.GCD = max(cast.GCD, every*time.Duration(times-1))
	}
}

// moreDamage is what the target's debuffs and health, and the buffs on the character, multiply the damage of one of
// the class's spells by (sun_cleric_scaling::Factor, and the debuffs' own).
func (p *SunCleric) moreDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit, _ bool) float64 {
	mult := 1.0
	if a.SchoolMask&classkit.MagicSchools != 0 && p.falling.IsActive() {
		mult *= 1 + p.Value(dawnfall, 0)/100
	}
	if a.SchoolMask&(classkit.Holy|classkit.Fire) != 0 {
		mult *= 1 + p.Value(purged, 0)/100*classkit.Stacks(p.purging.Get(target))
	}
	if a.SchoolMask&classkit.Fire != 0 && p.Has(fathersFlame) && classkit.On(p.burning, target) {
		mult *= 1 + p.Value(fathersFlame, 0)/100
	}
	if sim.IsExecutePhase35() {
		if p.Has(heretics) {
			mult *= 1 + p.Value(heretics, 0)/100
		}
		if p.is(a, flameHit) && p.Has(radiantFury) {
			mult *= 1 + p.Value(radiantFury, 0)/100
		}
	}
	switch {
	case p.is(a, horusath, rapture):
		if classkit.Up(p.scorching) {
			mult *= 1 + p.Value(scorched, 1)/100
		}
	case p.is(a, sunslamHit):
		mult *= 1 + p.Value(fervent, 0)/100*classkit.Stacks(p.fervors)
	case p.gavel(a):
		if p.Has(battleCleric) && classkit.Up(p.paragon) {
			mult *= 1 + p.Value(battling, 0)/100
		}
	}
	return mult
}

// moreCrit is the crit chance, in percent, that the moment and the target give a spell
// (sun_cleric_spells::OnSpellCritChance).
func (p *SunCleric) moreCrit(sim *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	crit := 0.0
	if a.SchoolMask&classkit.Fire != 0 && classkit.Up(p.set) {
		crit += p.Value(sunset, 0)
	}
	if a.DmgClass == coac.DmgClassMagic && classkit.On(p.hoped, target) {
		crit += p.Value(hopeMark, 0)
	}
	if a.SchoolMask&classkit.Holy != 0 && p.Has(giftOfTheSun) && classkit.Above(sim, 0.80) {
		crit += p.Value(giftOfTheSun, 0)
	}
	if id := p.Rank(guidance2, guidance1); id != 0 && a.SchoolMask&classkit.Holy != 0 {
		crit += p.Value(id, 0)
	}
	if p.Has(savior) && !classkit.Above(sim, 0.20) {
		crit += p.Value(savior, 0)
	}
	undead, demon := target.MobType == proto.MobType_MobTypeUndead, target.MobType == proto.MobType_MobTypeDemon
	if undead && p.Has(sintorcher) {
		crit += p.Value(sintorcher, 1)
	}
	if p.is(a, solarNova) && (undead || demon) || p.gavel(a) && undead && p.Has(judgement) {
		crit += 100
	}
	return crit
}

// armorLeft is Vindicator's: Glorious Execution ignores some of the target's armor with Vow of the Valkyr.
func (p *SunCleric) armorLeft(a *coac.Ability, _ *core.Unit) float64 {
	if p.is(a, executionMain, executionOff) && p.vowed(vowOfValkyr) {
		switch p.Rank(vindicator2, vindicator1) {
		case vindicator2:
			return 0.80
		case vindicator1:
			return 0.90
		}
	}
	return 1
}

// afterCast is what a cast of the character's brings once its hits are dealt (sun_cleric_spells::OnSpellCast).
func (p *SunCleric) afterCast(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	if p.invocation(a) && p.Has(devoted) {
		p.restoreMissing(sim, p.Value(missingMana, 0))
	}
	p.prayed(sim, a)
	switch {
	case p.is(a, horusath) && p.Has(blessedMagic):
		classkit.Ready(sim, p.Casts[execution])
	case p.is(a, dawnbreak):
		p.broke(sim)
	case p.is(a, sunslam) && p.Has(lightsBless):
		p.sooner(sim, pendant, p.Cut(blessCut, 1))
	case p.gavel(a):
		free := p.Has(battleCleric) && classkit.Up(p.paragon)
		if p.UseUp(sim, p.arrived) || free {
			p.readyGavels(sim)
		}
	}
	if p.moment.fulfils && p.vowed(vowOfGrace) && p.Has(finalVows) {
		p.lessen(sim, p.First(a), p.Value(finalVows, 0))
	}
	// Learning Light's charges are for spells that take time to cast.
	if a.DmgClass == coac.DmgClassMagic && !p.instant && p.Seen(p.taught) {
		classkit.Spend(sim, p.taught)
	}
	p.instant = false
	p.moment = moment{}
}

// readyGavels ends the Gavels' cooldown.
func (p *SunCleric) readyGavels(sim *core.Simulation) {
	for _, id := range gavels {
		classkit.Ready(sim, p.Casts[id])
	}
}

// flare launches a Solar Flare, which lands after what launched it is over.
func (p *SunCleric) flare(sim *core.Simulation, target *core.Unit) {
	p.lit(func() { p.flares.Cast(sim, target) })
}

// flaresAround has a place launch one at every enemy, which brings no Vow.
func (p *SunCleric) flaresAround(sim *core.Simulation, target *core.Unit, most int) {
	p.zoned = true
	for _, enemy := range p.Enemies(target, most) {
		p.flare(sim, enemy)
	}
	p.zoned = false
}

// flared is Sun's Hope, from any Solar Flare's damage.
func (p *SunCleric) flared(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt > 0 && p.hoped != nil {
		p.gain(sim, 1)
		p.hoped.Get(hit.Target).Activate(sim)
	}
}

// registerHorusath is Horusath Blast, with the Solar Flares and the second strike that Piety's talents give it.
func (p *SunCleric) registerHorusath(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 {
			return
		}
		if p.drawn != nil && p.Has(sunsGift) {
			p.drawn.Activate(sim)
		}
		p.restrike(sim, hit, p.suns, p.twice)
		if classkit.Up(p.accord) && classkit.Up(p.rise) {
			p.flare(sim, hit.Target)
		}
		if p.Has(absolution) {
			for _, enemy := range p.Enemies(hit.Target, p.Ability(absolved).MaxAffectedTargets) {
				p.flare(sim, enemy)
			}
		}
	}})
}

// registerGavel is one of the Gavels: the weapon and more. Gavel of Grace gives mana, and Gavel of Wrath strikes five
// more in Holy Form with Heaven's Appraisal.
func (p *SunCleric) registerGavel(a *coac.Ability) *core.Spell {
	appraised := p.Has(appraisal)
	s := classkit.Strike{A: a, Base: p.Weapon(a, true), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 || !p.is(a, gavelOfGrace) {
			return
		}
		p.restore(sim, a.Value(2))
		if appraised {
			p.restore(sim, p.G.MaxMana()*p.Value(energizeShare, 0)/100)
		}
	}}
	if appraised && p.is(a, gavelOfWrath) {
		s.Targets = func() int { return 1 + appraisedMore }
		s.Nth = func(n int) float64 {
			if n > 0 {
				return appraisedShare
			}
			return 1
		}
	}
	return p.Fire(s)
}

const (
	// appraisedMore is how many more enemies Gavel of Wrath strikes in Holy Form, for appraisedShare of its damage.
	appraisedMore  = 5
	appraisedShare = 0.60
)

// registerDawnfall is Dawnfall: for a while, its enemies take more damage from the character, and a Solar Flare every
// second.
func (p *SunCleric) registerDawnfall(a *coac.Ability) *core.Spell {
	every := time.Duration(a.Effect(1).Amplitude) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.falling.Activate(sim)
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) {
			p.flaresAround(sim, target, a.MaxAffectedTargets)
		})
	})
}

// registerRadiance is Radiance, which bursts every 2 sec.
func (p *SunCleric) registerRadiance(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.shine(sim, classkit.Length(a)) })
}

// shineEvery is how often Radiance bursts.
const shineEvery = 2 * time.Second

// shine gives Radiance for so long, from now.
func (p *SunCleric) shine(sim *core.Simulation, long time.Duration) {
	p.shines = sim.CurrentTime + long
	if p.shining.IsActive() {
		return
	}
	p.shining.Activate(sim)
	var next func(*core.Simulation)
	next = func(sim *core.Simulation) {
		p.apart(func() { p.burst.Cast(sim, p.G.CurrentTarget) })
		if sim.CurrentTime+shineEvery <= p.shines {
			classkit.After(sim, shineEvery, next)
			return
		}
		classkit.After(sim, p.shines-sim.CurrentTime, func(sim *core.Simulation) {
			// Dawn may have had it last longer since.
			if sim.CurrentTime < p.shines {
				next(sim)
				return
			}
			p.shining.Deactivate(sim)
		})
	}
	classkit.After(sim, shineEvery, next)
}

// shineOn is Hegemony: Dawn gives Radiance for 6 sec, or has it last that much longer.
func (p *SunCleric) shineOn(sim *core.Simulation) {
	more := dawnsRadiance
	if p.shining.IsActive() {
		more += p.shines - sim.CurrentTime
	}
	p.shine(sim, more)
}

const dawnsRadiance = 6 * time.Second

func (p *SunCleric) registerGlare(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 1)})
}

// registerConquest is Solar Invocation: Conquest: mana, and Solar Power but while Dawn is up. The resource's rules give
// nine of the ten Solar Power its script does.
func (p *SunCleric) registerConquest(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.restore(sim, p.G.MaxMana()*a.Value(0)/100)
		p.gain(sim, 1)
	})
}

// registerNewDay is New Day: Paragon is ready again.
func (p *SunCleric) registerNewDay(a *coac.Ability) *core.Spell {
	return p.Use(a, func(sim *core.Simulation, _ *core.Unit) bool {
		again := p.Casts[paragon]
		return again != nil && classkit.ReadyAt(again) > sim.CurrentTime
	}, func(sim *core.Simulation, _ *core.Unit) { classkit.Ready(sim, p.Casts[paragon]) })
}
