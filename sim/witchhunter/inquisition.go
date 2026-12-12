package witchhunter

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// inquisition is Flames of Sin, and Inquisition's blades.
type inquisition struct {
	// sins is Flames of Sin, and burns the share of each swing it deals again.
	sins  *core.Aura
	burns *core.Spell
	// torch is Torch the Wicked!, and questions Interrogator.
	torch     *core.Aura
	questions *classkit.Rolling
	// dawns and dusks are Dawn and Dusk, which Cycle of Despair uses up for despair.
	dawns, dusks, despair *core.Aura
	seared, lit, stopping *core.Aura
	// lights are the attacks on each target that Torchlight still has feed Flames of Sin, until lightEnds.
	lights    map[*core.Unit]int
	lightEnds map[*core.Unit]time.Duration
	// pures and wickeds are Purity and Wickedness on each target.
	pures, wickeds core.AuraArray
	purges         [2]*core.Spell
	flurry         *core.Spell
	resmite        *core.Spell
	flourishing    *core.Aura
	flourishes     *core.Spell
}

func (p *WitchHunter) registerInquisition() {
	p.lights, p.lightEnds = map[*core.Unit]int{}, map[*core.Unit]time.Duration{}
	p.OnReset(func() { clear(p.lights); clear(p.lightEnds) })
	p.sins, p.burns = p.Buff(sin), p.Copy(sinHit)
	if p.Has(torchWicked) {
		p.torch = p.Hasted(p.Buff(torched), classkit.SpeedMelee, p.Value(torched, 0))
	}
	if p.Has(interrogator) {
		p.questions = p.NewRolling(interrogated, 1)
		p.questions.OnTick = func(sim *core.Simulation, _ *core.Unit) { p.kindle(sim) }
	}
	if p.Has(dawnTalent) {
		p.dawns = p.Buff(dawned)
	}
	if p.Has(duskTalent) {
		p.dusks = p.Buff(dusked)
	}
	if p.Has(cycle) {
		p.despair = p.Gives(p.Hasted(p.Raised(p.Buff(cycled), classkit.AllSchools, p.Value(cycled, 0)), classkit.SpeedMelee, p.Value(cycled, 1)),
			classkit.CritChance(p.Value(cycled, 2)))
	}
	if p.Has(searing) {
		p.seared = p.Hasted(p.Buff(searingHaste), classkit.SpeedMelee, p.Value(searingHaste, 0))
	}
	if p.Has(lightbringer) {
		p.lit = p.Buff(enlightened)
	}
	if p.Has(heartstopper) {
		p.stopping = p.Buff(stopped)
	}
	if p.Has(purity) {
		p.pures, p.wickeds = p.Debuffs(pure, nil), p.Debuffs(wicked, nil)
		for i, id := range []int{pureFlame, wickedFlame} {
			h := p.Ability(id)
			// The server works out both from the first one's shares.
			power := p.Ability(pureFlame)
			p.purges[i] = p.Free(classkit.Strike{A: h, Targets: one, Base: func(_ *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
				return h.Value(0) + p.Power(power, 0, false, spell)
			}})
		}
	}
	if id := p.Rank(brushHits()...); id != 0 {
		h := p.Ability(brushOf[id])
		p.flurry = p.Free(classkit.Strike{A: offhanded(h), Base: p.OffStrike(h, nil, nil), Targets: one})
	}
	if p.Has(monsters) {
		p.Versus(p.Value(monsters, 2), proto.MobType_MobTypeUndead, proto.MobType_MobTypeDemon)
	}
}

// brushOf is the strike of each rank of Brushin' Off The Dusk.
var brushOf = map[int]int{brushing1: brushHit1, brushing2: brushHit2}

// brushHits are the ranks of Brushin' Off The Dusk, the best first.
func brushHits() []int { return []int{brushing2, brushing1} }

// offhanded is the ability as a melee strike, which the server makes of it as it loads it.
func offhanded(a *coac.Ability) *coac.Ability {
	spell, ability := *a.Spell, *a
	spell.DmgClass = coac.DmgClassMelee
	ability.Spell = &spell
	return &ability
}

// sear grants Flames of Sin, or has it last longer.
func (p *WitchHunter) sear(sim *core.Simulation, by time.Duration) {
	if p.sins.IsActive() {
		classkit.Lengthen(sim, p.sins, by, 0)
		return
	}
	p.sins.Duration = by
	p.sins.Activate(sim)
}

// sinning is what Flames of Sin deals for a swing, on more enemies during Flourish.
func (p *WitchHunter) sinning(sim *core.Simulation, target *core.Unit, dealt float64) {
	if !p.sins.IsActive() {
		return
	}
	share := p.Value(sin, 0) / 100
	if classkit.Up(p.pyroed) {
		// The server has it count for what it adds to Fire damage.
		share *= 1 + p.Value(pyro, 0)/100
	}
	reach := 1
	if classkit.Up(p.flourishing) {
		reach += int(p.Value(flourish, 2))
	}
	for _, enemy := range p.Enemies(target, reach) {
		classkit.CopyHit(sim, p.burns, enemy, dealt*share*p.purified(classkit.Fire, enemy))
		if p.torch != nil {
			if p.torch.IsActive() {
				// More of them doesn't have it last any longer.
				p.torch.AddStack(sim)
			} else {
				classkit.Stack(sim, p.torch)
			}
		}
		p.kindle(sim)
	}
}

// kindle is a stack of Dawn, from Fire damage.
func (p *WitchHunter) kindle(sim *core.Simulation) {
	classkit.Stack(sim, p.dawns)
	p.cycles(sim)
}

// cycles is Cycle of Despair, once there's as much of Dawn and of Dusk as there can be.
func (p *WitchHunter) cycles(sim *core.Simulation) {
	if p.despair == nil || classkit.Stacks(p.dawns) < cycleStacks || classkit.Stacks(p.dusks) < cycleStacks {
		return
	}
	p.dawns.Deactivate(sim)
	p.dusks.Deactivate(sim)
	p.despair.Activate(sim)
}

// cycleStacks is how much of each Cycle of Despair takes.
const cycleStacks = 20

// purified is what Purity and Wickedness on the target multiply the character's damage of a school by.
func (p *WitchHunter) purified(mask int, target *core.Unit) float64 {
	if p.pures == nil {
		return 1
	}
	mult := 1.0
	if mask&(classkit.Fire|classkit.Holy) != 0 {
		mult *= 1 + p.Value(pure, 0)/100*classkit.Stacks(p.pures.Get(target))
	}
	if mask&(classkit.Physical|classkit.Shadow) != 0 {
		mult *= 1 + p.Value(wicked, 0)/100*classkit.Stacks(p.wickeds.Get(target))
	}
	return mult
}

// blessed is purified for one of the class's spells.
func (p *WitchHunter) blessed(a *coac.Ability, target *core.Unit) float64 {
	return p.purified(a.SchoolMask, target)
}

// registerDusk is Dusk Blade, a strike with each hand.
func (p *WitchHunter) registerDusk(a *coac.Ability) *core.Spell {
	h := p.Ability(duskOff)
	off := p.Free(classkit.Strike{A: h, Base: p.OffStrike(h, nil, p.flat(a, 1)), Targets: one, Each: p.lightens})
	return p.Fire(classkit.Strike{A: a, Base: p.MainStrike(a, nil, p.flat(a, 0)), Targets: one, Each: p.lightens,
		Done: func(sim *core.Simulation, target *core.Unit) {
			if p.G.HasOHWeapon() {
				off.Cast(sim, target)
			}
		}})
}

// lightens is Lightbringer, from Dusk Blade's damage.
func (p *WitchHunter) lightens(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt > 0 && p.Rolls(sim, lightbringer) {
		p.Give(sim, p.lit)
	}
}

// registerEdge is Purifier's Edge, a strike with each hand.
func (p *WitchHunter) registerEdge(a *coac.Ability) *core.Spell {
	strike := func(id, i int, base func(*coac.Ability, func(*core.Spell) float64, func(*core.Spell) float64) func(*core.Simulation, *core.Spell, *core.Unit) float64) *core.Spell {
		h := p.Ability(id)
		return p.Free(classkit.Strike{A: h, Targets: one,
			Base: base(h, nil, func(spell *core.Spell) float64 { return a.Value(i) + p.Power(h, 0, false, spell) })})
	}
	return p.Both(a, strike(edgeMain, 0, p.MainStrike), strike(edgeOff, 1, p.OffStrike), nil)
}

// stops has Heartstopper leave Stake usable.
func (p *WitchHunter) stops(sim *core.Simulation) {
	if p.stopping != nil {
		p.stopping.Activate(sim)
	}
}

// registerSmite is Smite Evil, on six enemies, which strikes again at times.
func (p *WitchHunter) registerSmite(a *coac.Ability) *core.Spell {
	s := classkit.Strike{A: a, Base: p.Weapon(a, false)}
	p.resmite = p.Free(classkit.Strike{A: a, Base: s.Base})
	s.Each = func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 || !p.Has(sinned) {
			return
		}
		chance := p.Spells.Spell(sinned).ProcChance
		if p.sins.IsActive() {
			chance += int(p.Value(sin, 2))
		}
		if sim.Proc(float64(chance)/100, "Flames of the Sinned") {
			p.resmite.Cast(sim, hit.Target)
		}
	}
	return p.Fire(s)
}

// registerJudgement is Fiery Judgement, on every enemy near its target.
func (p *WitchHunter) registerJudgement(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: all})
}

// registerLantern is Darkslayer's Lantern, which needs Flames of Sin.
func (p *WitchHunter) registerLantern(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: all,
		When: func(*core.Simulation, *core.Unit) bool { return p.sins.IsActive() }})
}

// registerPyro is Pyro Tonic: Fire damage, crit damage, and with Torch the Wicked! a Torchlight at once.
func (p *WitchHunter) registerPyro(a *coac.Ability) *core.Spell {
	p.pyroed = p.HarderWith(p.Raised(p.Buff(pyro), classkit.Fire, p.Value(pyro, 0)), classkit.AllSchools, p.Value(pyro, 1))
	p.pyroed.Duration = classkit.Length(a)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.drink(sim, a)
		p.pyroed.Activate(sim)
		if spell := p.Casts[torchlight]; spell != nil && p.Has(torchWicked) {
			classkit.Ready(sim, spell)
		}
	})
}

// flourishTime is how much longer Flourish has Flames of Sin last.
const flourishTime = 10 * time.Second

// registerFlourish is Flourish: a wave of fire at once and every four seconds, and Flames of Sin on more enemies.
func (p *WitchHunter) registerFlourish(a *coac.Ability) *core.Spell {
	h := p.Ability(flourishPulse)
	p.flourishes = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return h.MaxAffectedTargets }})
	p.flourishing = p.Buff(flourish)
	every := time.Duration(p.Ability(flourishEvery).Effect(0).Amplitude) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.sear(sim, flourishTime)
		p.flourishing.Activate(sim)
		classkit.Every(sim, every, int(classkit.Length(a)/every)+1, true, func(sim *core.Simulation) { p.flourishes.Cast(sim, target) })
	})
}

// torchTime is how much longer each attack that Torchlight counts has Flames of Sin last, and torchAttacks how many it
// counts.
const (
	torchTime    = 2 * time.Second
	torchAttacks = 5
)

// registerTorchlight is Torchlight: its damage, the attacks it has feed Flames of Sin, and what Purity & Wickedness make
// of the stacks on the target.
func (p *WitchHunter) registerTorchlight(a *coac.Ability) *core.Spell {
	attacks := torchAttacks
	if p.Has(sinEater) {
		attacks += int(p.Value(sinEater, 0))
	}
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 1), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed {
			return
		}
		p.lights[hit.Target], p.lightEnds[hit.Target] = attacks, sim.CurrentTime+classkit.Length(a)
		if p.pures == nil {
			return
		}
		one, other := p.pures.Get(hit.Target), p.wickeds.Get(hit.Target)
		if !one.IsActive() && !other.IsActive() {
			return
		}
		i := 0
		if sim.RandomFloat("Purity & Wickedness") < 0.5 {
			i = 1
		}
		p.proc(func() { p.purges[i].Cast(sim, hit.Target) })
		one.Deactivate(sim)
		other.Deactivate(sim)
	}})
}

// lightsUp has an attack on a target of Torchlight feed Flames of Sin.
func (p *WitchHunter) lightsUp(sim *core.Simulation, target *core.Unit) {
	if p.lights[target] > 0 && sim.CurrentTime < p.lightEnds[target] {
		p.lights[target]--
		p.sear(sim, torchTime)
	}
}

// registerStake is Stake, on a dying enemy or after Heartstopper, which gives back half its mana on a crit.
func (p *WitchHunter) registerStake(a *coac.Ability) *core.Spell {
	var spell *core.Spell
	spell = p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one,
		When: func(sim *core.Simulation, _ *core.Unit) bool {
			return !classkit.Above(sim, executes) || classkit.Up(p.stopping)
		},
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Crit && p.Has(vitriol) {
				p.G.AddMana(sim, spell.CurCast.Cost/2, p.mana)
			}
		}})
	return spell
}

// saberRage is the Rage of Saber Slash, in tenths.
const saberRage = 100

// registerSaber is Saber Slash, Fire damage that gives Rage.
func (p *WitchHunter) registerSaber(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.MainStrike(a, nil, nil), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 {
			p.enrage(sim, saberRage)
		}
	}})
}
