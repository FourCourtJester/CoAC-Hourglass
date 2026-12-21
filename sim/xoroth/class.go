package xoroth

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
)

// The spells every Knight of Xoroth has, and what its casts and hits bring whatever its spec. Each is registered when
// the character has it, so the generic player leaves it alone; its other spells stay the generic player's.
type class struct {
	// riding is Hellrider, and rider how much faster it has the character swing, in percent.
	riding *core.Aura
	rider  float64
	// melted is Melt on each target, and melts what it takes of its armor, as a share.
	melted core.AuraArray
	melts  float64

	spiked  *core.Spell
	maddens *core.Aura
	// dreads counts toward Annihilation, annihilates is Annihilation in Meatsaw's place, and reaps the strike.
	dreads, annihilates *core.Aura
	reaps               *core.Spell
}

// dreadStacks is how much Dread brings Annihilation.
const dreadStacks = 10

func (p *Knight) registerClass() {
	if p.Has(taskmaster) && p.G.Env.Encounter.TargetUnits[0].MobType == proto.MobType_MobTypeDemon {
		p.G.AddStats(classkit.CritChance(p.Value(taskmaster, 0)))
	}
	p.riding = p.Buff(hellrider)
	p.riding.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { p.G.MultiplyMeleeSpeed(sim, 1+p.rider/100) })
	p.riding.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { p.G.MultiplyMeleeSpeed(sim, 1/(1+p.rider/100)) })
	p.melted = p.Debuffs(melt, func(target *core.Unit, aura *core.Aura) {
		given := 1.0
		aura.ApplyOnGain(func(*core.Aura, *core.Simulation) {
			given = 1 - p.melts
			target.PseudoStats.ArmorMultiplier *= given
		})
		aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) { target.PseudoStats.ArmorMultiplier /= given })
	})
	if p.Has(spikedChains) {
		h := p.Ability(spikes)
		p.spiked = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return 1 },
			Mult: func(_ *core.Simulation, target *core.Unit) float64 {
				if target.MobType == proto.MobType_MobTypeHumanoid {
					return 1 + p.Value(spikedChains, 1)/100
				}
				return 1
			}})
	}
	if p.Has(rageOfXoroth) {
		p.maddens = p.Hasted(p.Buff(raging), classkit.SpeedMelee, p.Value(raging, 0))
	}
	if p.Has(dread) {
		p.dreads, p.annihilates = p.Buff(dreadful), p.Buff(annihilating)
		a := p.Ability(annihilation)
		p.reaps = p.Turned(p.hits(classkit.Strike{A: a, Base: p.weapon(a, nil), Done: func(sim *core.Simulation, _ *core.Unit) {
			if p.landed {
				p.gain(sim, annihilationFire)
			}
		}}))
	}
}

// annihilationFire is the Demonfire of Annihilation.
const annihilationFire = 4

// builders are how each spell is registered, by its first rank.
func (p *Knight) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		infernalStrike: p.registerInfernal,
		meatsaw:        p.registerMeatsaw,
		skulltaker:     p.registerSkulltaker,
		sever:          p.registerSever,
		flames:         p.registerFlames,
		shieldgore:     p.registerShieldgore,
		warbringer:     p.registerWarbringer,
		bellows:        p.registerBellows,
		melt:           p.registerMelt,
		hellrider:      p.registerHellrider,
		chainwhip:      p.registerChainwhip,
		fleshHook:      p.registerHook,
		unleash:        p.registerUnleash,
		demonHeart:     p.registerHeart,
		burningRage:    p.registerBurningRage,
		conquest:       p.registerPestilence,
		famine:         p.registerPestilence,
		pestWar:        p.registerPestilence,

		gore:         p.registerGore,
		burningBlade: p.registerBlade,
		pestDeath:    p.registerPestilence,
		decimation:   p.registerDecimation,

		hellmaw:        p.registerHellmaw,
		pestApocalypse: p.registerPestilence,
		seekingFlame:   p.registerSeeking,
		hellfireForm:   p.registerForm,
		doom:           p.registerDoom,
		hellstorm:      p.registerStorm,

		callImp:   p.registerImp,
		implosion: p.registerImplosion,
		curse:     p.registerCurse,
		abyssal:   p.registerAbyssal,
		presence:  p.registerPresence,

		// These heal, guard, carry, hinder or need a steed under the character, and raid bosses can't be dragged or
		// imprisoned.
		suffuse: p.Nothing, snarl: p.Nothing, imprison: p.Nothing, leash: p.Nothing, drag: p.Nothing, warsteed: p.Nothing,
		stomp: p.Nothing, trample: p.Nothing, stirrups: p.Nothing, advance: p.Nothing, portal: p.Nothing, forge: p.Nothing,
		flay: p.Nothing, blackShield: p.Nothing, juggernaut: p.Nothing, malice: p.Nothing, sigil: p.Nothing,
		hellbound: p.Nothing, demonicPower: p.Nothing, circle: p.Nothing, chainsOfXoroth: p.Nothing, grit1: p.Nothing,
		grit2: p.Nothing,

		// The Marks last half an hour: the one switched on in the planner stays on.
		markBlaumeux: p.Nothing, markKorthazz: p.Nothing, markRivendare: p.Nothing, markZeliek: p.Nothing,
		greatBlaumeux: p.Nothing, greatKorthazz: p.Nothing, greatRivendare: p.Nothing, greatZeliek: p.Nothing,
	}
}

// gate has a spender need Demonfire.
func (p *Knight) gate(a *coac.Ability) core.CanCastCondition {
	if !p.spender(a) {
		return nil
	}
	return func(*core.Simulation, *core.Unit) bool { return p.burning.IsActive() }
}

// costShare is what the buffs on the character leave of a spell's Rage.
func (p *Knight) costShare(a *coac.Ability) float64 {
	switch {
	case p.is(a, infernalStrike, shieldgore) && classkit.Up(p.fiendish):
		return 0
	case p.is(a, meatsaw) && classkit.Up(p.annihilates):
		return float64(p.Ability(annihilation).ManaCost) / float64(a.ManaCost)
	case p.is(a, gore) && classkit.Up(p.bladed):
		return 1 + p.Value(bladed, 1)/100
	case p.is(a, hellmaw) && classkit.Up(p.steeled):
		return 1 + p.Value(steeled, 1)/100
	case p.is(a, abyssal):
		return max(0, 1-impsDiscount*float64(p.imps))
	}
	return 1
}

// impsDiscount is the share of its Rage that each Hellfire Imp takes off Call: Hellfire Abyssal.
const impsDiscount = 0.15

// modify shortens the global cooldown as Hellknight and The Butcher do, down to the server's least.
func (p *Knight) modify(a *coac.Ability, cast *core.Cast) {
	if cast.GCD < core.GCDMin {
		return
	}
	cut := p.Value(hellknightBuff, 0) / 100 * classkit.Stacks(p.hells)
	if p.is(a, meatsaw) {
		cut += p.Value(butchering, 1) / 100 * classkit.Stacks(p.butchers)
	}
	cast.GCD = max(core.GCDMin, time.Duration(float64(cast.GCD)*(1+cut)))
}

// moreDamage is what the Demonfire a spell took, the target's debuffs and health, and the buffs on the character,
// multiply its damage by (xoroth_scaling::Factor and xoroth_casts::OnSpellCalculatedTarget).
func (p *Knight) moreDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	mult := 1.0
	if p.spender(a) && p.Has(murderous) && !p.Masks(murderous, 0, a) {
		// The data has it for Skulltaker and Warbringer, and the server for every spender.
		mult *= 1 + p.Value(murderous, 0)/100
	}
	if a.SchoolMask&classkit.Fire != 0 {
		if id := p.Rank(invasion2, invasion1); id != 0 && classkit.Above(sim, 0.80) {
			mult *= 1 + p.Value(id, 0)/100
		}
		if p.emanates(pestApocalypse) {
			mult *= 1 + p.Value(apocalypseMark, 2)/100
		}
	}
	if ticks {
		return mult
	}
	mult *= 1 + float64(p.spent)*p.perFire(a)
	if p.is(a, skulltaker, warbringer) {
		mult *= 1 + p.Value(goredMark, 0)/100*classkit.Stacks(p.goreds.Get(target))
	}
	if p.is(a, skulltaker, flames) && p.Has(pummeling) && classkit.On(p.melted, target) {
		mult *= 1 + p.Value(pummeling, 0)/100
	}
	switch {
	case p.is(a, seekingFlame):
		mult *= p.seeks()
	case p.is(a, sever, bludgeon):
		if p.Has(seething) && p.burns(target) {
			mult *= 1 + p.Value(seething, 0)/100
		}
	case p.is(a, gore):
		if p.Seen(p.bladed) {
			mult *= 1 + p.Value(bladed, 0)/100
		}
	case p.is(a, meatsaw):
		mult *= 1 + p.Value(butchering, 0)/100*classkit.Stacks(p.butchers)
	case p.is(a, annihilation):
		// The character stays above 75% health.
		mult *= 1 + p.Value(healthyMore, 0)/100
	}
	return mult
}

// perFire is what each Demonfire a spell took adds to its damage, as a share.
func (p *Knight) perFire(a *coac.Ability) float64 {
	switch {
	case p.is(a, skulltaker, implosion):
		return 1
	case p.is(a, flames):
		return 0.5
	case p.is(a, warbringer):
		return 0.18
	case p.is(a, hellmaw):
		return 0.2
	}
	return 0
}

// moreCrit is the crit chance, in percent, that the moment and the target give a spell.
func (p *Knight) moreCrit(_ *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	crit := 0.0
	if p.spender(a) && p.Has(toAshes) && !p.Masks(toAshes, 0, a) {
		crit += p.Value(toAshes, 0)
	}
	if a.SchoolMask&classkit.Fire != 0 && classkit.Up(p.formed) {
		crit += p.Value(hellfireForm, 1)
	}
	if a.DmgClass == coac.DmgClassMagic && classkit.On(p.seethes, target) {
		crit += p.Value(seethed, 0)
	}
	switch {
	case p.is(a, skulltaker, warbringer):
		if p.Seen(p.decimates) {
			crit += 100
		}
		if p.is(a, skulltaker) && p.Seen(p.furies) {
			crit += p.Value(furious, 0) * classkit.Stacks(p.furies)
		}
	case p.is(a, infernalStrike, shieldgore):
		if p.Seen(p.furor) {
			crit += 100
		}
	case p.is(a, sever, bludgeon, meatsaw):
		if p.Has(chopShop) {
			crit += classkit.Stacks(p.bloods)
		}
	}
	return crit
}

// given is Value for a talent the character has, and nothing without it.
func (p *Knight) given(id, i int) float64 {
	if !p.Has(id) {
		return 0
	}
	return p.Value(id, i)
}

// moreCritDamage is Inferno Blast's, against a burning target, and Decimation's for Skulltaker and Warbringer, which
// the server adds to their crits' bonus last (Unit::CalculateSpellDamageTaken).
func (p *Knight) moreCritDamage(a *coac.Ability, target *core.Unit) float64 {
	more := 1.0
	if id := p.Rank(infernoBlast2, infernoBlast1); id != 0 && p.burns(target) {
		more *= 1 + p.Value(id, 0)/100
	}
	if p.is(a, skulltaker, warbringer) && p.Seen(p.decimates) {
		more *= 1 + p.Value(decimation, 1)/100
	}
	return more - 1
}

// weapon is the damage of a strike with the weapon, worked out in the order of the spell's effects: a percent of the
// weapon's counts for what's been added before it (Spell::EffectWeaponDmg), but for Meatsaw's, whose flat damage is
// always whole. percent changes the percent of effect i; nil for the data's.
func (p *Knight) weapon(a *coac.Ability, percent func(i int, pct float64) float64) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	normalized := classkit.Normalized(a)
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		dealt, whole := p.MainHand(sim, spell, normalized), 0.0
		for _, e := range a.Effects() {
			switch e.Type {
			case coac.EffectWeaponPercentDamage:
				pct := a.Value(e.Index)
				if percent != nil {
					pct = percent(e.Index, pct)
				}
				dealt *= pct / 100
			case coac.EffectNormalizedWeaponDmg, coac.EffectWeaponDamage:
				if p.is(a, meatsaw) {
					whole += a.Roll(sim, e.Index)
				} else {
					dealt += a.Roll(sim, e.Index)
				}
			}
		}
		return dealt + whole
	}
}

// hits has a strike of the character's bring what its talents give the hits of its own casts
// (xoroth_casts::OnSpellHitResult).
func (p *Knight) hits(s classkit.Strike) classkit.Strike {
	each := s.Each
	s.Each = func(sim *core.Simulation, hit classkit.Blow) {
		p.landed = p.landed || hit.Landed
		if each != nil {
			each(sim, hit)
		}
		if hit.Dealt <= 0 {
			return
		}
		if p.spender(s.A) && !p.hurt {
			p.hurt = true
			if p.Has(ripper) && p.gores != nil {
				p.gores.Give(sim)
			}
			p.sharpen(sim)
		}
	}
	return s
}

// afterCast is what a cast of the character's brings once its hits are dealt (xoroth_casts::OnSpellCast).
func (p *Knight) afterCast(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	if p.spent > 0 {
		if p.hostile(a) && !p.landed {
			p.gain(sim, p.spent)
			p.spent = 0
		} else {
			p.spend(sim, a)
		}
	}
	p.warred(sim, target, a)
	p.burned(sim, target, a)
	p.spent = 0
}

// hostile says whether a spender has to land on an enemy to take the Demonfire.
func (p *Knight) hostile(a *coac.Ability) bool { return !p.is(a, burningBlade, hellrider) }

// spend is what taking Demonfire brings.
func (p *Knight) spend(sim *core.Simulation, a *coac.Ability) {
	if p.Has(claws) && p.spent >= 4 {
		for _, enemy := range p.Enemies(p.G.CurrentTarget, 0) {
			if p.plague.Up(enemy) {
				p.plague.Last(sim, enemy)
			}
		}
		p.impPlagues(sim)
	}
	if p.Has(bloodFrenzy) && p.spent >= 4 {
		p.gain(sim, 1)
	}
	if p.Has(stoke) && p.spent == mostFire && p.is(a, skulltaker, melt) {
		p.gain(sim, 2)
	}
	if p.Has(unbound) && p.spent == mostFire {
		p.unleashed(sim, 0.5)
	}
}

// registerInfernal is Infernal Strike. With Crusher the percent of the weapon's damage is doubled.
func (p *Knight) registerInfernal(a *coac.Ability) *core.Spell {
	if p.Has(becomesShieldgore) {
		return p.Nothing(a)
	}
	double := func(i int, pct float64) float64 {
		if i == 1 && p.Has(crusher) {
			return 2 * pct
		}
		return pct
	}
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.weapon(a, double), Each: p.infernal}))
}

// infernal is what the hits of Infernal Strike and Shieldgore bring.
func (p *Knight) infernal(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt <= 0 {
		return
	}
	if p.blasts != nil && (p.scorched.Get(hit.Target).IsActive()) {
		p.blasts.Cast(sim, hit.Target)
	}
	p.Give(sim, p.furies)
	if p.Has(impcaller) {
		p.beckon(sim, hit.Target, 1, p.Duration(impOfStrike))
	}
}

// registerMeatsaw is Meatsaw on five enemies, whose button is Annihilation's while Dread has it so.
func (p *Knight) registerMeatsaw(a *coac.Ability) *core.Spell {
	base := p.weapon(a, nil)
	p.freeSaw = p.Free(classkit.Strike{A: a, Base: base})
	button := p.Fire(p.hits(classkit.Strike{A: a, Base: base, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 {
			p.sawed(sim, hit.Target)
		}
	}}))
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if classkit.Up(p.annihilates) {
			p.annihilates.Deactivate(sim)
			classkit.Becomes(sim, target, button, p.reaps)
			return
		}
		plain(sim, target, spell)
	}
	return button
}

// registerSkulltaker is Skulltaker, twice as strong for each Demonfire.
func (p *Knight) registerSkulltaker(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.weapon(a, nil), Each: p.skulled}))
}

// registerMelt is Melt: less armor for each Demonfire.
func (p *Knight) registerMelt(a *coac.Ability) *core.Spell {
	config := p.Utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		p.Begin(sim, target, a)
		if classkit.Lands(sim, target, spell, a) {
			p.landed = true
			mark := p.melted.Get(target)
			mark.Deactivate(sim)
			p.melts = meltEach * float64(p.spent)
			mark.Activate(sim)
		}
		p.AfterCast(sim, target, a)
	}
	return p.Register(config, classkit.Strike{A: a})
}

// meltEach is the share of its target's armor that Melt takes for each Demonfire.
const meltEach = 0.04

// registerHellrider is Hellrider, faster and longer for each Demonfire.
func (p *Knight) registerHellrider(a *coac.Ability) *core.Spell {
	long := classkit.Length(a)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.riding.Deactivate(sim)
		p.rider = a.Value(1) * (1 + riderEach*float64(p.spent))
		p.riding.Duration = time.Duration(float64(long) * (1 + riderEach*float64(p.spent)))
		p.riding.Activate(sim)
	})
}

// riderEach is what each Demonfire adds to Hellrider's haste and time, as a share.
const riderEach = 0.20

// registerChainwhip is Chainwhip, with Spiked Chains' blow, and on two more enemies with Chain Warden.
func (p *Knight) registerChainwhip(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: p.chained, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 && p.spiked != nil {
			p.spiked.Cast(sim, hit.Target)
		}
	}}))
}

func (p *Knight) chained() int { return 1 + int(p.given(chainWarden, 1)) }

// registerHook is Flesh Hook, which gives 10 Rage.
func (p *Knight) registerHook(a *coac.Ability) *core.Spell {
	return p.Fire(p.hits(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: p.chained, Done: func(sim *core.Simulation, _ *core.Unit) {
		p.enrage(sim, a.Value(2))
	}}))
}

// registerHeart is Demon Heart: Rage, and the Demonfire that the resource's rules give.
func (p *Knight) registerHeart(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.enrage(sim, a.Value(1)) })
}

// registerBurningRage is Burning Rage: Rage every second.
func (p *Knight) registerBurningRage(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		classkit.Every(sim, time.Second, int(classkit.Length(a)/time.Second), false, func(sim *core.Simulation) { p.enrage(sim, burningTenths) })
	})
}

// burningTenths is the Rage that Burning Rage gives each second, in tenths.
const burningTenths = 150
