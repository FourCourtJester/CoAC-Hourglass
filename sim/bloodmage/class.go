package bloodmage

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// class is what every Bloodmage has.
type class struct {
	// torments is Taldaram's Torment, and wounds Mortal Wounds.
	torments, wounds *classkit.Periodic
	// lacerates is Crimson Curse on each target.
	lacerates core.AuraArray
	// marks is Blood Mark on every target.
	marks core.AuraArray
	// raged is the Rage the character had before the cast being made.
	raged float64
	// blood are the amalgams' strikes, and swings their swings.
	strikes, swings *core.Spell
	packed          *core.Aura
	// rushes is Blood Rush, which can come again at rushAt, and hungers Everhungry.
	rushes, hungers *core.Aura
	rushAt          time.Duration
}

const (
	// The shares of a target's health that talents count under, and over.
	dying  = 0.35
	hearty = 0.75
	// An amalgam strikes after bloodFirst, then every bloodEvery, and swings every bloodSwing. Its attack power is a
	// share of the character's spell power and Intellect, and its swing so much for each level, rolled up to half as
	// much again of.
	bloodFirst = 2 * time.Second
	bloodEvery = 3 * time.Second
	bloodSwing = 2 * time.Second
	bloodPower = 0.40
	swingLevel = 1.0
	// rushEvery is the time between two of Blood Rush.
	rushEvery = 5 * time.Second
	// powerHealth is the power type of a spell that costs health, as the data has it.
	powerHealth = 4294967294
)

func (p *Bloodmage) registerClass() {
	t := p.NewPeriodic(p.Ability(p.known(torment)))
	t.Crits = true
	if p.Has(fearmonger) {
		// The server has it tick 30% more often, where the data has 30% less time between ticks.
		less := 1 + p.Value(fearmonger, 0)/100
		t.Pace = func() float64 { return 1 / (2 - less) / less }
	}
	t.OnTick = p.tormented
	p.torments = t

	if p.Has(mortalWounds) {
		p.wounds = p.NewPeriodic(p.Ability(mortalBleed)).Triggered()
	}
	if p.Has(crimsonCurse) {
		p.lacerates = p.Debuffs(lacerated, nil)
	}
	p.OnReset(func() { p.rushAt = 0 })
	if p.Has(bloodRush) {
		p.rushes = p.Hasted(p.Buff(rushing), classkit.SpeedAll, p.Value(rushing, 0))
	}
	if p.Has(everhungry) {
		p.hungers = p.Hasted(p.Buff(hungry), classkit.SpeedAll, p.Value(hungry, 0))
	}
	if p.Has(bloodMark) {
		p.marks = p.Debuffs(bloodMarked, func(t *core.Unit, aura *core.Aura) {
			taken, more := &t.PseudoStats.SchoolDamageTakenMultiplier[stats.SchoolIndexPhysical], 1+p.Value(bloodMarked, 0)/100
			aura.Duration = core.NeverExpires
			aura.OnGain = func(*core.Aura, *core.Simulation) { *taken *= more }
			aura.OnExpire = func(*core.Aura, *core.Simulation) { *taken /= more }
		})
	}
	if p.Has(packleader) {
		p.packed = p.Buff(packled)
	}
	p.strikes, p.swings = p.Creature(bloodStrike, 1, core.SpellSchoolShadow), p.Creature(animated, 1, core.SpellSchoolPhysical)
}

// known is the rank the character has of the spell, or its first for a spell it hasn't.
func (p *Bloodmage) known(root int) int {
	for _, id := range p.G.Coac.LearnedSpells(p.Spells) {
		if p.Spells.FirstRank(id) == root {
			return id
		}
	}
	return root
}

// builders are how each spell is registered, by its first rank.
func (p *Bloodmage) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		moonBlast:  p.registerMoonBlast,
		torment:    p.registerTorment,
		bloodbolt:  p.registerBloodbolt,
		rupture:    p.registerRupture,
		animated:   p.registerAnimated,
		bloodTap:   p.registerBloodTap,
		ravenous:   p.registerRavenous,
		clawSweep:  p.registerClawSweep,
		lunge:      p.registerLunge,
		howl:       p.registerHowl,
		shadowHowl: p.registerCry,
		wickedHowl: p.registerCry,
		bloodHowl:  p.registerCry,

		fang:          p.registerFang,
		transgression: p.registerTransgression,
		valanar:       p.registerValanar,
		keleseth:      p.registerKeleseth,
		malediction:   p.registerMalediction,
		anguish:       p.registerAnguish,
		craving:       p.registerCraving,
		rite:          p.registerRite,

		accursed:  p.registerAccursed,
		reave:     p.registerReave,
		veinburst: p.registerVeinburst,
		aortic:    p.registerAortic,
		surge:     p.registerSurge,
		hemoburst: p.registerHemoburst,
		embrace:   p.registerEmbrace,
		bloodfang: p.registerBloodfang,

		rotclaw:   p.registerRotclaw,
		resolve:   p.registerResolve,
		monstrous: p.registerMonstrous,

		kiss:       p.registerKiss,
		infuse:     p.registerInfuse,
		tide:       p.registerTide,
		redThirst:  p.registerThirst,
		gorge:      p.registerGorge,
		heartbreak: p.registerHeartbreak,

		// The forms that last, and the shields and offerings, are on before the fight.
		eternal: p.Nothing, essence: p.Nothing, 504296: p.Nothing, 504849: p.Nothing, 504897: p.Nothing,
		706630: p.Nothing, 680299: p.Nothing, 572400: p.Nothing, 572404: p.Nothing, 1108459: p.Nothing, 1200012: p.Nothing,
		802313: p.Nothing, 572116: p.Nothing, 504627: p.Nothing,
		// These heal, guard, carry, hinder or hide, or need a corpse or an ally.
		bloodCurse: p.Nothing, 802310: p.Nothing, 801952: p.Nothing, 801955: p.Nothing, 801074: p.Nothing, 806310: p.Nothing,
		681304: p.Nothing, 504263: p.Nothing, 705734: p.Nothing, 572305: p.Nothing, 801563: p.Nothing, 706605: p.Nothing,
		801957: p.Nothing, 806182: p.Nothing, 804203: p.Nothing, 562723: p.Nothing, 562228: p.Nothing, 800175: p.Nothing,
		806099: p.Nothing, 681190: p.Nothing, 800781: p.Nothing, 803681: p.Nothing, 681077: p.Nothing, 680828: p.Nothing,
		524907: p.Nothing, 680679: p.Nothing,
	}
}

// cursedNow says whether the character is in a Cursed Form, which its claws and fangs need.
func (p *Bloodmage) cursedNow() bool {
	return p.Has(eternalTalent) || p.Has(essenceTalent) || p.mortalNow() && classkit.Up(p.trans) || !p.mortalNow()
}

// mortalNow says whether the character can cast what needs Mortal Form. Transgression and Sanguine Essence let it.
func (p *Bloodmage) mortalNow() bool {
	return !p.Has(eternalTalent) && !classkit.Up(p.form) && !classkit.Up(p.embraced)
}

// gate has the spells of a form need it.
func (p *Bloodmage) gate(a *coac.Ability) core.CanCastCondition {
	cursed := a.CasterAuraSpell == cursedAtoms || a.CasterAuraSpell == cursedAtoms2
	mortal := a.ExcludeCasterAuraSpell != 0
	if !cursed && !mortal {
		return nil
	}
	return func(*core.Simulation, *core.Unit) bool {
		return (!cursed || p.cursedNow()) && (!mortal || p.mortalNow())
	}
}

// costsHealth says whether the spell costs health, which brings Thirst or Pooled Vitality.
func (p *Bloodmage) costsHealth(a *coac.Ability) bool {
	return uint32(a.PowerType) == powerHealth && (a.ManaCost > 0 || a.ManaCostPercentage > 0) || p.is(a, ruptureHit)
}

// costsRage says whether the spell costs Rage.
func costsRage(a *coac.Ability) bool { return a.PowerType == coac.PowerRage && a.ManaCost > 0 }

// costShare is what the buffs on the character leave of a spell's cost.
func (p *Bloodmage) costShare(a *coac.Ability) float64 {
	left := 1.0
	switch {
	case p.is(a, bloodfang) && classkit.Up(p.howls):
		left *= 1 + p.Value(monstrous, 1)/100
	case p.is(a, bloodbolt):
		left *= 1 + p.Value(sovereign, 0)/100*classkit.Stacks(p.sovereigns)
	case p.is(a, tide) && p.brims():
		left = 0
	}
	return left
}

// modify is what the buffs on the character make of a spell's cast.
func (p *Bloodmage) modify(a *coac.Ability, cast *core.Cast) {
	if p.is(a, valanar, keleseth) {
		cast.CastTime = time.Duration(float64(cast.CastTime) * max(0, 1+p.Value(thirstCast, 2)/100*classkit.Stacks(p.thirsts)))
	}
	if p.Has(darkFrenzy) && p.cursedNow() {
		cast.GCD = time.Duration(float64(cast.GCD) * (1 + p.Value(frenzyGCD, 2)/100))
	}
	if p.is(a, bloodfang) && classkit.Up(p.howls) {
		cast.GCD = min(cast.GCD, time.Duration(float64(core.GCDDefault)*(1+p.Value(monstrous, 0)/100)))
	}
}

// bleeding says whether the target bleeds for the character.
func (p *Bloodmage) bleeding(target *core.Unit) bool {
	for _, dot := range []*classkit.Periodic{p.torments, p.wounds, p.rots, p.tides, p.kisses, p.agonies, p.grounds} {
		if dot != nil && dot.Spell != nil && dot.Up(target) {
			return true
		}
	}
	return false
}

// moreDamage is what the target's debuffs and the buffs on the character multiply the damage of one of the class's
// spells by.
func (p *Bloodmage) moreDamage(sim *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	mult := 1.0
	if p.Has(bloodScent) && classkit.Up(p.form) && !classkit.Above(sim, dying) {
		mult *= 1 + p.Value(bloodScent, 0)/100
	}
	if classkit.On(p.corrupts, target) {
		mult *= 1 + p.Value(corruption, 0)/100
	}
	if a.SchoolMask&classkit.Shadow != 0 {
		if p.Has(darkHunt) && p.bleeding(target) {
			mult *= 1 + p.Value(darkHunt, 0)/100
		}
		if p.twists != nil {
			mult *= 1 + p.Value(twistedMagic, 0)/100*classkit.Stacks(p.twists.Get(target))
		}
	}
	if ticks {
		if classkit.On(p.lacerates, target) && p.is(a, torment, mortalBleed, rotclaw, tide, kiss, agonized, groundBleed) {
			mult *= 1 + p.Value(lacerated, 0)/100
		}
		return mult
	}

	if p.Has(nightmare) && costsRage(a) {
		// The character stays above half its health.
		mult *= 1 + p.Value(nightmareMore, 0)/100
	}
	return mult * p.thirstier(a, target) * p.fiercer(sim, a, target)
}

// moreCrit is the crit chance, in percent, that the moment and the target give a spell.
func (p *Bloodmage) moreCrit(sim *core.Simulation, a *coac.Ability, target *core.Unit) float64 {
	crit := 0.0
	if classkit.On(p.parasites, target) && a.DmgClass == coac.DmgClassMagic {
		crit += p.Value(parasited, 0)
	}
	if p.Has(adrenaline) && a.CasterAuraSpell != 0 && (classkit.Above(sim, hearty) || !classkit.Above(sim, dying)) {
		crit += p.Value(adrenaline, 0)
	}
	switch {
	case p.is(a, bloodbolt) && p.Has(princeCommand) && p.torments.Spell != nil && p.torments.Up(target),
		p.is(a, hemoburst) && p.bleeding(target),
		p.is(a, bloodfang, crimsonMaw) && classkit.Up(p.gore):
		crit += 100
	case p.is(a, veinburst, reave) && p.Has(killerInstinct):
		crit += min(50, p.G.CurrentRage()*p.Value(killerInstinct, 0)/1000)
	}
	return crit
}

// beforeCast notes the Rage the character had before it paid for the cast, and whether it takes all the
// Pooled Vitality.
func (p *Bloodmage) beforeCast(sim *core.Simulation, _ *core.Unit, a *coac.Ability) {
	p.raged = p.G.CurrentRage()
	if costsRage(a) {
		p.raged += float64(a.ManaCost) / 10 * p.costShare(a)
	}
	if p.is(a, bloodbolt, heartbreak, tide, animated) {
		p.empties(sim)
	}
	// The server gives the power as the spell launches, so its own hit has it, and a miss gives it too
	// (spell_ascension_bloodmage_empowered).
	if p.emptying && p.is(a, heartbreak) {
		p.powers.Activate(sim)
		p.viscerals.Activate(sim)
	}
}

// afterCast is what a cast of the character's brings once its hits are dealt.
func (p *Bloodmage) afterCast(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	if p.costsHealth(a) {
		p.thirsty(sim)
		p.pool(sim, 1)
	}
	p.sated(sim, target, a)
	p.savaged(sim, target, a)
	p.howled(sim, target, a)
	p.woven(sim, target, a)
}

// registerMoonBlast is Bloodmoon Blast, for its Rage too.
func (p *Bloodmage) registerMoonBlast(a *coac.Ability) *core.Spell {
	e := p.Ability(moonRage).Effect(1)
	low, high := e.Range()
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			// The spell gives what it rolls from its own number on.
			p.enrage(sim, a.Value(1)+float64(high-low)*sim.RandomFloat("Bloodmoon Blast's Rage"))
		}
		p.consumesSores(sim, hit)
		if p.essences != nil && hit.Dealt > 0 {
			p.essences.Add(sim, hit.Target, hit.Dealt)
		}
	}})
}

// registerTorment is Taldaram's Torment.
func (p *Bloodmage) registerTorment(a *coac.Ability) *core.Spell {
	return p.Afflict(p.torments, classkit.Strike{Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed {
			return
		}
		if p.parasites != nil {
			p.parasites.Get(hit.Target).Activate(sim)
		}
		if p.corrupts != nil && isType(hit.Target, proto.MobType_MobTypeHumanoid, proto.MobType_MobTypeBeast) {
			p.corrupts.Get(hit.Target).Activate(sim)
		}
	}})
}

// tormented is what a tick of Taldaram's Torment brings besides its damage.
func (p *Bloodmage) tormented(sim *core.Simulation, _ *core.Unit) {
	p.enrage(sim, p.Value(tormentRage, 0))
	classkit.Stack(sim, p.acuities)
}

// registerBloodbolt is Bloodbolt.
func (p *Bloodmage) registerBloodbolt(a *coac.Ability) *core.Spell {
	s := classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: func() int { return 1 + int(classkit.Stacks(p.sovereigns)) }}
	s.Mult = func(*core.Simulation, *core.Unit) float64 {
		if p.Has(nightFeast) {
			return 1 + p.raged/100
		}
		return 1
	}
	s.Nth = func(n int) float64 {
		if n == 0 && p.emptying {
			return 1 + p.Value(emptied, 0)/100
		}
		return 1
	}
	s.Each = func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Dealt <= 0 {
			return
		}
		if p.Has(swarm) && p.torments.Spell != nil && p.torments.Up(hit.Target) {
			p.torments.LastFor(sim, hit.Target, classkit.Length(p.torments.A))
		}
		if p.Has(battleweaver) {
			p.launches(sim, hit.Target, 1)
		}
	}
	return p.Fire(s)
}

// registerRupture is Sanguine Rupture, on every enemy near, with Rage for each.
func (p *Bloodmage) registerRupture(a *coac.Ability) *core.Spell {
	h := p.Ability(ruptureHit)
	base := func(sim *core.Simulation, spell *core.Spell, _ *core.Unit) float64 {
		return a.Roll(sim, 0) + p.Power(h, 0, false, spell)
	}
	energize := p.Ability(ruptureRage)
	return p.Fire(classkit.Strike{A: h, Cast: a, Base: base, Targets: all, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.enrage(sim, energize.Roll(sim, 1))
			if p.grounds != nil && len(p.Enemies(hit.Target, 0)) >= groundAt {
				p.grounds.Apply(sim, hit.Target)
			}
		}
		p.consumesSores(sim, hit)
	}})
}

// registerAnimated is Animated Blood: the amalgams that were there make way for the new ones.
func (p *Bloodmage) registerAnimated(a *coac.Ability) *core.Spell {
	h := p.Ability(bloodStrike)
	brood := 0
	p.OnReset(func() { brood = 0 })
	return p.Use(a, nil, func(sim *core.Simulation, target *core.Unit) {
		n := max(1, int(a.Value(0)))
		if p.emptying {
			n++
		}
		long := classkit.Length(a)
		if p.Has(constructor) {
			long += time.Duration(classkit.Stacks(p.thirsts)) * millis(p.Value(constructor, 0))
		}
		brood++
		mine := brood
		mult := func() float64 {
			mult := 1.0
			if p.Has(vampyrLord) {
				mult *= 1 + p.Value(vampyrLord, 0)/100
			}
			return mult * (1 + p.Value(packled, 0)/100*classkit.Stacks(p.packed))
		}
		strike := func(sim *core.Simulation) {
			if brood == mine {
				classkit.CreatureHit(sim, p.strikes, target, (h.Roll(sim, 0)+p.Power(h, 0, false, p.strikes))*mult())
			}
		}
		swing := func(sim *core.Simulation) {
			if brood == mine {
				power := bloodPower * (p.strikes.SpellPower() + p.G.GetStat(intellect))
				dealt := float64(p.G.Level)*swingLevel*(1+0.5*sim.RandomFloat("Amalgam's swing")) + power/14*bloodSwing.Seconds()
				classkit.CreatureHit(sim, p.swings, target, dealt*mult())
			}
		}
		for i := 0; i < n; i++ {
			classkit.After(sim, bloodFirst, func(sim *core.Simulation) {
				classkit.Every(sim, bloodEvery, 1+int((long-bloodFirst)/bloodEvery), true, strike)
			})
			classkit.Every(sim, bloodSwing, int(long/bloodSwing), false, swing)
		}
	})
}

// registerBloodTap is Blood Tap: Rage for health.
func (p *Bloodmage) registerBloodTap(a *coac.Ability) *core.Spell {
	return p.Use(a, nil, func(sim *core.Simulation, _ *core.Unit) { p.enrage(sim, mostRage*a.Value(0)/100) })
}

// mostRage is the most Rage there can be, in tenths.
const mostRage = 1000

// registerRavenous is Ravenous Strike, for its Rage too.
func (p *Bloodmage) registerRavenous(a *coac.Ability) *core.Spell {
	low, high := p.Ability(meleeRage).Effect(0).Range()
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if hit.Landed {
			p.enrage(sim, a.Value(1)+float64(high-low)*sim.RandomFloat("Ravenous Strike's Rage"))
		}
	}})
}

// registerClawSweep is Claw Sweep, on every enemy near.
func (p *Bloodmage) registerClawSweep(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 0), Targets: all})
}

// registerLunge is Lunge, with its Rage.
func (p *Bloodmage) registerLunge(a *coac.Ability) *core.Spell {
	return p.Fire(classkit.Strike{A: a, Base: p.Rolled(a, 1), Targets: one, Each: func(sim *core.Simulation, hit classkit.Blow) {
		if !hit.Landed {
			return
		}
		p.enrage(sim, p.Value(lungeRage, 0))
		if p.Has(cruelIntent) {
			// Three swings more at once.
			for i := 0; i < int(p.Value(cruelSwings, 0)); i++ {
				p.apart(func() { p.G.AutoAttacks.MHAuto().Cast(sim, hit.Target) })
			}
		}
	}})
}
