package guardian

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/classkit"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The spells every Guardian has, and what its casts and hits bring whatever its spec. Each is registered when
// the character has it, so the generic player leaves it alone; its other spells stay the generic player's.
type class struct {
	// opening is whether Reprisal can be cast, which a block or a talent allows, and answers its charges.
	opening *core.Aura
	answers *classkit.Charges
	// sundered is Ram's debuff, and perilous Glorious Arena's, whose stacks gore the target.
	sundered core.AuraArray
	perilous core.AuraArray
	gore     *core.Spell
	gored    float64

	valor *core.Aura
	again *core.Spell
	// enchant is the Reinforcement on the shield.
	enchant *core.Aura
}

func (p *Guardian) registerClass() {
	p.opening = p.BuffNamed("Reprisal Ready", reprisalReady)
	p.answers = p.NewCharges(reprisals, reprisalRecharge)
	p.sundered = p.ArmorCut(ramSunder, p.Value(ramSunder, 0))

	p.valor = p.Hasted(p.Buff(chivalry), classkit.SpeedMelee, p.Value(chivalry, 0))
	p.Grows(p.valor, stats.Strength, p.Value(chivalry, 1))
	p.Gives(p.valor, classkit.CritChance(p.Value(chivalry, 2)))

	if p.Has(glorious) {
		p.perilous = p.Debuffs(peril, func(_ *core.Unit, aura *core.Aura) { aura.MaxStacks = mostPeril })
		p.gore = p.Free(classkit.Strike{A: p.Ability(perilHit), Base: func(*core.Simulation, *core.Spell, *core.Unit) float64 {
			return float64(int(p.AP() * perilPower * p.gored))
		}})
	}
	if p.Has(valiantWarrior) {
		p.again = p.Copy(valiantStrike)
	}
	if p.Has(knightsAdvantage) {
		p.Versus(p.Value(knightsAdvantage, 0), proto.MobType_MobTypeHumanoid)
	}
	if p.Has(energetic) {
		every := time.Duration(p.Ability(energetic).Effect(0).Amplitude) * time.Millisecond
		p.G.RegisterResetEffect(func(sim *core.Simulation) {
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{Period: every, OnAction: func(sim *core.Simulation) {
				p.restore(sim, p.Value(energetic, 0))
			}})
		})
	}
}

const (
	// reprisals are Reprisal's charges, each back reprisalRecharge after the last (the client's spell charges).
	reprisals        = 2
	reprisalRecharge = 6 * time.Second
	// mostPeril is how many stacks of Peril stun the target, which takes them, and perilPower the share of attack
	// power each deals when a Pulverize takes them.
	mostPeril  = 5
	perilPower = 0.1
)

// builders are how each spell is registered, by its first rank.
func (p *Guardian) builders() map[int]func(*coac.Ability) *core.Spell {
	return map[int]func(*coac.Ability) *core.Spell{
		pulverize:      p.registerPulverize,
		ram:            p.registerRam,
		broadSweep:     p.registerSweep,
		reprisal:       p.registerReprisal,
		glorious:       p.registerArena,
		grandEntrance:  p.registerEntrance,
		pressTheAttack: p.registerPress,
		chivalry:       p.registerChivalry,
		raiseShield:    p.registerRaise,
		knightsCalling: p.registerCalling,

		assaultFormation: p.registerFormation,
		towerFormation:   p.registerFormation,
		lineFormation:    p.registerFormation,

		jagged:   p.registerJagged,
		weighted: p.registerWeighted,

		valiance:   p.registerValiance,
		supremacy:  p.registerSupremacy,
		mightOfArm: p.registerMight,

		centurion:    p.registerCenturion,
		finalVerdict: p.registerVerdict,

		harrowingMelody: p.registerMelody,
		herosMarch:      p.registerMarch,
		battleDrums:     p.registerDrums,
		songOfBattle:    p.registerSong,
		voiceOfAnAngel:  p.registerVoice,
		conquest:        p.registerBanner,
		swiftness:       p.registerBanner,
		inspiring:       p.registerInspiring,
		championsCall:   p.registerChampions,

		heavyBlow: p.registerHeavyBlow,
		hammer:    p.registerHammer,

		// These guard, heal, move or hinder, or wait for a block, and nothing attacks the character. Spear Throw and
		// Battle Rush ask for 8 yards between the character and its target.
		netThrow: p.Nothing, battleRush: p.Nothing, advance: p.Nothing, guard: p.Nothing, reclaim: p.Nothing,
		heroicResolve: p.Nothing, shieldTaunt: p.Nothing, shieldOfDenial: p.Nothing, turnTheBlade: p.Nothing,
		unyielding: p.Nothing, callToArms: p.Nothing, cavalryCharge: p.Nothing, burden: p.Nothing,
		peakPosture: p.Nothing, brace: p.Nothing, shrugItOff: p.Nothing, reflective: p.Nothing,
		counterStance: p.Nothing, recovery: p.Nothing, warding: p.Nothing, rallying: p.Nothing,
		spiked: p.Nothing, poised: p.Nothing, magicWard: p.Nothing, spearThrow: p.Nothing, liberation: p.Nothing,
		holdTheLine: p.Nothing, bastion: p.Nothing,
	}
}

// gate is what a spell asks for besides its cost and cooldown: its formation, an opening for Reprisal, and a weak
// target for Final Verdict.
func (p *Guardian) gate(a *coac.Ability) core.CanCastCondition {
	switch {
	case p.is(a, reprisal):
		return func(*core.Simulation, *core.Unit) bool { return p.opening.IsActive() && p.answers.Left() > 0 }
	case p.is(a, finalVerdict):
		return func(sim *core.Simulation, _ *core.Unit) bool { return sim.IsExecutePhase35() }
	}
	return p.formed(a)
}

// costShare is what the buffs on the character leave of a spell's Energy.
func (p *Guardian) costShare(a *coac.Ability) float64 {
	song := p.Has(inspiringLeader) && p.is(a, pulverize, broadSweep)
	switch {
	case song && classkit.Up(p.taste),
		p.is(a, pulverize) && !song && (classkit.Up(p.freely) || classkit.Up(p.knighted)),
		p.is(a, broadSweep) && classkit.Up(p.freely),
		p.is(a, ram) && classkit.Up(p.elegant):
		return 0
	case p.is(a, broadSweep):
		return 1 + p.Value(earthsplitterUp, 1)/100*classkit.Stacks(p.splitting)
	}
	return 1
}

// moreDamage is what the buffs on the character and the target's debuffs multiply the damage of one of the class's
// spells by.
func (p *Guardian) moreDamage(_ *core.Simulation, a *coac.Ability, target *core.Unit, ticks bool) float64 {
	mult := 1.0
	if a.SchoolMask&classkit.Physical == 0 && classkit.On(p.dissonant, target) {
		mult *= 1 + dissonance
	}
	if ticks {
		return mult
	}
	switch {
	case p.is(a, ram):
		if classkit.Up(p.executing) {
			mult *= 1 + p.Value(executioner, 0)/100
		}
		if classkit.Up(p.piped) {
			mult *= 1 + p.Value(piedPiperUp, 0)/100
		}
	case p.ballad(a):
		if classkit.Up(p.taste) {
			mult *= 1 + p.Value(harrowingTaste, 1)/100
		}
	case p.is(a, pulverize):
		if classkit.Up(p.knighted) {
			mult *= 1 + p.Value(valiantKnightUp, 1)/100
		}
	}
	return mult
}

// moreCrit is the crit chance, in percent, that the moment gives a spell.
func (p *Guardian) moreCrit(_ *core.Simulation, a *coac.Ability, _ *core.Unit) float64 {
	switch {
	case p.ballad(a) && classkit.Up(p.taste):
		return p.Value(harrowingTaste, 2)
	case p.is(a, ram) && classkit.Up(p.elegant):
		return p.Value(elegantUp, 1)
	case p.is(a, centurion) && p.wields(proto.WeaponType_WeaponTypeAxe):
		return p.Value(centurionAxe, 0)
	}
	return 0
}

// armorLeft is the share of the target's armor that counts against a spell.
func (p *Guardian) armorLeft(a *coac.Ability, _ *core.Unit) float64 {
	if p.is(a, centurion) && p.wields(proto.WeaponType_WeaponTypeMace) {
		return 1 + p.Value(centurionMace, 0)/100
	}
	return 1
}

// afterCast is what a cast of the character's brings once its hits are dealt (HandleAscensionClassMechanicsCast,
// HandleAscensionGuardianResourceCast and spell_ascension_guardian_ability::After). What the cast used of the
// character's buffs goes first.
func (p *Guardian) afterCast(sim *core.Simulation, target *core.Unit, a *coac.Ability) {
	switch {
	case p.is(a, ram):
		for _, used := range []*core.Aura{p.executing, p.piped, p.elegant} {
			if classkit.Up(used) {
				used.Deactivate(sim)
			}
		}
		if p.Has(gloryTalent) {
			p.glorify(sim)
		}
		fill(sim, p.rung)
	case p.is(a, pulverize):
		classkit.Spend(sim, p.freely)
		if classkit.Up(p.knighted) {
			p.knighted.Deactivate(sim)
		}
	case p.is(a, broadSweep):
		classkit.Spend(sim, p.freely)
		classkit.Stack(sim, p.splitting)
	case p.ballad(a):
		p.sung(sim, target, a)
	}
	if p.is(a, ram, pulverize) || p.conqueror(a) {
		if p.Has(guardbreaker) && sim.Proc(guardbreakerChance, "Guardbreaker") {
			classkit.Ready(sim, p.Casts[ram])
		}
	}
	if p.is(a, ram, pulverize) && p.fighting != nil {
		p.fighting.Deactivate(sim)
		p.fighting.Activate(sim)
	}
}

// guardbreakerChance is how often Ram and Pulverize have Ram ready again, and kingsGuardChance Raise Shield.
const (
	guardbreakerChance = 0.20
	kingsGuardChance   = 0.10
)

// kingly is King's Guard: a hit of Ram or Pulverize has Raise Shield ready again, now and then.
func (p *Guardian) kingly(sim *core.Simulation, hit classkit.Blow) {
	if hit.Dealt > 0 && p.Has(kingsGuard) && sim.CurrentTime >= p.guardAgain && sim.Proc(kingsGuardChance, "King's Guard") {
		p.guardAgain = sim.CurrentTime + time.Second
		classkit.Ready(sim, p.Casts[raiseShield])
	}
}
