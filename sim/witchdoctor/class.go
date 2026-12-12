package witchdoctor

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// The spells every Witch Doctor has, and what its casts and hits bring whatever its spec. Each is registered when the
// character has it, so the generic player leaves it alone; its other spells stay the generic player's.
type class struct {
	hexed *classkit.Periodic
	// grown is Growing Malice on each target, which each tick of Hex of Malice makes the next ones stronger by.
	grown  core.AuraArray
	free   *core.Aura
	veiled *core.Aura
	warded *core.Aura
	// tick is whether the blow being dealt is a tick of damage over time.
	tick bool
	// had is how many Spirits the character had as the cast being made began.
	had float64
}

func (p *WitchDoctor) registerClass() {
	p.BeforeCast = func(*core.Simulation, *core.Unit, *coac.Ability) { p.had = p.count() }
	if p.Has(mojoMadness) {
		p.free = p.Buff(mojoFree)
	}
	p.grown = p.Debuffs(growth, nil)
	p.veiled = p.Raised(p.Buff(veil), classkit.AllSchools, p.Value(veil, 0))
	if p.Has(warden) {
		p.warded = p.BuffNamed("Spirit Warden", wardened)
		for _, stat := range wardenStats {
			p.Grows(p.warded, stat, p.Value(wardened, 0))
		}
	}
}

// builders are how each spell is registered, by its first rank.
func (p *WitchDoctor) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		wrath:         p.registerWrath,
		hex:           p.registerHex,
		shadowflare:   p.registerShadowflare,
		veil:          p.registerVeil,
		mimic:         p.registerMimic,
		serpentWard:   p.registerWard,
		mirage:        p.registerMirage,
		shadowstalker: p.registerShadowstalker,
		golem:         p.registerGolem,
		spiritIdol:    p.registerIdol,

		juju:       p.registerJuju,
		hexfire:    p.registerHexfire,
		puppets:    p.registerPuppets,
		voice:      p.registerVoice,
		marionette: p.registerMarionette,
		grasp:      p.registerGrasp,

		reclamation: p.registerReclamation,
		glaive:      p.registerGlaive,
		eclipse:     p.registerEclipse,
		avatar:      p.registerAvatar,
		frenzied:    p.registerFrenzied,
		sseratus:    p.registerSseratus,

		// These heal, guard, carry or hinder, and nothing of theirs is measured.
		500957: p.Nothing, 504840: p.Nothing, 504759: p.Nothing, 505339: p.Nothing, 506634: p.Nothing, 506635: p.Nothing,
		507082: p.Nothing, 507084: p.Nothing, 674303: p.Nothing, 801678: p.Nothing, 706542: p.Nothing, 804226: p.Nothing,
		602220: p.Nothing, 500952: p.Nothing, 504465: p.Nothing, 500947: p.Nothing, 802719: p.Nothing, 804049: p.Nothing,
		801925: p.Nothing, 802065: p.Nothing, 803325: p.Nothing, 803678: p.Nothing, 806285: p.Nothing, 806240: p.Nothing,
		807743: p.Nothing, 681007: p.Nothing, 801670: p.Nothing, 801696: p.Nothing, 801661: p.Nothing,
		802710: p.Nothing, 500950: p.Nothing, 801660: p.Nothing, 801662: p.Nothing, 801663: p.Nothing, 801664: p.Nothing,
		500472: p.Nothing, 705850: p.Nothing, 705851: p.Nothing, 705864: p.Nothing, 705870: p.Nothing, 500962: p.Nothing,
		706369: p.Nothing, 804684: p.Nothing, 801689: p.Nothing, 503750: p.Nothing, 807908: p.Nothing,
		583092: p.Nothing, 801796: p.Nothing, 572747: p.Nothing, 807050: p.Nothing, 807070: p.Nothing,

		// The Wujus last half an hour: the one switched on in the planner stays on.
		560294: p.Nothing, 707671: p.Nothing, 712458: p.Nothing, 680872: p.Nothing, 578344: p.Nothing, 800195: p.Nothing,
	}
}

// costShare is what the buffs on the character, and what a button has become, leave of a spell's mana.
func (p *WitchDoctor) costShare(a *coac.Ability) float64 {
	if classkit.Up(p.free) {
		return 0
	}
	left := 1.0
	if id := p.Rank(wizened2, wizened1); id != 0 {
		left += p.Value(id, 1) / 100
	}
	other := 0
	switch {
	case p.is(a, wrath) && p.Has(arrowTalent):
		other = arrow
	case p.is(a, wrath) && classkit.Up(p.hexfiring):
		other = hexfireWrath
	case p.is(a, hex) && classkit.Up(p.umbraling):
		other = umbral
	case p.is(a, reclamation) && p.volleys():
		other = volley
	default:
		return left
	}
	return left * float64(p.Spells.Spell(other).ManaCostPercentage) / float64(a.ManaCostPercentage)
}

// modify is what a button has become makes of its cast time and global cooldown.
func (p *WitchDoctor) modify(a *coac.Ability, cast *core.Cast) {
	switch {
	case p.is(a, wrath) && p.Has(arrowTalent):
		cast.CastTime = 0
	case p.is(a, wrath) && classkit.Up(p.hexfiring):
		cast.CastTime = p.Ability(hexfireWrath).CastTime()
	case p.is(a, hex) && classkit.Up(p.umbraling):
		cast.GCD = 0
	}
}

// moreDamage is what the target's debuffs and the buffs on the character multiply the damage of one of the class's
// spells by (witch_doctor_casts::OnSpellCalculatedTarget, and the auras' own).
func (p *WitchDoctor) moreDamage(_ *core.Simulation, a *coac.Ability, target *core.Unit, _ bool) float64 {
	mult := 1.0
	switch {
	case p.is(a, hex):
		mult *= 1 + p.Value(growth, 0)/100*classkit.Stacks(p.grown.Get(target))
	case p.is(a, juju, wrath, hexfire, hexfireWrath, arrow):
		if id := p.Rank(ritual2, ritual1); id != 0 && p.hexed.Up(target) {
			mult *= 1 + p.Value(id, 0)/100
		}
		if classkit.Up(p.possessed) && p.is(a, juju, wrath, hexfireWrath) {
			mult *= 1 + p.Value(transformed, 0)/100
		}
		if p.is(a, arrow) {
			mult *= 1 + p.fed()
			mult *= p.starving()
		}
	case p.is(a, flareHit):
		if p.Has(darkEffigy) && p.strung(target) {
			mult *= effigyFlare
		}
		if p.Seen(p.lethal) {
			mult *= 1 + p.Value(dambalaReady, 0)/100
		}
	case p.is(a, eclipseHit, glaive):
		if p.is(a, eclipseHit) {
			mult *= 1 + p.fed()
		}
		mult *= p.truly
	case p.is(a, volley):
		if p.Has(gift) {
			mult *= 1 + giftEach*p.count()
		}
	}
	return mult
}

const (
	// effigyFlare is what Dark Effigy multiplies Shadowflare by on a target with Puppeteer's Threads.
	effigyFlare = 1.50
	// giftEach is what each Spirit adds to Spirit Volley with Bwonsamdi's Gift, as a share.
	giftEach = 0.02
)

// fed is what Soul Feeder adds for the character's Spirits, as a share.
func (p *WitchDoctor) fed() float64 {
	if !p.Has(soulFeeder) {
		return 0
	}
	return p.Value(soulFeeder, 1) / 100 * p.count()
}

// moreCrit is the crit chance, in percent, that the moment and the target give a spell.
func (p *WitchDoctor) moreCrit(_ *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	crit := 0.0
	if a.DmgClass == coac.DmgClassMagic && classkit.On(p.hollows, target) {
		crit += p.Value(hollowed, 0)
	}
	switch {
	case p.is(a, juju) && p.Has(jujuSpirits):
		crit += p.Value(jujuSpirits, 0) * p.count()
	case p.is(a, glaive) && p.Seen(p.paid):
		crit += 100
	}
	if classkit.Up(p.possessed) && p.is(a, juju, wrath, hexfireWrath) {
		crit += 100
	}
	return crit
}

// afterCast is what a cast of the character's brings once its hits are dealt, and the buffs it used up
// (witch_doctor_casts::OnSpellCast).
func (p *WitchDoctor) afterCast(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	p.hunted(sim, target, a)
	switch {
	case p.is(a, hexfire):
		p.Give(sim, p.hexfiring)
	case p.is(a, juju):
		if p.Has(unleashed) {
			p.sooner(sim, puppets, p.Cut(unleashedCut, 0))
		}
		if p.UseUp(sim, p.overflows) {
			p.sooner(sim, juju, p.Cut(overflowed, 1))
		}
	}
	p.UseUp(sim, p.free)
}

// registerHex is Hex of Malice, whose ticks crit, or Umbral Glaive while its button is that.
func (p *WitchDoctor) registerHex(a *coac.Ability) *core.Spell {
	p.hexed = p.NewPeriodic(a)
	p.hexed.Crits = true
	p.hexed.OnEnd = func(sim *core.Simulation, target *core.Unit) { p.grown.Get(target).Deactivate(sim) }
	button := p.Afflict(p.hexed, classkit.Strike{Base: p.Rolled(a, 1), Targets: func() int { return 1 }})
	p.turns(button, func() bool { return classkit.Up(p.umbraling) }, p.registerUmbral())
	return button
}

// turns has the button's cast be the other spell's while when holds.
func (p *WitchDoctor) turns(button *core.Spell, when func() bool, other *core.Spell) {
	if other == nil {
		return
	}
	plain := button.ApplyEffects
	button.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if when() {
			classkit.Becomes(sim, target, button, other)
			return
		}
		plain(sim, target, spell)
	}
}

// registerWrath is Malefic Wrath, or what a talent has its button be: Malefic Arrow, or Hexfire Wrath after Hexfire.
func (p *WitchDoctor) registerWrath(a *coac.Ability) *core.Spell {
	if p.Has(arrowTalent) {
		return p.registerArrow(a)
	}
	button := p.Fire(p.echoed(classkit.Strike{A: a, Base: p.Rolled(a, 0)}))
	p.turns(button, func() bool { return classkit.Up(p.hexfiring) }, p.registerHexfireWrath())
	return button
}

// echoed has the Mimic Wards cast the strike after the character.
func (p *WitchDoctor) echoed(s classkit.Strike) classkit.Strike {
	p.mirrored(s.A)
	done := s.Done
	s.Done = func(sim *core.Simulation, target *core.Unit) {
		if done != nil {
			done(sim, target)
		}
		n := 1
		if s.Targets != nil {
			n = s.Targets()
		}
		p.mirror(sim, target, s.A, s.Base, n)
	}
	return s
}

// registerShadowflare is Shadowflare, on every enemy near its target.
func (p *WitchDoctor) registerShadowflare(a *coac.Ability) *core.Spell {
	var struck []*core.Unit
	return p.Fire(classkit.Strike{A: p.Ability(flareHit), Cast: a, Base: p.Rolled(a, 0), Targets: func() int { return 0 },
		Before: func(*core.Simulation, *core.Unit) { struck = struck[:0] },
		Each: func(sim *core.Simulation, hit classkit.Blow) {
			p.hollowing(sim, hit)
			if hit.Dealt > 0 {
				struck = append(struck, hit.Target)
			}
		},
		Done: func(sim *core.Simulation, _ *core.Unit) {
			p.UseUp(sim, p.lethal)
			if p.Has(incantation) && len(struck) >= incantationEnemies {
				for _, enemy := range struck {
					p.hexed.Apply(sim, enemy)
				}
			}
		}})
}

// incantationEnemies is how many enemies Shadowflare has to strike for Dark Loa's Incantation to curse them.
const incantationEnemies = 3

// registerVeil is Veil of Darkness: more damage to the target, and some every 1.5 sec.
func (p *WitchDoctor) registerVeil(a *coac.Ability) *core.Spell {
	h := p.Ability(veilHit)
	dark := p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Targets: func() int { return 1 }})
	every := time.Duration(a.Effect(1).Amplitude) * time.Millisecond
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.veiled.Activate(sim)
		classkit.Every(sim, every, int(classkit.Length(a)/every), false, func(sim *core.Simulation) { dark.Cast(sim, target) })
	})
}

// mirageSpirits is how many Spirits Mirage brings.
const mirageSpirits = 5

// registerMirage is Mirage, for its Spirits. The character's next attack ends it.
func (p *WitchDoctor) registerMirage(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.mirages.Activate(sim)
		for i := 0; i < mirageSpirits; i++ {
			p.collect(sim)
		}
	})
}

// registerGolem is War Golem, for the haste that Malicious Golems gives.
func (p *WitchDoctor) registerGolem(a *coac.Ability) *core.Spell {
	if !p.Has(golems) {
		return p.Nothing(a)
	}
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.vigil.Activate(sim) })
}

// registerIdol is Spirit Idol: mana every 3 sec for the time it stands, and Spirit Warden.
func (p *WitchDoctor) registerIdol(a *coac.Ability) *core.Spell {
	tick := p.Ability(idolMana)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		if p.warded != nil {
			p.warded.Activate(sim)
		}
		classkit.Every(sim, idolEvery, int(classkit.Length(a)/idolEvery), false, func(sim *core.Simulation) {
			p.restore(sim, p.G.MaxMana()*tick.Value(0)/100)
		})
	})
}

// idolEvery is how often Spirit Idol gives its mana.
const idolEvery = 3 * time.Second
