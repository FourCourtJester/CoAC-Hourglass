package xoroth

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// War: blows with a two-handed weapon, and the Pestilence of Death.
type war struct {
	gores *classkit.Charges
	// blading is Burning Blade, which each melee attack uses up, and line the fire it sends out.
	blading *core.Aura
	attacks int
	line    *core.Spell

	fiendish  *core.Aura
	decimates *core.Aura
	frenzies  *core.Aura
	butchers  *core.Aura
	hells     *core.Aura
	// bladed is Demonic Blade, for two Gores, then a Meatsaw for nothing.
	bladed  *core.Aura
	freeSaw *core.Spell

	goreds    core.AuraArray
	conquered core.AuraArray
	// gorges count toward a Sever that leeches.
	gorges  *core.Aura
	leech   *core.Spell
	severed *core.Spell
	// leeched is whether this cast of Brimstone Bludgeon has leeched.
	leeched bool
}

const (
	gores        = 2
	goreRecharge = 8 * time.Second
	bladeAttacks = 6
	bladedGores  = 2
	decimations  = 5
	// gorgeStacks is how much Gorged has Sever leech, gorgeShare of its damage again from gorgeEnemies.
	gorgeStacks  = 3
	gorgeShare   = 2.0
	gorgeEnemies = 5
)

func (p *Knight) registerWar() {
	p.goreds = p.Debuffs(goredMark, nil)
	if p.Has(fiend) {
		p.fiendish = p.Buff(fiendish)
	}
	if p.Has(frenzy) {
		p.frenzies = p.Hasted(p.Buff(frenzied), classkit.SpeedMelee, p.Value(frenzied, 0))
	}
	if p.Has(butcher) {
		p.butchers = p.Buff(butchering)
	}
	if p.Has(hellknight) {
		p.hells = p.Gives(p.Raised(p.Buff(hellknightBuff), classkit.Physical, p.Value(hellknightBuff, 1)),
			classkit.CritChance(p.Value(hellknightBuff, 2)))
	}
	if p.Has(demonicBlade) {
		p.bladed = p.Buff(bladed)
		p.bladed.MaxStacks = bladedGores
		p.bladed.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) {
			if p.freeSaw != nil && sim.CurrentTime < sim.Duration {
				p.apart(func() { p.freeSaw.Cast(sim, p.G.CurrentTarget) })
			}
		})
	}
	if p.Has(conqueror) {
		p.conquered = p.Debuffs(conquered, func(target *core.Unit, aura *core.Aura) {
			more := 1 + p.Value(conquered, 0)/100
			aura.ApplyOnGain(func(*core.Aura, *core.Simulation) {
				target.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical] *= more
			})
			aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) {
				target.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical] /= more
			})
		})
	}
	if p.Has(gorged) {
		p.gorges = p.Buff(gorging)
		p.leech = p.Copy(gorgeLeech)
	}
}

// sharpen is Demonic Blade, from a spender's damage.
func (p *Knight) sharpen(sim *core.Simulation) {
	if p.bladed != nil {
		p.Give(sim, p.bladed)
		p.bladed.SetStacks(sim, bladedGores)
	}
}

// registerGore is Gore, with its two charges.
func (p *Knight) registerGore(a *coac.Ability) *core.Spell {
	p.gores = p.NewCharges(gores, goreRecharge)
	spell := p.Fire(p.hits(classkit.Strike{A: a, Base: p.weapon(a, nil),
		When:   func(*core.Simulation, *core.Unit) bool { return p.gores.Left() > 0 },
		Before: func(sim *core.Simulation, _ *core.Unit) { p.gores.Use(sim) },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			if hit.Dealt <= 0 {
				return
			}
			p.Give(sim, p.gorges)
			p.gore(sim, hit.Target)
		}}))
	spell.CD, p.gores.Spell = p.gores.Cooldown(p.Kit), spell
	return spell
}

// gore is Gored, on a target of Gore or Meatsaw.
func (p *Knight) gore(sim *core.Simulation, target *core.Unit) {
	if p.Has(gored) {
		classkit.Stack(sim, p.goreds.Get(target))
	}
}

// sawed is what Meatsaw's hits bring.
func (p *Knight) sawed(sim *core.Simulation, target *core.Unit) {
	classkit.Stack(sim, p.butchers)
	p.gore(sim, target)
	p.tear(sim, target)
}

// registerSever is Sever, or Brimstone Bludgeon in its place: more of the weapon's damage for each Demonfire with Hand
// of Doom, 20 Rage, and with Gorged a second blow after a second and a leech for three of its stacks.
func (p *Knight) registerSever(a *coac.Ability) *core.Spell {
	if p.Has(becomesBludgeon) {
		return p.registerBludgeon(a)
	}
	base := p.weapon(a, func(i int, pct float64) float64 { return pct + p.doomed(i) })
	p.severed = p.Free(classkit.Strike{A: a, Base: base})
	return p.Fire(p.hits(classkit.Strike{A: a, Base: base, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.enrage(sim, a.Value(2))
		}
		p.severs(sim, hit)
	}}))
}

// registerBludgeon is Brimstone Bludgeon on Sever's button: every enemy near, and the Pestilence the character emanates.
func (p *Knight) registerBludgeon(button *coac.Ability) *core.Spell {
	a := p.Ability(bludgeon)
	base := p.weapon(a, func(i int, pct float64) float64 { return pct + p.doomed(i) })
	p.severed = p.Free(classkit.Strike{A: a, Base: base, Targets: func() int { return 0 }})
	config := classkit.Strike{A: a, Cast: button, Base: base, Targets: func() int { return 0 }, Each: p.severs,
		Before: func(*core.Simulation, *core.Unit) { p.leeched = false }}
	spell := p.Fire(p.hits(config))
	spell.CD.Duration, spell.SharedCD.Duration = a.Cooldown(), a.CategoryCooldown()
	return spell
}

// doomed is what Hand of Doom adds to the percent of the weapon's damage, for the Demonfire the character has.
func (p *Knight) doomed(i int) float64 {
	if i != 1 || !p.Has(handOfDoom) {
		return 0
	}
	return doomEach * p.fires()
}

// doomEach is what each Demonfire adds to Hand of Doom, whose first tenth the data has.
const doomEach = 10

// severs is what Sever's hits bring. Gorged leeches from the first hit that deals damage, once a cast.
func (p *Knight) severs(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt <= 0 {
		return
	}
	if !p.leeched && p.Seen(p.gorges) && classkit.Stacks(p.gorges) >= gorgeStacks {
		p.leeched = true
		for _, enemy := range p.Enemies(hit.Target, gorgeEnemies) {
			classkit.ResolvedHit(sim, p.leech, enemy, hit.Dealt*gorgeShare)
		}
	}
	if p.seethes != nil {
		p.seethes.Get(hit.Target).Activate(sim)
	}
}

// registerWarbringer is Warbringer in Flames of Xoroth's place, on every enemy near.
func (p *Knight) registerWarbringer(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.weapon(a, nil), Targets: func() int { return a.MaxAffectedTargets }}))
}

// registerBlade is Burning Blade: for a while, armor counts less and each crit of a melee attack, up to its charges,
// sends out a line of fire.
func (p *Knight) registerBlade(a *coac.Ability) *core.Spell {
	p.blading = p.Gives(p.Buff(burningBlade), stats.Stats{stats.ArmorPenetration: p.Value(burningBlade, 1) * core.ArmorPenPerPercentArmor})
	p.blading.Duration = core.NeverExpires
	h := p.Ability(bladeFire)
	p.line = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 1), Targets: func() int { return 0 }})
	most := a.Mods.Apply(coac.SpellModCharges, bladeAttacks)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.blading.Activate(sim)
		p.attacks = int(most) + int(p.spent)
	})
}

// registerDecimation is Decimation: the next five Skulltakers or Warbringers surely crit, with twice the crit's bonus.
func (p *Knight) registerDecimation(a *coac.Ability) *core.Spell {
	p.decimates = p.Buff(decimation)
	p.decimates.MaxStacks = decimations
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.Give(sim, p.decimates)
		p.decimates.SetStacks(sim, decimations)
	})
}

// warred is what War's talents bring for a cast, and the buffs it used up.
func (p *Knight) warred(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	switch {
	case p.is(a, meatsaw) && p.Has(hellBlender) && p.Rolls(sim, hellBlender):
		p.enrage(sim, p.Value(blended, 0))
	case p.is(a, sever, bludgeon):
		p.Give(sim, p.fiendish)
		if p.frenzies != nil {
			p.frenzies.Activate(sim)
		}
		if p.is(a, bludgeon) {
			p.unleashed(sim, 1)
		}
		if p.gorges != nil {
			if classkit.Stacks(p.gorges) >= gorgeStacks {
				p.UseUp(sim, p.gorges)
			}
			p.delay(sim, a)
			classkit.After(sim, time.Second, func(sim *core.Simulation) { p.severed.Cast(sim, target) })
		}
	case p.is(a, gore):
		if classkit.Up(p.frenzies) {
			classkit.Lengthen(sim, p.frenzies, p.time(frenzyTime), p.frenzies.Duration)
		}
		if p.Seen(p.bladed) {
			classkit.Spend(sim, p.bladed)
		}
	case p.is(a, infernalStrike, shieldgore):
		p.UseUp(sim, p.fiendish)
	case p.is(a, skulltaker, warbringer):
		if p.Seen(p.decimates) {
			classkit.Spend(sim, p.decimates)
		}
	}
}

// delay is what Gorged adds to the cooldown of Sever, or of Brimstone Bludgeon.
func (p *Knight) delay(sim *core.Simulation, a *coac.Ability) {
	more := 2 * time.Second
	if p.is(a, bludgeon) {
		more = 12 * time.Second
	}
	spell := p.Casts[sever]
	if spell == nil {
		return
	}
	for _, cd := range []core.Cooldown{spell.CD, spell.SharedCD} {
		if cd.Timer != nil && !cd.IsReady(sim) {
			cd.Set(cd.ReadyAt() + more)
		}
	}
}

// time is the time a spell's first effect has, in milliseconds.
func (p *Knight) time(id int) time.Duration {
	return time.Duration(p.Value(id, 0)) * time.Millisecond
}
