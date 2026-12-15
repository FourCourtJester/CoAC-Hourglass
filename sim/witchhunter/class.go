package witchhunter

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The spells every Witch Hunter has, and what its casts and hits bring whatever its spec. Each is registered when the
// character has it, so the generic player leaves it alone; its other spells stay the generic player's.
type class struct {
	// brims is when Brimming Hatred can next come.
	brims time.Duration
	// smites is Slayer of Darkness' blow.
	smites *core.Spell
	marked *core.Aura
	// damned is Brand of the Damned's curse on each target, and blast what it deals first.
	damned   core.AuraArray
	blast    *core.Spell
	profaned *core.Aura
	smashed  core.AuraArray
	// replenished is Replenishment, and replenishing whether it has a tick pending.
	replenished  *core.Aura
	replenishing bool
	// witched is whether this cast has brought Witching, and stormed whether it has rolled for Shadowstorm.
	witched, stormed bool
}

func (p *WitchHunter) registerClass() {
	p.OnReset(func() { p.brims, p.witched, p.stormed, p.replenishing = 0, false, false, false })
	p.BeforeCast = func(*core.Simulation, *core.Unit, *coac.Ability) { p.witched, p.stormed = false, false }
	if p.Has(slayerDark) {
		p.Versus(p.Value(slayerDark, 0), proto.MobType_MobTypeUndead, proto.MobType_MobTypeDemon)
		h := p.Ability(slayerDarkHit)
		p.smites = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: one})
	}
	if p.Has(brushing1) || p.Has(brushing2) || p.Has(foresight) {
		p.replenished = p.Buff(replenishment)
	}
	p.smashed = p.Debuffs(pommelMark, func(_ *core.Unit, aura *core.Aura) { aura.MaxStacks = pommelMost })
	p.damned = p.Debuffs(brandCurse, nil)
}

// pommelMost is how often Pommel Smash's mark stacks on a target.
const pommelMost = 5

// builders are how each spell is registered, by its first rank.
func (p *WitchHunter) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		dawn:             p.registerDawn,
		darkslayer:       p.registerDarkslayer,
		shadowblast:      p.registerShadowblast,
		pommel:           p.registerPommel,
		bola:             p.registerBola,
		burrow:           p.registerBurrow,
		caltrops:         p.registerCaltrops,
		shadowTrap:       p.registerShadowTrap,
		shadowTrapLaunch: p.registerShadowTrap,
		deathTrap:        p.registerDeathTrap,
		deathTrapLaunch:  p.registerDeathTrap,
		scourgeTrap:      p.registerScourgeTrap,
		scourgeLaunch:    p.registerScourgeTrap,
		launcher:         p.registerLauncher,
		brandDamned:      p.registerDamned,
		brandProfane:     p.registerProfane,
		mark:             p.registerMark,
		regeneration:     p.registerRegeneration,
		darkTonic:        p.registerTonic,
		surgingTonic:     p.registerSurging,
		witchblood:       p.registerTonic,
		vampiric:         p.registerTonic,
		holyWater:        p.registerHolyWater,
		vault:            p.registerVault,
		escape:           p.registerEscape,

		witchbane:    p.registerWitchbane,
		heartseeking: p.registerHeartseeking,
		damnation:    p.registerDamnation,
		tormentor:    p.registerTormentor,
		frenzy:       p.registerFrenzy,
		dash:         p.registerDash,

		unleash:     p.registerUnleash,
		call:        p.registerCall,
		quickdraw:   p.registerQuickdraw,
		sixfoldShot: p.Nothing,
		decimate:    p.registerDecimate,
		flock:       p.registerFlock,
		repulse:     p.registerRepulse,
		rearm:       p.registerRearmament,

		dusk:       p.registerDusk,
		edge:       p.registerEdge,
		smite:      p.registerSmite,
		judgement:  p.registerJudgement,
		lantern:    p.registerLantern,
		pyro:       p.registerPyro,
		flourish:   p.registerFlourish,
		torchlight: p.registerTorchlight,
		stake:      p.registerStake,
		saber:      p.registerSaber,

		noctis:      p.registerNoctis,
		march:       p.registerMarch,
		desecrate:   p.Nothing, // It needs an attack avoided, and nothing attacks the character.
		witchblight: p.registerWitchblight,
		seal:        p.registerSeal,
		chains:      p.registerChains,

		// These heal, guard, carry, hinder or call what is already there, and raid bosses can't be charmed or silenced.
		whistle: p.Nothing, 578118: p.Nothing, 680263: p.Nothing, 562573: p.Nothing, 501380: p.Nothing, 681445: p.Nothing,
		681562: p.Nothing, 802013: p.Nothing, 804667: p.Nothing, 804432: p.Nothing, 807733: p.Nothing, 804802: p.Nothing,
		802281: p.Nothing, 562225: p.Nothing, 572306: p.Nothing, 805770: p.Nothing, 805756: p.Nothing,
		520865: p.Nothing, 804051: p.Nothing, 802138: p.Nothing,
		// Hunt needs five yards of room, which a fight with a raid boss doesn't leave.
		802006: p.Nothing,

		// Dark Aura and the Edicts stay on: those switched on in the planner are there.
		680535: p.Nothing, 706741: p.Nothing, 707684: p.Nothing, 523485: p.Nothing, 681442: p.Nothing, 523510: p.Nothing,
		680303: p.Nothing,
	}
}

// begin starts what's there all along: the hounds, and the damage for a target that's hale or dying.
func (p *WitchHunter) begin(sim *core.Simulation) {
	p.kennel(sim)
	if p.slaying == nil {
		return
	}
	p.slaying.Activate(sim)
	classkit.WhenBelow(sim, contractHale, p.slaying.Deactivate)
	classkit.WhenBelow(sim, executes, p.slaying.Activate)
}

const (
	// executes is the share of its health under which a target can be executed, and contractHale the one above which
	// Contract Killing counts too.
	executes     = 0.35
	contractHale = 0.75
)

// costShare is what the buffs on the character, and what a button has become, leave of a spell's cost.
func (p *WitchHunter) costShare(a *coac.Ability) float64 {
	left := 1.0
	if p.Has(devil) {
		left += p.Value(devil, 1) / 100
	}
	if classkit.Up(p.surged) {
		left *= max(0, 1+p.Value(p.surgedBy, 0)/100)
	}
	switch {
	case p.is(a, dawn) && p.turnedTo() != 0:
		left *= float64(p.Ability(p.turnedTo()).ManaCost) / float64(a.ManaCost)
		if classkit.Up(p.dawning) {
			return 0
		}
	case p.is(a, dawn) && classkit.Up(p.dawning), p.is(a, edge) && classkit.Up(p.lit), p.is(a, quickdraw) && p.sixReady(),
		p.is(a, bola) && p.Has(purifiedTalent):
		return 0
	}
	return left
}

// modify is what the buffs on the character, and what a button has become, make of a spell's cast time.
func (p *WitchHunter) modify(a *coac.Ability, cast *core.Cast) {
	if p.is(a, darkslayer) && classkit.Up(p.darkness) {
		cast.CastTime = 0
	}
}

// moreDamage is what the target's debuffs and the buffs on the character multiply the damage of one of the class's
// spells by (witch_hunter_casts::OnSpellCalculatedTarget, and the auras' own).
func (p *WitchHunter) moreDamage(_ *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	mult := p.boltDamage(a, target) * p.blessed(a, target)
	if ticks {
		if p.is(a, brand) && p.Has(shadowOrder2) && p.Masks(shadowOrder2, 2, a) {
			mult /= 1 + p.Value(shadowOrder2, 2)/100
		}
		return mult
	}
	switch {
	case p.is(a, pommel) && p.Has(guardbreaker2):
		// The data doesn't say what it's for.
		mult *= 1 + p.Value(guardbreaker2, 2)/100
	case p.is(a, dawn, surgingBlade, peril, rage):
		if p.Has(shadowOrder2) && !p.Masks(shadowOrder2, 2, a) {
			// The data has its second rank raise Shadow Brand twice, and the server has the second time be for Dawn Blade.
			mult *= 1 + p.Value(shadowOrder2, 2)/100
		}
		if p.is(a, dawn) && p.Has(bulwark) {
			mult *= 1 + p.Value(bulwark, 1)/100*classkit.Stacks(p.smashed.Get(target))
		}
		mult *= 1 + p.Value(dusked, 0)/100*classkit.Stacks(p.dusks)
		if classkit.Up(p.dawning) {
			mult *= 1 + p.Value(dawnReady, 1)/100
		}
	case p.is(a, stake):
		mult *= 1 + p.Value(dusked, 0)/100*classkit.Stacks(p.dusks)
	case p.is(a, torchlight, dusk, duskOff):
		mult *= 1 + p.Value(dawned, 0)/100*classkit.Stacks(p.dawns)
	case p.is(a, noctis, graspHit) && p.brands != nil && p.brands.Up(target):
		if p.Has(wideSwings) {
			mult *= 1 + p.Value(wideSwings, 0)/100
		}
		if p.is(a, noctis) && p.Has(nightKing) {
			mult *= 1 + p.Value(nightKing, 0)/100
		}
	}
	return mult
}

// moreCrit is the crit chance, in percent, that the moment and the target give a spell.
func (p *WitchHunter) moreCrit(sim *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	crit := 0.0
	if id := p.Rank(society2, society1); id != 0 && a.SchoolMask&classkit.Shadow != 0 {
		crit += p.Value(id, 0)
	}
	if a.DmgClass == coac.DmgClassMagic && classkit.On(p.damned, target) {
		crit += p.Value(brandCurse, 0)
	}
	if p.Has(burned) && !classkit.Above(sim, dying) {
		crit += p.Value(burned, 0)
	}
	switch {
	case p.is(a, heartseeking) && p.Has(kingdomHearts) && !classkit.Above(sim, dying),
		p.is(a, quickdraw) && p.Has(devil),
		p.is(a, stake) && p.Has(evilDoers) && classkit.Above(sim, contractHale),
		p.is(a, dawn) && p.Has(foresight) && unholy(target):
		crit += 100
	case p.is(a, damnation) && p.Has(witchingBolt) && unholy(target):
		crit += p.Value(witchingBolt, 0)
	}
	return crit
}

// dying is the share of its health under which Kingdom Hearts and Burned Alive count.
const dying = 0.20

// armorLeft has Stake ignore armor.
func (p *WitchHunter) armorLeft(a *coac.Ability, _ *core.Unit) float64 {
	if p.is(a, stake) {
		return 0
	}
	return 1
}

// afterCast is what a cast of the character's brings once its hits are dealt, and the buffs it used up
// (spell_ascension_witch_hunter_ability::After).
func (p *WitchHunter) afterCast(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	p.shot(sim, a)
	switch {
	case p.is(a, dawn, surgingBlade, fever, peril, rage):
		p.UseUp(sim, p.dawning)
		if p.is(a, dawn) && p.Has(flamesTalent) {
			p.sear(sim, flamesTime)
		}
	case p.is(a, repulse):
		p.brings(sim)
	case p.is(a, stake):
		p.sear(sim, flamesTime)
	case p.is(a, edge):
		p.sear(sim, flamesTime)
		if p.seared != nil {
			p.seared.Activate(sim)
		}
		if classkit.Up(p.lit) && sim.RandomFloat("Lightbringer") >= keepsLight {
			p.UseUp(sim, p.lit)
		}
		p.stops(sim)
	case p.is(a, judgement):
		p.sear(sim, flamesTime)
		p.stops(sim)
	}
}

const (
	// flamesTime is how much longer most spells have Flames of Sin last.
	flamesTime = 3 * time.Second
	// keepsLight is the chance that Purifier's Edge leaves Lightbringer.
	keepsLight = 0.25
)

// with is a strike's damage with the weapon, and that of effect i, which counts apart from the weapon's percent.
func (p *WitchHunter) with(a *coac.Ability, i int) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	weapon, more := p.Weapon(a, false), p.Rolled(a, i)
	return func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
		return weapon(sim, spell, target) + more(sim, spell, target)
	}
}

// flat is the damage of effect i and what the character's stats add, for a strike of either hand.
func (p *WitchHunter) flat(a *coac.Ability, i int) func(*core.Spell) float64 {
	return func(spell *core.Spell) float64 { return a.Value(i) + p.Power(a, i, false, spell) }
}

// registerPommel is Pommel Smash: its mark on each enemy it strikes, twice with Guardbreaker, and Shadowstorm at times.
func (p *WitchHunter) registerPommel(a *coac.Ability) *core.Spell {
	marks := 1
	if p.Has(guardbreaker2) {
		marks++
	}
	return p.Fire(classkit.Strike{A: a, Base: p.Weapon(a, false), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed {
			return
		}
		for i := 0; i < marks; i++ {
			classkit.Stack(sim, p.smashed.Get(hit.Target))
		}
		if !p.stormed && p.storm != nil {
			p.stormed = true
			if p.Rolls(sim, shadowstorm) {
				p.storm.Cast(sim, hit.Target)
			}
		}
	}})
}

const (
	// Purified Bola Throw's charges.
	bolas       = 2
	bolaReturns = 15 * time.Second
)

// registerBola is Bola Throw, or Purified Bola Throw in its place.
func (p *WitchHunter) registerBola(a *coac.Ability) *core.Spell {
	if !p.Has(purifiedTalent) {
		return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 1), Targets: one})
	}
	h := p.Ability(purifiedBola)
	cost := float64(h.ManaCost) / 10
	charges := p.NewCharges(bolas, bolaReturns)
	spell := p.Fire(classkit.Strike{A: h, Cast: a, Base: p.Rolled(h, 1), Targets: one,
		When:   func(*core.Simulation, *core.Unit) bool { return charges.Left() > 0 && p.G.CurrentRage() >= cost },
		Before: func(sim *core.Simulation, _ *core.Unit) { charges.Use(sim); p.G.SpendRage(sim, cost, p.rage) }})
	spell.CD, charges.Spell = charges.Cooldown(p.Kit), spell
	return spell
}

// registerBurrow is Burrow Bolt, whose pull a raid boss shrugs off.
func (p *WitchHunter) registerBurrow(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one})
}

// registerMark is Slayer's Mark: attack power, and crit chance that grows each second.
func (p *WitchHunter) registerMark(a *coac.Ability) *core.Spell {
	long := classkit.Length(a)
	p.marked = p.Gives(p.Buff(mark), classkit.CritChance(p.Value(mark, 0)))
	p.marked.MaxStacks = int32(long / time.Second)
	given := stats.Stats{stats.AttackPower: markAttackPower, stats.RangedAttackPower: markAttackPower}
	p.marked.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { p.G.AddStatsDynamic(sim, given) })
	p.marked.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { p.G.AddStatsDynamic(sim, given.Invert()) })
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.marked.Activate(sim)
		p.marked.SetStacks(sim, 1)
		classkit.Every(sim, time.Second, int(long/time.Second)-1, false, func(sim *core.Simulation) { p.marked.AddStack(sim) })
	})
}

// markAttackPower is what the server has Slayer's Mark give everyone who attacks its target.
const markAttackPower = 150

// registerRegeneration is Dark Regeneration.
func (p *WitchHunter) registerRegeneration(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.restore(sim, a.Value(0))
		p.enrage(sim, a.Value(1)*core.MaxRage/10)
	})
}

const (
	// brandEvery is how often Brand of the Damned looks at its target's health, and brandFalls the share of it under
	// which it goes off.
	brandEvery = 500 * time.Millisecond
	brandFalls = 0.10
)

// registerDamned is Brand of the Damned, which goes off as its target falls below a tenth of its health.
func (p *WitchHunter) registerDamned(a *coac.Ability) *core.Spell {
	h := p.Ability(brandBlast)
	p.blast = p.Free(classkit.Strike{A: h, Targets: one,
		Base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return a.Roll(sim, 0) + p.Power(h, 0, false, spell)
		},
		Mult: func(_ *core.Simulation, target *core.Unit) float64 {
			if unholy(target) {
				return 2
			}
			return 1
		}})
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		if p.profaned != nil {
			p.profaned.Deactivate(sim)
		}
		done := false
		classkit.Every(sim, brandEvery, int(classkit.Length(a)/brandEvery), false, func(sim *core.Simulation) {
			if done || classkit.Above(sim, brandFalls) {
				return
			}
			done = true
			p.blast.Cast(sim, target)
			p.damned.Get(target).Activate(sim)
		})
	})
}

// registerProfane is Brand of the Profane, for the character's own attacks.
func (p *WitchHunter) registerProfane(a *coac.Ability) *core.Spell {
	p.profaned = p.Gives(p.Buff(brandProfane), stats.Stats{stats.MeleeHit: p.Value(brandProfane, 1) * core.MeleeHitRatingPerHitChance})
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.profaned.Activate(sim) })
}

const (
	// Replenishment gives replenishShare percent of the character's mana every replenishEvery.
	replenishEvery = 5 * time.Second
	replenishShare = 5
)

// replenish is Replenishment, which a new one has last its whole time again. A refresh keeps the
// pending tick, and so does one that comes back before that tick: its ticks go on, never twice.
func (p *WitchHunter) replenish(sim *core.Simulation) {
	p.replenished.Activate(sim)
	if p.replenishing {
		return
	}
	p.replenishing = true
	var tick func(*core.Simulation)
	tick = func(sim *core.Simulation) {
		if !p.replenished.IsActive() && p.replenished.ExpiresAt() < sim.CurrentTime {
			p.replenishing = false
			return
		}
		p.restore(sim, replenishShare)
		if p.replenished.IsActive() {
			classkit.After(sim, replenishEvery, tick)
		} else {
			p.replenishing = false
		}
	}
	classkit.After(sim, replenishEvery, tick)
}
