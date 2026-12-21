package pyromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The spells every Pyromancer has, and what its casts and hits bring whatever its spec. Each is registered when
// the character has it, so the generic player leaves it alone; its other spells stay the generic player's.
type class struct {
	blaze *classkit.Periodic
	// eternal is which targets' Blaze surely crits, for twice the bonus (Aspect of Eternity).
	eternal map[*core.Unit]bool
	erupted *core.Aura
	obliter *core.Aura
	// spenders is the mask the server gives Pyromaniac's crit chance and Arsonist's crit damage: every spell that
	// takes an Ember's (ApplyContracts).
	spenders [3]uint32
}

func (p *Pyromancer) registerClass() {
	p.eternal = map[*core.Unit]bool{}
	p.OnReset(func() { clear(p.eternal) })
	if p.Has(obliteration) {
		p.obliter = p.Hasted(p.Buff(obliterationHaste), classkit.SpeedCasts, p.Value(obliterationHaste, 0))
	}
	p.erupted = p.Raised(p.Buff(eruption), classkit.Fire, p.Value(eruption, 0))
	for _, root := range []int{explode, echo, neltharion, blaze, emberTouch, pyroclasm, ignis, roaringPyre, phoenixDive, firestorm} {
		for i, flags := range p.Spells.Spell(root).SpellFamilyFlags {
			p.spenders[i] |= flags
		}
	}
}

// unified says whether the talent's effect 0 counts for the spell by the server's mask, where the data's doesn't:
// Pyromaniac's and Arsonist's cover what takes an Ember, Pyroclasm's burn too, but not Firestorm's strikes
// (ApplyContracts, pyromancer_summoned_ember_spenders). The burn ignores the character's modifiers but for these.
func (p *Pyromancer) unified(a *coac.Ability, talent int) bool {
	switch {
	case !p.Has(talent) || p.is(a, firestormHit):
		return false
	case p.is(a, pyroclasmBurn):
		return true
	}
	return a.Affects(familyPyromancer, p.spenders) && !p.Masks(talent, 0, a)
}

// builders are how each spell is registered, by its first rank.
func (p *Pyromancer) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		flareBolt:    p.registerFlareBolt,
		explode:      p.registerExplode,
		lavaShard:    p.registerLavaShard,
		blaze:        p.registerBlaze,
		neltharion:   p.registerNeltharion,
		invocation:   p.registerInvocation,
		eruption:     p.registerEruption,
		meteor:       p.registerMeteor,
		dragonLeap:   p.registerLeap,
		ignis:        p.registerIgnis,
		circleOfFire: p.registerCircle,
		firestorm:    p.registerFirestorm,
		malygos:      p.registerMalygos,

		ignite:    p.registerIgnite,
		firedUp:   p.registerFiredUp,
		pillar:    p.registerPillar,
		pyroclasm: p.registerPyroclasm,

		aspectsBlessing: p.registerBlessing,
		firefall:        p.registerFirefall,
		maw:             p.registerMaw,

		cleansingFlames: p.registerCleansing,
		sunstrider:      p.registerSunstrider,
		emberheart:      p.registerEmberheart,
		volcanicShell:   p.registerShell,

		// These heal, guard, carry or hinder, and a raid boss isn't put to sleep or disarmed.
		emberTouch: p.Nothing, cinderheart: p.Nothing, kindle: p.Nothing, campfire: p.Nothing, cindergrip: p.Nothing,
		phoenixRebirth: p.Nothing, meltLock: p.Nothing, flameStep: p.Nothing, cauterize: p.Nothing, spellburn: p.Nothing,
		flameSeeker: p.Nothing, rebornFromAsh: p.Nothing, supernova: p.Nothing, cataclysm: p.Nothing,
		infernoBarrier: p.Nothing, graceOfAlexstrasza: p.Nothing, gazeOfYsera: p.Nothing,
		neltharionsBreath: p.Nothing, deathFromAbove: p.Nothing, phoenixEgg: p.Nothing, phoenixDive: p.Nothing,
		kaelsCommand: p.Nothing, roaringPyre: p.Nothing, burnImpurities: p.Nothing, resolve: p.Nothing,
	}
}

// registerShell is Volcanic Shell, for its Heat. Nothing attacks the character for it to absorb.
func (p *Pyromancer) registerShell(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(*core.Simulation, *core.Unit) {})
}

// gate has a spell that takes an Ember need one.
func (p *Pyromancer) gate(a *coac.Ability) core.CanCastCondition {
	if !costsEmber(a) {
		return nil
	}
	return func(*core.Simulation, *core.Unit) bool { return p.ember.IsActive() }
}

// costShare is what the buffs on the character leave of a spell's mana.
func (p *Pyromancer) costShare(a *coac.Ability) float64 {
	if classkit.Up(p.legacy) && p.is(a, maw, firefall) || classkit.Up(p.shards) && p.is(a, lavaShard) {
		return 0
	}
	return 1
}

// modify is what the buffs on the character leave of a spell's cast time.
func (p *Pyromancer) modify(a *coac.Ability, cast *core.Cast) {
	instant := classkit.Up(p.fired) && p.is(a, explode, echo, neltharion) ||
		classkit.Up(p.invoked) && p.is(a, explode, echo, neltharion) ||
		classkit.Up(p.legacy) && p.is(a, maw, firefall)
	switch {
	case instant:
		cast.CastTime = 0
	case p.is(a, explode) && p.Has(residualPower) && !p.Has(echoTalent):
		cut := -p.Value(residualPower, 0) / 100 * classkit.Stacks(p.ember)
		cast.CastTime = time.Duration(float64(cast.CastTime) * (1 - cut))
	}
}

// afterCast is what a cast of the character's brings once its hits are dealt (pyromancer_spells::OnSpellCast).
func (p *Pyromancer) afterCast(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	if costsEmber(a) {
		p.spendEmber(sim)
	}
	p.incinerated(sim, a)
	p.aspected(sim, target, a)
}

// moreDamage is what the target's debuffs and health, and the buffs on the character, multiply the damage of one
// of the class's spells by (pyromancer_scaling::Factor).
func (p *Pyromancer) moreDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	mult := 1.0
	if ticks {
		mult *= 1 + p.Value(burned, 0)/100*stacksOn(p.burning, target)
		if p.is(a, blaze) && p.Has(execution) && sim.IsExecutePhase35() {
			mult *= 1 + p.Value(execution, 0)/100
		}
		return mult
	}
	if p.is(a, explode, neltharion) {
		if p.Has(accelerants) && p.burns(target) > 0 {
			mult *= 1 + p.Value(accelerants, 0)/100
		}
		mult *= 1 + p.Value(flowSpenders, 0)/100*classkit.Stacks(p.flowing)
		if p.Has(heatWave) {
			mult *= 1 + p.Value(flamecasting, 2)/100*classkit.Stacks(p.flames)
		}
	}
	if p.is(a, explode) && p.Has(combustion) {
		mult *= 1 + combustionShare*float64(p.burns(target))
	}
	if p.is(a, flareBolt) {
		if id := p.Rank(cataclysmic3, cataclysmic2, cataclysmic1); id != 0 {
			mult *= 1 + p.Value(id, 0)/100*float64(p.owned(target, p.blaze, p.ignited, p.infernal)+p.scorching(target))
		}
		mult *= 1 + p.Value(flowFlare, 0)/100*classkit.Stacks(p.flowingFlare)
	}
	if p.spender(a) {
		mult *= p.brimstoned()
	}
	if classkit.Up(p.legacy) && p.is(a, maw, firefall) {
		mult *= 1 + p.Value(deathwingBuff, 2)/100
	}
	return mult
}

// combustionShare is what Combustion adds to Explode for each of the character's burns on the target, which the
// scripts have by themselves.
const combustionShare = 0.15

// brimstoned is what Fire and Brimstone multiplies the spells that take an Ember by.
func (p *Pyromancer) brimstoned() float64 {
	return 1 + p.Value(brimstoneBuff, 0)/100*classkit.Stacks(p.brimstone)
}

// moreCrit is the crit chance, in percent, that the moment and the target give a spell.
func (p *Pyromancer) moreCrit(_ *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	crit := 0.0
	if p.is(a, lavaShard) {
		// Lava Shard is Physical, whose spell crit the server has as none, so it is given Fire's (OnSpellCritChance).
		crit += p.G.GetStat(stats.SpellCrit) / core.CritRatingPerCritChance
		if p.Has(dragonsBane) && p.burns(target) > 0 {
			crit += p.Value(dragonsBane, 0)
		}
	}
	if p.unified(a, pyromaniac) {
		crit += p.Value(pyromaniac, 0)
	}
	if a.SchoolMask&classkit.Physical == 0 && classkit.On(p.melting, target) {
		crit += p.Value(meltingDebuff, 0)
	}
	if classkit.Up(p.blessing) && p.is(a, echo, neltharion) || classkit.Up(p.forever) && p.is(a, blaze) {
		crit += 100
	}
	return crit
}

// moreCritDamage is the share added to the bonus of a spell's crits: Pyromancy's, Draconic Aspect's and Aspect of
// Magic's together, then Arsonist's where the data's mask misses and Aspect of Eternity's on Blaze.
func (p *Pyromancer) moreCritDamage(a *coac.Ability, target *core.Unit) float64 {
	more := 0.0
	if a.SchoolMask&classkit.Physical == 0 {
		if p.Has(pyromancy) {
			more += p.Value(pyromancy, 0) / 100
		}
		if p.Has(draconicTalent) {
			more += p.Value(draconicAspect, 1) / 100
		}
	}
	more += p.Value(magicCrits, 1) / 100 * classkit.Stacks(p.crits)
	bonus := 1 + more
	if p.unified(a, arsonist) {
		bonus *= 1 + p.Value(arsonist, 0)/100
	}
	if p.is(a, blaze) && p.eternal[target] {
		bonus *= 1 + p.Value(eternityBuff, 1)/100
	}
	return bonus - 1
}

// owned is how many of the character's damage over time is on the target.
func (p *Pyromancer) owned(target *core.Unit, burns ...*classkit.Periodic) int {
	n := 0
	for _, burn := range burns {
		if burn.Up(target) {
			n++
		}
	}
	return n
}

// scorching is 1 for a target that's Scorched, for a count of its burns.
func (p *Pyromancer) scorching(target *core.Unit) int {
	if p.scorch.Up(target) {
		return 1
	}
	return 0
}

// burns is how many of the character's burns are on the target, of every kind.
func (p *Pyromancer) burns(target *core.Unit) int {
	n := p.owned(target, p.blaze, p.ignited, p.infernal, p.erupting) + p.scorching(target)
	if p.pyroclastic.Up(target) {
		n++
	}
	return n
}

// stacksOn is how many stacks the aura has on the target.
func stacksOn(auras core.AuraArray, target *core.Unit) float64 {
	if auras == nil {
		return 0
	}
	return classkit.Stacks(auras.Get(target))
}

// registerFlareBolt is Flare Bolt. Soul of the Dragon casts another for nothing now and then.
func (p *Pyromancer) registerFlareBolt(a *coac.Ability) *core.Spell {
	s := classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: p.detonate}
	p.extraFlare = p.Free(s)
	return p.Fire(s)
}

// registerExplode is Explode, or Echo of Nozdormu on its button for a Draconic.
func (p *Pyromancer) registerExplode(a *coac.Ability) *core.Spell {
	if !p.Has(echoTalent) {
		return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: p.spenderHit})
	}
	return p.registerEcho(a)
}

// registerNeltharion is Flames of Neltharion, on the target and two more.
func (p *Pyromancer) registerNeltharion(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.spenderHit(sim, hit)
		p.aspect(sim, hit)
	}})
}

// spenderHit is what a hit of Explode or Flames of Neltharion brings.
func (p *Pyromancer) spenderHit(sim *core.Simulation, hit classkit.Blow) {
	p.detonate(sim, hit)
	if hit.Crit {
		p.passOn(sim, hit.Target)
		if classkit.Up(p.fired) && p.Has(flamespiller) {
			classkit.Lengthen(sim, p.fired, time.Duration(p.Value(flamespillerTime, 0))*time.Millisecond, 0)
		}
	}
}

// registerLavaShard is Lava Shard, which gives an Ember. It's Physical, so the character's own crit chance
// doesn't count for it, and neither do its Fire talents.
func (p *Pyromancer) registerLavaShard(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{
		A: a, Base: p.Rolled(a, 0),
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Dealt <= 0 {
				return
			}
			p.proc(func() {
				if p.infernal != nil {
					delete(p.longer, stoked{p.infernal, hit.Target})
					p.infernal.Apply(sim, hit.Target)
				}
				p.spreadBlaze(sim, hit.Target)
				p.blastAround(sim, hit)
				p.prolong(sim, hit.Target)
			})
		},
		Done: func(sim *core.Simulation, _ *core.Unit) { p.gainEmbers(sim, 1) },
	})
}

// registerBlaze is Blaze, which ticks as it's cast too. Perpetual Burning has it last longer for each Ember held,
// Agonizing Burns tick at the pace of the character's haste, and Aspect of Eternity crit.
func (p *Pyromancer) registerBlaze(a *coac.Ability) *core.Spell {
	b := p.NewPeriodic(a)
	p.blaze = b
	b.Crits = p.Has(lightingTheFuse) || p.Has(eternity)
	gift := 1.0
	if p.Has(alexstraszasGift) {
		// The server has the talent raise Blaze's ticks too, as a spell that takes an Ember.
		gift += p.Value(alexstraszasGift, 0) / 100
	}
	b.Mult = func(*core.Simulation, *core.Unit) float64 { return gift * p.brimstoned() }
	b.Pace = func() float64 {
		pace := p.sulfurPace()
		if p.Has(agonizing) {
			pace *= p.G.CastSpeed
		}
		return pace
	}
	b.Longer = func() time.Duration {
		longer := time.Duration(0)
		if p.Has(perpetual) {
			longer += time.Duration(p.Value(perpetual, 0)*classkit.Stacks(p.ember)) * time.Millisecond
		}
		if classkit.Up(p.forever) {
			longer += time.Duration(p.Value(eternityBuff, 2) / 100 * float64(classkit.Length(a)+longer))
		}
		return longer
	}
	return p.Afflict(b, classkit.Strike{
		Before: func(_ *core.Simulation, target *core.Unit) { p.eternal[target] = classkit.Up(p.forever) },
		Done: func(sim *core.Simulation, _ *core.Unit) {
			if classkit.Up(p.forever) {
				p.forever.Deactivate(sim)
			}
		},
	})
}

// registerInvocation is Draconic Invocation: five Embers, which bring nothing of what generating one does.
func (p *Pyromancer) registerInvocation(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.ember.Activate(sim)
		p.ember.SetStacks(sim, mostEmbers)
		if p.invoked != nil {
			p.invoked.Activate(sim)
		}
		if p.Has(invocationFlames) {
			p.gainFlames(sim, 5)
		}
	})
}

// registerEruption is Eruption: more Fire damage, and 5 Heat every half second.
func (p *Pyromancer) registerEruption(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.erupt(sim, p.erupted.Duration) })
}

// eruptionHeat is the Heat of each of Eruption's ticks (Generate 5 Heat, 807392).
const eruptionHeat = 5

// erupt has Eruption last so long from now.
func (p *Pyromancer) erupt(sim *core.Simulation, long time.Duration) {
	ticking := p.erupted.IsActive()
	if ticking {
		// A shorter Eruption doesn't cut a longer one short (since live-2026-12-20).
		long = max(long, p.erupted.RemainingDuration(sim))
	}
	p.erupted.Activate(sim)
	classkit.Lengthen(sim, p.erupted, long-p.erupted.Duration, 0)
	if p.obliter != nil {
		p.obliter.Activate(sim)
	}
	if !ticking {
		p.eruptTick(sim)
	}
}

// eruptTick has the next of Eruption's Heat come, for as long as it's up.
func (p *Pyromancer) eruptTick(sim *core.Simulation) {
	classkit.After(sim, time.Duration(p.Ability(eruption).Effect(2).Amplitude)*time.Millisecond, func(sim *core.Simulation) {
		if p.erupted.IsActive() || p.erupted.ExpiresAt() == sim.CurrentTime {
			p.gainHeat(sim, eruptionHeat)
		}
		if p.erupted.IsActive() {
			p.eruptTick(sim)
		}
	})
}

// registerMeteor is Meteor, on eight enemies. Raid bosses can't be disoriented.
func (p *Pyromancer) registerMeteor(a *coac.Ability) *core.Spell {
	h := p.Ability(meteorHit)
	return p.Fire(classkit.Strike{
		A: h, Cast: a,
		Targets: func() int { return a.MaxAffectedTargets },
		Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return a.Roll(sim, 0) + p.Power(h, 0, false, spell)
		},
	})
}

// registerLeap is Dragon Leap, which a Pyromancer can make where it stands. Blessing of the Firelands has the
// Heat held strengthen it, and Ascender have it back sooner.
func (p *Pyromancer) registerLeap(a *coac.Ability) *core.Spell {
	var spell *core.Spell
	struck := false
	spell = p.Fire(classkit.Strike{
		A: a, Base: p.Rolled(a, 0), Targets: func() int { return a.MaxAffectedTargets },
		Mult: func(*core.Simulation, *core.Unit) float64 {
			if !p.Has(firelands) {
				return 1
			}
			return 1 + p.Value(firelands, 0)/100*classkit.Stacks(p.heat)
		},
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Dealt <= 0 {
				return
			}
			struck = true
			if p.Has(heated) {
				p.gainHeat(sim, heatedHeat)
			}
		},
		Done: func(sim *core.Simulation, _ *core.Unit) {
			if struck && p.Has(ascender) {
				classkit.Sooner(sim, spell, p.Cut(ascenderCut, 0))
			}
			struck = false
		},
	})
	return spell
}

// heatedHeat is the Heat each hit of Dragon Leap gives with Heated (Generate 10 Heat, 807394).
const heatedHeat = 10

// registerIgnis is Ignis Ultimatus: 2 sec of channeling, then a line of fire that nothing resists, stronger for
// every stack of Flamecasting it uses up.
func (p *Pyromancer) registerIgnis(a *coac.Ability) *core.Spell {
	flames := 0.0
	h := p.Ability(ignisHit)
	config := p.HitSpell(h)
	cast := p.Utility(a)
	config.ActionID, config.Cast, config.ManaCost = cast.ActionID, cast.Cast, cast.ManaCost
	config.Cast.DefaultCast.CastTime = classkit.Length(a)
	config.Cast.IgnoreHaste = true
	config.Flags |= core.SpellFlagIgnoreResists
	config.ExtraCastCondition = cast.ExtraCastCondition
	s := classkit.Strike{
		A: h, Cast: a, Base: p.Rolled(h, 0), Targets: func() int { return 0 },
		Before: func(sim *core.Simulation, _ *core.Unit) { flames = p.takeFlames(sim) },
		Mult:   func(*core.Simulation, *core.Unit) float64 { return 1 + ignisFlames*flames },
		Done:   func(sim *core.Simulation, _ *core.Unit) { p.spendEmber(sim) },
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) { p.Play(sim, target, spell, s, true) }
	return p.Register(config, s)
}

// ignisFlames is what each stack of Flamecasting adds to Ignis Ultimatus (680382).
const ignisFlames = 0.15

// registerCircle is Circle of Fire, which burns an enemy as it enters, once.
func (p *Pyromancer) registerCircle(a *coac.Ability) *core.Spell {
	h := p.Ability(circleHit)
	return p.Fire(classkit.Strike{A: h, Cast: a, Base: p.Rolled(h, 0), Targets: func() int { return h.MaxAffectedTargets }})
}

// registerFirestorm is Firestorm, which strikes an enemy as it comes over it, once.
func (p *Pyromancer) registerFirestorm(a *coac.Ability) *core.Spell {
	h := p.Ability(firestormHit)
	return p.Fire(classkit.Strike{A: h, Cast: a, Base: p.Rolled(h, 0), Targets: func() int { return h.MaxAffectedTargets },
		Done: func(sim *core.Simulation, _ *core.Unit) { p.spendEmber(sim) }})
}

// registerMalygos is Essence of Malygos, on the Pyromancer itself: a share of its mana every second, twice what
// an ally would get.
func (p *Pyromancer) registerMalygos(a *coac.Ability) *core.Spell {
	every := time.Duration(a.Effect(0).Amplitude) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) {
			p.restore(sim, 2*a.Value(0)/100*p.G.MaxMana())
		})
	})
}
