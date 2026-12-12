package core

import (
	"fmt"
	"math"

	"github.com/wowsims/wotlk/sim/core/proto"
)

const MaxRage = 100.0

// RageConversion turns damage into rage at a level (Unit::RewardRage): 230.6 at 60.
func RageConversion(level int) float64 {
	l := float64(level)
	c := 0.0091107836*l*l + 3.225598133*l + 4.2652911
	if level > 70 {
		c += 13.27 * (l - 70)
	}
	return c
}

// RageFactor is RageConversion at the character's level.
var RageFactor = RageConversion(CharacterLevel)

// SwingRage is the rage a melee auto attack gives, as Unit::RewardRage works it out: half of the
// damage's rage plus the weapon's speed factor (3.5 a second of speed for the main hand, 1.75 for
// the off hand, whole numbers only, doubled on a crit), at most twice the damage's rage, counted in
// tenths of a point.
func SwingRage(damage float64, speed float64, offHand bool, crit bool) float64 {
	return SwingRageMod(damage, speed, offHand, crit, 1)
}

// SwingRageMod is SwingRage with the MOD_RAGE_FROM_DAMAGE_DEALT auras' multiplier, which the game
// applies before it counts the rage in tenths.
func SwingRageMod(damage float64, speed float64, offHand bool, crit bool, multiplier float64) float64 {
	perSecond := 3.5
	if offHand {
		perSecond = 1.75
	}
	hitFactor := math.Floor(speed * perSecond)
	if crit {
		hitFactor *= 2
	}
	fromDamage := damage / RageFactor * 7.5
	rage := min((fromDamage+hitFactor)/2, fromDamage*2) * multiplier
	return math.Floor(rage*10) / 10
}

const ThreatPerRageGained = 5

// AddRageFromDamageDealt adds pct percent to MOD_RAGE_FROM_DAMAGE_DEALT's multiplier mid-fight, as
// a buff that changes it does; a negative pct takes it off. The game adds the auras up.
func (rb *rageBar) AddRageFromDamageDealt(pct float64) {
	rb.rageFromDamageDealt += pct / 100
}

// RageFromDamageDealt is MOD_RAGE_FROM_DAMAGE_DEALT's multiplier on the Rage her damage gives.
func (rb *rageBar) RageFromDamageDealt() float64 {
	return rb.rageFromDamageDealt
}

type rageBar struct {
	unit *Unit

	startingRage float64
	currentRage  float64
	// The most it holds, MaxRage unless a talent raises it.
	mostRage float64

	// MOD_RAGE_FROM_DAMAGE_DEALT's multiplier of auto attacks' rage.
	rageFromDamageDealt float64

	RageRefundMetrics *ResourceMetrics
}

type RageBarOptions struct {
	StartingRage   float64
	RageMultiplier float64
	MHSwingSpeed   float64
	OHSwingSpeed   float64
	// RageFromDamageDealtMultiplier scales auto attacks' rage before it's counted in tenths, as
	// MOD_RAGE_FROM_DAMAGE_DEALT does (Unit::RewardRage). 0 means 1.
	RageFromDamageDealtMultiplier float64
	// MoreRage is what a talent adds to MaxRage (MOD_INCREASE_ENERGY for Rage).
	MoreRage float64
}

func (unit *Unit) EnableRageBar(options RageBarOptions) {
	if options.RageFromDamageDealtMultiplier == 0 {
		options.RageFromDamageDealtMultiplier = 1
	}
	rageFromDamageTakenMetrics := unit.NewRageMetrics(ActionID{OtherID: proto.OtherAction_OtherActionDamageTaken})

	unit.SetCurrentPowerBar(RageBar)
	unit.RegisterAura(Aura{
		Label:    "RageBar",
		Duration: NeverExpires,
		OnReset: func(aura *Aura, sim *Simulation) {
			aura.Activate(sim)
		},
		OnSpellHitDealt: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if unit.GetCurrentPowerBar() != RageBar {
				return
			}
			if result.Outcome.Matches(OutcomeMiss) {
				return
			}

			var speed float64
			offHand := false
			if spell.ProcMask == ProcMaskMeleeMHAuto {
				speed = options.MHSwingSpeed
			} else if spell.ProcMask == ProcMaskMeleeOHAuto {
				speed = options.OHSwingSpeed
				offHand = true
			} else {
				return
			}

			damage := result.Damage
			if result.Outcome.Matches(OutcomeDodge | OutcomeParry) {
				// Rage is still generated for dodges/parries, based on the damage it WOULD have done.
				damage = result.PreOutcomeDamage
			}

			generatedRage := SwingRageMod(damage, speed, offHand, result.Outcome.Matches(OutcomeCrit), unit.rageBar.rageFromDamageDealt)
			generatedRage *= options.RageMultiplier

			var metrics *ResourceMetrics
			if spell.Cost != nil {
				metrics = spell.Cost.(*RageCost).ResourceMetrics
			} else {
				if spell.ResourceMetrics == nil {
					spell.ResourceMetrics = spell.Unit.NewRageMetrics(spell.ActionID)
				}
				metrics = spell.ResourceMetrics
			}
			unit.AddRage(sim, generatedRage, metrics)
		},
		OnSpellHitTaken: func(aura *Aura, sim *Simulation, spell *Spell, result *SpellResult) {
			if unit.GetCurrentPowerBar() != RageBar {
				return
			}
			generatedRage := result.Damage * 2.5 / RageFactor
			unit.AddRage(sim, generatedRage, rageFromDamageTakenMetrics)
		},
	})

	// Not a real spell, just holds metrics from rage gain threat.
	unit.RegisterSpell(SpellConfig{
		ActionID: ActionID{OtherID: proto.OtherAction_OtherActionRageGain},
	})

	unit.rageBar = rageBar{
		unit:                unit,
		startingRage:        max(0, min(options.StartingRage, MaxRage+options.MoreRage)),
		mostRage:            MaxRage + options.MoreRage,
		rageFromDamageDealt: options.RageFromDamageDealtMultiplier,
		RageRefundMetrics:   unit.NewRageMetrics(ActionID{OtherID: proto.OtherAction_OtherActionRefund}),
	}
}

func (unit *Unit) HasRageBar() bool {
	return unit.rageBar.unit != nil
}

func (rb *rageBar) CurrentRage() float64 {
	return rb.currentRage
}

func (rb *rageBar) AddRage(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	if amount < 0 {
		panic("Trying to add negative rage!")
	}

	newRage := min(rb.currentRage+amount, rb.mostRage)
	metrics.AddEvent(amount, newRage-rb.currentRage)

	if sim.Log != nil {
		rb.unit.Log(sim, "Gained %0.3f rage from %s (%0.3f --> %0.3f).", amount, metrics.ActionID, rb.currentRage, newRage)
	}

	rb.currentRage = newRage
	if !sim.Options.Interactive {
		rb.unit.Rotation.DoNextAction(sim)
	}
}

func (rb *rageBar) SpendRage(sim *Simulation, amount float64, metrics *ResourceMetrics) {
	if amount < 0 {
		panic("Trying to spend negative rage!")
	}

	newRage := rb.currentRage - amount
	metrics.AddEvent(-amount, -amount)

	if sim.Log != nil {
		rb.unit.Log(sim, "Spent %0.3f rage from %s (%0.3f --> %0.3f).", amount, metrics.ActionID, rb.currentRage, newRage)
	}

	rb.currentRage = newRage
}

func (rb *rageBar) reset(_ *Simulation) {
	if rb.unit == nil {
		return
	}

	rb.currentRage = rb.startingRage
}

func (rb *rageBar) doneIteration() {
	if rb.unit == nil {
		return
	}

	rageGainSpell := rb.unit.GetSpell(ActionID{OtherID: proto.OtherAction_OtherActionRageGain})

	for _, resourceMetrics := range rb.unit.Metrics.resources {
		if resourceMetrics.Type != proto.ResourceType_ResourceTypeRage {
			continue
		}
		if resourceMetrics.ActionID.SameActionIgnoreTag(ActionID{OtherID: proto.OtherAction_OtherActionDamageTaken}) {
			continue
		}
		if resourceMetrics.ActionID.SameActionIgnoreTag(ActionID{OtherID: proto.OtherAction_OtherActionRefund}) {
			continue
		}
		if resourceMetrics.ActualGain <= 0 {
			continue
		}

		// Need to exclude rage gained from white hits. Rather than have a manual list of all IDs that would
		// apply here (autos, WF attack, sword spec procs, etc), just check if the effect caused any damage.
		sourceSpell := rb.unit.GetSpell(resourceMetrics.ActionID)
		if sourceSpell != nil && sourceSpell.SpellMetrics[0].TotalDamage > 0 {
			continue
		}

		rageGainSpell.SpellMetrics[0].Casts += resourceMetrics.EventsForCurrentIteration()
		rageGainSpell.ApplyAOEThreatIgnoreMultipliers(resourceMetrics.ActualGainForCurrentIteration() * ThreatPerRageGained)
	}
}

type RageCostOptions struct {
	Cost float64

	Refund        float64
	RefundMetrics *ResourceMetrics // Optional, will default to unit.RageRefundMetrics if not supplied.
}
type RageCost struct {
	Refund          float64
	RefundMetrics   *ResourceMetrics
	ResourceMetrics *ResourceMetrics
}

func newRageCost(spell *Spell, options RageCostOptions) *RageCost {
	spell.DefaultCast.Cost = options.Cost
	if options.Refund > 0 && options.RefundMetrics == nil {
		options.RefundMetrics = spell.Unit.RageRefundMetrics
	}

	return &RageCost{
		Refund:          options.Refund * options.Cost,
		RefundMetrics:   options.RefundMetrics,
		ResourceMetrics: spell.Unit.NewRageMetrics(spell.ActionID),
	}
}

func (rc *RageCost) MeetsRequirement(_ *Simulation, spell *Spell) bool {
	spell.CurCast.Cost = spell.ApplyCostModifiers(spell.CurCast.Cost)
	return spell.Unit.CurrentRage() >= spell.CurCast.Cost
}
func (rc *RageCost) CostFailureReason(sim *Simulation, spell *Spell) string {
	return fmt.Sprintf("not enough rage (Current Rage = %0.03f, Rage Cost = %0.03f)", spell.Unit.CurrentRage(), spell.CurCast.Cost)
}
func (rc *RageCost) SpendCost(sim *Simulation, spell *Spell) {
	if spell.CurCast.Cost > 0 {
		spell.Unit.SpendRage(sim, spell.CurCast.Cost, rc.ResourceMetrics)
	}
}
func (rc *RageCost) IssueRefund(sim *Simulation, spell *Spell) {
	if rc.Refund > 0 {
		spell.Unit.AddRage(sim, rc.Refund, rc.RefundMetrics)
	}
}
