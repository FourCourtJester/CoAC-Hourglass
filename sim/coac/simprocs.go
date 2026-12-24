package coac

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/wowsims/wotlk/sim/core"
	"github.com/wowsims/wotlk/sim/core/proto"
	"github.com/wowsims/wotlk/sim/core/stats"
)

// The gear's procs in the sim, read from the spells' data for every item: no item is coded by
// hand. A proc is one of three triggers:
//
//   - An item's chance on hit (Fiery War Axe, Bloodrazor) or a weapon enchant's (Crusader, Fiery
//     Weapon): a melee or ranged hit that deals damage rolls it (Player::CastItemCombatSpell). A
//     weapon's procs on its own hand's attacks, any other item's on every attack.
//   - An equip spell's proc aura (Witching Hourglass, Hand of Justice, Totem of Infliction): the
//     damage events its spell_proc row takes (ProcRule) roll it.
//
// What fires is the spell it casts, played as ProcKind reads it: damage to the target, a stat
// buff, a proc or periodic aura for a while (as a use's, simuses.go), extra main hand swings, a
// debuff that lowers the target's armor, or guardians a chance on hit summons (gearsummons.go).
// Anything else (heals, mana, other summons, a slow alone) is given back unplayed. Spells the procs
// cast are triggered: they proc nothing that triggered spells don't, as the server casts them with
// TRIGGERED_FULL_MASK.

// The server's normalized weapon chance (ProcRate.Weapon) as procs per minute: main hand speed ×
// 1.8%, off hand × 1.6%.
const (
	weaponProcPPMMainHand = 1.8 * 60 / 100
	weaponProcPPMOffHand  = 1.6 * 60 / 100
)

// The proc flags of the damage the character deals, which the sim's events raise (ProcRule.eventFlags).
const procFlagsDoneDamage = ProcFlagDoneMeleeAutoAttack | ProcFlagDoneSpellMeleeDmgClass | ProcFlagDoneRangedAutoAttack |
	ProcFlagDoneSpellRangedDmgClass | ProcFlagDoneSpellNoneDmgClassNeg | ProcFlagDoneSpellMagicDmgClassNeg |
	ProcFlagDonePeriodic | ProcFlagDoneMainhandAttack | ProcFlagDoneOffhandAttack

// ApplyGearProcs registers the gear's procs the sim can play, read from spells at the character's
// level. It returns the gear spells it leaves out. Call it once auto attacks are enabled: a proc
// per minute needs the weapons' speeds.
func ApplyGearProcs(character *core.Character, gear *SimGear, spells *SpellData) (left []GearSpell) {
	if spells == nil {
		return gear.Spells
	}
	b := &procBuilder{character: character, spells: spells, labels: map[string]int{},
		enchantCasts: map[int]func(*core.Simulation, *core.Unit){}}
	for _, gs := range gear.Spells {
		if !b.chanceOnHit(gs) && !b.equipProc(gs) && !b.equipSchoolPower(gs) &&
			!b.schoolRotation(gs) && !b.magicalSurge(gs) {
			left = append(left, gs)
		}
	}
	return left
}

// The kinds of proc the sim plays (ProcKind).
const (
	ProcDamage       = "damage"
	ProcStats        = "stats"
	ProcAura         = "proc"
	ProcPeriodic     = "periodic"
	ProcExtraAttacks = "extra attacks"
	ProcArmor        = "armor"
	ProcSchoolPower  = "school power"
)

// ProcKind is the kind of effect the sim plays a spell a proc casts as, at level, "" for none:
//
//   - "damage": every effect deals damage to the target (school damage, health leech, weapon
//     damage, a periodic damage aura) or is one procIgnored leaves out, as IsDamageSpell reads it.
//   - "armor": a debuff on the target that lowers its armor, by points or a percent, with or
//     without damage (Annihilator, Strike of the Hydra).
//   - "extra attacks": main hand swings at once (Hand of Justice, Thrash Blade).
//   - "stats", "school power", "proc", "periodic": a buff on the character for a while, as
//     GearUseKind reads it.
//   - "summon": guardians the sim knows (gearsummons.go), for an item's chance on hit.
func ProcKind(sp *Spell, spells *SpellData, level int) string {
	if sp == nil {
		return ""
	}
	if extraAttacks(sp, level) > 0 {
		return ProcExtraAttacks
	}
	if _, _, ok := armorDebuff(sp, level); ok {
		return ProcArmor
	}
	kind := GearUseKind(sp, spells, level)
	if kind == "stats" && !onCharacter(sp) {
		// A debuff on the target that lowers its stats (Stalvan's Reaper): the boss's stats don't
		// change its damage taken.
		return ""
	}
	return kind
}

// onCharacter is true for a spell whose every effect lands on its caster, heals left out.
func onCharacter(sp *Spell) bool {
	for _, e := range sp.Effects() {
		if e.Type != EffectHeal && !onCaster(sp, e.Index) {
			return false
		}
	}
	return true
}

// procIgnored is true for an effect of a damage proc the sim leaves out, as it changes nothing in a
// fight with a raid boss: crowd control, slows and stat cuts on the target (bosses are immune, or
// stand still), and heals, mana and absorbs on the character.
// ignoredSpell reports whether every effect of sp is one the sim leaves out: a proc that only stuns
// beside one that strikes plays the strike.
func ignoredSpell(sp *Spell) bool {
	for _, e := range sp.Effects() {
		if !procIgnored(sp, e) {
			return false
		}
	}
	return true
}

func procIgnored(sp *Spell, e SpellEffect) bool {
	self := onCaster(sp, e.Index)
	switch e.Type {
	case EffectHeal, EffectEnergize:
		return self
	case EffectApplyAura:
	default:
		return false
	}
	if self {
		switch e.Aura {
		case AuraSchoolAbsorb, AuraPeriodicEnergize, AuraModLanguage:
			return true
		}
		return false
	}
	switch e.Aura {
	case AuraModConfuse, AuraModFear, AuraModStun, AuraModRoot, AuraModSilence, AuraModDecreaseSpeed,
		AuraModDisarm, AuraModMeleeHaste, AuraModRangedHaste, AuraModStat:
		return true
	}
	return false
}

// extraAttacks is the number of extra main hand swings the spell gives, at level, 0 for a spell
// that does anything else.
func extraAttacks(sp *Spell, level int) int {
	n := 0
	for _, e := range sp.Effects() {
		switch {
		case e.Type == EffectAddExtraAttacks:
			n += int(sp.ValueAt(e, level))
		case !procIgnored(sp, e):
			return 0
		}
	}
	return n
}

// armorDebuff is how much a stack of the spell's debuff lowers its target's armor, at level: by
// points (MOD_RESISTANCE on armor) and by a fraction of what's left (Ascension's
// MOD_IGNORE_ARMOR_PCT, Unit::CalcArmorReducedDamage). ok is false for a spell with no such debuff
// or with an effect the sim plays neither as damage nor as one procIgnored leaves out.
func armorDebuff(sp *Spell, level int) (points, pct float64, ok bool) {
	if sp.DurationMs() <= 0 {
		return 0, 0, false
	}
	for _, e := range sp.Effects() {
		switch {
		case e.Type == EffectApplyAura && !onCaster(sp, e.Index) && e.Aura == AuraModResistance && e.Misc&1 != 0 && sp.ValueAt(e, level) < 0:
			points -= sp.ValueAt(e, level)
		case e.Type == EffectApplyAura && !onCaster(sp, e.Index) && e.Aura == AuraAscensionModIgnoreArmorPct && sp.ValueAt(e, level) > 0:
			pct += sp.ValueAt(e, level) / 100
		case isDamageEffect(sp, e) || procIgnored(sp, e):
		default:
			return 0, 0, false
		}
	}
	return points, min(pct, 1), points > 0 || pct > 0
}

// EquipProcBuff is the stat buff an equip spell's proc aura casts on the character, at level: the
// trigger spell of its PROC_TRIGGER_SPELL or PROC_TRIGGER_SPELL_WITH_VALUE aura, when that's the
// aura's only effect.
func EquipProcBuff(sp *Spell, spells *SpellData, level int) (*Spell, stats.Stats, bool) {
	triggers := procTriggers(sp, spells, level)
	if len(triggers) != 1 || ProcKind(triggers[0], spells, level) != ProcStats {
		return nil, stats.Stats{}, false
	}
	buffStats, _ := procStats(triggers[0], level)
	return spells.Spell(triggers[0].ID), buffStats, true
}

// procStats is a stat buff's stats at level.
func procStats(sp *Spell, level int) (stats.Stats, bool) {
	buff, ok := BuffStats(sp, level)
	if !ok {
		return stats.Stats{}, false
	}
	out, err := ItemStats(buff.Stats, buff.Armor, buff.Resistances)
	return out, err == nil
}

// procTriggers are the spells a proc aura casts, at level: the trigger spell of each of its
// PROC_TRIGGER_SPELL and PROC_TRIGGER_SPELL_WITH_VALUE auras, when those are its only effects. A
// WITH_VALUE aura casts its spell with the aura's value as the spell's first effect's
// (AuraEffect::HandleProcTriggerSpellWithValueAuraProc).
func procTriggers(sp *Spell, spells *SpellData, level int) []*Spell {
	var out []*Spell
	for _, e := range sp.Effects() {
		if cooldownMarkers[e.Trigger] {
			continue
		}
		if e.Type == EffectApplyAura && e.Aura == AuraAscensionProcPercentEvent && infernalFangs[sp.ID] {
			e.Aura = AuraProcTriggerSpell
		}
		if e.Type != EffectApplyAura || (e.Aura != AuraProcTriggerSpell && e.Aura != AuraProcTriggerSpellWithValue) {
			return nil
		}
		trigger := spells.Spell(e.Trigger)
		if trigger == nil {
			return nil
		}
		if e.Aura == AuraProcTriggerSpellWithValue {
			valued := *trigger
			valued.EffectBasePoints[0] = int(sp.ValueAt(e, level)) - 1
			valued.EffectDieSides[0] = 1
			valued.EffectRealPointsPerLevel[0] = 0
			trigger = &valued
		}
		out = append(out, trigger)
	}
	return out
}

// Infernal Fang's auras are the server's proc-percent kind, which it plays as a plain trigger of
// Infernal Fang's strike (ProcInfernalFangStrike, AscensionWorldforgedSpellContracts.cpp).
var infernalFangs = map[int]bool{201106: true, 312368: true, 316368: true, 320368: true}

// highRiskMarker is up for the 19 sec that Spellbinder's Rage, Grovewarden's Blessing and Arcane
// Artillery wait after any of them procs. Their auras' script refuses a proc while it is, since
// live-2026-12-24 (AscensionHighRiskWeaponEnchants.cpp).
const (
	highRiskMarker = 985813
	highRiskScript = "aura_ascension_high_risk_weapon_enchant"
)

// cooldownMarkers are the empty auras weapon enchants put up to mark a cooldown. The one of Ninja's
// Focus isn't read: its cooldown is in its spell_proc row.
var cooldownMarkers = map[int]bool{968894: true, highRiskMarker: true}

// perWeaponEnchants are the enchants' proc auras that keep a buff for each weapon
// (AscensionNinjasFocus.cpp). Any other casts its buff without its weapon
// (AuraEffect::HandleProcTriggerSpellAuraProc), so two weapons' refresh one.
var perWeaponEnchants = map[int]bool{968716: true}

// Ninja's Focus is worth 35% more with a two-hander and nothing in the off hand, the fraction
// dropped (spell_ascension_enchant_strider, on it since live-2026-12-22).
const (
	striderScript        = "spell_ascension_enchant_strider"
	striderTwoHandFactor = 1.35
)

func singleTwoHander(character *core.Character) bool {
	return character.MainHand().HandType == proto.HandType_HandTypeTwoHand && character.OffHand().ID == 0
}

// Molten Fang's auras fire on every 10th attack they take that lands, not on each
// (aura_worldforged_molten_fang_counter).
var moltenFangs = map[int]bool{313810: true, 317810: true, 321810: true, 985810: true}

const moltenFangInterval = 10

type procBuilder struct {
	character *core.Character
	spells    *SpellData
	// Extra attacks are being swung: they give no more (Unit::HandleProcExtraAttackFor).
	swinging bool
	// How many times each label is taken: an item may carry two procs of one name.
	labels map[string]int
	// What the enchants' proc auras cast, by spell, for those two weapons share.
	enchantCasts map[int]func(*core.Simulation, *core.Unit)
	// The cooldown the high-risk weapon enchants share, nil until one is worn.
	highRisk *core.Timer
}

// procCooldown is what holds the proc aura back after a proc: the high-risk enchants' shared
// cooldown, or its rule's own. Its Timer is nil for one with neither.
func (b *procBuilder) procCooldown(sp *Spell, rule *ProcRule) core.Cooldown {
	if marker := b.spells.Spell(highRiskMarker); marker != nil && slices.Contains(b.spells.Scripts(sp.ID), highRiskScript) {
		if b.highRisk == nil {
			b.highRisk = b.character.NewTimer()
		}
		return core.Cooldown{Timer: b.highRisk, Duration: time.Duration(marker.DurationMs()) * time.Millisecond}
	}
	if rule.Cooldown > 0 {
		return core.Cooldown{Timer: b.character.NewTimer(), Duration: rule.Cooldown}
	}
	return core.Cooldown{}
}

// unique is label, numbered past its first use.
func (b *procBuilder) unique(label string) string {
	b.labels[label]++
	if n := b.labels[label]; n > 1 {
		return fmt.Sprintf("%s #%d", label, n)
	}
	return label
}

// action is what a proc that casts sp does, nil when the sim doesn't play it. label and actionID
// name its auras and spells; a stat buff's aura is statsLabel.
func (b *procBuilder) action(sp *Spell, label, statsLabel string, actionID core.ActionID) func(*core.Simulation, *core.Unit) {
	character := b.character
	level := int(character.Level)
	if pool := randomBuffs[sp.ID]; pool != nil {
		return b.randomBuff(sp, pool, label, actionID)
	}
	if sp.ID == charredBarrel {
		return b.charredBarrel(sp, label, actionID)
	}
	duration := time.Duration(sp.DurationMs()) * time.Millisecond
	switch ProcKind(sp, b.spells, level) {
	case ProcDamage:
		strike := DataDamageSpell(character, sp, b.spells, actionID, true, core.CastConfig{})
		return func(sim *core.Simulation, target *core.Unit) { strike.Cast(sim, target) }
	case ProcArmor:
		var strike *core.Spell
		if IsDamageSpell(sp) {
			strike = DataDamageSpell(character, sp, b.spells, actionID, true, core.CastConfig{})
		}
		debuffs := b.armorDebuffs(sp, label, actionID)
		return func(sim *core.Simulation, target *core.Unit) {
			if strike != nil {
				strike.Cast(sim, target)
			}
			if aura := debuffs[target]; aura != nil {
				aura.Activate(sim)
				aura.AddStack(sim)
			}
		}
	case ProcExtraAttacks:
		n := extraAttacks(sp, level)
		return func(sim *core.Simulation, target *core.Unit) {
			swing := character.AutoAttacks.MHAuto()
			if b.swinging || swing == nil {
				return
			}
			b.swinging = true
			for i := 0; i < n; i++ {
				swing.Cast(sim, target)
			}
			b.swinging = false
		}
	case ProcStats:
		buffStats, _ := procStats(sp, level)
		if slices.Contains(b.spells.Scripts(sp.ID), striderScript) && singleTwoHander(character) {
			for stat, amount := range buffStats {
				buffStats[stat] = math.Trunc(amount * striderTwoHandFactor)
			}
		}
		aura := character.NewTemporaryStatsAura(statsLabel, actionID, buffStats, duration)
		return func(sim *core.Simulation, _ *core.Unit) { aura.Activate(sim) }
	case ProcSchoolPower:
		aura := SchoolPowerAura(character, sp, statsLabel, actionID, duration)
		return func(sim *core.Simulation, _ *core.Unit) {
			aura.Activate(sim)
			aura.AddStack(sim)
		}
	case ProcAura:
		aura := ProcTriggerAura(character, sp, b.spells, label, actionID, duration)
		return func(sim *core.Simulation, _ *core.Unit) { aura.Activate(sim) }
	case ProcPeriodic:
		aura := PeriodicTriggerAura(character, sp, b.spells, label, actionID, duration)
		return func(sim *core.Simulation, _ *core.Unit) { aura.Activate(sim) }
	}
	return nil
}

// randomBuffs are the buffs a randomizer casts one of, at random
// (spell_worldforged_owlbeast_talon_random: Owlbeast Talon's tiers).
var randomBuffs = map[int][]int{
	202151: {202153, 202154, 202155, 202156, 202157},
	312762: {312759, 312760, 312763, 312764, 312765},
	316762: {316759, 316760, 316763, 316764, 316765},
	320762: {320759, 320760, 320763, 320764, 320765},
}

// randomBuff casts one of pool's buffs at random, nil when the sim can't play them all. label is
// the randomizer's, its name then the item's.
func (b *procBuilder) randomBuff(sp *Spell, pool []int, label string, actionID core.ActionID) func(*core.Simulation, *core.Unit) {
	source := strings.TrimPrefix(label, sp.SpellName+" ")
	var buffs []func(*core.Simulation, *core.Unit)
	for _, id := range pool {
		buff := b.spells.Spell(id)
		if buff == nil {
			return nil
		}
		name := b.unique(fmt.Sprintf("%s %s", buff.SpellName, source))
		fire := b.action(buff, name, name, core.ActionID{SpellID: int32(id), Tag: actionID.Tag})
		if fire == nil {
			return nil
		}
		buffs = append(buffs, fire)
	}
	return func(sim *core.Simulation, target *core.Unit) {
		i := int(sim.RandomFloat(label) * float64(len(buffs)))
		buffs[min(i, len(buffs)-1)](sim, target)
	}
}

// armorDebuffs are the armor debuff's auras on each of the encounter's targets. Stacks add up: a
// stack's points, then its fraction of what's left.
func (b *procBuilder) armorDebuffs(sp *Spell, label string, actionID core.ActionID) map[*core.Unit]*core.Aura {
	points, pct, _ := armorDebuff(sp, int(b.character.Level))
	maxStacks := int32(max(sp.StackAmount, 1))
	// The server ignores at most all of the armor: keep a sliver, so stacks divide back out.
	pct = min(pct, 0.99/float64(maxStacks))
	out := map[*core.Unit]*core.Aura{}
	env := b.character.Env
	if env == nil {
		return out
	}
	for _, target := range env.Encounter.TargetUnits {
		out[target] = target.RegisterAura(core.Aura{
			Label:     fmt.Sprintf("%s %s", label, b.character.Label),
			ActionID:  actionID,
			Duration:  time.Duration(sp.DurationMs()) * time.Millisecond,
			MaxStacks: maxStacks,
			OnStacksChange: func(aura *core.Aura, sim *core.Simulation, oldStacks, newStacks int32) {
				delta := float64(newStacks - oldStacks)
				aura.Unit.AddStatDynamic(sim, stats.Armor, -points*delta)
				aura.Unit.PseudoStats.ArmorMultiplier *= (1 - pct*float64(newStacks)) / (1 - pct*float64(oldStacks))
			},
		})
	}
	return out
}

// chanceOnHit plays an item's chance on hit or a weapon enchant's proc. The server rolls it for a
// melee or ranged hit that deals damage: a weapon's (or its enchant's) on its own hand's attacks,
// any other item's on every attack.
func (b *procBuilder) chanceOnHit(gs GearSpell) bool {
	if gs.Trigger != EnchantSpell && gs.Trigger != ItemSpellChanceOnHit {
		return false
	}
	sp := b.spells.Spell(gs.Spell)
	if sp == nil {
		return false
	}
	rate := gs.Proc
	if rate == nil {
		if gs.Trigger == EnchantSpell {
			return false
		}
		// An item's spell with no rate rolls the spell's chance; 100 or more is the weapon chance.
		rate = &ProcRate{Chance: float64(sp.ProcChance), Weapon: sp.ProcChance >= 100}
	}
	var mask core.ProcMask
	switch gs.Slot {
	case "mainHand":
		mask = core.ProcMaskMeleeMH
	case "offHand":
		mask = core.ProcMaskMeleeOH
	case "ranged":
		mask = core.ProcMaskRanged
	default:
		mask = core.ProcMaskMeleeOrRanged
	}

	trigger := core.ProcTrigger{
		Name:            b.unique(fmt.Sprintf("%s (%s)", sp.SpellName, gs.Source)),
		Callback:        core.CallbackOnSpellHitDealt,
		ProcMask:        mask,
		ProcMaskExclude: core.ProcMaskSuppressedProc,
		Outcome:         core.OutcomeLanded,
		Harmful:         true,
		ICD:             time.Duration(rate.Cooldown) * time.Millisecond,
	}
	switch {
	case rate.PPM > 0:
		trigger.PPM = rate.PPM
	case rate.Weapon && gs.Slot == "offHand":
		trigger.PPM = weaponProcPPMOffHand
	case rate.Weapon:
		trigger.PPM = weaponProcPPMMainHand
	case rate.Chance > 0:
		trigger.ProcChance = rate.Chance / 100
	default:
		return false
	}

	// Each item's proc is its own: two weapons' are two.
	actionID := core.ActionID{SpellID: int32(sp.ID), Tag: int32(gearSlotToSim[gs.Slot])}
	var fire func(*core.Simulation, *core.Unit)
	if ProcKind(sp, b.spells, int(b.character.Level)) == ProcSummon {
		if summon := summonAction(b.character, gs, sp); summon != nil {
			fire = func(sim *core.Simulation, _ *core.Unit) { summon(sim) }
		}
	} else {
		fire = b.action(sp, trigger.Name, b.unique(fmt.Sprintf("%s %s", sp.SpellName, gs.Slot)), actionID)
	}
	if fire == nil {
		return false
	}
	trigger.Handler = func(sim *core.Simulation, _ *core.Spell, result *core.SpellResult) {
		fire(sim, result.Target)
	}
	core.MakeProcTriggerAura(&b.character.Unit, trigger)
	return true
}

// equipProc plays an equip spell's proc aura (Witching Hourglass: haste rating for 10 sec on a
// spell's hit, 45 sec cooldown; Hand of Justice: an extra swing). It procs on the damage events its
// spell_proc row takes, as ProcRule reads them; heals aren't played. A proc casts each of the
// aura's trigger spells, on the event's target. An enchant's equip spell (Arcane Artillery) is one
// too: it has no rate of its own, as a chance on hit does.
func (b *procBuilder) equipProc(gs GearSpell) bool {
	character := b.character
	level := int(character.Level)
	enchant := gs.Trigger == EnchantSpell && gs.Proc == nil
	if gs.Trigger != ItemSpellOnEquip && !enchant {
		return false
	}
	sp := b.spells.Spell(gs.Spell)
	if sp == nil {
		return false
	}
	triggers := procTriggers(sp, b.spells, level)
	rule := NewProcRule(sp, b.spells)
	// A proc on what the wearer takes, or on a heal, never fires in the sim: its damage events are
	// all dealt.
	if len(triggers) == 0 || rule.Flags&procFlagsDoneDamage == 0 {
		return false
	}
	var fires []func(*core.Simulation, *core.Unit)
	for _, trigger := range triggers {
		if enchant && !perWeaponEnchants[sp.ID] {
			fire, ok := b.enchantCasts[trigger.ID]
			if !ok {
				name := b.unique(trigger.SpellName)
				fire = b.action(trigger, name, name, core.ActionID{SpellID: int32(trigger.ID)})
				b.enchantCasts[trigger.ID] = fire
			}
			if fire == nil {
				return false
			}
			fires = append(fires, fire)
			continue
		}
		// Each item's proc is its own: two trinkets' are two.
		actionID := core.ActionID{SpellID: int32(trigger.ID), Tag: int32(gearSlotToSim[gs.Slot])}
		name := b.unique(fmt.Sprintf("%s %s", trigger.SpellName, gs.Source))
		fire := b.action(trigger, name, name, actionID)
		switch {
		case fire != nil:
			fires = append(fires, fire)
		case !ignoredSpell(trigger):
			return false
		}
	}
	if len(fires) == 0 {
		return false
	}
	icd := b.procCooldown(sp, rule)
	label := b.unique(fmt.Sprintf("%s (%s)", sp.SpellName, gs.Source))
	landed := 0
	handle := func(sim *core.Simulation, spell *core.Spell, result *core.SpellResult, periodic bool) {
		if !rule.Takes(spell, result, periodic) || (icd.Timer != nil && !icd.IsReady(sim)) {
			return
		}
		if moltenFangs[sp.ID] {
			if landed++; landed%moltenFangInterval != 0 {
				return
			}
		}
		if !rule.Roll(sim, spell, label) {
			return
		}
		if icd.Timer != nil {
			icd.Use(sim)
		}
		for _, fire := range fires {
			fire(sim, result.Target)
		}
	}
	core.MakePermanent(character.RegisterAura(core.Aura{
		Label:   label,
		OnReset: func(_ *core.Aura, _ *core.Simulation) { landed = 0 },
		OnSpellHitDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			handle(sim, spell, result, false)
		},
		OnPeriodicDamageDealt: func(_ *core.Aura, sim *core.Simulation, spell *core.Spell, result *core.SpellResult) {
			handle(sim, spell, result, true)
		},
	}))
	return true
}
