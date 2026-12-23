package coac

import (
	"fmt"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// selfAuraEffect is true for an aura effect a spell puts on its caster: an aura on the caster or
// on its party or raid around it, or an area aura of its party or raid, which the caster is in.
func selfAuraEffect(sp *Spell, e SpellEffect) bool {
	switch e.Type {
	case EffectApplyAura:
		a := sp.EffectImplicitTargetA[e.Index]
		return onCaster(sp, e.Index) || a == TargetUnitCasterAreaParty || a == TargetUnitCasterAreaRaid
	case EffectApplyAreaAuraParty, EffectApplyAreaAuraRaid, EffectApplyAreaAuraFriend:
		return true
	}
	return false
}

// AppliesSelfAura says whether the spell puts an aura on its caster (a stance, a form, a buff).
func AppliesSelfAura(sp *Spell) bool {
	for _, e := range sp.Effects() {
		if selfAuraEffect(sp, e) {
			return true
		}
	}
	return false
}

// AllyBuffMs is how long the buff the spell puts on an ally lasts (Grim Mandate's 30 min), or 0 when it puts none.
func AllyBuffMs(sp *Spell) int {
	for _, e := range sp.Effects() {
		if e.Type != EffectApplyAura {
			continue
		}
		switch sp.EffectImplicitTargetA[e.Index] {
		case TargetUnitTargetAlly, TargetUnitTargetParty, TargetUnitTargetRaid, TargetUnitTargetAreaRaidClass:
			return sp.DurationMs()
		}
	}
	return 0
}

// PlaysSelfAura says whether SelfAura plays all the spell does: each of its effects is an aura on
// the caster of stats, damage done or a shapeshift.
func PlaysSelfAura(sp *Spell, level int) bool {
	effects := sp.Effects()
	if len(effects) == 0 {
		return false
	}
	scratch := SpellStats{Stats: map[string]float64{}, Resistances: map[string]float64{}}
	for _, e := range effects {
		if !selfAuraEffect(sp, e) {
			return false
		}
		if e.Aura != AuraModDamagePercentDone && e.Aura != AuraModShapeshift && !addEffectStats(sp, e, level, &scratch) {
			return false
		}
	}
	return true
}

// SelfAura is the aura the spell puts on the caster, or nil when it puts none: labelled with the
// spell's name, for the spell's duration (for good when it has none). It plays the aura's stats
// and its damage done (MOD_DAMAGE_PERCENT_DONE, 79), by school. A shapeshift (MOD_SHAPESHIFT, 36)
// ends the caster's other shapeshifts.
func (c *Caster) SelfAura(sp *Spell) *core.Aura {
	var effects []SpellEffect
	for _, e := range sp.Effects() {
		if selfAuraEffect(sp, e) {
			effects = append(effects, e)
		}
	}
	if len(effects) == 0 {
		return nil
	}
	level := c.Coac.Level
	buff := SpellStats{Stats: map[string]float64{}, Resistances: map[string]float64{}}
	var damage []SpellEffect
	shapeshift := false
	for _, e := range effects {
		switch e.Aura {
		case AuraModDamagePercentDone:
			damage = append(damage, e)
		case AuraModShapeshift:
			shapeshift = true
		default:
			addEffectStats(sp, e, level, &buff)
		}
	}
	add, _ := ItemStats(buff.Stats, buff.Armor, buff.Resistances)

	label := sp.SpellName
	if c.Char.GetAura(label) != nil {
		label = fmt.Sprintf("%s (%d)", sp.SpellName, sp.ID)
	}
	duration := core.NeverExpires
	if ms := sp.DurationMs(); ms > 0 {
		duration = time.Duration(ms) * time.Millisecond
	}
	mults := func(invert bool) {
		for _, e := range damage {
			mult := 1 + sp.ValueAt(e, level)/100
			if invert {
				mult = 1 / mult
			}
			if e.Misc&127 == 127 {
				c.Char.PseudoStats.DamageDealtMultiplier *= mult
				continue
			}
			for mask, school := range schoolIndex {
				if e.Misc&mask != 0 {
					c.Char.PseudoStats.SchoolDamageDealtMultiplier[school] *= mult
				}
			}
		}
	}
	aura := c.Char.RegisterAura(core.Aura{
		Label:    label,
		ActionID: core.ActionID{SpellID: int32(sp.ID)},
		Duration: duration,
		OnGain: func(aura *core.Aura, sim *core.Simulation) {
			if shapeshift {
				for _, f := range c.shapeshifts {
					if f != aura {
						f.Deactivate(sim)
					}
				}
			}
			if add != (stats.Stats{}) {
				aura.Unit.AddStatsDynamic(sim, add)
			}
			mults(false)
		},
		OnExpire: func(aura *core.Aura, sim *core.Simulation) {
			if add != (stats.Stats{}) {
				aura.Unit.AddStatsDynamic(sim, add.Multiply(-1))
			}
			mults(true)
		},
	})
	if shapeshift {
		c.shapeshifts = append(c.shapeshifts, aura)
	}
	return aura
}
