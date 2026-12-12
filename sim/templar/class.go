package templar

import (
	"slices"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The spells every Templar has, and what its casts and hits bring whatever its spec. Each is registered when
// the character has it, so the generic player leaves it alone; its other spells stay the generic player's.
type class struct {
	// The damage over time, nil for a spell the character doesn't have.
	condemned_ *periodic
	blade      *periodic

	pulverized *core.Spell
	// The Librams: their auras, of which one is up at a time, and what Libram of Consecration strikes for.
	librams     map[int]*core.Aura
	consecrated *core.Spell
	sanctified  *core.Aura
	blessed     *core.Aura

	// inProc is true while one of the talents' procs plays, which brings no other
	// (TemplarState::event).
	inProc bool
}

func (t *Templar) registerClass() {
	t.librams = map[int]*core.Aura{}
	if t.has(pulverizing) {
		t.pulverized = t.around(pulverizingHit, 0)
	}
	if t.has(sanctify) {
		t.sanctified = t.hasted(t.buff("Sanctify", sanctifyHaste), t.value(sanctifyHaste, 0))
	}
	if t.has(eonar) {
		t.blessed = t.raised(t.buff("Blessing of Eonar", eonarBuff), func() float64 { return t.value(eonarBuff, 0) })
	}
}

func (t *Templar) resetClass() { t.inProc = false }

// around registers effect i of the spell as a strike on every enemy that another spell or a talent casts.
func (t *Templar) around(id, i int) *core.Spell {
	a := t.ability(id)
	return t.free(strike{a: a, targets: func() int { return a.MaxAffectedTargets }, base: t.rolled(a, i)})
}

// raised has the aura raise all the damage the character deals by a percent, for every stack it has.
func (t *Templar) raised(aura *core.Aura, pct func() float64) *core.Aura {
	given := 1.0
	set := func(stacks float64) {
		t.g.PseudoStats.DamageDealtMultiplier /= given
		given = 1 + pct()/100*stacks
		t.g.PseudoStats.DamageDealtMultiplier *= given
	}
	if aura.MaxStacks > 0 {
		aura.OnStacksChange = func(_ *core.Aura, _ *core.Simulation, _, to int32) { set(float64(to)) }
		return aura
	}
	aura.ApplyOnGain(func(*core.Aura, *core.Simulation) { set(1) })
	aura.ApplyOnExpire(func(*core.Aura, *core.Simulation) { set(0) })
	return aura
}

// builders are how each spell is registered, by its first rank.
func (t *Templar) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		righteousLunge: t.registerLunge,
		holyCleave:     t.registerCleave,
		condemn:        t.registerCondemn,
		chastise:       t.registerChastise,
		titanstrike:    t.registerTitanstrike,
		consecration:   t.registerConsecration,
		gracesLibram:   t.registerLibram,
		giftOfZeal:     t.registerGift,
		greaterZeal:    t.registerGift,
		giftOfFervor:   t.registerGift,
		greaterFervor:  t.registerGift,

		bladeOfFaith:  t.registerBlade,
		divineForce:   t.registerForce,
		hope:          t.registerHope,
		enlightenment: t.registerEnlightenment,
		fervor:        t.registerFervor,
		tenacity:      t.registerLibram,
		silverhand:    t.registerSilverhand,
		glory:         t.registerGlory,

		argentBlade:      t.registerArgentBlade,
		righteousTempest: t.registerTempest,
		strength:         t.registerStrength,

		vindication: t.registerVindication,
		upheaval:    t.registerUpheaval,
		zealLibram:  t.registerZealLibram,
		golganneth:  t.registerGolganneth,
		norgannon:   t.registerNorgannon,

		reckoning:       t.registerReckoning,
		eternalBlessing: t.registerEternal,

		// Sacred Swing follows a parry or a dodge, and nothing attacks the character in the sim. The rest
		// heal, guard, hinder or carry, and a raid boss isn't put to sleep.
		sacredSwing:      t.registerNothing,
		tranquilCircle:   t.registerNothing,
		custodian:        t.registerNothing,
		resolve:          t.registerNothing,
		ascension:        t.registerNothing,
		divineStand:      t.registerNothing,
		testamentOfFaith: t.registerNothing,
		testamentOfWill:  t.registerNothing,
		fortitude:        t.registerNothing,
		templeGuardian:   t.registerNothing,
		benediction:      t.registerNothing,
		interdict:        t.registerNothing,
		crusadersBrand:   t.registerNothing,
		divineCharge:     t.registerNothing,
		barrierOfLight:   t.registerNothing,
		tomeOfLight:      t.registerNothing,
		absolution:       t.registerNothing,
	}
}

// registerNothing is a spell the fight has no place for.
func (t *Templar) registerNothing(a *coac.Ability) *core.Spell {
	config := t.utility(a)
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return false }
	config.ApplyEffects = func(*core.Simulation, *core.Unit, *core.Spell) {}
	return t.g.RegisterSpell(config)
}

// registerGift is Gift of Zeal or Gift of Fervor, a buff the class keeps on itself, not cast again while
// it's up. One switched on in the planner is up from the start, and counted on the character sheet. The
// greater one gives the same, to the raid.
func (t *Templar) registerGift(a *coac.Ability) *core.Spell {
	lesser := map[int]int{greaterZeal: giftOfZeal, greaterFervor: giftOfFervor}
	same := func(id int) int {
		first := t.spells.FirstRank(id)
		if to := lesser[first]; to != 0 {
			return to
		}
		return first
	}
	kind := same(a.ID)
	label := t.spells.Spell(kind).SpellName
	kept := t.g.GetAura(label)
	if kept == nil {
		kept = t.g.RegisterAura(core.Aura{Label: label, ActionID: core.ActionID{SpellID: int32(kind)}, Duration: length(a)})
		switch {
		case slices.ContainsFunc(t.g.Coac.ClassBuffs, func(buff *coac.ClassBuff) bool { return same(buff.ID) == kind }):
			core.MakePermanent(kept)
		case kind == giftOfZeal:
			given := stats.Stats{stats.Agility: a.Value(0)}
			t.gives(kept, func() stats.Stats { return given })
		default:
			t.gives(kept, func() stats.Stats { return t.allStats(a.Value(0) / 100) })
		}
	}
	config := t.utility(a)
	config.ExtraCastCondition = func(*core.Simulation, *core.Unit) bool { return !kept.IsActive() }
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) { kept.Activate(sim) }
	return t.g.RegisterSpell(config)
}

// allStats is a share of each of the character's attributes.
func (t *Templar) allStats(share float64) stats.Stats {
	out := stats.Stats{}
	for _, s := range []stats.Stat{stats.Strength, stats.Agility, stats.Stamina, stats.Intellect, stats.Spirit} {
		out[s] = t.g.GetStat(s) * share
	}
	return out
}

// gives has the aura give stats, worked out as it goes up.
func (t *Templar) gives(aura *core.Aura, what func() stats.Stats) *core.Aura {
	given := stats.Stats{}
	aura.ApplyOnGain(func(_ *core.Aura, sim *core.Simulation) {
		given = what()
		t.g.AddStatsDynamic(sim, given)
	})
	aura.ApplyOnExpire(func(_ *core.Aura, sim *core.Simulation) { t.g.AddStatsDynamic(sim, given.Multiply(-1)) })
	return aura
}

// registerLunge is Righteous Lunge, which grants its Oath.
func (t *Templar) registerLunge(a *coac.Ability) *core.Spell {
	return t.fire(strike{a: a, base: t.weapon(a), each: t.deliver})
}

// registerCleave is Holy Cleave, on one more enemy.
func (t *Templar) registerCleave(a *coac.Ability) *core.Spell {
	return t.fire(strike{a: a, base: t.weapon(a)})
}

// weapon is a normalized strike with the main hand's weapon.
func (t *Templar) weapon(a *coac.Ability) func(*core.Simulation, *core.Spell, *core.Unit) float64 {
	return func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return weaponHit(a, t.mainHand(sim, spell, true), t.power(a, spell))
	}
}

// registerCondemn is Condemn, stacking on the target. Each Oath: Righteous Lunge held as it goes up has every
// stack raise what Condemn and the spells that grant Oaths deal to the target.
func (t *Templar) registerCondemn(a *coac.Ability) *core.Spell {
	p := t.newPeriodic(a, int(a.Mods.Apply(coac.SpellModMaxAuraStacks, float64(a.StackAmount))))
	p.crits = t.has(condemnation)
	p.onTick = t.condemnTick
	t.condemned_ = p
	dot := p.dot(nil, nil)
	snapshot := dot.OnSnapshot
	dot.OnSnapshot = func(sim *core.Simulation, target *core.Unit, dot *core.Dot, rollover bool) {
		st := &p.on[target.UnitIndex]
		st.empowered = t.whole(oathLunge, 1) / 100 * t.stacks(oathLunge) * float64(st.stacks)
		snapshot(sim, target, dot, rollover)
	}
	return t.afflict(p, dot)
}

// condemned is what the character's Condemn on the target multiplies the damage of the spell by: Templar's
// Might for some spells, and Oath: Righteous Lunge's share for those that grant Oaths.
func (t *Templar) condemned(a *coac.Ability, target *core.Unit) float64 {
	stacks := t.condemned_.stacks(target)
	if stacks == 0 {
		return 1
	}
	mult := 1.0
	if a.Affects(familyTemplar, mightMask) || a.ID == norgannonHit {
		mult *= 1 + t.whole(t.condemned_.a.ID, 1)/100*float64(stacks)
	}
	if t.masks(t.condemned_.a.ID, 2, a) {
		mult *= 1 + t.condemned_.on[target.UnitIndex].empowered
	}
	return mult
}

// mightMask are the spells Templar's Might strengthens on a condemned target: Righteous Lunge, Chastise,
// Scourgebane and, as the server adds, Blade of Faith.
var mightMask = [3]uint32{0x8, 0x4800800, 0}

// condemnTick is what a tick of Condemn brings besides what any tick does.
func (t *Templar) condemnTick(sim *core.Simulation, target *core.Unit) {
	if t.rolls(sim, pulverizing) {
		t.proc(func() { t.pulverized.Cast(sim, target) })
	}
}

// registerChastise is Chastise, with a weapon strike as well for a Crusader (Martial Training). It calls
// down Scourgebane with Righteousness, and spends Scarlet Champion for High General.
func (t *Templar) registerChastise(a *coac.Ability) *core.Spell {
	swings := a.Value(2) / 100
	rolled, struck := t.rolled(a, 0), false
	return t.fire(strike{
		a: a,
		base: func(sim *core.Simulation, spell *core.Spell, target *core.Unit) float64 {
			base := rolled(sim, spell, target)
			if swings > 0 {
				base += swings * t.mainHand(sim, spell, false)
			}
			return base
		},
		mult: func(*core.Simulation, *core.Unit) float64 {
			if t.general() {
				return 1 + t.value(highGeneral, 0)/100
			}
			return 1
		},
		crit: func(*core.Simulation, *core.Unit) float64 {
			if t.general() {
				return 100
			}
			return 0
		},
		each: func(sim *core.Simulation, hit blow) {
			struck = struck || hit.dealt > 0
			if hit.dealt > 0 && t.has(righteousness) {
				t.scourge.Cast(sim, hit.target)
			}
		},
		done: func(sim *core.Simulation, target *core.Unit) {
			if struck {
				t.guardFaith(sim, target)
			}
			struck = false
			t.spendChampion(sim)
		},
	})
}

// registerTitanstrike is Titanstrike, on a target below 35% health, or on any for three of them with
// Testament of Strength, which then come twice as often. It has the Oath Chain last longer.
func (t *Templar) registerTitanstrike(a *coac.Ability) *core.Spell {
	longer := time.Duration(t.value(titanExtend, 0)) * time.Millisecond
	var spell *core.Spell
	spell = t.fire(strike{
		a:    a,
		base: t.rolled(a, 0),
		when: func(sim *core.Simulation, _ *core.Unit) bool { return sim.IsExecutePhase35() || up(t.strong) },
		mult: func(*core.Simulation, *core.Unit) float64 {
			if up(t.strong) {
				return 1 + t.value(strength, 1)/100
			}
			return 1
		},
		done: func(sim *core.Simulation, _ *core.Unit) {
			t.lengthen(sim, longer)
			if up(t.strong) {
				sooner(sim, spell, time.Duration(-t.value(strength, 0)/100*float64(spell.SharedCD.Duration)))
				t.strong.RemoveStack(sim)
			}
		},
	})
	return spell
}

// registerBlade is Blade of Faith, whose ticks can crit. Its scripts have every kind of Oath raise the ticks
// in its own way (AddBladeOfFaithUnreachedOathBonus): Righteous Lunge and Retribution together, Condemn and
// Vindication together, and Holy Cleave by points.
func (t *Templar) registerBlade(a *coac.Ability) *core.Spell {
	p := t.newPeriodic(a, 1)
	p.crits = true
	t.blade = p
	penance := 1.0
	if t.has(onePunchMan) {
		// The server adds Blade of Faith to its Oath Breakers.
		penance += t.value(onePunchMan, 0) / 100
	}
	return t.afflict(p, p.dot(func() float64 { return penance * t.bladeOaths() }, t.bladePoints))
}

// bladeOaths is what the Oaths held multiply Blade of Faith's ticks by: Righteous Lunge and Retribution
// together, then Condemn and Vindication together.
func (t *Templar) bladeOaths() float64 {
	debuff := t.whole(oathCondemn, 1)*t.stacks(oathCondemn) + t.whole(oathVindication, 1)*t.stacks(oathVindication)
	return (1 + t.broken(oathLunge, oathRetribution)) * (1 + debuff/100)
}

// bladePoints is what Oath: Holy Cleave adds to each of its ticks.
func (t *Templar) bladePoints() float64 { return t.whole(oathCleave, 2) * t.stacks(oathCleave) }

// registerForce is Divine Force, whose leap a Templar already in melee reach can make as well. Transcending
// Strikes has it back sooner from a target with Blade of Faith.
func (t *Templar) registerForce(a *coac.Ability) *core.Spell {
	var spell *core.Spell
	spell = t.fire(strike{a: a, base: t.rolled(a, 2), each: func(sim *core.Simulation, hit blow) {
		if hit.dealt > 0 && t.has(transcending) && t.blade.up(hit.target) {
			sooner(sim, spell, t.cut(transcendingCut))
		}
	}})
	return spell
}

// cut is how much time the spell takes off a cooldown (MODIFY_COOLDOWN).
func (t *Templar) cut(id int) time.Duration {
	return time.Duration(-t.value(id, 0)) * time.Millisecond
}

// registerSilverhand is Silverhand Incantation: a hammer on everyone near the target. It blesses a Templar
// that has Blessing of Eonar only when it has Scourgebane too, so for none.
func (t *Templar) registerSilverhand(a *coac.Ability) *core.Spell {
	return t.fire(strike{a: a, targets: func() int { return 25 }, base: t.rolled(a, 0)})
}

// registerGlory is Glory: attack speed for 5 sec, then again 5 sec later (Redemption), with healing between
// and after.
func (t *Templar) registerGlory(a *coac.Ability) *core.Spell {
	glory := t.hasted(t.buff("Glory", a.ID), a.Value(0))
	redeemed := t.hasted(t.buff("Redemption", redemption), t.value(redemption, 0))
	config := t.utility(a)
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		glory.Activate(sim)
		scheduled(sim, 2*glory.Duration, redeemed.Activate)
	}
	return t.g.RegisterSpell(config)
}

// registerEnlightenment is Profound Enlightenment, which halves what's left of the cooldown of Testaments. Of
// those it names, only Testament of Hope has a place in the fight.
func (t *Templar) registerEnlightenment(a *coac.Ability) *core.Spell {
	config := t.utility(a)
	config.ExtraCastCondition = func(sim *core.Simulation, _ *core.Unit) bool {
		spell := t.casts[hope]
		return !up(t.whirling) && spell != nil && !spell.CD.IsReady(sim)
	}
	config.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		left := t.casts[hope].CD.ReadyAt() - sim.CurrentTime
		sooner(sim, t.casts[hope], time.Duration(float64(left)*a.Value(2)/100))
	}
	return t.g.RegisterSpell(config)
}
