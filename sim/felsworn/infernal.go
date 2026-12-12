package felsworn

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
)

// Infernal: Fel Fireball for Felfury, Ruin to spend it, and Felstrikes that burn.
type infernalist struct {
	// The buffs the next Sargeron Smite, Fel Fireball or Ruin uses up: Archimonde's Fury, Felforged, Cursed Flames and
	// Sculptor of Doom, whose crits sculpt counts.
	archfury *core.Aura
	forging  *core.Aura
	curse    *core.Aura
	doomed   *core.Aura
	sculpt   *core.Aura
	// curseAgain is when Cursed Flames can next come.
	curseAgain time.Duration

	beam    *core.Aura
	shards  *core.Aura
	insight *core.Aura
	shock   core.AuraArray
	argued  core.AuraArray

	burn    *classkit.Periodic
	ruining *classkit.Rolling
	blaze   *classkit.Periodic
	chaos   *classkit.Periodic
	bursts  *core.Spell
	heralds *core.Spell
	fiend   *core.Spell
	// odd is which of each target's ticks of Bane of Chaos came last, as every other brings a burst, and ruins how
	// many Ruins and Felwraths there have been.
	odd   map[*core.Unit]bool
	ruins int
}

func (p *Felsworn) registerInfernal() {
	p.odd = map[*core.Unit]bool{}
	p.OnReset(func() { clear(p.odd); p.ruins, p.curseAgain = 0, 0 })

	if p.Has(furyOfArch) {
		p.archfury = p.Buff(archFury)
		p.archfury.MaxStacks = 0
	}
	if p.Has(felforged) {
		p.forging = p.Buff(forged)
		p.forging.MaxStacks = forgedFireballs
	}
	if p.Has(cursedFlames) {
		p.curse = p.Buff(cursed)
	}
	if p.Has(sculptor) || p.Has(trueBlessing) {
		p.doomed = p.Buff(sculpted)
	}
	if p.Has(sculptor) {
		p.sculpt = p.Buff(sculpting)
		p.sculpt.MaxStacks = sculptorCrits
	}
	if p.Has(intuition) {
		p.insight = p.HarderWith(p.Buff(intuited), classkit.MagicSchools, p.Value(intuited, 0))
	}
	if p.Has(malice) {
		p.shards = p.Gives(p.Buff(fragment), classkit.CritChance(p.Value(fragment, 0)))
	}
	if p.Has(felshock) {
		more := p.Value(shocked, 0) * core.SpellHitRatingPerHitChance
		p.shock = p.Debuffs(shocked, func(_ *core.Unit, aura *core.Aura) {
			aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) { p.G.AddStatDynamic(sim, spellHit, more) })
			aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { p.G.AddStatDynamic(sim, spellHit, -more) })
		})
	}
	if p.Has(curseOfArgus) {
		p.argued = p.Debuffs(argus, nil)
	}
	if p.Has(apprentice) || p.Has(malice) {
		p.burn = p.NewPeriodic(p.Ability(felstrike)).Triggered()
		p.burn.Most = int(p.burn.A.StackAmount)
	}
	if p.Has(ruin) {
		p.ruining = p.NewRolling(ruinBurn, ruinShare)
	}
	if p.Has(felwrath) {
		a := p.Ability(felwrathBurn)
		p.blaze = p.NewPeriodic(a)
		p.blaze.Most = int(a.StackAmount)
		p.blaze.Base = func(_ *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return a.Value(0)/felwrathTicks + p.Power(a, 0, true, spell)
		}
		p.blaze.Triggered()
	}
	if p.Has(herald) {
		p.heralds = p.Copy(heraldHit)
	}
	p.fiend = p.Creature(infernalFiend, 1, core.SpellSchoolPhysical)
}

const (
	// forgedFireballs is how many Fel Fireballs Felforged speeds, and sculptorCrits how many crits bring Sculptor of
	// Doom.
	forgedFireballs = 3
	sculptorCrits   = 3
	// ruinShare is what Ruin burns for again with Inner Demon.
	ruinShare = 0.30
	// infernalFiend is the spell that has the Infernal fight by the character.
	infernalFiend = 572183
)

// afresh has the copy of a hit start again on the target, with nothing of the last one's left.
func afresh(sim *core.Simulation, bleed *classkit.Rolling, target *core.Unit, dealt float64) {
	bleed.End(sim, target)
	bleed.Add(sim, target, dealt)
}

// felburn is a Felstrike, another stack of it.
func (p *Felsworn) felburn(sim *core.Simulation, target *core.Unit) {
	p.burn.ApplyStacks(sim, target, min(p.burn.Most, p.burn.Stacks(target)+1))
}

// registerRuin is Ruin, which burns on with Inner Demon.
func (p *Felsworn) registerRuin(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Before: p.begins(a), Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt > 0 && p.inner() {
			afresh(sim, p.ruining, hit.Target, hit.Dealt)
		}
	}})
}

// registerFelwrath is Felwrath, on the target and those near it. With Inner Demon, five enemies struck burn.
func (p *Felsworn) registerFelwrath(a *coac.Ability) *core.Spell {
	var struck []*core.Unit
	return p.Fire(classkit.Strike{
		A: a, Base: p.Rolled(a, 0), Targets: func() int { return 0 },
		Before: func(*core.Simulation, *core.Unit) {
			p.begin(a)
			struck = struck[:0]
		},
		Each: func(_ *core.Simulation, hit classkit.Blow) {
			if hit.Dealt > 0 {
				struck = append(struck, hit.Target)
			}
		},
		Done: func(sim *core.Simulation, _ *core.Unit) {
			if !p.inner() || len(struck) < felwrathEnemies {
				return
			}
			for _, t := range struck {
				p.blaze.ApplyStacks(sim, t, min(p.blaze.Most, p.blaze.Stacks(t)+1))
			}
		},
	})
}

const felwrathEnemies = 5

// registerChaos is Bane of Chaos. With Inner Demon, every other tick brings a burst.
func (p *Felsworn) registerChaos(a *coac.Ability) *core.Spell {
	h := p.Ability(chaosHit)
	p.bursts = p.Free(classkit.Strike{A: h, Base: p.Rolled(h, 0), Each: func(sim *core.Simulation, hit classkit.Blow) {
		p.worsen(sim, hit.Target, hit.Dealt)
	}})
	p.chaos = p.NewPeriodic(a)
	p.chaos.Crits = a.ID == lastChaos
	p.chaos.OnTick = func(sim *core.Simulation, target *core.Unit) {
		p.odd[target] = !p.odd[target]
		if !p.odd[target] && p.inner() {
			p.bursts.Cast(sim, target)
		}
	}
	return p.Afflict(p.chaos, classkit.Strike{Before: func(sim *core.Simulation, target *core.Unit) {
		p.unbane(sim, target)
		p.odd[target] = false
	}})
}

// lastChaos is the one rank of Bane of Chaos whose ticks can crit.
const lastChaos = 706420

// worsen is what damage of Bane of Chaos brings: Curse of Argus, and Herald of the Legion's half of it to those near.
func (p *Felsworn) worsen(sim *core.Simulation, target *core.Unit, dealt float64) {
	if dealt <= 0 {
		return
	}
	if p.argued != nil {
		classkit.Stack(sim, p.argued.Get(target))
	}
	if p.heralds == nil {
		return
	}
	for _, t := range p.Enemies(target, 1+heraldEnemies)[1:] {
		classkit.CopyHit(sim, p.heralds, t, dealt*heraldShare)
	}
}

const (
	heraldEnemies = 8
	heraldShare   = 0.50
)

// registerInfernalFall is Infernal: the blow as it lands, and the Infernal to fight on.
func (p *Felsworn) registerInfernalFall(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 1), Targets: func() int { return 0 }, Before: p.begins(a),
		Done: func(sim *core.Simulation, target *core.Unit) {
			lasts := infernalTime
			if p.inner() {
				lasts += time.Second
			}
			p.summon(sim, target, lasts)
		}})
}

// infernalTime is how long an Infernal fights, swinging every infernalSwing.
const (
	infernalTime  = 15 * time.Second
	infernalSwing = 2 * time.Second
)

// summon has an Infernal fight the target, with a share of the character's attack and spell power
// (npc_ascension_felsworn_infernal::Scale).
func (p *Felsworn) summon(sim *core.Simulation, target *core.Unit, lasts time.Duration) {
	classkit.Every(sim, infernalSwing, int(lasts/infernalSwing), false, func(sim *core.Simulation) {
		damage := 2*float64(p.G.Level) + 0.10*p.AP() + 0.15*p.Stat(spellPower)
		roll := 0.8 + 0.4*sim.RandomFloat("Infernal")
		classkit.CreatureHit(sim, p.fiend, target, damage*roll+classkit.CreatureAttackPower/14*infernalSwing.Seconds())
	})
}

// ruined is Infernal Ruin: every third Ruin or Felwrath brings an Infernal.
func (p *Felsworn) ruined(sim *core.Simulation) {
	if !p.Has(infernalRuin) {
		return
	}
	if p.ruins++; p.ruins%3 == 0 {
		p.summon(sim, p.G.CurrentTarget, infernalTime)
	}
}

// registerEmbrace is Sargeras Embrace: for 5.5 sec the character channels it, and Fel Fireball and Ruin are free and
// instant. Its damage comes as it ends.
func (p *Felsworn) registerEmbrace(a *coac.Ability) *core.Spell {
	p.beam = p.Buff(a.ID)
	config := p.HitSpell(a)
	config.Cast, config.EnergyCost = p.Utility(a).Cast, p.Utility(a).EnergyCost
	last := p.Free(classkit.Strike{A: a, Base: p.Rolled(a, 1)})
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		p.beam.Activate(sim)
		classkit.After(sim, classkit.Length(a), func(sim *core.Simulation) { last.Cast(sim, target) })
	})
}
