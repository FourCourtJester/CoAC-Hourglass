package primalist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
)

// The gear's uses the sim plays.

// Shadowhide Infusion, Shadowhide Claw's use at each item level, and the cooldown the sim gives it.
// Masterwork's items don't carry a use's cooldown, and the 12/5 dummy log only bounds it: her two
// uses were 187 sec apart. The sim assumes 2 min.
var shadowhideInfusions = map[int]bool{303084: true, 312915: true, 316915: true, 320915: true}

const shadowhideCooldown = 2 * time.Minute

// applyGearUses registers the uses of the gear the sim plays, and gives back the gear spells it
// leaves out.
func (p *Primalist) applyGearUses(gear []coac.GearSpell) (left []coac.GearSpell) {
	for _, gs := range gear {
		if gs.Trigger == coac.ItemSpellOnUse && shadowhideInfusions[gs.Spell] && p.ShadowhideInfusion == nil {
			p.registerShadowhideInfusion(gs.Spell)
			continue
		}
		left = append(left, gs)
	}
	return left
}

// Shadowhide Infusion: for 15 sec, each of her abilities that lands and deals damage strikes the
// same target with Shadowhide Strike, the infusion's trigger spell: Shadow damage of the melee
// class, so it rolls melee hit and crit, plus 8.4% of spell power and of attack power
// (spell_bonus_data). The server's spell_proc row takes done damage from abilities of every
// damage class, at 100%. Auto attacks aren't abilities, periodic ticks aren't hits, and the server
// clears SPELL_ATTR3_CAN_PROC_FROM_PROCS, so triggered spells (Hammer of Life, Neptulon's Wrath's
// hits, Douse) don't strike (the item-shadowhide conformance scenarios). In the 12/5 dummy log
// Wildclaw, its off hand and Geode Barrage's stones struck, as the sim has them.
func (p *Primalist) registerShadowhideInfusion(id int) {
	infusion := p.Ability(id)
	var strikeID int
	for _, e := range infusion.Effects() {
		if e.Aura == coac.AuraProcTriggerSpell {
			strikeID = e.Trigger
		}
	}
	strike := p.Ability(strikeID)

	config := p.SpellConfig(strike)
	config.Flags = core.SpellFlagNoOnCastComplete
	if strike.Melee() {
		config.Flags |= core.SpellFlagMeleeMetrics
	}
	config.ProcMask |= core.ProcMaskSuppressedProc
	config.Cast = core.CastConfig{}
	config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
		damage := strike.Damage(sim, spell, 0, false)
		if strike.Melee() {
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMeleeSpecialHitAndCrit)
		} else {
			spell.CalcAndDealDamage(sim, target, damage, spell.OutcomeMagicHitAndCrit)
		}
	}
	p.ShadowhideStrike = p.RegisterSpell(config)

	p.ShadowhideInfusionAura = p.RegisterAura(core.Aura{
		Label:    "Shadowhide Infusion",
		ActionID: infusion.ActionID(),
		Duration: time.Duration(infusion.DurationMs()) * time.Millisecond,
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			if !result.Landed() || result.Damage <= 0 || spell == p.ShadowhideStrike ||
				!spell.ProcMask.Matches(core.ProcMaskSpecial) || spell.ProcMask.Matches(core.ProcMaskSuppressedProc) {
				return
			}
			p.ShadowhideStrike.Cast(sim, result.Target)
		},
	})

	p.ShadowhideInfusion = p.RegisterSpell(core.SpellConfig{
		ActionID: infusion.ActionID(),
		Flags:    core.SpellFlagNoOnCastComplete,
		Cast: core.CastConfig{
			CD: core.Cooldown{Timer: p.NewTimer(), Duration: shadowhideCooldown},
		},
		ApplyEffects: func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
			p.ShadowhideInfusionAura.Activate(sim)
		},
	})
	// A use, as the sim's trinkets are: the rotation's Autocast Other Cooldowns uses it when it's
	// ready, unless the rotation casts it itself.
	p.AddMajorCooldown(core.MajorCooldown{Spell: p.ShadowhideInfusion, Type: core.CooldownTypeDPS})
}
