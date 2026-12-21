package pyromancer

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Draconic: Echo of Nozdormu, crits that make Heat, and Dragon's Wrath with every hit.
type draconic struct {
	echoed *core.Spell
	again  *core.Spell

	blessing *core.Aura
	invoked  *core.Aura
	legacy   *core.Aura
	forever  *core.Aura

	wrath  *core.Spell
	wild   *core.Spell
	mind   *core.Aura
	crits  *core.Aura
	hitter *core.Aura

	// earth is Aspect of Earth's count of casts, and ready whether the next hit brings the volcano.
	earth    *core.Aura
	volcanic *core.Aura
	erupting *classkit.Periodic
}

func (p *Pyromancer) registerDraconic() {
	if p.Has(aspectOfTime) {
		p.again = p.Copy(aspectOfTimeHit)
	}
	if p.Has(invoke) {
		p.invoked = p.Buff(invokeBuff)
	}
	if p.Has(deathwing) {
		p.legacy = p.Buff(deathwingBuff)
	}
	if p.Has(eternity) {
		p.forever = p.Buff(eternityBuff)
	}
	if p.Has(tempest) {
		p.hitter = p.Gives(p.Buff(tempestDebuff), stats.Stats{stats.SpellHit: p.Value(tempestDebuff, 0) * core.SpellHitRatingPerHitChance})
	}
	if p.Has(aspectOfMagic) {
		p.mind = p.Grows(p.Buff(magicIntellect), stats.Intellect, p.Value(magicIntellect, 0))
		p.crits = p.Gives(p.Buff(magicCrits), classkit.CritChance(p.Value(magicCrits, 0)))
	}
	if p.Has(aspectOfEarth) {
		p.earth = p.G.RegisterAura(core.Aura{
			Label: "Aspect of Earth Count", ActionID: core.ActionID{SpellID: earthCount},
			Duration: p.Duration(earthCount), MaxStacks: earthCasts,
		})
		p.volcanic = p.BuffNamed("Aspect of Earth", volcanoBuff)
		p.erupting = p.NewPeriodic(p.Ability(volcano))
		p.erupting.OnTick = func(sim *core.Simulation, _ *core.Unit) {
			p.gainHeat(sim, 1)
			p.restore(sim, volcanoMana*p.missing())
		}
		p.erupting.Triggered()
	}
	p.registerWrath()
}

// earthCasts is how many casts of Echo of Nozdormu or Flames of Neltharion bring Aspect of Earth, and volcanoMana
// the share of the missing mana each of the volcano's hits gives.
const (
	earthCasts  = 3
	volcanoMana = 0.02
)

// registerWrath is Dragon's Wrath, which nothing resists. Aspect of Magic has it raise Intellect, and Wild Magic
// deal more for mana.
func (p *Pyromancer) registerWrath() {
	if !p.Has(draconicTalent) && !p.Has(draconicRage) {
		return
	}
	if p.Has(wildMagicTalent) {
		p.wild = p.Copy(wildMagicHit)
	}
	a := p.Ability(dragonsWrath)
	p.wrath = p.Free(classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 {
			return
		}
		classkit.Stack(sim, p.mind)
		if p.wild != nil && sim.Proc(p.Chance(wildMagic), "Wild Magic") {
			mind := p.Stat(stats.Intellect)
			classkit.CopyHit(sim, p.wild, hit.Target, hit.Dealt*(p.Value(wildMagic, 0)+wildDamage*mind)/100)
			if burnt := min(p.Value(wildMagic, 1)+wildCost*mind, p.G.CurrentMana()); burnt > 0 {
				p.G.SpendMana(sim, burnt, p.mana)
			}
		}
	}})
	p.wrath.Flags |= core.SpellFlagIgnoreResists
}

// Wild Magic's share of Intellect in the percent of Dragon's Wrath it deals again, and in the mana it burns.
const (
	wildDamage = 0.165
	wildCost   = 0.40
)

// registerEcho is Echo of Nozdormu on Explode's button. It takes a little off every cooldown.
func (p *Pyromancer) registerEcho(button *coac.Ability) *core.Spell {
	a := p.Ability(echo)
	p.echoed = p.Turned(classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.aspect(sim, hit)
		if hit.Dealt > 0 {
			p.lastForever(sim)
		}
	}})
	config := p.Utility(button)
	config.ManaCost = p.Utility(a).ManaCost
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		classkit.Becomes(sim, target, spell, p.echoed)
	}
	return p.Register(config, classkit.Strike{A: button})
}

// aspect is Aspect of Time: a hit of Echo of Nozdormu or Flames of Neltharion strikes again for a share of it.
// Aspect's Blessing makes that sure. Each strike that lands rolls once for each of a pool of three more, and those
// that come strike for a share of it in turn, until the pool is spent or none is on its way (ADR 0058).
func (p *Pyromancer) aspect(sim *core.Simulation, hit classkit.Blow) {
	if p.again == nil || hit.Dealt <= 0 || !classkit.Up(p.blessing) && !p.Rolls(sim, aspectOfTime) {
		return
	}
	p.aspectCopy(sim, hit.Target, hit.Dealt, &aspectPool{left: aspectChain, flying: 1})
}

// aspectPool is what's left of a hit's Aspect of Time: the strikes it can still bring, and those on their way.
type aspectPool struct {
	left, flying int
	gone         bool
}

// aspectCopy is one of Aspect of Time's strikes, for a share of the hit before it.
func (p *Pyromancer) aspectCopy(sim *core.Simulation, target *core.Unit, of float64, pool *aspectPool) {
	share := p.Value(aspectOfTime, 0) / 100
	dealt := classkit.CopyHit(sim, p.again, target, of*share)
	fired := 0
	if !pool.gone {
		pool.flying--
		if dealt*share > 0 {
			for i := 0; i < pool.left; i++ {
				if p.Rolls(sim, aspectOfTime) {
					fired++
				}
			}
		}
		pool.left -= fired
		pool.flying += fired
		pool.gone = pool.left == 0 || pool.flying == 0
	}
	if dealt <= 0 {
		return
	}
	p.lastForever(sim)
	for i := 0; i < fired; i++ {
		p.aspectCopy(sim, target, dealt, pool)
	}
}

// aspectChain is how many more strikes a hit's Aspect of Time can bring after its first.
const aspectChain = 3

// lastForever is Aspect of Eternity, for the next Blaze.
func (p *Pyromancer) lastForever(sim *core.Simulation) {
	if p.Rolls(sim, eternity) {
		p.forever.Activate(sim)
	}
}

// registerBlessing is Aspect's Blessing: the next Echo of Nozdormu or Flames of Neltharion surely crits and
// strikes again, or the next three with Flames of Fate.
func (p *Pyromancer) registerBlessing(a *coac.Ability) *core.Spell {
	charges := int32(a.Mods.Apply(coac.SpellModCharges, 1))
	p.blessing = p.G.RegisterAura(core.Aura{
		Label: "Aspect's Blessing", ActionID: a.ActionID(), Duration: classkit.Length(a), MaxStacks: charges,
	})
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.blessing.Activate(sim)
		p.blessing.SetStacks(sim, charges)
	})
}

// registerFirefall is Firefall, on the target and seven others.
func (p *Pyromancer) registerFirefall(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 {
			p.prolong(sim, hit.Target)
		}
	}})
}

// registerMaw is Destroyer's Maw, which nothing resists.
func (p *Pyromancer) registerMaw(a *coac.Ability) *core.Spell {
	spell := p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0)})
	spell.Flags |= core.SpellFlagIgnoreResists
	return spell
}

// prolong is Draconic Tempest: more of Blaze's time, and spells that hit the target more surely.
func (p *Pyromancer) prolong(sim *core.Simulation, target *core.Unit) {
	if p.hitter != nil {
		p.blaze.Extend(sim, target, time.Duration(p.Value(tempestDebuff, 1))*time.Millisecond)
		p.hitter.Activate(sim)
	}
}

// spreadBlaze is Overwhelming Flames: Lava Shard takes Blaze to one more enemy.
func (p *Pyromancer) spreadBlaze(sim *core.Simulation, from *core.Unit) {
	if !p.Has(overwhelming) {
		return
	}
	for _, to := range p.Enemies(from, 0)[1:] {
		if p.blaze.CopyTo(sim, from, to) {
			return
		}
	}
}

// aspected is what a cast brings a Draconic.
func (p *Pyromancer) aspected(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	switch {
	case p.is(a, flareBolt):
		if p.Rolls(sim, soulOfTheDragon) {
			classkit.After(sim, soulDelay, func(sim *core.Simulation) { p.extraFlare.Cast(sim, target) })
		}
	case p.is(a, maw):
		if p.Has(flamesOfAspects) {
			p.gainFlames(sim, 2)
		}
	}
	if p.is(a, maw, firefall) && classkit.Up(p.legacy) {
		p.legacy.Deactivate(sim)
	}
	if !p.is(a, echo, neltharion) {
		return
	}
	classkit.Spend(sim, p.blessing)
	if classkit.Up(p.invoked) {
		p.invoked.Deactivate(sim)
	}
	if p.earth != nil {
		classkit.Stack(sim, p.earth)
		if p.earth.GetStacks() >= earthCasts {
			p.earth.Deactivate(sim)
			p.volcanic.Activate(sim)
		}
	}
	if p.is(a, echo) {
		p.rewind(sim)
	}
}

// soulDelay is how long after a Flare Bolt Soul of the Dragon's comes.
const soulDelay = 300 * time.Millisecond

// rewind is Echo of Nozdormu taking a share of every cooldown off what's left of it, more of Aspect's Blessing's
// with Expediting Power.
func (p *Pyromancer) rewind(sim *core.Simulation) {
	for id, spell := range p.Casts {
		share := echoRewinds
		if id == aspectsBlessing && p.Has(expediting) {
			share += p.Value(expediting, 0) / 100
		}
		shareOfCooldown(sim, spell, share)
	}
}

// echoRewinds is the share of each cooldown that Echo of Nozdormu takes off.
const echoRewinds = 0.05
