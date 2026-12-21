package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The Spirit Beast, which Spirit Beast Master has a Wildwalker tame: a hunter's pet to the server (Guardian::InitStatsForLevel
// and spell_hun_generic_scaling). The sim plays a beast with Claw, which every focus dump is as good as, and no talents or
// family skill of its own.
const (
	SpiritBeastMasterID = 92148
	// ClawID is the rank a level 60 beast has, and TamedPetID the passive that every tamed pet has.
	ClawID     = 3009
	TamedPetID = 17208
)

const (
	// A level 60 pet's Strength is 136: twice that less 20 is its attack power, and it has 57% of its owner's melee on top
	// (spell_hun_generic_scaling, for a Primalist's pet).
	beastAttackPower = 2*136 - 20
	beastOwnerPower  = 0.57
	// beastAbilityPower is what a Primalist's pet's abilities add of its attack power, Claw's included, on top of the
	// data's 7%: 23.3% in all (primalist_pet_abilities).
	beastAbilityPower = 0.07 * (0.233/0.07 - 1)
	// Its swing is its level, a quarter less to a quarter more, and 25% more again as it's always happy with a Wildwalker.
	beastSwingMin = 45
	beastSwingMax = 75
	beastHappy    = 1.25
	beastCrit     = 5.0
	// ownerCritPast is the owner's melee crit chance that the beast doesn't get.
	ownerCritPast = 5.0

	beastFocus      = 100.0
	beastFocusRegen = 24.0
	beastFocusEvery = 4 * time.Second
)

// beast is the Spirit Beast, with what its owner's talents give it (beasttalents.go).
type beast struct {
	core.Pet
	p *Primalist

	claw *core.Spell
	// clawFocus is what Claw costs, and clawGCD the global cooldown it starts.
	clawFocus float64
	clawGCD   time.Duration
	focus     float64
	// free is when it can use Claw again.
	free time.Duration

	beastTalents
}

// newBeast adds the Spirit Beast of a character that has one. It must be there as the character is built.
func (p *Primalist) newBeast() {
	if !p.Coac.Learned(SpiritBeastMasterID) {
		return
	}
	_, data := coac.SimData()
	b := &beast{p: p}
	base := stats.Stats{stats.AttackPower: beastAttackPower, stats.MeleeCrit: beastCrit * core.CritRatingPerCritChance}
	b.Pet = core.NewPet("Spirit Beast", &p.Character, base, b.inherit, true, false)
	b.PseudoStats.DamageDealtMultiplier *= 1 + auraValue(data.Spell(TamedPetID), coac.AuraModDamagePercentDone)/100
	b.EnableAutoAttacks(b, core.AutoAttackOptions{
		MainHand: core.Weapon{
			BaseDamageMin: beastSwingMin, BaseDamageMax: beastSwingMax,
			SwingSpeed: 2, NormalizedSwingSpeed: 2,
			AttackPowerPerDPS: core.DefaultAttackPowerPerDPS,
			CritMultiplier:    b.DefaultMeleeCritMultiplier(),
			SpellSchool:       core.SpellSchoolPhysical,
		},
		AutoSwingMelee: true,
	})
	b.AutoAttacks.MHConfig().DamageMultiplier *= beastHappy
	b.OnPetEnable = b.start
	p.beast = b
	p.AddPet(b)
}

// inherit is what the beast has of its owner's stats, as they change (live-2026-12-20): attack power from the melee one; the
// melee chance to hit, and 26/8 expertise for each 1% of it (spell_pet_hit_expertise_scalling); and the melee crit chance
// past 5% (Unit::GetUnitCriticalChance).
func (b *beast) inherit(owner stats.Stats) stats.Stats {
	hit := owner[stats.MeleeHit] / core.MeleeHitRatingPerHitChance
	return stats.Stats{
		stats.AttackPower: owner[stats.AttackPower] * beastOwnerPower,
		stats.MeleeHit:    owner[stats.MeleeHit],
		stats.Expertise:   hit * 26 / 8 * core.ExpertisePerQuarterPercentReduction,
		stats.MeleeCrit:   max(0, owner[stats.MeleeCrit]-ownerCritPast*core.CritRatingPerCritChance),
	}
}

func (b *beast) GetPet() *core.Pet { return &b.Pet }

func (b *beast) Initialize() {
	b.EnableDynamicStats(b.inherit)
	claw := b.p.Ability(ClawID)
	b.clawFocus, b.clawGCD = float64(claw.ManaCost), time.Duration(claw.StartRecoveryTime)*time.Millisecond
	// Its share of spell power is left out: the beast has none for Physical spells.
	_, power := claw.Coefficients(0, false)
	power += beastAbilityPower
	b.claw = b.ability(ClawID, core.SpellConfig{
		ApplyEffects: func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			spell.CalcAndDealDamage(sim, target, claw.Roll(sim, 0)+power*spell.MeleeAttackPower(), spell.OutcomeMeleeSpecialHitAndCrit)
		},
	})
}

// ability registers a physical strike of the beast's, which its owner's talents have it cast.
func (b *beast) ability(id int, config core.SpellConfig) *core.Spell {
	config.ActionID = core.ActionID{SpellID: int32(id)}
	config.SpellSchool = core.SpellSchoolPhysical
	config.ProcMask = core.ProcMaskMeleeMHSpecial
	config.Flags |= core.SpellFlagMeleeMetrics | core.SpellFlagNoOnCastComplete
	if config.DamageMultiplier == 0 {
		config.DamageMultiplier = 1
	}
	config.CritMultiplier = b.DefaultMeleeCritMultiplier()
	config.ThreatMultiplier = 1
	return b.RegisterSpell(config)
}

func (b *beast) Reset(_ *core.Simulation) {}

// ExecuteCustomRotation has nothing to do: attack casts its spells.
func (b *beast) ExecuteCustomRotation(_ *core.Simulation) {}

// start has the beast use Claw from the start of the fight, as often as its Focus lets it.
func (b *beast) start(sim *core.Simulation) {
	b.focus, b.free = beastFocus, 0
	b.resetTalents()
	core.StartPeriodicAction(sim, core.PeriodicActionOptions{
		Period: beastFocusEvery, OnAction: func(sim *core.Simulation) { b.gainFocus(sim, beastFocusRegen) },
	})
	b.attack(sim)
}

// gainFocus gives the beast Focus, which it uses at once if it can.
func (b *beast) gainFocus(sim *core.Simulation, amount float64) {
	if b == nil || !b.IsEnabled() {
		return
	}
	b.focus = min(beastFocus, b.focus+amount)
	b.attack(sim)
}

// attack has the beast use Claw, if it has the Focus and isn't still on its global cooldown, and again after that.
func (b *beast) attack(sim *core.Simulation) {
	if b.focus < b.clawFocus || sim.CurrentTime < b.free || !b.IsEnabled() {
		return
	}
	b.focus -= b.clawFocus
	b.free = sim.CurrentTime + b.clawGCD
	core.StartDelayedAction(sim, core.DelayedActionOptions{DoAt: b.free, OnAction: b.attack})
	b.claw.Cast(sim, b.CurrentTarget)
}

// boonOfTheBear is what the character's Boon of the Bear gives of attack power and of melee haste, in percent; ok is false
// without it.
func (p *Primalist) boonOfTheBear() (power, haste float64, ok bool) {
	_, data := coac.SimData()
	for _, e := range p.Coac.PassiveEffects(data) {
		if e.Buff == nil || e.Buff.ID != BoonOfTheBearID {
			continue
		}
		ok = true
		switch e.Aura {
		case coac.AuraModAttackPowerPct:
			power = float64(e.Value)
		case coac.AuraModMeleeHaste:
			haste = float64(e.Value)
		}
	}
	return power, haste, ok
}
