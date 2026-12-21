package witchhunter

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// bolts are the shots every Witch Hunter has, and Boltslinger's own.
type bolts struct {
	extra  *core.Spell
	baned  *core.Aura
	slung  *core.Aura
	slings time.Duration
	// masters is Arbalest Mastery, which each shot of Witchbane makes the next ones stronger by.
	masters *core.Aura
	slaying *core.Aura
	// bounties is Bounty Hunter, and collects the damage Heartseeking Bolt collects it as.
	bounties *core.Aura
	collects *core.Spell
	dashing  *core.Aura
	torments *classkit.Periodic
	// again are the shots that Heavy Crossbows and Everything You Have have strike again.
	heavier, beats, spins *core.Spell
	// spent is the Rage that the Damnation being cast took on top of its cost.
	spent float64
	whirl *core.Spell
	// energizes is the Rage of Darkslayer and Quickdraw.
	energizes *coac.Ability
}

// masteredLasts is how long each stack of Arbalest Mastery lasts against a creature.
const masteredLasts = 4 * time.Second

func (p *WitchHunter) registerBolts() {
	p.energizes = p.Ability(darkslayerRage)
	p.OnReset(func() { p.slings, p.spent = 0, 0 })
	if p.Has(boltslinger) {
		h := p.Ability(boltExtra)
		p.extra = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: one})
	}
	if p.Has(bane) {
		p.baned = p.Raised(p.Buff(baned), classkit.Physical, p.Value(baned, 0))
	}
	if p.Has(slinging) {
		p.slung = p.Buff(slung)
	}
	if p.Has(mastery) {
		p.masters = p.Buff(mastered)
		// The server gives each shot's stack 4 sec against a creature, not the data's 1.2.
		p.masters.Duration = masteredLasts
	}
	if p.Has(contract) {
		p.slaying = p.Raised(p.BuffNamed("Contract Killing", contract), classkit.AllSchools, p.Value(contract, 0))
		p.slaying.Duration = core.NeverExpires
	}
	if p.Has(bounty) {
		p.bounties = p.Buff(bountied)
		h := p.Ability(bountyHit)
		p.collects = p.Free(classkit.Strike{A: h, Targets: one, Base: func(_ *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return (p.Value(bountied, 0) + p.Power(h, 0, false, spell)) * classkit.Stacks(p.bounties)
		}})
	}
}

// boltDamage is what the talents and the target add to the damage of the bolts.
func (p *WitchHunter) boltDamage(a *coac.Ability, target *core.Unit) float64 {
	mult := 1.0
	if p.Has(silverBolts) && p.is(a, heartseeking, shadowblast, damnation) {
		more := p.Value(silverBolts, 2) / 100
		if p.is(a, shadowblast) && !p.Masks(silverBolts, 2, a) {
			// The server has it count, which the data doesn't.
			mult *= 1 + more
		}
		if unholy(target) || p.trapped.Up(target) {
			mult *= (1 + more + p.Value(silverBolts, 0)/100) / (1 + more)
		}
	}
	if id := p.Rank(silver2, silver1); id != 0 && p.is(a, darkslayer) && target.MobType == proto.MobType_MobTypeUndead {
		more := p.Value(id, 0) / 100
		mult *= (1 + more + p.Value(id, 1)/100) / (1 + more)
	}
	if p.is(a, witchbaneShot) {
		mult *= 1 + p.Value(mastered, 0)/100*classkit.Stacks(p.masters)
	}
	return mult
}

// darkRage is the Rage that Darkslayer and Quickdraw give as they land, in tenths.
func (p *WitchHunter) darkRage(sim *core.Simulation) {
	p.enrage(sim, p.energizes.Roll(sim, 2))
}

// registerDarkslayer is Darkslayer, which gives Rage as it lands.
func (p *WitchHunter) registerDarkslayer(a *coac.Ability) *core.Spell {
	s := classkit.Strike{A: a, Base: p.Weapon(a, false), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.darkRage(sim)
		}
	}}
	if p.Has(heavy) {
		p.heavier = p.Free(s)
	}
	return p.Fire(p.repeats(s, heavy, func() *core.Spell { return p.heavier }))
}

// repeats has the strike come again by the talent's chance. The second one never brings a third.
func (p *WitchHunter) repeats(s classkit.Strike, talent int, again func() *core.Spell) classkit.Strike {
	each := s.Each
	s.Each = func(sim *core.Simulation, hit classkit.Blow) {
		if each != nil {
			each(sim, hit)
		}
		if hit.Dealt > 0 && again() != nil && p.Rolls(sim, talent) {
			again().Cast(sim, hit.Target)
		}
	}
	return s
}

// registerShadowblast is Shadowblast.
func (p *WitchHunter) registerShadowblast(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Weapon(a, false), Targets: one})
}

// channels has a spell take the character's whole time, for as long as it lasts.
func (p *WitchHunter) channels(a *coac.Ability, when core.CanCastCondition, do func(sim *core.Simulation, target *core.Unit)) *core.Spell {
	config := p.Utility(a)
	config.Cast.DefaultCast.CastTime = 0
	config.Cast.DefaultCast.GCD = max(core.GCDDefault, classkit.Length(a))
	config.Cast.IgnoreHaste = true
	s := classkit.Strike{A: a, When: when}
	config.ExtraCastCondition = when
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		p.Begin(sim, target, a)
		do(sim, target)
		p.AfterCast(sim, target, a)
	}
	return p.Register(config, s)
}

// registerWitchbane is Witchbane, a channel of five shots, the first as it starts.
func (p *WitchHunter) registerWitchbane(a *coac.Ability) *core.Spell {
	h := p.Ability(witchbaneShot)
	base := p.Rolled(a, 0)
	shot := p.Free(classkit.Strike{A: h, Base: base})
	every := time.Duration(a.Mods.Apply(coac.SpellModActivationTime, float64(a.Effect(0).Amplitude))) * time.Millisecond
	return p.channels(a, nil, func(sim *core.Simulation, target *core.Unit) {
		classkit.Every(sim, every, int(classkit.Length(a)/every)+1, true, func(sim *core.Simulation) {
			shot.Cast(sim, target)
			classkit.Stack(sim, p.masters)
		})
	})
}

// registerHeartseeking is Heartseeking Bolt: Rage for what it deals, and the bounties it collects.
func (p *WitchHunter) registerHeartseeking(a *coac.Ability) *core.Spell {
	s := classkit.Strike{A: a, Base: p.with(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 {
			p.enrage(sim, 10*core.SwingRage(hit.Dealt, p.G.AutoAttacks.Ranged().SwingSpeed, false, hit.Crit))
		}
	}}
	if p.Has(heavy) {
		p.beats = p.Free(s)
	}
	s = p.repeats(s, heavy, func() *core.Spell { return p.beats })
	each := s.Each
	s.Each = func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed && classkit.Up(p.bounties) {
			p.collects.Cast(sim, hit.Target)
		}
		each(sim, hit)
	}
	s.Mult = func(*core.Simulation, *core.Unit) float64 {
		if p.Seen(p.dashing) {
			return 1 + p.Value(dash, 0)/100
		}
		return 1
	}
	return p.Fire(s)
}

// damnationEach is what each Rage past its cost adds to Damnation at level 60, and damnationRAP the share of
// ranged attack power that each adds against a creature on top.
const (
	damnationEach = 0.5 * 60
	damnationRAP  = 0.015
)

// registerDamnation is Damnation, which takes all the Rage there is.
func (p *WitchHunter) registerDamnation(a *coac.Ability) *core.Spell {
	weapon := p.Weapon(a, false)
	return p.Fire(classkit.Strike{A: a, Targets: one,
		Base: func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
			// The server counts the Rage it took in whole points.
			rage := math.Floor(p.spent)
			return weapon(sim, spell, target) + rage*(damnationEach+damnationRAP*p.RAP())
		},
		When: func(sim *core.Simulation, _ *core.Unit) bool {
			return !classkit.Above(sim, executes) || classkit.Up(p.slung)
		},
		Before: func(sim *core.Simulation, _ *core.Unit) {
			p.spent = p.G.CurrentRage()
			if p.spent > 0 {
				p.G.SpendRage(sim, p.spent, p.rage)
			}
		},
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Crit && p.Has(pursuit) {
				p.enrage(sim, p.Value(pursuitRage, 0))
			}
		}})
}

// registerTormentor is Tormentor: a hit, and damage over time that crits with its talent.
func (p *WitchHunter) registerTormentor(a *coac.Ability) *core.Spell {
	p.torments = p.NewPeriodic(a)
	p.torments.Crits = p.Has(tormented)
	return p.Afflict(p.torments, classkit.Strike{Base: p.Rolled(a, 2), Targets: one})
}

// frenzyEvery is the time between the shots of Twilight Frenzy, and frenzyEnemies how many enemies each is for:
// the server's 12 for its pulse 805752 outside a battleground, not the data's 8.
const (
	frenzyEvery   = 500 * time.Millisecond
	frenzyEnemies = 12
)

// registerFrenzy is Twilight Frenzy, a channel of shots at every enemy near, in which Auto Shot rests.
func (p *WitchHunter) registerFrenzy(a *coac.Ability) *core.Spell {
	h := p.Ability(frenzyShot)
	s := classkit.Strike{A: h, Base: p.with(h, 0), Targets: func() int { return frenzyEnemies }}
	if p.Has(everything) {
		more := s
		more.Targets = one
		p.spins = p.Free(more)
	}
	p.whirl = p.Free(p.repeats(s, everything, func() *core.Spell { return p.spins }))
	return p.channels(a, nil, func(sim *core.Simulation, target *core.Unit) {
		long := classkit.Length(a)
		p.G.AutoAttacks.DelayRangedUntil(sim, sim.CurrentTime+long)
		classkit.Every(sim, frenzyEvery, int(long/frenzyEvery), false, func(sim *core.Simulation) { p.whirl.Cast(sim, target) })
	})
}

// registerDash is Bolt and Dash: a stronger Heartseeking Bolt that has no cooldown, or two.
func (p *WitchHunter) registerDash(a *coac.Ability) *core.Spell {
	p.dashing = p.Buff(dash)
	uses := int32(1)
	if p.Has(deadAndGone) {
		uses++
	}
	p.dashing.MaxStacks = uses
	spell := p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.Give(sim, p.dashing)
		p.dashing.SetStacks(sim, uses)
	})
	// Dead and Gone's shorter cooldown is for Pavise alone on the server, whatever the data says.
	spell.CD.Duration = time.Duration(a.RecoveryTime) * time.Millisecond
	return spell
}

// shot is what the bolts bring as they're cast, and the buffs they used up.
func (p *WitchHunter) shot(sim *core.Simulation, a *coac.Ability) {
	if p.is(a, darkslayer, witchbane) {
		classkit.Stack(sim, p.bounties)
	}
	switch {
	case p.is(a, heartseeking):
		if p.baned != nil {
			p.baned.Activate(sim)
		}
		if p.Has(kingdomHearts) {
			p.restore(sim, p.Value(kingdomMana, 0))
		}
		if classkit.Up(p.bounties) {
			p.bounties.Deactivate(sim)
		}
		if p.Seen(p.dashing) {
			classkit.Ready(sim, p.Casts[heartseeking])
			classkit.Spend(sim, p.dashing)
		}
	case p.is(a, damnation):
		p.UseUp(sim, p.slung)
	case p.is(a, darkslayer):
		p.UseUp(sim, p.darkness)
	case p.is(a, shadowblast):
		p.enrageHounds(sim)
		if p.Has(sharpshooter) {
			p.restore(sim, p.Value(sharpMana, 0))
		}
	}
	if p.is(a, darkslayer, shadowblast) {
		p.load(sim)
	}
}
