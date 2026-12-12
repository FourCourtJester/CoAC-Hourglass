package ranger

import (
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// Farstrider: the falconer. Horns, poisons and War Falcons that fight beside the Ranger
// (AscensionRangerFalconstrike.cpp, AscensionRangerSecondary.cpp, AscensionRangerTalents.cpp).
type farstrider struct {
	horns    map[int]*core.Aura
	hornCast []*core.Spell
	hornOf   *core.ResourceMetrics

	counter, ready *core.Aura
	falcon         *coac.Ability
	falconHit      *core.Spell
	// falconCost is Falconstrike's Focus as a share of Quick Shot's, whose button casts it, and
	// falconAgain when it's ready again.
	falconCost  float64
	falconAgain time.Duration

	// Highlander's count of the Dream Flowers, and the free Falconstrike that three of them give.
	flowers, freeFalcon *core.Aura
	flowerAgain         time.Duration
	plumes              *core.Aura
	threaded            *core.Aura
	flare               *core.Spell

	beak, peck   *core.Spell
	birds        int
	coordination *core.Aura
}

// How long the Ranger's birds stay, before Falcon Charmer, and how often each strikes.
const (
	falconTime     = 6 * time.Second
	dragonhawkTime = 15 * time.Second
	birdSwing      = 2 * time.Second
)

// A War Falcon's or Dragonhawk's strike at level 60: the weapon damage of a level 60 creature, up to half
// as much again, and 2 sec of its attack power (creature_classlevelstats, ranger_wingman_companions).
const (
	birdDamage      = 33.9625
	birdAttackPower = 252.0
	birdCrit        = 0.05
)

func (r *Ranger) registerFarstrider() {
	r.horns = map[int]*core.Aura{}
	if r.has(falconstrikeTalent) {
		r.registerFalconstrike()
	}
	r.registerReach()
	if r.has(highlander) {
		r.flowers = r.buff("Highlander", highlanderStacks)
		r.freeFalcon = r.buff("Highlander ready", highlanderReady)
	}
	if r.has(plumesOfWar) {
		r.plumes = r.buff("Plumes of War", plumesBuff)
	}
	if r.has(threadTheNeedle) {
		r.threaded = r.g.RegisterAura(core.Aura{Label: "Thread The Needle", ActionID: core.ActionID{SpellID: threadedBuff}, Duration: r.duration(threadedBuff), MaxStacks: 3})
	}
	if r.has(queldoreiTalent) {
		p := r.newPeriodic(r.ability(queldoreiPoison), 0)
		p.poisons = true
		r.quelPoison = p.triggered()
	}
	if r.has(falconstrikeTalent) || r.has(falconsCall) || r.has(falconsAid) || r.has(phoenixPlumes) || r.has(dragonhawkTamer) {
		r.registerBirds()
	}
}

func (r *Ranger) resetFarstrider() { r.birds, r.falconAgain, r.flowerAgain = 0, 0, 0 }

// registerReach is Windrunner's Reach's crit chance against the undead, beasts and dragonkin.
func (r *Ranger) registerReach() {
	id := r.rank(windrunnersReach2, windrunnersReach1)
	if id == 0 {
		return
	}
	for _, t := range r.g.Env.Encounter.TargetUnits {
		if hunted(t) || t.MobType == proto.MobType_MobTypeUndead {
			t.PseudoStats.BonusCritRatingTaken += r.value(id, 1) * core.CritRatingPerCritChance
		}
	}
}

// critFlower is Dream Flowers: a crit has one grow, at most once a second. A flower only heals, but
// Highlander counts them.
func (r *Ranger) critFlower(sim *core.Simulation) {
	if r.flowers != nil && sim.CurrentTime >= r.flowerAgain && r.has(dreamFlowers) {
		r.flowerAgain = sim.CurrentTime + time.Second
		r.flower(sim)
	}
}

// heraldFlower is Forest Herald: Toxic Dart and what spends Advantage have one grow now and then.
func (r *Ranger) heraldFlower(sim *core.Simulation) {
	if r.flowers != nil && r.has(forestHerald) && sim.Proc(r.chance(forestHerald), "Forest Herald") {
		r.flower(sim)
	}
}

// flower is a green Dream Flower, for Highlander: the third makes the next Falconstrike free.
func (r *Ranger) flower(sim *core.Simulation) {
	stack(sim, r.flowers)
	if r.flowers.GetStacks() >= r.flowers.MaxStacks {
		r.flowers.Deactivate(sim)
		r.freeFalcon.Activate(sim)
	}
}

// registerBirds is what a bird beside the Ranger deals. It's a creature of its own: it takes none of the
// Ranger's attack power, damage or crit chance, and what it deals brings nothing of the Ranger's but
// Coordination and Pecking.
func (r *Ranger) registerBirds() {
	strike := func(id int, tag int32, base func(*core.Simulation) float64) *core.Spell {
		return r.g.RegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: int32(id), Tag: tag},
			SpellSchool:      core.SpellSchoolPhysical,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagIgnoreAttackerModifiers | core.SpellFlagNoOnDamageDealt | core.SpellFlagNoOnCastComplete | core.SpellFlagMeleeMetrics,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			CritMultiplier:   2,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				spell.CalcAndDealDamage(sim, target, base(sim), birdOutcome)
			},
		})
	}
	r.beak = strike(falconsCall, 1, func(sim *core.Simulation) float64 {
		return birdDamage*sim.Roll(1, 1.5) + birdAttackPower/14*birdSwing.Seconds()
	})
	if r.has(peckingTalent) {
		r.peck = strike(pecking, 0, func(*core.Simulation) float64 { return r.value(pecking, 0) })
	}
	if r.has(coordinationTalent) {
		r.coordination = r.g.RegisterAura(core.Aura{
			Label: "Coordination", ActionID: core.ActionID{SpellID: coordinationBuff}, Duration: r.duration(coordinationBuff), MaxStacks: 10,
			OnStacksChange: func(_ *core.Aura, sim *core.Simulation, from, to int32) {
				r.g.AddStatsDynamic(sim, critChance(float64(to-from)))
			},
		})
	}
}

// birdOutcome is a level 60 creature's roll against a raid boss from behind: 8% to miss, 6.5% dodged and
// its own 5% to crit.
func birdOutcome(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
	switch roll := sim.RandomFloat("Bird"); {
	case roll < 0.08+0.065:
		result.Outcome = core.OutcomeMiss
		result.Damage = 0
	case roll < 0.08+0.065+birdCrit:
		result.Outcome = core.OutcomeCrit
		result.Damage *= 2
	default:
		result.Outcome = core.OutcomeHit
	}
}

// summon brings a War Falcon for that long. Falcon Charmer has it stay longer.
func (r *Ranger) summon(sim *core.Simulation, d time.Duration) {
	if r.has(falconCharmer) {
		d += time.Duration(r.value(falconCharmer, 0)) * time.Millisecond
	}
	r.bird(sim, d)
}

// bird has one of the Ranger's birds fight for that long, from one swing after it comes.
func (r *Ranger) bird(sim *core.Simulation, d time.Duration) {
	if r.beak == nil {
		return
	}
	r.flock(1)
	scheduled(sim, d, func(*core.Simulation) { r.flock(-1) })
	core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: birdSwing, NumTicks: int(d / birdSwing), OnAction: func(sim *core.Simulation) {
		target := r.g.CurrentTarget
		before := r.beak.SpellMetrics[target.UnitIndex].TotalDamage
		r.beak.Cast(sim, target)
		if r.beak.SpellMetrics[target.UnitIndex].TotalDamage == before {
			return
		}
		if r.coordination != nil {
			stack(sim, r.coordination)
		}
		if r.peck != nil && sim.Proc(r.chance(peckingTalent), "Pecking") {
			for _, t := range r.enemies(target, peckTargets) {
				r.peck.Cast(sim, t)
			}
		}
	}})
}

// peckTargets is how many enemies Pecking hits.
const peckTargets = 3

// flock counts the birds that are out. Guidance has the character deal 1% more Physical and Nature damage
// for each.
func (r *Ranger) flock(n int) {
	before := r.birds
	r.birds += n
	if r.has(guidance) {
		mult := (1 + float64(r.birds)/100) / (1 + float64(before)/100)
		dealt := &r.g.PseudoStats.SchoolDamageDealtMultiplier
		dealt[stats.SchoolIndexPhysical] *= mult
		dealt[stats.SchoolIndexNature] *= mult
	}
}

// falconstrikes are Falconstrike's ranks, which no table of the data's links.
var falconstrikes = []int{806345, 806437, 806438, 806439, 806440, 806441, 806442, 806443}

func isFalconstrike(a *coac.Ability) bool { return slices.Contains(falconstrikes, a.ID) }

// falconstrikeRank is the highest rank of the character's level.
func (r *Ranger) falconstrikeRank() int {
	best := falconstrikes[0]
	for _, id := range falconstrikes {
		if r.spells.Spell(id).SpellLevel <= r.g.Coac.Level {
			best = id
		}
	}
	return best
}

// registerFalconstrike is Falconstrike, which Quick Shot's button casts after five Quick Shots or a Horn.
func (r *Ranger) registerFalconstrike() {
	a := r.ability(r.falconstrikeRank())
	r.falcon = a
	r.counter = r.g.RegisterAura(core.Aura{Label: "Falconstrike counter", ActionID: core.ActionID{SpellID: falconstrikeCounter}, Duration: r.duration(falconstrikeCounter), MaxStacks: quickShotsToFalcons})
	r.ready = r.g.RegisterAura(core.Aura{Label: "Falconstrike ready", ActionID: core.ActionID{SpellID: falconstrikeReady}, Duration: r.duration(falconstrikeCounter)})
	r.falconHit = r.free(shot{
		a:     a,
		gains: 1,
		base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
			return (r.bow(sim, spell, t) + a.Value(0)) * falconstrikeWeapon
		},
		mult: func(*core.Simulation, *core.Unit) float64 {
			if !up(r.plumes) {
				return 1
			}
			return 1 + r.value(plumesBuff, 0)/100*float64(r.plumes.GetStacks())
		},
		each: func(sim *core.Simulation, t *core.Unit, crit bool, dealt float64) {
			r.abilityHit(sim, nil, a, t, crit, dealt)
			r.summon(sim, falconTime)
			if !crit {
				return
			}
			if r.plumes != nil {
				stack(sim, r.plumes)
			}
			if r.has(forestFighter) {
				r.summon(sim, falconTime)
			}
		},
	})
}

const (
	quickShotsToFalcons = 5
	// falconstrikeWeapon is Falconstrike's share of the weapon's damage. The data has the spell's flat
	// damage there, which the server puts right (ApplyFalconstrikeWeaponContract).
	falconstrikeWeapon = 1.21
)

// orFalconstrike has Quick Shot's button cast Falconstrike when it's ready.
func (r *Ranger) orFalconstrike(config *core.SpellConfig) {
	if r.falconHit == nil {
		return
	}
	a := r.falcon
	cooldown := time.Duration(a.RecoveryTime) * time.Millisecond
	r.falconCost = a.Energy() / config.EnergyCost.Cost
	// It takes the button's place, so while it cools down there's no Quick Shot either.
	free := config.ExtraCastCondition
	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool {
		return (!up(r.ready) || sim.CurrentTime >= r.falconAgain) && free(sim, target)
	}
	quick := config.ApplyEffects
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if !up(r.ready) {
			quick(sim, target, spell)
			return
		}
		r.ready.Deactivate(sim)
		if up(r.freeFalcon) {
			r.freeFalcon.Deactivate(sim)
		}
		r.falconAgain = sim.CurrentTime + cooldown
		r.gainAdvantage(sim, 1)
		r.falconHit.Cast(sim, target)
		r.leaveElude(sim)
	}
}

// countQuickShot counts a Quick Shot towards Falconstrike.
func (r *Ranger) countQuickShot(sim *core.Simulation) {
	if r.counter == nil || up(r.ready) {
		return
	}
	stack(sim, r.counter)
	if r.counter.GetStacks() >= quickShotsToFalcons {
		r.counter.Deactivate(sim)
		r.ready.Activate(sim)
	}
}

// farstriderHit is what a hit of a spell the character cast brings for Farstrider.
func (r *Ranger) farstriderHit(sim *core.Simulation, a *coac.Ability, t *core.Unit, crit bool) {
	first := r.spells.FirstRank(a.ID)
	if crit && r.threaded != nil && (first == quickShot || isFalconstrike(a)) {
		stack(sim, r.threaded)
	}
	if r.quelPoison != nil && (first == woodlandArrow || first == emeraldArrow) {
		r.quelPoison.spell.Cast(sim, t)
	}
}

// threadCast is what Thread The Needle takes off the cast time of a spell that spends Advantage.
func (r *Ranger) threadCast(config *core.SpellConfig) {
	config.Cast.ModifyCast = func(_ *core.Simulation, _ *core.Spell, cast *core.Cast) {
		if up(r.threaded) {
			share := r.value(threadedBuff, 0) / 100 * float64(r.threaded.GetStacks())
			cast.CastTime = time.Duration(float64(cast.CastTime) * max(0, 1+share))
		}
	}
}

// registerHorn is one of the Horns, Perseverance's cheaper spells (costShare) or Endurance's protection, which
// also gives Focus every second. It readies Falconstrike and calls a Dragonhawk.
func (r *Ranger) registerHorn(a *coac.Ability) *core.Spell {
	first := r.spells.FirstRank(a.ID)
	if r.hornOf == nil {
		r.hornOf = r.g.NewEnergyMetrics(core.ActionID{SpellID: hornOfPerseverance})
	}
	aura := r.buff(a.SpellName, a.ID)
	r.horns[first] = aura
	config := r.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		aura.Activate(sim)
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: time.Second, NumTicks: int(aura.Duration / time.Second), OnAction: func(sim *core.Simulation) {
			r.gainFocus(sim, hornFocus, r.hornOf)
		}})
		if r.ready != nil {
			r.counter.Deactivate(sim)
			r.ready.Activate(sim)
		}
		if r.has(dragonhawkTamer) {
			r.bird(sim, dragonhawkTime)
		}
	}
	spell := r.g.RegisterSpell(config)
	r.hornCast = append(r.hornCast, spell)
	return spell
}

// hornFocus is the Focus a Horn gives each second.
const hornFocus = 3.0

// registerWoodlandArrow is Woodland Arrow, which brings the Horns back sooner, by more for each
// Advantage.
func (r *Ranger) registerWoodlandArrow(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(0, false)
	return r.fire(shot{
		a:    a,
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*r.rap() },
		each: func(sim *core.Simulation, _ *core.Unit, _ bool, _ float64) {
			by := time.Duration(1+r.spent()) * 2 * time.Second
			for _, horn := range r.hornCast {
				cooldowns(sim, horn, func(left time.Duration) time.Duration { return left - by })
			}
		},
		cast: r.threadCast,
	})
}

// registerEmeraldArrow is Emerald Arrow: a hit, and a flare that burns the enemies in it every 2 sec, once
// for each Advantage.
func (r *Ranger) registerEmeraldArrow(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(0, false)
	f := r.ability(enchantedFlare)
	_, flareAP := f.Coefficients(0, true)
	every := time.Duration(f.Mods.Apply(coac.SpellModActivationTime, float64(f.Effect(0).Amplitude))) * time.Millisecond
	config := triggered(r.hitSpell(f))
	config.DamageMultiplier = f.DamageMultiplier(true)
	r.flare = r.g.RegisterSpell(config)
	return r.fire(shot{
		a:    a,
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*r.rap() },
		each: func(sim *core.Simulation, target *core.Unit, _ bool, _ float64) {
			lasts := time.Duration(r.spent()) * 2 * time.Second
			tick := f.Value(0) + flareAP*r.rap()
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: every, NumTicks: max(1, int(lasts/every)), OnAction: func(sim *core.Simulation) {
				for _, t := range r.enemies(target, 0) {
					r.flare.SpellMetrics[t.UnitIndex].Casts++
					r.flare.CalcAndDealPeriodicDamage(sim, t, tick, r.flare.OutcomeMagicHit)
				}
			}})
		},
		cast: r.threadCast,
	})
}

// registerFalconsCall is Falcon's Call: a War Falcon for each enemy, up to eight.
func (r *Ranger) registerFalconsCall(a *coac.Ability) *core.Spell {
	const most = 8
	config := r.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		for range r.enemies(target, most) {
			r.summon(sim, length(a))
		}
	}
	return r.focusSpell(config, a)
}

// registerWhipvine is Whipvine Arrow, on one more enemy for each Advantage. Raid bosses can't be rooted.
func (r *Ranger) registerWhipvine(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(1, false)
	return r.fire(shot{
		a:       a,
		targets: func() int { return 1 + int(r.spent()) },
		base:    func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 1) + ap*r.rap() },
		cast:    r.threadCast,
	})
}

// registerThalassianBrand is Thalassian Brand: damage over time, and 300 ranged attack power for those
// who shoot the target. It can't be branded again for 90 sec, which the cooldown is longer than.
func (r *Ranger) registerThalassianBrand(a *coac.Ability) *core.Spell {
	p := r.newPeriodic(a, 1)
	power := a.Value(0)
	config := r.hitSpell(a)
	config.SpellSchool = core.SpellSchoolNature
	config.Dot = p.debuff()
	changed := config.Dot.Aura.OnGain
	config.Dot.Aura.OnGain = func(aura *core.Aura, sim *core.Simulation) {
		changed(aura, sim)
		aura.Unit.PseudoStats.BonusRangedAttackPowerTaken += power
	}
	config.Dot.Aura.OnExpire = func(aura *core.Aura, sim *core.Simulation) {
		aura.Unit.PseudoStats.BonusRangedAttackPowerTaken -= power
		changed(aura, sim)
	}
	config.ExtraCastCondition = r.gate(shot{a: a})
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if r.lands(sim, target, spell, a) {
			p.apply(sim, target)
		}
	}
	p.spell = r.focusSpell(config, a)
	return p.spell
}
