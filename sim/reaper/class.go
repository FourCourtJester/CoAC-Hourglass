package reaper

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The spells every Reaper has, and what its casts and hits bring whatever its spec. Each is registered when the
// character has it, so the generic player leaves it alone; its other spells stay the generic player's.
type class struct {
	// withers is Withering Touch on each target, and rends Soulrend's hold on its armor.
	withers, rends core.AuraArray
	screeches      *core.Spell
	bolts          *core.Spell
	reliquaries
}

func (p *Reaper) registerClass() {
	p.withers = p.ArmorCut(withering, p.Value(withering, 0))
	p.expose(p.withers, 1+p.Value(witherMagic, 0)/100)
	p.rends = p.ArmorCut(soulrent, -p.Value(soulrent, 0))
	h := p.Ability(soulBolt)
	p.OnReset(func() { p.due, p.lastBolt = nil, -boltEvery })
	ap := p.Coefficients[classkit.Effect{Spell: soulBolt}].AP
	base := func(*core.Simulation, *core.Spell, *core.Unit) float64 { return boltBase + ap*p.AP() }
	p.bolts = p.Free(classkit.Strike{A: h, Base: base, Targets: all, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 && p.Has(beyondDeath) && !p.inBolt && p.Rolls(sim, beyondDeath) {
			p.inBolt = true
			p.bolts.Cast(sim, hit.Target)
			p.inBolt = false
		}
	}})
}

// expose has the targets of the auras take mult times as much damage of every school but Physical while they're up.
func (p *Reaper) expose(auras core.AuraArray, mult float64) {
	for _, aura := range auras {
		if aura == nil {
			continue
		}
		taken := &aura.Unit.PseudoStats.SchoolDamageTakenMultiplier
		scale := func(by float64) {
			for school := stats.SchoolIndexArcane; school < stats.SchoolLen; school++ {
				taken[school] *= by
			}
		}
		aura.ApplyOnGain(func(*core.Aura, *core.Simulation) { scale(mult) })
		aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) { scale(1 / mult) })
	}
}

// builders are how each spell is registered, by its first rank.
func (p *Reaper) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		reap:        p.registerReap,
		soulStrike:  p.registerSoulStrike,
		murder:      p.registerMurder,
		wraithblade: p.registerWraithblade,
		tormented:   p.registerTormented,
		withering:   p.registerWithering,
		soulTap:     p.registerSoulTap,
		limbo:       p.registerLimbo,
		siphon:      p.registerSiphon,
		screech:     p.registerScreech,
		soulslam:    p.registerSoulslam,
		soulrend:    p.registerSoulrend,
		reliquary:   p.registerReliquary,
		masochism:   p.registerMasochism,

		doomrend:      p.registerDoomrend,
		slaughter:     p.registerSlaughter,
		crows:         p.registerCrows,
		harvestTime:   p.registerHarvestTime,
		shudderScythe: p.Nothing, // It comes on Murder's button.

		deathchaser: p.registerDeathchaser,
		dirge:       p.registerDirge,
		ghostly:     p.registerGhostly,
		endbringer:  p.registerEndbringer,

		dreadwake: p.registerDreadwake,
		requiem:   p.registerRequiem,
		bolstered: p.registerBolstered,
		scythe:    p.registerScythe,
		warden:    p.registerWarden,
		renewal:   p.registerRenewal,

		litany: p.registerLitany,
		stride: p.registerStride,
		shade:  p.registerShade,

		// These heal, guard, carry, hinder or hide, or enter Underwalk, which can't be done in a fight.
		500359: p.Nothing, 800174: p.Nothing, 520046: p.Nothing, 520047: p.Nothing, 520862: p.Nothing, 561083: p.Nothing,
		561289: p.Nothing, 561376: p.Nothing, 573425: p.Nothing, 705413: p.Nothing,
		800797: p.Nothing, 801337: p.Nothing, 803985: p.Nothing, 803989: p.Nothing, 803990: p.Nothing,
		804054: p.Nothing, 805718: p.Nothing, 807234: p.Nothing, 807735: p.Nothing,

		// The Rites last half an hour: the one switched on in the planner stays on.
		575839: p.Nothing, 575842: p.Nothing, 578126: p.Nothing, 578130: p.Nothing, 800198: p.Nothing, 680298: p.Nothing,
	}
}

// costShare is what the buffs on the character, and what a button has become, leave of a spell's Runic Power.
func (p *Reaper) costShare(a *coac.Ability) float64 {
	cost := float64(a.ManaCost)
	switch {
	case p.is(a, murder) && p.Has(shudder):
		return float64(p.Ability(shudderScythe).ManaCost) / cost
	case p.is(a, murder):
		if classkit.Up(p.unpaid) {
			return 0
		}
		return 1 + p.Value(thirsty, 1)/100*classkit.Stacks(p.thirst)
	case p.is(a, slaughter) && classkit.Up(p.extinction):
		return 1 + p.Value(extinct, 1)/cost
	case p.is(a, dreadwake) && classkit.Up(p.bargains):
		return 1 + p.Value(bargained, 1)/cost
	case p.is(a, soulStrike) && p.decimates():
		return 0
	}
	return 1
}

// The shares of a target's health under which the talents count.
const (
	dying   = 0.35
	nearing = 0.20
)

// moreDamage is what the target's debuffs and the buffs on the character multiply the damage of one of the class's
// spells by.
func (p *Reaper) moreDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit, _ bool) float64 {
	mult := 1.0
	if p.Has(hemorrhage) && !classkit.Above(sim, dying) {
		mult *= 1 + p.Value(hemorrhage, 1)/100
	}
	if a.SchoolMask&(classkit.Shadow|classkit.Frost) != 0 && classkit.On(p.weaks, target) {
		mult *= 1 + p.Value(weakenedSoul, 0)/100
	}
	if classkit.On(p.intimidates, target) {
		mult *= 1 + p.Value(intimidated, 0)/100
	}
	switch {
	case p.is(a, doomrend, slaughter) && classkit.On(p.ruins, target):
		mult *= 1 + p.Value(ruined, 0)/100
	case p.is(a, murder, shudderHit):
		mult *= 1 + p.Value(thirsty, 0)/100*classkit.Stacks(p.thirst)
	case p.is(a, soulrend, soulBolt):
		mult *= 1 + p.Value(purgatorial, 0)/100*classkit.Stacks(p.purging)
		if p.is(a, soulBolt) && p.Has(unbound) && !classkit.Above(sim, nearing) {
			mult *= 1 + p.Value(unbound, 1)/100
		}
	case p.is(a, wraithblade) && p.Has(shattered) && classkit.On(p.rends, target):
		mult *= 1 + p.Value(shattered, 0)/100
	case p.is(a, dirgeHit) && classkit.Up(p.ending):
		mult *= 1 + p.Value(endbringer, 2)/100
	case p.is(a, reap) && p.low:
		mult *= 1 + backswingMore
	case p.is(a, soulStrike, decimate) && p.Has(culling) && p.scythes > 0:
		mult *= 1 + p.Value(culling, 0)/100
	}
	return mult * p.swears()
}

// moreCrit is the crit chance, in percent, that the moment gives a spell.
func (p *Reaper) moreCrit(sim *core.Simulation, a *coac.Ability, _ *core.Unit) float64 {
	crit := 0.0
	if p.Has(hemorrhage) && !classkit.Above(sim, dying) {
		crit += p.Value(hemorrhage, 0)
	}
	if p.is(a, soulBolt) && p.Has(unbound) && !classkit.Above(sim, nearing) {
		crit += 100
	}
	if id := p.Rank(finalReq2, finalReq1); id != 0 && a.SchoolMask&classkit.Shadow != 0 && !classkit.Above(sim, nearing) {
		crit += p.Value(id, 0)
	}
	return crit
}

// beforeCast notes the Reaped Souls the character has as a cast goes off, and whether it's low on Runic Power.
func (p *Reaper) beforeCast(*core.Simulation, *core.Unit, *coac.Ability) {
	p.had, p.landed, p.rotPaid = p.count(), false, false
	p.low = p.Has(backswing) && p.G.CurrentRunicPower() < backswingBelow
}

// afterCast is what a cast of the character's brings once its hits are dealt: the Reaped Souls it takes come first.
func (p *Reaper) afterCast(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	p.takes(sim, a)
	p.forswears(sim)
	if p.landed {
		p.gains(sim, a)
	}
	p.slain(sim, target, a)
	p.haunted(sim, target, a)
	p.dominated(sim, target, a)
	if p.landed && a.DmgClass == coac.DmgClassMelee {
		p.launches(sim, target)
	}
}

// hits has a strike of the character's count as landed, for what its cast takes and gives. each, if not nil, is what
// else each of its blows brings.
func (p *Reaper) hits(s classkit.Strike, each func(sim *core.Simulation, hit classkit.Blow)) classkit.Strike {
	s.Each = func(sim *core.Simulation, hit classkit.Blow) {
		p.landed = p.landed || hit.Landed
		if each != nil {
			each(sim, hit)
		}
	}
	return s
}

// with is a strike's damage with the weapon, and that of effect i, which counts apart from the weapon's percent.
func (p *Reaper) with(a *coac.Ability, i int) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	weapon, more := p.Weapon(a, false), p.Rolled(a, i)
	return func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
		return weapon(sim, spell, target) + more(sim, spell, target)
	}
}

// afterPercent is a weapon strike whose flat damage comes after the weapon's percent, as its data has their order.
func (p *Reaper) afterPercent(a *coac.Ability) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	return p.Weapon(a, true)
}

// registerReap is Reap: a Soul Fragment, and what its button becomes with Redshade.
func (p *Reaper) registerReap(a *coac.Ability) *core.Spell {
	button := p.Fire(p.hits(classkit.Strike{A: a, Base: p.afterPercent(a), Targets: p.hilted(one), Nth: p.legion}, p.fragmented()))
	blades := p.reapBlades()
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if id := p.reapIs(); id != 0 {
			classkit.Becomes(sim, target, button, blades[id])
			return
		}
		plain(sim, target, spell)
	}
	return button
}

// fragmented is what a strike that splits off one Soul Fragment has its first hit do.
func (p *Reaper) fragmented() func(sim *core.Simulation, hit classkit.Blow) {
	return func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 && !p.split {
			p.split = true
			p.splits(sim, 1)
		}
	}
}

// strikeShare is the share of the normalized weapon's damage that Soul Strike deals, and Decimate: the server's scripts
// have it, and the data another.
const strikeShare = 0.85

// registerSoulStrike is Soul Strike: a Reaped Soul, and Strength with Essence Binder, and the Decimate that its button
// becomes with Decimation.
func (p *Reaper) registerSoulStrike(a *coac.Ability) *core.Spell {
	flat := a.Value(a.EffectIndex(coac.EffectNormalizedWeaponDmg, 0))
	base := func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return strikeShare*p.Kit.MainHand(sim, spell, true) + flat + p.will()
	}
	// Each Spectral Scythe sweeps at what it hits.
	button := p.Fire(p.hits(classkit.Strike{A: a, Base: base, Targets: p.hilted(one), Nth: p.legion}, p.spirited))
	if p.counts == nil {
		return button
	}
	blade := p.decimator(a, base)
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if p.decimates() {
			classkit.Becomes(sim, target, button, blade)
			return
		}
		plain(sim, target, spell)
	}
	return button
}

// registerMurder is Murder, or Shudder Scythe on its button.
func (p *Reaper) registerMurder(a *coac.Ability) *core.Spell {
	if p.Has(shudder) {
		return p.registerShudder(a)
	}
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one}, func(sim *core.Simulation, hit classkit.Blow) {
		p.murders(sim, hit)
		if hit.Crit && p.Has(generator) {
			p.harvests(sim, 1)
		}
	}))
}

// murders is what Murder's damage, or Shudder Scythe's, brings.
func (p *Reaper) murders(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt > 0 && p.ruins != nil {
		p.ruins.Get(hit.Target).Activate(sim)
	}
}

// registerWraithblade is Wraithblade: the weapon's damage and more, and three Reaped Souls.
func (p *Reaper) registerWraithblade(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.with(a, 1), Targets: p.hilted(one), Nth: p.legion}, func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 && !p.split {
			p.split = true
			p.harvests(sim, soulsFor)
		}
	}))
}

// registerTormented is Tormented Souls, for the Runic Power of each Reaped Soul it takes.
func (p *Reaper) registerTormented(a *coac.Ability) *core.Spell {
	energize := p.Ability(power7)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		for i := 0; i < p.had; i++ {
			p.empower(sim, energize.Roll(sim, 0))
		}
		p.bargain(sim)
	})
}

// registerWithering is Withering Touch, for the armor it takes.
func (p *Reaper) registerWithering(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.landed = true
		p.withers.Get(target).Activate(sim)
	})
}

// registerSoulTap is Soul Tap.
func (p *Reaper) registerSoulTap(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.empower(sim, a.Value(0)) })
}

// registerLimbo is Limbo, for its Runic Power, a percent of the most there can be.
func (p *Reaper) registerLimbo(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.empower(sim, 10*a.Value(1)) })
}

// registerRenewal is Sepulchral Renewal, which has Limbo and Soulslam ready. It waits for one of them to be on cooldown.
func (p *Reaper) registerRenewal(a *coac.Ability) *core.Spell {
	waiting := func(sim *core.Simulation, _ *core.Unit) bool {
		for _, id := range []int{limbo, soulslam} {
			if spell := p.Casts[id]; spell != nil && classkit.CooldownLeft(sim, spell) > 0 {
				return true
			}
		}
		return false
	}
	return p.Use(a, waiting, func(sim *core.Simulation, _ *core.Unit) {
		classkit.Ready(sim, p.Casts[limbo])
		classkit.Ready(sim, p.Casts[soulslam])
	})
}

// registerSiphon is Siphon Essence, a leech.
func (p *Reaper) registerSiphon(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 1), Targets: one})
}

// screechIn is how long Ghastly Screech takes to deal its damage.
const screechIn = 3800 * time.Millisecond

// registerScreech is Ghastly Screech: its damage as it ends, on every enemy near.
func (p *Reaper) registerScreech(a *coac.Ability) *core.Spell {
	h := p.Ability(screechHit)
	p.screeches = p.Free(classkit.Strike{A: h, Targets: all, Base: func(_ *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Value(2) + p.Power(h, 0, false, spell)
	}})
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.After(sim, screechIn, func(sim *core.Simulation) { p.screeches.Cast(sim, target) })
	})
}

// registerSoulslam is Soulslam, on every enemy near.
func (p *Reaper) registerSoulslam(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.Rolled(a, 1), Targets: all}, nil))
}

// registerSoulrend is Soulrend: for a while its target's armor counts less.
func (p *Reaper) registerSoulrend(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: p.hilted(one), Nth: p.legion}, func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed {
			return
		}
		p.rends.Get(hit.Target).Activate(sim)
		if p.weaks != nil {
			p.weaks.Get(hit.Target).Activate(sim)
		}
	}))
}

const (
	// boltKept is how long Reliquary of the Lost keeps its last bolt: those before it go boltEvery earlier each, and
	// no two go closer together.
	boltKept  = 6 * time.Second
	boltEvery = 500 * time.Millisecond
	// boltBase is a bolt's damage, which its text has: the data's row has another.
	boltBase = 642
	// boltPower is the Runic Power, in tenths, that each bolt gives as it launches (SOUL_BOLT_RUNIC_POWER).
	boltPower = 100
)

// reliquaries are the bolts that Reliquary of the Lost keeps.
type reliquaries struct {
	// due is when each goes by itself, and aimed the enemy it was cast on, for those.
	due   []time.Duration
	aimed *core.Unit
	// lastBolt is when one last went, and waits counts the waits for the next, of which only the latest holds.
	lastBolt time.Duration
	waits    int
}

// launches has a bolt go at the target, and those that are left no sooner than boltEvery after one another.
func (p *Reaper) launches(sim *core.Simulation, target *core.Unit) {
	if len(p.due) == 0 || sim.CurrentTime < p.lastBolt+boltEvery {
		return
	}
	p.lastBolt, p.due = sim.CurrentTime, p.due[1:]
	for i := range p.due {
		p.due[i] = max(p.due[i], sim.CurrentTime+time.Duration(i+1)*boltEvery)
	}
	p.empower(sim, boltPower)
	p.apart(func() { p.bolts.Cast(sim, target) })
	p.awaits(sim)
}

// awaits has the next bolt go by itself once it's due.
func (p *Reaper) awaits(sim *core.Simulation) {
	p.waits++
	if len(p.due) == 0 {
		return
	}
	wait := p.waits
	classkit.After(sim, p.due[0]-sim.CurrentTime, func(sim *core.Simulation) {
		if p.waits == wait {
			p.launches(sim, p.aimed)
		}
	})
}

// registerReliquary is Reliquary of the Lost: a bolt for each Reaped Soul, each with its Runic Power. Every melee
// ability that lands has one go, and the rest go by themselves.
func (p *Reaper) registerReliquary(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.due, p.aimed = p.due[:0], target
		for left := p.had - 1; left >= 0; left-- {
			p.due = append(p.due, sim.CurrentTime+boltKept-time.Duration(left)*boltEvery)
		}
		p.awaits(sim)
		if classkit.Up(p.shatters) {
			p.shatters.Deactivate(sim)
			p.sooner(sim, reliquary, time.Duration(float64(a.Cooldown())*-p.Value(shatteredBlood, 0)/100))
		}
	})
}

// registerMasochism is Masochistic Rage, a second after it's cast.
func (p *Reaper) registerMasochism(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		classkit.After(sim, time.Second, func(sim *core.Simulation) { p.enrages(sim, p.Duration(masochistic)) })
	})
}
