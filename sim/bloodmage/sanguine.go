package bloodmage

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// intellect is the stat an amalgam's attack power counts.
const intellect = stats.Intellect

// sanguine is Sanguine: Thirst, which its spells build up and Vampiric Fang drinks.
type sanguine struct {
	// thirsts is Thirst, and starves Insatiable's toll at its last stack.
	thirsts, starves *core.Aura
	// hastes and crits are Thirst for Blood's two sides.
	hastes, crits *core.Aura
	trans         *core.Aura
	feasts        *core.Spell
	terror        *core.Aura

	parasites, twists core.AuraArray
	soring            core.AuraArray
	curses            *classkit.Periodic
	// cursedFor is Malediction's hold on the next direct spells.
	cursedFor core.AuraArray
	acuities  *core.Aura
	cardiacs  *classkit.Rolling
	grounds   *classkit.Periodic
	agonies   *classkit.Periodic

	// plagues are what Atherann's Anguish has gathered on each target, and blasts what it explodes with.
	plagues map[*core.Unit]float64
	blasts  *core.Spell
}

const (
	mostThirst = 10
	thirstRage = 50
	// starveEvery is how often Insatiable takes its toll.
	starveEvery = 3 * time.Second
	// hasteUpTo is the Thirst up to which Thirst for Blood gives haste, and crits past it.
	hasteUpTo = 5
	// tortureAt is how much Thirst has Torture make Transgression longer, and tortureFor how much.
	tortureAt  = 9
	tortureFor = 5 * time.Second
	// groundAt is how many enemies Cursed Ground needs.
	groundAt = 5
	// gatherShare is the share of the character's damage that Atherann's Anguish gathers.
	gatherShare = 0.30
	// maledictions is how many direct spells Malediction has deal more.
	maledictions = 5
	cravingEvery = 2 * time.Second
	cravingTimes = 6
)

func (p *Bloodmage) registerSanguine() {
	p.plagues = map[*core.Unit]float64{}
	p.OnReset(func() { clear(p.plagues) })
	if p.Has(thirstTalent) {
		p.thirsts = p.Buff(thirst)
		if p.Has(reckless) {
			p.Gives(p.thirsts, classkit.CritChance(p.Value(reckless, 0)))
		}
		p.starves = p.Raised(p.Buff(insatiated), classkit.AllSchools, p.Value(insatiated, 0))
		if p.Has(thirstFor) {
			p.hastes = p.Hasted(p.Buff(sated), classkit.SpeedCasts, p.Value(sated, 0))
			p.crits = p.HarderWith(p.Buff(ravened), classkit.AllSchools, p.Value(ravened, 0))
			p.hastes.Duration, p.crits.Duration = core.NeverExpires, core.NeverExpires
		}
		classkit.PerStack(p.thirsts, p.slakes)
	}
	if p.Has(transTalent) {
		p.trans, p.feasts = p.Buff(transgression), p.Copy(feast)
		if p.Has(crimsonTerror) {
			p.terror = p.GivesNow(p.Buff(terrorPower), func() stats.Stats {
				return stats.Stats{stats.SpellPower: p.Value(terrorPower, 0) / 100 * p.Stat(stats.Spirit)}
			})
		}
	}
	if p.Has(parasites) {
		p.parasites = p.Debuffs(parasited, nil)
	}
	if p.Has(twisted) {
		p.twists = p.Debuffs(twistedMagic, nil)
	}
	if p.Has(soresTalent) {
		p.soring = p.Debuffs(sores, nil)
	}
	if p.Has(malediction) {
		p.curses = p.NewPeriodic(p.Ability(maledicted)).Triggered()
		p.cursedFor = p.Debuffs(malediction, func(_ *core.Unit, aura *core.Aura) {
			aura.MaxStacks, aura.Duration = maledictions, p.Duration(maledicted)
		})
	}
	if p.Has(council) {
		p.acuities = p.Buff(acuity)
	}
	if p.Has(cardiac) {
		p.cardiacs = p.NewRolling(cardiacBleed, cardiacShare)
		p.cardiacs.Resolved = true
	}
	if p.Has(cursedGround) {
		p.grounds = p.NewPeriodic(p.Ability(groundBleed)).Triggered()
	}
	if p.Has(agony) {
		p.agonies = p.NewPeriodic(p.Ability(agonized)).Triggered()
	}
	p.blasts = p.Copy(anguishBlast)
}

// cardiacShare is the share of Valanar's Vengeance that Cardiac Arrest deals again.
const cardiacShare = 0.50

// thirsty is one more Thirst, with its Rage. At the last one the character is Insatiable.
func (p *Bloodmage) thirsty(sim *core.Simulation) {
	if p.thirsts == nil {
		return
	}
	before := classkit.Stacks(p.thirsts)
	classkit.Stack(sim, p.thirsts)
	p.enrage(sim, thirstRage)
	if before < mostThirst && classkit.Stacks(p.thirsts) >= mostThirst {
		p.starve(sim)
	}
}

// starve has Insatiable take its toll every three seconds until Thirst ends.
func (p *Bloodmage) starve(sim *core.Simulation) {
	classkit.After(sim, starveEvery, func(sim *core.Simulation) {
		if classkit.Stacks(p.thirsts) >= mostThirst {
			classkit.Stack(sim, p.starves)
			p.starve(sim)
		}
	})
}

// slakes is what a change of Thirst brings: Thirst for Blood's side, and the end of Insatiable with it.
func (p *Bloodmage) slakes(sim *core.Simulation, stacks float64) {
	if stacks == 0 && p.starves.IsActive() {
		p.starves.Deactivate(sim)
	}
	if p.hastes == nil {
		return
	}
	for aura, on := range map[*core.Aura]bool{p.hastes: stacks > 0 && stacks <= hasteUpTo, p.crits: stacks > hasteUpTo} {
		if on && !aura.IsActive() {
			aura.Activate(sim)
		} else if !on && aura.IsActive() {
			aura.Deactivate(sim)
		}
	}
}

// thirstier is what Thirst, Bloodsores and Malediction multiply a direct spell by.
func (p *Bloodmage) thirstier(a *coac.Ability, target *core.Unit) float64 {
	mult, stacks := 1.0, classkit.Stacks(p.thirsts)
	switch {
	case p.is(a, valanar, keleseth):
		mult *= 1 + p.Value(thirst, 1)/100*stacks
		mult *= 1 + p.Value(acuity, 0)/100*classkit.Stacks(p.acuities)
	case p.is(a, moonBlast, ruptureHit):
		mult *= 1 + p.Value(thirst, 2)/100*stacks
		if p.soring != nil {
			mult *= 1 + p.Value(sores, 0)/100*classkit.Stacks(p.soring.Get(target))
		}
	case p.is(a, fang):
		mult *= 1 + p.Value(fangScale, 2)/100*stacks
	}
	if p.maledicts(a) && classkit.On(p.cursedFor, target) {
		mult *= 1 + p.Value(maledicted, 0)/100
	}
	return mult
}

// maledicts says whether the spell is one that Malediction has deal more.
func (p *Bloodmage) maledicts(a *coac.Ability) bool {
	return p.is(a, valanar, moonBlast, bloodbolt, fang, ruptureHit)
}

// consumesSores has a hit use the target's Bloodsores up, unless Blood Lord keeps them.
func (p *Bloodmage) consumesSores(sim *core.Simulation, hit classkit.Blow) {
	if !hit.Landed || !classkit.On(p.soring, hit.Target) {
		return
	}
	if id := p.Rank(bloodLord2, bloodLord1); id != 0 && sim.RandomFloat("Blood Lord") < -p.Value(id, 0)/100 {
		return
	}
	p.soring.Get(hit.Target).Deactivate(sim)
}

// gathers is the share of the character's damage to the target that its plagues store.
func (p *Bloodmage) gathers(target *core.Unit, dealt float64) {
	if stored, ok := p.plagues[target]; ok {
		p.plagues[target] = stored + dealt*gatherShare
	}
	if stored, ok := p.infusions[target]; ok {
		p.infusions[target] = stored + dealt*infuseShare
	}
}

// registerFang is Vampiric Fang, which drinks the Thirst.
func (p *Bloodmage) registerFang(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed || p.thirsts == nil {
			return
		}
		if p.Has(torture) && classkit.Stacks(p.thirsts) >= tortureAt && classkit.Up(p.trans) {
			for _, aura := range []*core.Aura{p.trans, p.terror} {
				classkit.Lengthen(sim, aura, tortureFor, 0)
			}
		}
		p.thirsts.Deactivate(sim)
	}})
}

// registerTransgression is Transgression: a fifth of every direct spell again, and spell power with Crimson Terror.
func (p *Bloodmage) registerTransgression(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		p.trans.Activate(sim)
		if p.terror != nil {
			p.terror.Duration = p.trans.Duration
			p.terror.Activate(sim)
		}
	})
}

// registerValanar is Valanar's Vengeance, part of which goes on with Cardiac Arrest.
func (p *Bloodmage) registerValanar(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.cardiacs.Add(sim, hit.Target, hit.Dealt)
		p.assembled(sim, hit)
	}})
}

// registerKeleseth is Keleseth's Calamity, on every enemy in its area.
func (p *Bloodmage) registerKeleseth(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: all, Each: p.assembled})
}

// assembled is what The Council Assembled takes off Malediction's cooldown for a hit.
func (p *Bloodmage) assembled(sim *core.Simulation, hit classkit.Blow) {
	if hit.Landed && p.Has(council) {
		p.sooner(sim, malediction, p.Cut(councilCut, 0))
	}
}

// registerMalediction is Malediction: its damage over time, and more from the next five direct spells.
func (p *Bloodmage) registerMalediction(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.curses.Apply(sim, target)
		aura := p.cursedFor.Get(target)
		aura.Activate(sim)
		aura.SetStacks(sim, maledictions)
	})
}

// registerAnguish is Atherann's Anguish: for ten seconds it gathers what the character deals, then explodes for that.
func (p *Bloodmage) registerAnguish(a *coac.Ability) *core.Spell {
	long := classkit.Length(a)
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		for _, enemy := range p.Enemies(target, a.MaxAffectedTargets) {
			enemy := enemy
			p.plagues[enemy] = 0
			classkit.After(sim, long, func(sim *core.Simulation) {
				stored := p.plagues[enemy]
				delete(p.plagues, enemy)
				classkit.CopyHit(sim, p.blasts, enemy, stored)
				if p.agonies != nil && stored > 0 {
					p.agonies.Apply(sim, enemy)
				}
			})
		}
	})
}

// registerCraving is Blood Craving, for a share of the Rage that's missing every two seconds.
func (p *Bloodmage) registerCraving(a *coac.Ability) *core.Spell {
	buff := p.Buff(a.ID)
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) {
		buff.Activate(sim)
		classkit.Every(sim, cravingEvery, cravingTimes, false, func(sim *core.Simulation) {
			p.enrage(sim, (mostRage-10*p.G.CurrentRage())*p.Value(cravingRage, 1)/100)
		})
	})
}

// registerRite is Sacrificial Rite, for its haste.
func (p *Bloodmage) registerRite(a *coac.Ability) *core.Spell {
	buff := p.Hasted(p.Buff(a.ID), classkit.SpeedAll, a.Value(0))
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { buff.Activate(sim) })
}

// sated is what Sanguine's talents make of a cast, and the buffs it used up.
func (p *Bloodmage) sated(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	if p.is(a, valanar, keleseth) && classkit.Up(p.acuities) {
		p.acuities.Deactivate(sim)
	}
	if p.maledicts(a) && classkit.On(p.cursedFor, target) {
		p.cursedFor.Get(target).RemoveStack(sim)
	}
}
