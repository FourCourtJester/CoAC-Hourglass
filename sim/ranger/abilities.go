package ranger

import (
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The spells every Ranger has, and what its hits bring whatever its spec. Each is registered when the
// character has it, so the generic player leaves it alone; its other spells stay the generic player's.

// dots are the damage over time spells, for the talents that ask what's on a target.
type dots struct {
	serrated, toxic *periodic
	ravaged, barbed *periodic
	piercing        []pierce
	quelPoison      *periodic

	// What being bled and poisoned multiply each target's damage by now (Serrations), by its index.
	states []float64

	whereItHurts core.AuraArray
	shiv         []shivWindow
	shivHit      *core.Spell
	shivUp       core.AuraArray
	rapid        *core.Spell
	rapidReady   time.Duration

	instinctUp, guile *core.Aura
	pinpoint          *core.ResourceMetrics
}

// shivWindow is what a Rusty Shiv on one target has gathered.
type shivWindow struct{ gathered float64 }

func (r *Ranger) registerDots() {
	n := len(r.g.Env.AllUnits)
	r.states = make([]float64, n)
	r.shiv = make([]shivWindow, n)
	for i := range r.states {
		r.states[i] = 1
	}
	r.pinpoint = r.g.NewEnergyMetrics(core.ActionID{SpellID: pinpointFocus})
	if r.has(rapidStrikes) {
		r.rapid = r.copySpell(rapidStrike)
	}
	r.g.RegisterResetEffect(func(*core.Simulation) {
		r.rapidReady = 0
		for i := range r.shiv {
			r.shiv[i] = shivWindow{}
		}
	})
}

func (r *Ranger) registerAbilities() {
	r.buildEach(map[int]func(*coac.Ability) *core.Spell{
		quickShot:       r.registerQuickShot,
		skullpiercer:    r.registerSkullpiercer,
		toxicDart:       r.registerToxicDart,
		serratedShot:    r.registerSerratedShot,
		uncoverWeakness: r.registerUncoverWeakness,
		instinct:        r.registerInstinct,
		rustyShiv:       r.registerRustyShiv,
		wildStrike:      r.registerWildStrike,
		flank:           r.registerFlank,
		snapseed:        r.registerSnapseed,
		cutthroat:       r.registerCutthroat,
		woodlandAdept:   r.registerWoodlandAdept,
		onslaught:       r.registerOnslaught,
		guise:           r.registerGuise,

		precisionShot:  r.registerPrecisionShot,
		skirmish:       r.registerSkirmish,
		huntingShot:    r.registerHuntingShot,
		deadshot:       r.registerDeadshot,
		neurotoxin:     r.registerNeurotoxin,
		incendiaryShot: r.registerIncendiaryShot,
		brutalShot:     r.registerBrutalShot,

		ravage:      r.registerRavage,
		assault:     r.registerAssault,
		dirtyBlades: r.registerDirtyBlades,
		hookshot:    r.registerHookshot,
		quills:      r.registerQuills,
		outmaneuver: r.registerOutmaneuver,
		skewer:      r.registerSkewer,
		vipersBite:  r.registerVipersBite,

		woodlandArrow:   r.registerWoodlandArrow,
		emeraldArrow:    r.registerEmeraldArrow,
		falconsCall:     r.registerFalconsCall,
		whipvine:        r.registerWhipvine,
		thalassianBrand: r.registerThalassianBrand,

		hornOfPerseverance: r.registerHorn,
		hornOfEndurance:    r.registerHorn,

		elude:         r.registerNothing,
		feralPressure: r.registerNothing,
		throwWeapon:   r.registerNothing,
		shootWeapon:   r.registerNothing,
	})
	r.registerUpkeep()
}

// registerNothing is a spell the fight has no place for: Elude can't be cast in combat, Feral Pressure needs
// an ally, and Throw and Shoot are the ranged weapon's own attack.
func (r *Ranger) registerNothing(a *coac.Ability) *core.Spell {
	config := r.utility(a)
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return false }
	config.ApplyEffects = func(*core.Simulation, *core.Unit, *core.Spell) {}
	return r.g.RegisterSpell(config)
}

// What's on a target.

func (r *Ranger) bleeding(t *core.Unit) bool {
	return r.serrated.up(t) || r.ravaged.up(t) || r.barbed.up(t) || r.piercingOn(t)
}

func (r *Ranger) poisoned(t *core.Unit) bool {
	return r.toxic.up(t) || r.poison.up(t) || r.quelPoison.up(t)
}

// stateChanged keeps what the target takes from the character as Serrations has it: more while it
// bleeds, and more while it's poisoned, both at once for both.
func (r *Ranger) stateChanged(t *core.Unit) {
	id := r.rank(serrations2, serrations1)
	if id == 0 {
		return
	}
	mult, each := 1.0, 1+r.value(id, 0)/100
	if r.bleeding(t) {
		mult *= each
	}
	if r.poisoned(t) {
		mult *= each
	}
	r.g.AttackTables[t.UnitIndex].DamageTakenMultiplier *= mult / r.states[t.UnitIndex]
	r.states[t.UnitIndex] = mult
}

// bleedTaken is what debuffs multiply a bleed's tick on the target by: the server counts the strongest of them alone.
func (r *Ranger) bleedTaken(t *core.Unit) float64 {
	more := 0.0
	if on(r.whereItHurts, t) {
		more = r.value(whereItHurtsDebuff, 0)
	}
	if on(r.jagged, t) {
		more = max(more, r.value(jaggedEdge, 0))
	}
	return 1 + more/100
}

// bleedMult is what Trueshot Lodge Training multiplies bleeds by with a polearm.
func (r *Ranger) bleedMult() float64 {
	if id := r.rank(lodgeTraining2, lodgeTraining1); id != 0 && r.polearm {
		return 1 + r.value(id, 1)/100
	}
	return 1
}

// against is what the talents and debuffs that ask about the target multiply the spell's hit by, with
// the Advantage it spends.
func (r *Ranger) against(t *core.Unit, a *coac.Ability) float64 {
	mult := 1.0
	first := r.spells.FirstRank(a.ID)
	if spends(a) {
		mult *= r.advantageMult(a)
	}
	if first == skullpiercer && r.has(huntingTactics) && r.poisoned(t) {
		mult *= 1 + r.value(huntingTactics, 0)/100
	}
	if first == assault && r.has(ravager) && r.bleeding(t) {
		mult *= 1 + r.value(ravager, 2)/100
	}
	return mult * r.bountied(t, a)
}

// abilityHit is what a hit of a spell the character cast brings, whatever the spell.
func (r *Ranger) abilityHit(sim *core.Simulation, spell *core.Spell, a *coac.Ability, t *core.Unit, crit bool, dealt float64) {
	r.quiverHit(sim, a, t, dealt)
	if crit && r.has(pinpointAccuracy) {
		r.gainFocus(sim, r.value(pinpointFocus, 0), r.pinpoint)
	}
	if crit && r.whereItHurts != nil {
		r.whereItHurts.Get(t).Activate(sim)
	}
	r.archeryHit(sim, a, t, crit, dealt)
	r.brigandHit(sim, a, t, crit, dealt)
	r.farstriderHit(sim, a, t, crit)
}

// registerEvents has the character's damage bring what it brings.
func (r *Ranger) registerEvents() {
	core.MakePermanent(r.g.RegisterAura(core.Aura{
		Label: "Ranger",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage <= 0 {
				return
			}
			// What follows reads these after the result is given back.
			t, dealt, crit := result.Target, result.Damage, result.DidCrit()
			r.gather(t, dealt)
			auto := spell.ProcMask.Matches(core.ProcMaskWhiteHit)
			if auto || !spell.ProcMask.Matches(core.ProcMaskSuppressedProc) {
				r.direct(sim, spell, crit)
			}
			if auto {
				r.autoHit(sim, spell, t, dealt)
			}
			if crit {
				r.critFlower(sim)
			}
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
			t, dealt := result.Target, result.Damage
			if dealt <= 0 {
				return
			}
			r.gather(t, dealt)
			r.brigandTick(sim)
			if result.DidCrit() {
				r.critFlower(sim)
			}
			if r.has(falconsAid) && sim.Proc(r.chance(falconsAid), "Falcon's Aid") {
				r.summon(sim, falconTime)
			}
		},
	}))
}

// direct is what any hit the character makes itself can bring, an auto attack or a spell it casts.
func (r *Ranger) direct(sim *core.Simulation, spell *core.Spell, crit bool) {
	if r.silent != nil && spell.SpellSchool == core.SpellSchoolPhysical && sim.Proc(r.chance(silentButDeadly), "Silent, But Deadly") {
		r.silent.Activate(sim)
	}
	if r.highway != nil {
		if r.highway.IsActive() {
			drop(sim, r.highway)
		}
		if crit {
			r.highway.Activate(sim)
			r.highway.SetStacks(sim, r.highway.MaxStacks)
		}
	}
	if crit && r.marked != nil && r.dagger && sim.IsExecutePhase35() {
		r.marked.Activate(sim)
	}
}

// autoHit is what an auto attack's hit brings.
func (r *Ranger) autoHit(sim *core.Simulation, spell *core.Spell, t *core.Unit, dealt float64) {
	ranged := spell.ProcMask.Matches(core.ProcMaskRanged)
	if ranged {
		r.autoShot(sim, t)
	} else if up(r.dirty) {
		copyHit(sim, r.dirtyHit, t, dealt*r.value(dirtyBlades, 0)/100)
	}
	if r.rapid != nil && sim.CurrentTime >= r.rapidReady && sim.Proc(r.chance(rapidStrikes), "Rapid Strikes") {
		r.rapidReady = sim.CurrentTime + time.Second
		copyHit(sim, r.rapid, t, dealt*r.value(rapidStrikes, 0)/100)
	}
	if r.beatdown != nil && sim.Proc(r.beatdownChance(), "Beatdown") {
		r.beatdown.Activate(sim)
	}
}

// registerQuickShot is Quick Shot, which Falconstrike takes the place of every fifth time and after a Horn.
func (r *Ranger) registerQuickShot(a *coac.Ability) *core.Spell {
	weapon := a.Value(1) / 100
	studs := 1.0
	if id := r.rank(studdedArrows2, studdedArrows1); id != 0 {
		// A percent of its damage, which the server puts right from points on an effect it doesn't have.
		studs += float64(r.spells.Spell(id).Effects()[0].Value()) / 100
	}
	return r.fire(shot{
		a:     a,
		gains: 1,
		base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
			return (r.bow(sim, spell, t) + a.Value(0)) * weapon
		},
		mult: func(*core.Simulation, *core.Unit) float64 { return studs },
		cast: r.orFalconstrike,
		done: func(sim *core.Simulation, _ *core.Unit) { r.countQuickShot(sim) },
	})
}

// registerSkullpiercer is Skullpiercer, a quarter of ranged attack power and a tenth of melee.
func (r *Ranger) registerSkullpiercer(a *coac.Ability) *core.Spell {
	scale := r.underhanded()
	return r.fire(shot{
		a: a,
		base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 {
			return a.Roll(sim, 0) + (0.25*r.rap()+0.10*r.ap())*scale
		},
		mult: func(*core.Simulation, *core.Unit) float64 { return r.ambush() },
		crit: func(sim *core.Simulation, _ *core.Unit) float64 { return r.instinctCrit(sim) },
		each: func(sim *core.Simulation, t *core.Unit, crit bool, dealt float64) {
			if crit {
				r.pierce(sim, t, dealt)
				r.fightDirty(sim)
			}
		},
	})
}

// underhanded is what Underhanded multiplies the attack power in Skullpiercer by, which the server's script adds.
// Serrated Shot's is in its data, which has the talent's modifier itself.
func (r *Ranger) underhanded() float64 {
	if id := r.rank(underhanded2, underhanded1); id != 0 {
		return 1 + r.value(id, 0)/100
	}
	return 1
}

// registerToxicDart is Toxic Dart. Ranged haste shortens its period and its duration alike, so it always
// ticks as often. Skirmisher carries an aura of its own for it, which the data doesn't link.
func (r *Ranger) registerToxicDart(a *coac.Ability) *core.Spell {
	p := r.newPeriodic(a, 0)
	p.poisons = true
	every, long, base := p.every(), p.long(), p.base
	share := 1.0
	if r.has(skirmisher) {
		share += r.value(skirmishersDart, 1) / 100
		every = time.Duration(float64(every) * (1 + r.value(skirmishersDart, 0)/100))
	}
	hasted := func(d time.Duration) time.Duration {
		return time.Duration(float64(d) / r.g.RangedSwingSpeed()).Truncate(time.Millisecond)
	}
	p.every = func() time.Duration { return hasted(every) }
	p.long = func() time.Duration { return hasted(long) }
	p.base = func(sim *core.Simulation, spell *core.Spell) float64 { return base(sim, spell) * share }
	p.onTick = func(sim *core.Simulation, _ *core.Unit) { r.headshot(sim) }
	r.toxic = p
	return r.overTime(p, 1)
}

// registerSerratedShot is Serrated Shot, a bleed that lasts longer for the Advantage it spends.
func (r *Ranger) registerSerratedShot(a *coac.Ability) *core.Spell {
	p := r.newPeriodic(a, 0)
	p.bleeds = true
	p.crits = r.has(bleedingEdge)
	_, ap := a.Coefficients(0, true)
	p.base = func(sim *core.Simulation, _ *core.Spell) float64 {
		return (a.Roll(sim, 0) + ap*r.rap()) * r.bleedMult()
	}
	p.long = func() time.Duration { return r.lasts(a) }
	p.onTick = func(sim *core.Simulation, _ *core.Unit) { r.headshot(sim) }
	r.serrated = p
	return r.overTime(p, 0)
}

// overTime registers a spell whose hit only puts up its damage over time, and gives gains Advantage.
func (r *Ranger) overTime(p *periodic, gains int) *core.Spell {
	a := p.a
	config := r.hitSpell(a)
	config.Dot = p.debuff()
	config.ExtraCastCondition = r.gate(shot{a: a})
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		if gains > 0 {
			r.gainAdvantage(sim, gains)
		}
		landed := r.lands(sim, target, spell, a)
		if landed {
			p.apply(sim, target)
			r.quiverHit(sim, a, target, 0)
		}
		r.leaveElude(sim)
		r.castDone(sim, target, a, landed)
		if r.spells.FirstRank(a.ID) == toxicDart {
			r.heraldFlower(sim)
		}
	}
	p.spell = r.focusSpell(config, a)
	return p.spell
}

// registerUncoverWeakness is Uncover Weakness: a quarter less armor for a while.
func (r *Ranger) registerUncoverWeakness(a *coac.Ability) *core.Spell {
	share := 1 + a.Value(0)/100
	auras := r.targetAuras("Uncover Weakness", a.ID, func(t *core.Unit, aura *core.Aura) {
		aura.OnGain = func(*core.Aura, *core.Simulation) { t.PseudoStats.ArmorMultiplier *= share }
		aura.OnExpire = func(*core.Aura, *core.Simulation) { t.PseudoStats.ArmorMultiplier /= share }
	})
	config := r.hitSpell(a)
	config.ExtraCastCondition = r.gate(shot{a: a})
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		landed := r.lands(sim, target, spell, a)
		if landed {
			aura := auras.Get(target)
			aura.Duration = r.lasts(a)
			aura.Activate(sim)
			r.quiverHit(sim, a, target, 0)
		}
		r.leaveElude(sim)
		r.castDone(sim, target, a, landed)
	}
	return r.focusSpell(config, a)
}

// registerInstinct is Instinct: Focus, and attack power from Agility.
func (r *Ranger) registerInstinct(a *coac.Ability) *core.Spell {
	melee, ranged := a.Value(1)/100, a.Value(2)/100
	focus := r.g.NewEnergyMetrics(a.ActionID())
	give := stats.Stats{}
	r.instinctUp = r.buff("Instinct", a.ID)
	r.instinctUp.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
		agility := r.g.GetStat(stats.Agility)
		give = stats.Stats{stats.AttackPower: melee * agility, stats.RangedAttackPower: ranged * agility}
		r.g.AddStatsDynamic(sim, give)
	})
	r.instinctUp.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { r.g.AddStatsDynamic(sim, give.Multiply(-1)) })
	if r.has(guileOfTheRanger) {
		rating := stats.Stats{}
		share := r.value(guileBuff, 0) / 100
		r.guile = r.buff("Guile of the Ranger", guileBuff)
		r.guile.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
			crit := share * r.g.GetStat(stats.Agility)
			rating = stats.Stats{stats.MeleeCrit: crit, stats.SpellCrit: crit}
			r.g.AddStatsDynamic(sim, rating)
		})
		r.guile.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { r.g.AddStatsDynamic(sim, rating.Multiply(-1)) })
	}
	config := r.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		r.gainFocus(sim, a.Value(0), focus)
		r.instinctUp.Activate(sim)
		if r.guile != nil {
			r.guile.Activate(sim)
		}
		r.readyInstinct(sim)
	}
	return r.g.RegisterSpell(config)
}

// registerRustyShiv is Rusty Shiv: for 10 sec it gathers a fifth of what the character deals to the
// target, and deals it all as it ends.
func (r *Ranger) registerRustyShiv(a *coac.Ability) *core.Spell {
	r.shivHit = r.copySpell(rustyShivHit)
	r.shivUp = r.targetAuras("Rusty Shiv", a.ID, func(t *core.Unit, aura *core.Aura) {
		aura.OnExpire = func(_ *core.Aura, sim *core.Simulation) {
			window := &r.shiv[t.UnitIndex]
			if window.gathered > 0 {
				copyHit(sim, r.shivHit, t, window.gathered*shivShare)
				r.markBounty(sim, t)
			}
			window.gathered = 0
		}
	})
	config := r.utility(a)
	// Another one would start the gathering over, which nobody wants.
	free := config.ExtraCastCondition
	config.ExtraCastCondition = func(sim *core.Simulation, target *core.Unit) bool { return !on(r.shivUp, target) && free(sim, target) }
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		r.shiv[target.UnitIndex].gathered = 0
		r.shivUp.Get(target).Activate(sim)
	}
	return r.focusSpell(config, a)
}

// shivShare is the share of the damage Rusty Shiv gathers (RUSTY_SHIV_DAMAGE_DIVISOR).
const shivShare = 0.20

// gather is damage the character dealt, for a Rusty Shiv on the target.
func (r *Ranger) gather(t *core.Unit, dealt float64) {
	if on(r.shivUp, t) {
		r.shiv[t.UnitIndex].gathered += dealt
	}
}

// registerWildStrike is Wild Strike, with the off hand too when there's a weapon in it. Wild Man has it
// hit two more enemies.
func (r *Ranger) registerWildStrike(a *coac.Ability) *core.Spell {
	weapon := a.Value(0) / 100
	gains := 1
	if r.has(ravager) {
		gains++
	}
	s := shot{
		a:     a,
		gains: gains,
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return (r.mainHand(sim, spell) + a.Value(2)) * weapon
		},
		targets: func() int {
			if r.has(wildMan) {
				return 3
			}
			return 1
		},
	}
	var off *core.Spell
	if r.offHand {
		b := r.ability(wildStrikeOff)
		// The rank's flat bonus goes to the off hand as well, where it's halved with the weapon (live-2026-12-20).
		flat := a.Value(2) / 2 * r.offHandMultiplier()
		config := r.free(shot{a: b, base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return r.offHandRoll(sim, spell) + flat
		}})
		config.ProcMask = core.ProcMaskMeleeOHSpecial | core.ProcMaskSuppressedProc
		off = config
	}
	again := r.free(shot{a: a, base: s.base, targets: s.targets})
	again.ActionID = again.ActionID.WithTag(1)
	s.each = func(sim *core.Simulation, t *core.Unit, _ bool, _ float64) {
		if off != nil {
			off.Cast(sim, t)
		}
	}
	s.done = func(sim *core.Simulation, t *core.Unit) {
		if r.has(tipOfTheSpear) && r.polearm && sim.Proc(r.chance(tipOfTheSpear), "Tip of the Spear") {
			for i := 0; i < 3; i++ {
				again.Cast(sim, t)
			}
		}
	}
	return r.fire(s)
}

// registerFlank is Flank, from behind and from Elude, twice as strong with a dagger.
func (r *Ranger) registerFlank(a *coac.Ability) *core.Spell {
	weapon := a.Value(1) / 100
	if r.dagger {
		weapon *= 2
	}
	return r.fire(shot{
		a:        a,
		gains:    2,
		stealthy: true,
		base: func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
			return (r.mainHand(sim, spell) + a.Roll(sim, 0)) * weapon
		},
		mult: func(*core.Simulation, *core.Unit) float64 { return r.ambush() },
		each: func(sim *core.Simulation, t *core.Unit, _ bool, dealt float64) {
			if dealt > 0 {
				r.markBounty(sim, t)
			}
		},
	})
}

// registerSnapseed is Snapseed.
func (r *Ranger) registerSnapseed(a *coac.Ability) *core.Spell {
	_, ap := a.Coefficients(0, false)
	return r.fire(shot{a: a, base: func(sim *core.Simulation, _ *core.Spell, _ *core.Unit) float64 { return a.Roll(sim, 0) + ap*r.rap() }})
}

// registerCutthroat is Cutthroat, whose stun a raid boss doesn't feel.
func (r *Ranger) registerCutthroat(a *coac.Ability) *core.Spell {
	return r.fire(shot{a: a, base: func(sim *core.Simulation, spell *core.Spell, t *core.Unit) float64 {
		return r.bow(sim, spell, t) + a.Value(0)
	}})
}

// upkeep are the buffs the class casts on its allies and itself. The sim has no allies, so a cast is
// only its cost and its GCD.
var upkeep = []struct {
	label string
	ids   []int
}{
	{"Adaptation", []int{footpads, greaterFootpads, woodsmans, greaterWoodsmans}},
	{"Wild Blessing", []int{wildBlessing}},
}

// registerUpkeep has none of the class's lasting buffs cast while one of its kind is up. One switched on
// in the planner is up from the start, and counted on the character sheet.
func (r *Ranger) registerUpkeep() {
	for _, kind := range upkeep {
		ids := kind.ids
		kept := r.g.RegisterAura(core.Aura{Label: kind.label, Duration: max(time.Minute, r.duration(ids[0]))})
		for _, b := range r.g.Coac.ClassBuffs {
			if slices.Contains(ids, r.spells.FirstRank(b.ID)) {
				core.MakePermanent(kept)
			}
		}
		for _, id := range r.g.Coac.LearnedSpells(r.spells) {
			if !slices.Contains(ids, r.spells.FirstRank(id)) {
				continue
			}
			config := r.utility(r.ability(id))
			config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return !kept.IsActive() }
			config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { kept.Activate(sim) }
			r.g.RegisterSpell(config)
		}
	}
}
