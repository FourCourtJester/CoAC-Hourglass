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
	// falconCost is Falconstrike's Focus as a share of Quick Shot's, whose button casts it.
	falconCost float64

	// Highlander's count of the Dream Flowers, and the free Falconstrike that three of them give.
	flowers, freeFalcon *core.Aura
	flowerAgain         time.Duration
	plumes              *core.Aura
	threaded            *core.Aura
	flare               *core.Spell

	beak, peck, rush, hawkStrike *core.Spell
	// striking is the companion whose strike is being cast.
	striking     *companion
	hawkFocus    *core.ResourceMetrics
	birds        int
	coordination *core.Aura
}

// How long the Ranger's birds stay, before Falcon Charmer, and how often each strikes.
const (
	falconTime     = 6 * time.Second
	dragonhawkTime = 15 * time.Second
	birdSwing      = 2 * time.Second
)

// A companion's swing at level 60: the weapon damage of a level 60 creature, up to half as much again,
// and 2 sec of its attack power (creature_classlevelstats). It crits 5% of the time.
const (
	birdDamage      = 33.9625
	birdAttackPower = 252.0
	birdCrit        = 0.05
)

// companion is one of the Ranger's birds, by its creature. Each takes a share of the Ranger's attack
// power, melee or ranged, whichever is more, the Ranger's hit chance and its melee haste, but not its
// crit chance (SyncWingmanCompanionStats, ranger ADR 0049, live-2026-12-20).
type companion struct {
	weapon, power, share float64
	// rush is the War Falcon's Falcon Rush when it comes; hawk is the Dragonhawk's Focus and Dragonhawk
	// Strike.
	rush, hawk bool
}

var (
	// callFalcon is Falcon's Call's War Falcon (50264): three and a half times the weapon, no attack power.
	callFalcon = companion{weapon: birdDamage * 3.5}
	// warFalcon is the War Falcon the rest of the Ranger's spells call (50393).
	warFalcon = companion{weapon: birdDamage, power: birdAttackPower, share: 0.22, rush: true}
	// dragonhawk is Dragonhawk Tamer's Dragonhawk (52393).
	dragonhawk = companion{weapon: birdDamage, power: birdAttackPower, share: 0.28, hawk: true}
)

// power is the companion's attack power.
func (r *Ranger) power(c *companion) float64 {
	if c.power == 0 {
		return 0
	}
	return c.power + c.share*max(0, r.ap(), r.rap())
}

// The AP coefficients of the companions' spells (spell_bonus_data). Dragonhawk Strike isn't in the
// site's data, so its 52% is all it deals.
const (
	peckingPower     = 0.28
	falconRushPower  = 0.24
	hawkStrikePower  = 0.52
	dragonhawkStrike = 705895
	falconRush       = 800295
	dragonhawkAura   = 681394
	// hawkStrikeChance is Dragonhawk Strike Applier's (803504) chance on a Dragonhawk's swing or Pecking.
	hawkStrikeChance = 0.25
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

func (r *Ranger) resetFarstrider() { r.birds, r.flowerAgain = 0, 0 }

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
// Ranger's damage or crit chance, and what it deals brings nothing of the Ranger's but Coordination and
// Pecking.
func (r *Ranger) registerBirds() {
	strike := func(id int, tag int32, outcome core.OutcomeApplier, base func(*core.Simulation, *companion) float64) *core.Spell {
		return r.g.RegisterSpell(core.SpellConfig{
			ActionID:         core.ActionID{SpellID: int32(id), Tag: tag},
			SpellSchool:      core.SpellSchoolPhysical,
			ProcMask:         core.ProcMaskEmpty,
			Flags:            core.SpellFlagIgnoreAttackerModifiers | core.SpellFlagNoOnDamageDealt | core.SpellFlagNoOnCastComplete | core.SpellFlagMeleeMetrics,
			DamageMultiplier: 1,
			ThreatMultiplier: 1,
			CritMultiplier:   2,
			ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
				result := spell.CalcAndDealDamage(sim, target, base(sim, r.striking), outcome)
				m := &spell.SpellMetrics[target.UnitIndex]
				switch result.Outcome {
				case core.OutcomeCrit:
					m.Crits++
				case core.OutcomeHit:
					m.Hits++
				default:
					m.Misses++
				}
			},
		})
	}
	// The creature's swing adds its attack power over its unhasted swing.
	r.beak = strike(falconsCall, 1, r.birdOutcome, func(sim *core.Simulation, c *companion) float64 {
		return c.weapon*sim.Roll(1, 1.5) + r.power(c)/14*birdSwing.Seconds()
	})
	if r.has(peckingTalent) {
		r.peck = strike(pecking, 0, r.birdOutcome, func(_ *core.Simulation, c *companion) float64 {
			return r.value(pecking, 0) + peckingPower*r.power(c)
		})
	}
	if r.has(falconstrikeTalent) || r.has(falconsAid) || r.has(phoenixPlumes) || r.has(forestFighter) {
		rush := r.g.AbilityOf(r.spells.Spell(falconRush))
		r.rush = strike(falconRush, 0, r.birdOutcome, func(sim *core.Simulation, c *companion) float64 {
			return rush.Roll(sim, 0) + falconRushPower*r.power(c)
		})
	}
	if r.has(dragonhawkTamer) {
		// A magic strike, on the spell table's miss. Its school isn't in the data: the sim keeps it Physical.
		r.hawkStrike = strike(dragonhawkStrike, 0, r.hawkOutcome, func(_ *core.Simulation, c *companion) float64 {
			return hawkStrikePower * r.power(c)
		})
		r.hawkFocus = r.g.NewEnergyMetrics(core.ActionID{SpellID: dragonhawkAura})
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

// ownerHit is the hit chance the birds take from the Ranger, 0 to 1.
func (r *Ranger) ownerHit() float64 {
	return max(0, r.g.GetStat(stats.MeleeHit)/(core.MeleeHitRatingPerHitChance*100))
}

// birdOutcome is a level 60 creature's roll against a raid boss from behind: 8% to miss, less the
// Ranger's hit chance, 6.5% dodged and its own 5% to crit.
func (r *Ranger) birdOutcome(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
	r.roll(sim, result, max(0, 0.08-r.ownerHit())+0.065)
}

// hawkOutcome is the Dragonhawk's magic strike: a level 60 caster's 17% to miss a raid boss, less the
// Ranger's hit chance, melee or spell, whichever is more.
func (r *Ranger) hawkOutcome(sim *core.Simulation, result *core.SpellResult, _ *core.AttackTable) {
	hit := max(r.ownerHit(), r.g.GetStat(stats.SpellHit)/(core.SpellHitRatingPerHitChance*100))
	r.roll(sim, result, max(0.01, 0.17-hit))
}

func (r *Ranger) roll(sim *core.Simulation, result *core.SpellResult, missed float64) {
	switch roll := sim.RandomFloat("Bird"); {
	case roll < missed:
		result.Outcome = core.OutcomeMiss
		result.Damage = 0
	case roll < missed+birdCrit:
		result.Outcome = core.OutcomeCrit
		result.Damage *= 2
	default:
		result.Outcome = core.OutcomeHit
	}
}

// summon brings a War Falcon for that long.
func (r *Ranger) summon(sim *core.Simulation, d time.Duration) { r.bird(sim, r.charmed(d), &warFalcon) }

// charmed is how long a falcon stays: Falcon Charmer has it stay longer.
func (r *Ranger) charmed(d time.Duration) time.Duration {
	if r.has(falconCharmer) {
		d += time.Duration(r.value(falconCharmer, 0)) * time.Millisecond
	}
	return d
}

// birdSwing is how long a bird's swing takes: the Ranger's melee haste speeds it, and nothing slows it.
func (r *Ranger) birdSwing() time.Duration {
	return time.Duration(float64(birdSwing) / max(1, r.g.SwingSpeed()))
}

// cast has the companion cast the spell at the target.
func (r *Ranger) cast(c *companion, spell *core.Spell, sim *core.Simulation, target *core.Unit) bool {
	r.striking = c
	before := spell.SpellMetrics[target.UnitIndex].TotalDamage
	spell.Cast(sim, target)
	return spell.SpellMetrics[target.UnitIndex].TotalDamage > before
}

// bird has one of the Ranger's birds fight for that long, from one swing after it comes. A War Falcon
// rushes the enemies before it as it comes; a Dragonhawk gives the Ranger 1 Focus a second.
func (r *Ranger) bird(sim *core.Simulation, d time.Duration, c *companion) {
	if r.beak == nil {
		return
	}
	r.flock(1)
	end := sim.CurrentTime + d
	scheduled(sim, d, func(*core.Simulation) { r.flock(-1) })
	if c.rush && r.rush != nil {
		for _, t := range r.enemies(r.g.CurrentTarget, 0) {
			r.cast(c, r.rush, sim, t)
		}
	}
	if c.hawk && r.hawkFocus != nil {
		core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: time.Second, NumTicks: int(d / time.Second), OnAction: func(sim *core.Simulation) {
			r.gainFocus(sim, r.value(dragonhawkAura, 1), r.hawkFocus)
		}})
	}
	var swing func(*core.Simulation)
	next := func(sim *core.Simulation) {
		if at := sim.CurrentTime + r.birdSwing(); at <= end {
			core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: at, OnAction: swing})
		}
	}
	swing = func(sim *core.Simulation) {
		defer next(sim)
		target := r.g.CurrentTarget
		if !r.cast(c, r.beak, sim, target) {
			return
		}
		r.hawkProc(sim, c, target)
		if r.coordination != nil {
			stack(sim, r.coordination)
		}
		if r.peck != nil && sim.Proc(r.chance(peckingTalent), "Pecking") {
			for _, t := range r.enemies(target, peckTargets) {
				if r.cast(c, r.peck, sim, t) {
					r.hawkProc(sim, c, t)
				}
			}
		}
	}
	next(sim)
}

// hawkProc is Dragonhawk Strike's chance on what a Dragonhawk lands.
func (r *Ranger) hawkProc(sim *core.Simulation, c *companion, target *core.Unit) {
	if c.hawk && r.hawkStrike != nil && sim.Proc(hawkStrikeChance, "Dragonhawk Strike") {
		r.cast(c, r.hawkStrike, sim, target)
	}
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

// orFalconstrike has Quick Shot's button cast Falconstrike when it's ready. It has no cooldown, in
// the data (since Masterwork 2026-12-19.2+2) or on the server.
func (r *Ranger) orFalconstrike(config *core.SpellConfig) {
	if r.falconHit == nil {
		return
	}
	r.falconCost = r.falcon.Energy() / config.EnergyCost.Cost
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
		r.gainAdvantage(sim, 1)
		done := r.castOn(target)
		r.falconHit.Cast(sim, target)
		done()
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
			r.bird(sim, dragonhawkTime, &dragonhawk)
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
			r.bird(sim, r.charmed(length(a)), &callFalcon)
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
