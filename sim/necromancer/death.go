package necromancer

import (
	"math"
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/coac/generic"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// SpecDeath is Death's spec ID.
const SpecDeath = 34

// Death's spells and talents, by spell ID.
const (
	cryptSwarmHit        = 800343 // Crypt Swarm's damage, each tick of its channel.
	cryptSwarmEnergize   = 800344 // Crypt Swarm's Runic Power, each tick.
	cryptPlague          = 570131 // The stacking disease the Plague talents apply.
	cryptPlagueTalent    = 92121  // Crypt Swarm's hits apply Crypt Plague, Lichfrost's two stacks.
	parasiticInfestation = 804272 // Flesh to Worms' Runic Power, each tick.
	plagueRevenant       = 806321 // Crits apply Crypt Plague.
	foulContagion        = 300965 // Crypt Plague extends Flesh to Worms...
	foulContagionTime    = 301337 // ...by its first effect's value, in ms.
	rottingFleshWorms    = 301304 // Flesh to Worms' ticks are hasted.
	damnation            = 806149 // More Shadow damage, doubled below 35% health; by rank.
	damnationHigh        = 807925
	plagueScience        = 704163 // Diseases and Crypt Swarm deal 125% more below 20% health.
	fiend                = 707627 // Lichfrost deals 30% more to a diseased target.
	lichplagueBonus      = 704291 // Lichplague's damage per disease on the target.
	wakingCrypts         = 570136 // Crypt Swarm deals 4% more per disease on the target.
	masterOfDeath        = 806328 // Command: Undead applies Crypt Plague.
	festeringDecay       = 806324 // Command: Undead casts...
	festeringDecayDebuff = 806325 // ...more magic damage taken, on the target.
	rotFetishist         = 805675 // Virulency casts...
	rotFetishistBuff     = 573223 // ...a buff while which the caster's periodic damage...
	rotFetishistCopy     = 573242 // ...deals a fifth again in Shadow.

	// SPELL_ATTR5_HASTE_AFFECT_DURATION: the spell's periodic ticks are hasted.
	attr5HasteAffectsDuration = 0x2000
)

// The Necromancer's diseases the sim casts, by name: the server knows a disease by its dispel type
// (Disease), or by Crypt Plague's and Lichplague's IDs.
var diseaseNames = map[string]bool{
	"Flesh to Worms":    true,
	"Plague of Undeath": true,
	"Lichplague":        true,
	"Harvest Plague":    true,
}

// Death is the Death Necromancer's spells and talents: diseases, Crypt Swarm and Crypt Plague.
type Death struct {
	necro

	// diseases are the disease spells, Crypt Plague's among them; the server's damage factor counts
	// those on the target.
	diseases                                       []*core.Spell
	worms, plague, swarmHit, lichfrost, lichplague *core.Spell
	harvest                                        *core.Spell
	minions                                        *minions

	// rotFetishist is Rot Fetishist's buff and rotCopy its Shadow copy of the periodic damage.
	rotFetishist *core.Aura
	rotCopy      *core.Spell

	// extendWorms is how long Crypt Plague extends Flesh to Worms by (Foul Contagion).
	extendWorms time.Duration
	// damnation is Damnation's Shadow damage increase, as a fraction; lichplaguePer is Lichplague's
	// per disease on the target.
	damnation, lichplaguePer float64
}

// newDeath builds the spec with its minions, which are pets: they must be there when the character
// is built.
func newDeath(g *generic.Generic) generic.Spec {
	d := &Death{necro: necro{g: g}}
	d.minions = d.buildMinions()
	return d
}

func (d *Death) Initialize(g *generic.Generic) {
	_, spells := coac.SimData()
	d.initClass()
	d.minions.register()
	if d.has(foulContagion) {
		if s := spells.Spell(foulContagionTime); s != nil {
			d.extendWorms = time.Duration(math.Abs(g.AbilityOf(s).Value(0))) * time.Millisecond
		}
	}
	for _, id := range []int{damnationHigh, damnation} {
		if d.has(id) {
			d.damnation = g.AbilityOf(spells.Spell(id)).Value(1) / 100
			break
		}
	}
	if s := spells.Spell(lichplagueBonus); s != nil {
		d.lichplaguePer = g.AbilityOf(s).Value(0) / 100
	}
	d.registerCryptPlague()
	d.registerRotFetishist()
	for _, id := range g.Coac.LearnedSpells(spells) {
		s := spells.Spell(id)
		if s == nil || s.SpellFamilyName != familyNecromancer || s.IsPassive() {
			continue
		}
		if g.GetSpell(core.ActionID{SpellID: int32(s.ID)}) != nil {
			continue
		}
		switch {
		case diseaseNames[s.SpellName]:
			d.registerDisease(s)
		case s.SpellName == "Crypt Swarm":
			d.registerCryptSwarm(s)
		case s.SpellName == "Virulency":
			d.registerVirulency(s)
		case isLichfrost(s) && d.lichfrost == nil:
			d.lichfrost = d.registerLichfrost(s)
		case isBlight(s):
			d.registerBlight(s)
		default:
			d.registerClassSpell(s)
		}
	}
	d.registerPlagueProcs()
	d.registerCommandTalents()
	for _, target := range g.Env.Encounter.TargetUnits {
		target.AddDynamicDamageTakenModifier(d.factor)
	}
}

func (d *Death) Reset(_ *core.Simulation) {}

// registerDisease is one of the diseases: its periodic damage, which a refresh by Virulency keeps
// (the server refreshes the aura's duration alone). Flesh to Worms' ticks can crit at the caster's
// spell crit (the server's class script), and give Runic Power (Parasitic Infestation, which the
// server casts at each tick). Plague of Undeath's ticks are hasted, and Flesh to Worms' are with
// Rotting Flesh.
func (d *Death) registerDisease(s *coac.Spell) {
	g := d.g
	_, spells := coac.SimData()
	a := withCoefficients(g.AbilityOf(s))
	config := g.DamageSpellConfig(a)
	isWorms := s.SpellName == "Flesh to Worms"
	config.Dot.AffectedByCastSpeed = s.AttributesEx5&attr5HasteAffectsDuration != 0 || isWorms && d.has(rottingFleshWorms)
	snapshot := config.Dot.OnSnapshot
	config.Dot.OnSnapshot = func(sim *core.Simulation, target *core.Unit, dot *core.Dot, rollover bool) {
		if rollover {
			return
		}
		snapshot(sim, target, dot, rollover)
		if isWorms {
			dot.SnapshotCritChance = dot.Spell.SpellCritChance(target)
		}
	}
	if isWorms {
		energize := g.AbilityOf(spells.Spell(parasiticInfestation))
		d.rpMetricsFor(parasiticInfestation)
		config.Dot.OnTick = func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeSnapshotCrit)
			d.gainRP(sim, parasiticInfestation, energize.Roll(sim, 1)/10)
		}
	}
	spell := g.RegisterSpell(config)
	d.diseases = append(d.diseases, spell)
	switch s.SpellName {
	case "Flesh to Worms":
		d.worms = spell
	case "Lichplague":
		d.lichplague = spell
	case "Harvest Plague":
		d.harvest = spell
	}
}

// registerCryptPlague is Crypt Plague, which the talents apply in stacks: each stack deals its
// damage every 2 sec. A new stack doesn't refresh it.
func (d *Death) registerCryptPlague() {
	g := d.g
	_, spells := coac.SimData()
	s := spells.Spell(cryptPlague)
	a := withCoefficients(g.AbilityOf(s))
	n, period, _ := a.Ticks(0)
	maxStacks := int32(a.Mods.Apply(coac.SpellModMaxAuraStacks, float64(s.StackAmount)))
	tickMultiplier := a.DamageMultiplier(true)
	config := d.hitSpell(a)
	config.Dot = core.DotConfig{
		Aura:          core.Aura{Label: "Crypt Plague", MaxStacks: maxStacks},
		NumberOfTicks: n,
		TickLength:    period,
		OnSnapshot: func(sim *core.Simulation, target *core.Unit, dot *core.Dot, rollover bool) {
			if rollover {
				return
			}
			dot.SnapshotBaseDamage = a.Damage(sim, dot.Spell, 0, true) * tickMultiplier
			dot.SnapshotAttackerMultiplier = dot.Spell.AttackerDamageMultiplier(dot.Spell.Unit.AttackTables[target.UnitIndex])
		},
		OnTick: func(sim *core.Simulation, target *core.Unit, dot *core.Dot) {
			base := dot.SnapshotBaseDamage
			dot.SnapshotBaseDamage *= float64(dot.GetStacks())
			dot.CalcAndDealPeriodicSnapshotDamage(sim, target, dot.OutcomeTick)
			dot.SnapshotBaseDamage = base
		},
	}
	config.ApplyEffects = func(*core.Simulation, *core.Unit, *core.Spell) {}
	d.plague = g.RegisterSpell(config)
	d.diseases = append(d.diseases, d.plague)
}

// addPlague is the server's Plague: stacks of Crypt Plague, up to its most, and with Foul
// Contagion a longer Flesh to Worms.
func (d *Death) addPlague(sim *core.Simulation, target *core.Unit, stacks int32) {
	dot := d.plague.Dot(target)
	if dot.IsActive() {
		dot.SetStacks(sim, min(dot.MaxStacks, dot.GetStacks()+stacks))
	} else {
		dot.Apply(sim)
		dot.SetStacks(sim, min(dot.MaxStacks, stacks))
	}
	if d.extendWorms > 0 && d.worms != nil {
		if worms := d.worms.Dot(target); worms.IsActive() {
			worms.UpdateExpires(worms.ExpiresAt() + d.extendWorms)
		}
	}
}

// registerPlagueProcs is what applies Crypt Plague: Crypt Swarm's hits (one stack) and
// Lichfrost's (two) with the Crypt Plague talent, and the caster's crits with Plague Revenant.
func (d *Death) registerPlagueProcs() {
	talent, revenant := d.has(cryptPlagueTalent), d.has(plagueRevenant)
	if !talent && !revenant {
		return
	}
	onHit := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
		if !result.Landed() || spell == d.plague {
			return
		}
		if talent {
			switch spell {
			case d.swarmHit:
				d.addPlague(sim, result.Target, 1)
			case d.lichfrost:
				d.addPlague(sim, result.Target, 2)
			}
		}
		if revenant && result.DidCrit() {
			d.addPlague(sim, result.Target, 1)
		}
	}
	core.MakePermanent(d.g.RegisterAura(core.Aura{
		Label: "Crypt Plague Procs",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			onHit(sim, spell, result)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			onHit(sim, spell, result)
		},
	}))
}

// registerCryptSwarm is Crypt Swarm: a channel whose every tick deals its first effect's value in
// Shadow (the server gives its triggered hit the channel's amount) and gives Runic Power.
func (d *Death) registerCryptSwarm(s *coac.Spell) {
	g := d.g
	_, spells := coac.SimData()
	a := g.AbilityOf(s)
	hitA := g.AbilityOf(spells.Spell(cryptSwarmHit))
	energize := g.AbilityOf(spells.Spell(cryptSwarmEnergize))
	n, period, atApply := a.Ticks(0)
	hc := d.hitSpell(hitA)
	hc.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		spell.CalcAndDealDamage(sim, target, a.Roll(sim, 0), spell.OutcomeMagicHitAndCrit)
	}
	d.swarmHit = g.RegisterSpell(hc)
	d.rpMetricsFor(int32(s.ID))
	tick := func(sim *core.Simulation, target *core.Unit) {
		d.swarmHit.Cast(sim, target)
		d.gainRP(sim, int32(s.ID), energize.Roll(sim, 1)/10)
	}

	config := g.SpellConfig(a)
	config.ProcMask = core.ProcMaskEmpty
	config.Flags |= core.SpellFlagChanneled
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), nil)
	config.Dot = core.DotConfig{
		Aura:                core.Aura{Label: "Crypt Swarm"},
		NumberOfTicks:       n,
		TickLength:          period,
		AffectedByCastSpeed: s.AttributesEx5&attr5HasteAffectsDuration != 0,
		OnTick: func(sim *core.Simulation, target *core.Unit, _ *core.Dot) {
			tick(sim, target)
		},
	}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		dot := spell.Dot(target)
		dot.Apply(sim)
		if atApply {
			tick(sim, target)
		}
		g.WaitUntil(sim, dot.ExpiresAt())
	}
	g.RegisterSpell(config)
}

// registerVirulency is Virulency: every disease of the caster's on the target refreshed, its
// damage kept. It needs a disease on the target. (Infesting another target isn't simmed: the sim
// fights one.)
func (d *Death) registerVirulency(s *coac.Spell) {
	g := d.g
	config := g.SpellConfig(g.AbilityOf(s))
	config.ProcMask = core.ProcMaskEmpty
	config.ExtraCastCondition = g.Resource.Gate(int32(s.ID), func(_ *core.Simulation, target *core.Unit) bool {
		return d.diseasesOn(target) > 0
	})
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, _ *core.Spell) {
		for _, disease := range d.diseases {
			if dot := disease.Dot(target); dot.IsActive() {
				dot.Rollover(sim)
			}
		}
		if d.rotFetishist != nil {
			d.rotFetishist.Activate(sim)
		}
	}
	g.RegisterSpell(config)
}

// registerRotFetishist is Rot Fetishist: Virulency's buff, while which each periodic hit of the
// caster's deals a fifth of its damage again in Shadow (the server's Copy, which can't crit and
// ignores the caster's and the target's modifiers).
func (d *Death) registerRotFetishist() {
	_, spells := coac.SimData()
	buff := spells.Spell(rotFetishistBuff)
	if !d.has(rotFetishist) || buff == nil || spells.Spell(rotFetishistCopy) == nil {
		return
	}
	d.rotCopy = d.g.RegisterSpell(core.SpellConfig{
		ActionID:         core.ActionID{SpellID: rotFetishistCopy},
		SpellSchool:      core.SpellSchoolShadow,
		ProcMask:         core.ProcMaskEmpty,
		Flags:            core.SpellFlagNoOnCastComplete | core.SpellFlagIgnoreModifiers,
		DamageMultiplier: 1,
		ThreatMultiplier: 1,
	})
	d.rotFetishist = d.g.RegisterAura(core.Aura{
		Label:    "Rot Fetishist",
		ActionID: core.ActionID{SpellID: rotFetishistBuff},
		Duration: time.Duration(buff.DurationMs()) * time.Millisecond,
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if result.Damage > 0 && spell != d.rotCopy {
				d.rotCopy.CalcAndDealDamage(sim, result.Target, result.Damage*0.2, d.rotCopy.OutcomeAlwaysHit)
			}
		},
	})
}

// registerCommandTalents is what Command: Undead does to its target besides command the minions:
// Master of Death's stack of Crypt Plague, and Festering Decay's debuff (the server's command
// script).
func (d *Death) registerCommandTalents() {
	g := d.g
	_, spells := coac.SimData()
	command := g.GetSpell(core.ActionID{SpellID: commandUndead})
	if command == nil {
		return
	}
	var debuffs core.AuraArray
	if s := spells.Spell(festeringDecayDebuff); s != nil && d.has(festeringDecay) {
		taken := 1 + g.AbilityOf(s).Value(0)/100
		schools := []stats.SchoolIndex{stats.SchoolIndexArcane, stats.SchoolIndexFire, stats.SchoolIndexFrost,
			stats.SchoolIndexHoly, stats.SchoolIndexNature, stats.SchoolIndexShadow}
		debuffs = g.NewEnemyAuraArray(func(target *core.Unit) *core.Aura {
			return target.GetOrRegisterAura(core.Aura{
				Label:    "Festering Decay",
				ActionID: core.ActionID{SpellID: festeringDecayDebuff},
				Duration: time.Duration(s.DurationMs()) * time.Millisecond,
				OnGain: func(aura *core.Aura, _ *core.Simulation) {
					for _, school := range schools {
						aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[school] *= taken
					}
				},
				OnExpire: func(aura *core.Aura, _ *core.Simulation) {
					for _, school := range schools {
						aura.Unit.PseudoStats.SchoolDamageTakenMultiplier[school] /= taken
					}
				},
			})
		})
	}
	master := d.has(masterOfDeath) && d.plague != nil
	if !master && debuffs == nil {
		return
	}
	apply := command.ApplyEffects
	command.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		apply(sim, target, spell)
		if master {
			d.addPlague(sim, target, 1)
		}
		if debuffs != nil {
			debuffs.Get(target).Activate(sim)
		}
	}
}

// diseasesOn is how many of the caster's diseases are on the target.
func (d *Death) diseasesOn(target *core.Unit) int {
	count := 0
	for _, disease := range d.diseases {
		if disease.Dot(target).IsActive() {
			count++
		}
	}
	return count
}

func (d *Death) isDisease(spell *core.Spell) bool {
	for _, disease := range d.diseases {
		if spell == disease {
			return true
		}
	}
	return false
}

// factor is the server's damage factor for Death's talents (necromancer_scaling's Factor): the
// target's health is the fight's time left.
func (d *Death) factor(sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
	if spell.Unit != &d.g.Unit || result.Damage <= 0 || spell.Flags.Matches(core.SpellFlagIgnoreModifiers) {
		return
	}
	factor := 1.0
	if d.damnation > 0 && spell.SpellSchool.Matches(core.SpellSchoolShadow) && sim.IsExecutePhase35() {
		factor *= (1 + 2*d.damnation) / (1 + d.damnation)
	}
	if sim.IsExecutePhase20() && d.has(plagueScience) && (spell == d.swarmHit || d.isDisease(spell)) {
		factor *= 2.25
	}
	switch spell {
	case d.lichfrost:
		if d.has(fiend) && d.diseasesOn(result.Target) > 0 {
			factor *= 1.3
		}
	case d.lichplague:
		factor *= 1 + float64(d.diseasesOn(result.Target))*d.lichplaguePer
	case d.swarmHit:
		if d.has(wakingCrypts) {
			factor *= 1 + float64(d.diseasesOn(result.Target))*0.04
		}
	case d.harvest:
		// Harvest Plague deals only periodic damage.
		factor *= 2 - sim.GetRemainingDurationPercent()
	}
	result.Damage *= factor
}

var deathStatus = generic.SpecStatus(SpecDeath, deathCoverages)

func (d *Death) TalentStatus(t *coac.TalentInfo, spell int) (proto.CoacTalentStatus, string) {
	return deathStatus(t, spell)
}
