package cultist

import (
	"time"

	"github.com/wowsims/wotlk/sim/coac"
	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// What the Cultist's damage procs: aura_ascension_cultist_event's Check and Proc
// (AscensionCultistEvents.cpp). The script answers for every one of these auras in place of their
// spell_proc rows, each rolling its spell's own chance. While a proc plays, what it does procs
// nothing more.
type procs struct {
	inEvent bool

	whispers          *core.Aura
	mindRots          core.AuraArray
	unrelenting       core.AuraArray
	madnessDebuffs    core.AuraArray
	prayer            *core.Spell
	doom              *core.Aura
	doomHit           *core.Spell
	doomReady         core.Cooldown
	madnessPerStack   float64
	hasDarkRevelation bool
	bastion           int // Eldritch Bastion's rank, 0 for none.
}

func (c *Cultist) registerProcAuras() {
	g := c.g
	c.hasDarkRevelation = c.has(darkRevelation)
	c.bastion = c.rank(eldritchBastion2, eldritchBastion1)
	if c.has(corruptingWhispers) {
		c.whispers = c.magicDamageAura("Corrupting Whispers", whispersBuff)
		cheaper := -c.value(whispersBuff, 2) / 100
		c.whispers.ApplyOnGain(func(*core.Aura, *core.Simulation) { g.PseudoStats.CostMultiplier -= cheaper })
		c.whispers.ApplyOnExpire(func(*core.Aura, *core.Simulation) { g.PseudoStats.CostMultiplier += cheaper })
	}
	if c.has(mindRotTalent) || c.has(eldritchScreams) {
		hit := stats.Stats{stats.SpellHit: c.value(mindRot, 0) * core.SpellHitRatingPerHitChance}
		c.mindRots = c.targetAuras("Mind Rot", mindRot, func(t *core.Unit, aura *core.Aura) {
			// The target is easier to hit for everyone. The sim's raid is the character alone.
			aura.OnGain = func(*core.Aura, *core.Simulation) { t.PseudoStats.BonusSpellHitRatingTaken += hit[stats.SpellHit] }
			aura.OnExpire = func(*core.Aura, *core.Simulation) { t.PseudoStats.BonusSpellHitRatingTaken -= hit[stats.SpellHit] }
		})
	}
	if c.has(unrelentingVoid) {
		per := c.value(unrelentingDebuff, 0) / 100
		c.unrelenting = c.targetAuras("Unrelenting Void", unrelentingDebuff, func(t *core.Unit, aura *core.Aura) {
			aura.OnStacksChange = func(_ *core.Aura, _ *core.Simulation, before, after int32) {
				g.AttackTables[t.UnitIndex].DamageTakenMultiplier *= (1 + per*float64(after)) / (1 + per*float64(before))
			}
		})
	}
	if c.has(glimpseOfMadness1) || c.has(glimpseOfMadness2) {
		c.madnessPerStack = c.value(madnessDebuff, 0) / 100
		c.madnessDebuffs = c.targetAuras("Madness", madnessDebuff, func(*core.Unit, *core.Aura) {})
	}
	if c.has(abyssalDestruction) {
		c.abyssal = g.RegisterAura(core.Aura{
			Label:     "Abyssal Destruction",
			ActionID:  core.ActionID{SpellID: abyssalStacks},
			Duration:  c.duration(abyssalStacks),
			MaxStacks: c.maxStacks(c.spells.Spell(abyssalStacks)),
		})
	}
	if c.has(blackPrayer) {
		a := c.ability(c.spells.Spell(blackPrayerDot))
		config := triggered(c.hitSpell(a, a))
		config.Dot = c.dot(a, 0, false)
		config.ApplyEffects = func(sim *core.Simulation, target *core.Unit, spell *core.Spell) {
			for _, t := range c.enemies(target, 0) {
				result := spell.CalcOutcome(sim, t, spell.OutcomeMagicHit)
				landed := result.Landed()
				spell.DealOutcome(sim, result)
				if landed {
					spell.Dot(t).ApplyOrRefresh(sim)
				}
			}
		}
		c.prayer = g.RegisterSpell(config)
	}
	if c.has(worrysomeIdol) {
		c.registerWorrysomeIdol()
	}
}

// registerWorrysomeIdol is Worrysome Idol's mana: a share of what's missing every 10 sec.
func (c *Cultist) registerWorrysomeIdol() {
	share := c.value(worrysomeIdolMana, 0) / 100
	period := time.Duration(c.spells.Spell(worrysomeIdol).Effects()[0].Amplitude) * time.Millisecond
	metrics := c.g.NewManaMetrics(core.ActionID{SpellID: worrysomeIdolMana})
	core.MakePermanent(c.g.RegisterAura(core.Aura{
		Label: "Worrysome Idol",
		OnGain: func(_ *core.Aura, sim *core.Simulation) {
			core.StartPeriodicAction(sim, core.PeriodicActionOptions{
				Period: period,
				OnAction: func(sim *core.Simulation) {
					c.g.AddMana(sim, share*(c.g.MaxMana()-c.g.CurrentMana()), metrics)
				},
			})
		},
	}))
}

// registerVisionOfDoom is Vision of Doom: for a minute or 5 times, a direct hit dooms its target
// (and the enemies near it) to take its damage again 3 sec later, at most every 3 sec. The doom can't
// crit, and PvE Power doesn't scale it again.
func (c *Cultist) registerVisionOfDoom(a *coac.Ability) {
	hit := c.ability(c.spells.Spell(visionOfDoomHit))
	config := triggered(c.hitSpell(hit, hit))
	config.DamageMultiplier = 1
	config.Flags |= core.SpellFlagIgnoreModifiers | core.SpellFlagIgnoreResists | core.SpellFlagNoOnDamageDealt
	config.ApplyEffects = nil
	c.doomHit = c.g.RegisterSpell(config)
	c.doomReady = core.Cooldown{Timer: c.g.NewTimer(), Duration: 3 * time.Second}

	c.doom = c.g.RegisterAura(core.Aura{
		Label:     "Vision of Doom",
		ActionID:  a.ActionID(),
		Duration:  c.duration(a.ID),
		MaxStacks: 5,
	})
	cast := c.utility(a)
	cast.ApplyEffects = func(sim *core.Simulation, _ *core.Unit, _ *core.Spell) {
		c.doom.Activate(sim)
		c.doom.SetStacks(sim, c.doom.MaxStacks)
	}
	c.g.RegisterSpell(cast)
}

// foretell dooms the target to the damage again.
func (c *Cultist) foretell(sim *core.Simulation, target *core.Unit, amount float64) {
	if c.doom == nil || !c.doom.IsActive() || !c.doomReady.IsReady(sim) {
		return
	}
	c.doomReady.Use(sim)
	c.doom.RemoveStack(sim)
	for _, t := range c.enemies(target, 0) {
		t := t
		c.doomHit.SpellMetrics[t.UnitIndex].Casts++
		scheduled(sim, 3*time.Second, func(sim *core.Simulation) {
			c.doomHit.CalcAndDealDamage(sim, t, resolved(c.doomHit, t, amount), c.doomHit.OutcomeAlwaysHit)
		})
	}
}

// madnessMultiplier is how much more Gaze of C'Thun and Obliteration Beam deal to the target for its
// stacks of Madness.
func (c *Cultist) madnessMultiplier(target *core.Unit) float64 {
	if c.madnessDebuffs == nil {
		return 1
	}
	return 1 + c.madnessPerStack*float64(c.madnessDebuffs.Get(target).GetStacks())
}

// registerEvents has the character's damage proc what it procs.
func (c *Cultist) registerEvents() {
	core.MakePermanent(c.g.RegisterAura(core.Aura{
		Label: "Cultist",
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			c.dealt(sim, spell, result, false)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			c.dealt(sim, spell, result, true)
		},
	}))
}

// dealt is the event of damage the character deals.
func (c *Cultist) dealt(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, periodic bool) {
	if c.inEvent || result.Damage <= 0 {
		return
	}
	// The procs read these after the result is given back.
	target, amount, crit := result.Target, result.Damage, result.DidCrit()
	c.inEvent = true
	defer func() { c.inEvent = false }()

	if periodic {
		c.periodicProcs(sim, target)
	}
	if c.hasDarkRevelation && c.revelation(sim, darkRevelation) {
		c.g.Resource.Add(sim, 5)
	}
	switch {
	case !periodic && (spell == c.horrorbolt || spell == c.wrath) && c.has(wrathRevelation):
		c.revelation(sim, wrathRevelation)
	case spell == c.gaze && c.has(depthsOfMadness):
		if sim.Proc(c.chance(depthsOfMadness), "Depths of Madness") {
			c.openPortal(sim, target)
		}
	case spell == c.beam && c.madnessDebuffs != nil:
		stack(sim, c.madnessDebuffs.Get(target))
	}

	if crit {
		if c.has(dreadful) {
			cut := c.cooldownCut(dreadfulCooldown, 0)
			reduce(sim, c.dreadfall, cut)
			reduce(sim, c.form, cut)
		}
		if !periodic && !spell.ProcMask.Matches(core.ProcMaskWhiteHit) {
			c.abilityCrit(sim, target)
		}
	}
	if c.bastion != 0 && spell.SpellSchool.Matches(core.SpellSchoolShadow) && sim.Proc(c.chance(c.bastion), "Eldritch Bastion") {
		reduce(sim, c.shieldtoss, -1)
	}

	// Neither the Presences nor Corrupting Whispers proc from Thoughtseize.
	if spell != c.thoughtseize {
		if c.whispers != nil && sim.Proc(c.chance(whispersProc), "Corrupting Whispers") {
			c.whispers.Activate(sim)
		}
		c.presenceProcs(sim, spell, target)
	}
	if !periodic {
		if c.prayer != nil && sim.Proc(c.chance(blackPrayer), "Black Prayer") {
			c.prayer.Cast(sim, target)
		}
		c.foretell(sim, target, amount)
	}
	if spell.ProcMask.Matches(core.ProcMaskMelee) && !periodic {
		c.meleeProcs(sim, spell, target, amount, crit)
	}
}

// periodicProcs are what periodic and channeled damage procs.
func (c *Cultist) periodicProcs(sim *core.Simulation, target *core.Unit) {
	if c.has(mindRotTalent) && sim.Proc(c.chance(mindRotTalent), "Mind Rot") {
		c.mindRots.Get(target).Activate(sim)
	}
	if c.abyssal != nil {
		c.g.Resource.Add(sim, 2)
		stack(sim, c.abyssal)
		reduce(sim, c.beam, c.cooldownCut(abyssalStacks, 1))
	}
	if c.unrelenting != nil {
		stack(sim, c.unrelenting.Get(target))
	}
}

// revelation rolls one of the Dark Revelations, which resets Gaze of C'Thun: more often over 40
// Insanity with Horrific Visions.
func (c *Cultist) revelation(sim *core.Simulation, id int) bool {
	chance := c.chance(id)
	if c.stacks() > 40 && c.has(horrificVisions) {
		chance += c.value(horrificVisions, 0) / 100
	}
	if !sim.Proc(chance, "Dark Revelation") {
		return false
	}
	reduce(sim, c.gaze, -1)
	return true
}

// presenceProcs are the procs of the Presence that's up. Presence of N'Zoth's back tentacles aren't
// played.
func (c *Cultist) presenceProcs(sim *core.Simulation, spell *core.Spell, target *core.Unit) {
	switch {
	case c.presenceUp(presenceCthun):
		if sim.Proc(c.chance(presenceCthun), "Presence of C'Thun") {
			c.cthunHaste.Activate(sim)
		}
	case c.presenceUp(presenceYogg):
		if sim.Proc(c.chance(presenceYogg), "Presence of Yogg-Saron") {
			c.yoggHit.Cast(sim, target)
		}
	case c.presenceUp(presenceYshaarj) && spell != c.ground:
		if sim.Proc(c.chance(presenceYshaarj), "Presence of Y'Shaarj") {
			c.ground.Cast(sim, target)
		}
	}
}
