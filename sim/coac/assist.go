package coac

// What the server's rotation assist (`.rotation`, CoARotationAssist.cpp) will cast, from the spell
// data alone. A spell passes its Allowed check when it does damage, isn't positive, is aimed at a
// unit, isn't passive or an auto-repeat shot, has no effect a player must steer (a charge, a summon,
// a taunt, a shapeshift...), and isn't aimed at a place, an item or an object. That needs the
// server's idea of a positive spell (SpellInfo::_IsPositiveEffect) and of a spell's explicit targets
// (SpellInfo::_InitializeExplicitTargetMask), ported here from SpellInfo.cpp. The tables they read
// (TargetInfos, EffectTargetInfos) are generated from the server source.
//
// The server also sets a spell's custom attributes from its database (spell_custom_attr, in the
// data) and its own code (SpellMgr's corrections, which aren't: they're C++, not a table). A spell
// the corrections make positive or negative is judged by its Spell.dbc row here.

// SpellAttribute bits this reads (SharedDefines.h).
const (
	attr0Passive      = 0x00000040 // SPELL_ATTR0_PASSIVE
	attr0AuraIsDebuff = 0x04000000 // SPELL_ATTR0_AURA_IS_DEBUFF
	attr2AutoRepeat   = 0x00000020 // SPELL_ATTR2_AUTO_REPEAT

	mechanicBandage         = 16
	mechanicShield          = 19
	mechanicMount           = 21
	mechanicInvulnerability = 25
	mechanicImmuneShield    = 29
)

// IsPassive is SpellInfo::IsPassive.
func (s *Spell) IsPassive() bool { return s.Attributes&attr0Passive != 0 }

// IsAutoRepeat is SpellInfo::IsAutoRepeatRangedSpell: Auto Shot and Wand.
func (s *Spell) IsAutoRepeat() bool { return s.AttributesEx2&attr2AutoRepeat != 0 }

// weaponWand is the item subclass of wands, as a mask.
const weaponWand = 1 << 19

// IsWand says whether the spell is Wand, which any cast stops, unlike Auto Shot (Unit::SetCurrentCastedSpell).
func (s *Spell) IsWand() bool { return s.IsAutoRepeat() && s.EquippedItemSubClassMask == weaponWand }

// categoryShoot is the cooldown category of Throw and Shoot.
const categoryShoot = 76

// IsRangedSwing says whether the spell is the ranged weapon's own attack: Auto Shot and Wand, which
// repeat by themselves, and Throw and Shoot, which the server gives the weapon's speed as their cooldown
// (Player::AddSpellAndCategoryCooldowns).
func (s *Spell) IsRangedSwing() bool { return s.IsAutoRepeat() || s.Category == categoryShoot }

// FitsWeapon says whether the spell can be cast with the weapon (SpellInfo::EquippedItemSubClassMask).
func (s *Spell) FitsWeapon(item *ItemData) bool {
	return s.EquippedItemSubClassMask == 0 || fitsWeapons(uint32(s.EquippedItemSubClassMask), item)
}

// HasAura says whether one of the spell's effects applies the aura type.
func (s *Spell) HasAura(aura int) bool {
	for i := 0; i < 3; i++ {
		if s.Effect[i] != 0 && s.EffectApplyAuraName[i] == aura {
			return true
		}
	}
	return false
}

// IsPeriodic says whether the spell ticks on its target, as the rotation assist reads it: periodic
// damage, a percent of health, a leech or a heal. The assist won't cast such a spell while the
// player's own one is on the target.
func (s *Spell) IsPeriodic() bool {
	return s.HasAura(AuraPeriodicDamage) || s.HasAura(AuraPeriodicDamagePercent) ||
		s.HasAura(AuraPeriodicLeech) || s.HasAura(AuraPeriodicHeal)
}

// IsAffectingArea is SpellInfo::IsAffectingArea: an effect picks its targets in an area or a cone,
// leaves an area aura on the ground, or is an area aura.
func (s *Spell) IsAffectingArea() bool {
	for i := 0; i < 3; i++ {
		switch s.Effect[i] {
		case 0:
			continue
		case EffectPersistentAreaAura, EffectApplyAreaAuraParty, EffectApplyAreaAuraRaid,
			EffectApplyAreaAuraFriend, EffectApplyAreaAuraEnemy, EffectApplyAreaAuraPet,
			EffectApplyAreaAuraOwner, EffectAscensionApplyAuraToSummons:
			return true
		}
		if targetIsArea(s.EffectImplicitTargetA[i]) || targetIsArea(s.EffectImplicitTargetB[i]) {
			return true
		}
	}
	return false
}

func targetInfo(target int) TargetInfo {
	if target < 0 || target >= len(TargetInfos) {
		return TargetInfo{}
	}
	return TargetInfos[target]
}

func targetIsArea(target int) bool {
	c := targetInfo(target).Category
	return c == TargetCategoryArea || c == TargetCategoryCone
}

// AreaEffect says whether the spell's effect i is for everyone in an area, rather than a target and those it
// jumps to.
func AreaEffect(s *Spell, i int) bool {
	return targetIsArea(s.EffectImplicitTargetA[i]) || targetIsArea(s.EffectImplicitTargetB[i])
}

// targetFlagMask is GetTargetFlagMask: the cast target flags an object type stands for.
func targetFlagMask(object int) uint32 {
	switch object {
	case TargetObjectDest:
		return TargetFlagDestLocation
	case TargetObjectUnitAndDest:
		return TargetFlagDestLocation | TargetFlagUnit
	case TargetObjectCorpseAlly:
		return TargetFlagCorpseAlly
	case TargetObjectCorpseEnemy:
		return TargetFlagCorpseEnemy
	case TargetObjectCorpse:
		return TargetFlagCorpseAlly | TargetFlagCorpseEnemy
	case TargetObjectUnit:
		return TargetFlagUnit
	case TargetObjectGobj:
		return TargetFlagGameobject
	case TargetObjectGobjItem:
		return TargetFlagGameobjectItem
	case TargetObjectItem:
		return TargetFlagItem
	case TargetObjectSrc:
		return TargetFlagSourceLocation
	}
	return 0
}

// explicitTargetMask is SpellImplicitTargetInfo::GetExplicitTargetMask: what the cast must be aimed
// at for an implicit target to find its own.
func explicitTargetMask(target int, srcSet, dstSet *bool) uint32 {
	info := targetInfo(target)
	var mask uint32
	if target == TargetDestTraj {
		if !*srcSet {
			mask = TargetFlagSourceLocation
		}
		if !*dstSet {
			mask |= TargetFlagDestLocation
		}
	} else {
		switch info.Reference {
		case TargetReferenceSrc:
			if !*srcSet {
				mask = TargetFlagSourceLocation
			}
		case TargetReferenceDest:
			if !*dstSet {
				mask = TargetFlagDestLocation
			}
		case TargetReferenceTarget:
			switch info.Object {
			case TargetObjectGobj:
				mask = TargetFlagGameobject
			case TargetObjectGobjItem:
				mask = TargetFlagGameobjectItem
			case TargetObjectUnitAndDest, TargetObjectUnit, TargetObjectDest:
				switch info.Check {
				case TargetCheckEnemy:
					mask = TargetFlagUnitEnemy
				case TargetCheckAlly:
					mask = TargetFlagUnitAlly
				case TargetCheckParty:
					mask = TargetFlagUnitParty
				case TargetCheckRaid:
					mask = TargetFlagUnitRaid
				case TargetCheckPassenger:
					mask = TargetFlagUnitPassenger
				default:
					mask = TargetFlagUnit
				}
			}
		}
	}
	switch info.Object {
	case TargetObjectSrc:
		*srcSet = true
	case TargetObjectDest, TargetObjectUnitAndDest:
		*dstSet = true
	}
	return mask
}

// missingTargetMask is SpellEffectInfo::GetMissingTargetMask: what an effect type acts on that its
// implicit targets don't give it.
func (s *Spell) missingTargetMask(i int, srcSet, dstSet bool, mask uint32) uint32 {
	var effectMask uint32
	if e := s.Effect[i]; e >= 0 && e < len(EffectTargetInfos) {
		effectMask = targetFlagMask(EffectTargetInfos[e].Object)
	}
	provided := targetFlagMask(targetInfo(s.EffectImplicitTargetA[i]).Object) |
		targetFlagMask(targetInfo(s.EffectImplicitTargetB[i]).Object) | mask
	if provided&TargetFlagUnitMask != 0 {
		effectMask &^= TargetFlagUnitMask
	}
	if provided&TargetFlagCorpseMask != 0 {
		effectMask &^= TargetFlagUnitMask | TargetFlagCorpseMask
	}
	if provided&TargetFlagGameobjectItem != 0 {
		effectMask &^= TargetFlagGameobjectItem | TargetFlagGameobject | TargetFlagItem
	}
	if provided&TargetFlagGameobject != 0 {
		effectMask &^= TargetFlagGameobject | TargetFlagGameobjectItem
	}
	if provided&TargetFlagItem != 0 {
		effectMask &^= TargetFlagItem | TargetFlagGameobjectItem
	}
	if dstSet || provided&TargetFlagDestLocation != 0 {
		effectMask &^= TargetFlagDestLocation
	}
	if srcSet || provided&TargetFlagSourceLocation != 0 {
		effectMask &^= TargetFlagSourceLocation
	}
	return effectMask
}

// ExplicitTargetMask is SpellInfo::_InitializeExplicitTargetMask: TargetFlag* bits for what the
// player aims the cast at, such as an enemy (TargetFlagUnitEnemy) or a place (TargetFlagDestLocation).
func (s *Spell) ExplicitTargetMask() uint32 {
	srcSet, dstSet := false, false
	mask := s.Targets
	noRange := s.Range == nil || (s.Range.MaxHostile == 0 && s.Range.MaxFriend == 0)
	for i := 0; i < 3; i++ {
		e := s.Effect[i]
		if e == 0 {
			continue
		}
		mask |= explicitTargetMask(s.EffectImplicitTargetA[i], &srcSet, &dstSet)
		mask |= explicitTargetMask(s.EffectImplicitTargetB[i], &srcSet, &dstSet)
		if e < 0 || e >= len(EffectTargetInfos) || EffectTargetInfos[e].Implicit != EffectImplicitTargetExplicit {
			continue
		}
		effectMask := s.missingTargetMask(i, srcSet, dstSet, mask)
		if noRange {
			effectMask &^= TargetFlagUnitMask | TargetFlagGameobject | TargetFlagCorpseMask | TargetFlagDestLocation
		}
		mask |= effectMask
	}
	return mask
}

// NeedsExplicitUnitTarget is SpellInfo::NeedsExplicitUnitTarget: the cast is aimed at a unit.
func (s *Spell) NeedsExplicitUnitTarget() bool {
	return s.ExplicitTargetMask()&TargetFlagUnitMask != 0
}

// isPositiveTarget is SpellInfo::_IsPositiveTarget: no target picks enemies.
func isPositiveTarget(a, b int) bool {
	switch a {
	case TargetUnitNearbyEnemy, TargetUnitTargetEnemy, TargetUnitSrcAreaEnemy, TargetUnitDestAreaEnemy,
		TargetUnitConeEnemy24, TargetUnitConeEnemy54, TargetUnitConeEnemy104, TargetDestDynobjEnemy,
		TargetDestTargetEnemy:
		return false
	}
	if b != 0 {
		return isPositiveTarget(b, 0)
	}
	return true
}

// The custom attribute bits IsPositive reads (SpellInfo.h).
const (
	attr0CuNegativeEff0 = 0x00001000 // SPELL_ATTR0_CU_NEGATIVE_EFF0; EFF1 and EFF2 follow.
	attr0CuPositiveEff0 = 0x02000000 // SPELL_ATTR0_CU_POSITIVE_EFF0; EFF1 and EFF2 follow.
	attr0CuNegative     = attr0CuNegativeEff0 * 7
	attr0CuPositive     = attr0CuPositiveEff0 * 7
)

// IsPositive is SpellInfo::IsPositive as the server sets it up at load: no effect is negative, or
// one is forced positive. An effect is negative when SpellInfo::_IsPositiveEffect (not deep) says
// so, or spell_custom_attr marks it so; spell_custom_attr can also mark one positive. It needs the
// spell data for triggered spells.
func (d *SpellData) IsPositive(s *Spell) bool {
	cu := d.custom[s.ID]
	for i := 0; i < 3; i++ {
		if !d.isPositiveEffect(s, i, false) {
			cu |= attr0CuNegativeEff0 << i
		}
	}
	return cu&attr0CuNegative == 0 || cu&attr0CuPositive != 0
}

// isPositiveSpell is SpellInfo::_IsPositiveSpell: every effect positive, looked at shallowly.
func (d *SpellData) isPositiveSpell(s *Spell) bool {
	for i := 0; i < 3; i++ {
		if !d.isPositiveEffect(s, i, true) {
			return false
		}
	}
	return true
}

func (s *Spell) effectValue(i int) int {
	return SpellEffect{Base: s.EffectBasePoints[i], DieSides: s.EffectDieSides[i]}.Value()
}

// isPositiveEffect is SpellInfo::_IsPositiveEffect.
func (d *SpellData) isPositiveEffect(s *Spell, i int, deep bool) bool {
	if s.Attributes&attr0AuraIsDebuff != 0 {
		return false
	}
	if s.Mechanic == mechanicImmuneShield {
		return true
	}
	for j := 0; j < 3; j++ {
		if s.Effect[j] != 0 && s.EffectApplyAuraName[j] == AuraModStealth {
			return true
		}
	}

	switch s.Effect[i] {
	case EffectHeal, EffectLearnSpell, EffectSkillStep, EffectHealPct, EffectEnergizePct:
		return true
	case EffectApplyAreaAuraEnemy, EffectGameobjectDamage:
		return false
	case EffectSchoolDamage:
		// The server's loop looks at this effect each time, so school damage is always negative.
		return false
	case EffectApplyAura, EffectApplyAreaAuraFriend:
		switch s.EffectApplyAuraName[i] {
		case AuraModDamageDone, AuraModStat, AuraModSkill, AuraModDodgePercent, AuraModHealingPct,
			AuraModHealingDone, AuraModDamagePercentDone:
			if s.effectValue(i) < 0 {
				return false
			}
		case AuraModDamageTaken:
			if s.effectValue(i) > 0 {
				return false
			}
		case AuraModCritPct, AuraModSpellCritChance:
			if s.effectValue(i) > 0 {
				return true
			}
		case AuraAddTargetTrigger:
			return true
		case AuraPeriodicTriggerSpellWithValue, AuraPeriodicTriggerSpellFromClient, AuraPeriodicTriggerSpell:
			if !deep {
				if t := d.Spell(s.EffectTriggerSpell[i]); t != nil {
					for j := 0; j < 3; j++ {
						if t.Effect[j] == 0 {
							continue
						}
						if isPositiveTarget(t.EffectImplicitTargetA[j], t.EffectImplicitTargetB[j]) &&
							!d.isPositiveEffect(t, j, true) {
							return false
						}
					}
				}
			}
		case AuraModStun:
			if i == 0 && s.Effect[1] == 0 && s.Effect[2] == 0 {
				return false
			}
		case AuraModPacifySilence:
			return s.ID == 24740 // Wisp Costume
		case AuraModRoot, AuraModFear, AuraModSilence, AuraGhost, AuraPeriodicLeech, AuraModStalked,
			AuraPeriodicDamagePercent, AuraPreventResurrection:
			return false
		case AuraPeriodicDamage:
			if s.EffectImplicitTargetA[i] == TargetUnitCaster {
				return false
			}
		case AuraModDecreaseSpeed:
			if s.EffectImplicitTargetA[i] != TargetUnitCaster {
				return false
			}
		case AuraMechanicImmunity:
			switch s.EffectMiscValue[i] {
			case mechanicBandage, mechanicShield, mechanicMount, mechanicInvulnerability:
				return false
			}
		case AuraAddFlatModifier, AuraAddPctModifier:
			if s.EffectMiscValue[i] == SpellModCost && s.effectValue(i) > 0 && !deep {
				negative := true
				for j := 0; j < 3; j++ {
					if j != i && d.isPositiveEffect(s, j, true) {
						negative = false
						break
					}
				}
				if negative {
					return false
				}
			}
		}
	}

	if !isPositiveTarget(s.EffectImplicitTargetA[i], s.EffectImplicitTargetB[i]) {
		return false
	}
	if !deep && s.EffectApplyAuraName[i] == 0 && s.EffectTriggerSpell[i] != 0 {
		if t := d.Spell(s.EffectTriggerSpell[i]); t != nil && !d.isPositiveSpell(t) {
			return false
		}
	}
	return true
}

// DealsDamage is the rotation assist's DealsDamage: an effect does damage, or ticks damage, or
// triggers a spell that does, three triggers deep.
func (d *SpellData) DealsDamage(s *Spell) bool { return d.dealsDamage(s, 0) }

func (d *SpellData) dealsDamage(s *Spell, depth int) bool {
	if depth > 3 {
		return false
	}
	for i := 0; i < 3; i++ {
		switch s.Effect[i] {
		case EffectSchoolDamage, EffectWeaponDamage, EffectWeaponDamageNoschool, EffectNormalizedWeaponDmg,
			EffectWeaponPercentDamage, EffectHealthLeech, EffectPowerBurn:
			return true
		}
		switch s.EffectApplyAuraName[i] {
		case AuraPeriodicDamage, AuraPeriodicDamagePercent, AuraPeriodicLeech:
			return true
		}
		if t := d.Spell(s.EffectTriggerSpell[i]); t != nil && d.dealsDamage(t, depth+1) {
			return true
		}
	}
	return false
}

// HasManualEffect is the rotation assist's HasManualEffect: an effect moves the player, summons,
// taunts, shapeshifts or charms, or a spell it triggers does, three triggers deep.
func (d *SpellData) HasManualEffect(s *Spell) bool { return d.hasManualEffect(s, 0) }

func (d *SpellData) hasManualEffect(s *Spell, depth int) bool {
	if depth > 3 {
		return true
	}
	for i := 0; i < 3; i++ {
		switch s.Effect[i] {
		case EffectJump, EffectJumpDest, EffectCharge, EffectChargeDest, EffectLeap, EffectLeapBack,
			EffectTeleportUnits, EffectTeleportUnitsFaceCaster, EffectAttackMe, EffectSummon,
			EffectSummonPet, EffectResurrect, EffectResurrectNew, EffectSelfResurrect, EffectCreateItem,
			EffectCreateItem2, EffectLearnSpell, EffectOpenLock:
			return true
		}
		switch s.EffectApplyAuraName[i] {
		case AuraModTaunt, AuraModShapeshift, AuraModPossess, AuraModCharm, AuraForceMoveForward:
			return true
		}
		if t := d.Spell(s.EffectTriggerSpell[i]); t != nil && d.hasManualEffect(t, depth+1) {
			return true
		}
	}
	return false
}

// IdleInFight says whether casting the spell in a fight does nothing: Auto Attack, whose swings go on by
// themselves once the fight is on, and a pickpocket (Sticky Fingers), which wants an enemy that isn't fighting.
func (s *Spell) IdleInFight() bool {
	return s.Effect[0] == EffectAttack || s.Effect[0] == EffectPickpocket
}

// OutOfFight says whether every effect of the spell is one that does nothing in a fight: summoning a
// party member to the caster (Windride), resurrecting, making an item, learning a spell, opening a
// lock. A player pressing their buttons in a fight never casts it; the server's rules for a spec
// can still list it, as the `.rotation` command never casts it (HasManualEffect).
func (s *Spell) OutOfFight() bool {
	any := false
	for i := 0; i < 3; i++ {
		switch s.Effect[i] {
		case 0:
		case EffectSummonPlayer, EffectResurrect, EffectResurrectNew, EffectCreateItem, EffectCreateItem2,
			EffectLearnSpell, EffectOpenLock, EffectBindSight, EffectDuel, EffectStuck:
			any = true
		default:
			return false
		}
	}
	return any
}

// AssistCasts is the rotation assist's Allowed check in damage mode: whether `.rotation` would ever
// cast the spell. Its Ready check then tries the cast on the enemy, which a spell aimed only at
// allies fails (Neptulon's Wrath, a buff that does its damage through the ally), so that's out too.
func (d *SpellData) AssistCasts(s *Spell) bool {
	if s == nil || !d.DealsDamage(s) || d.IsPositive(s) || !s.NeedsExplicitUnitTarget() ||
		s.IsPassive() || s.IsAutoRepeat() || d.HasManualEffect(s) {
		return false
	}
	const notAimable = TargetFlagDestLocation | TargetFlagItem | TargetFlagTradeItem | TargetFlagGameobject |
		TargetFlagGameobjectItem
	mask := s.ExplicitTargetMask()
	return mask&notAimable == 0 && mask&(TargetFlagUnit|TargetFlagUnitEnemy) != 0
}

// AssistFallback says whether the rotation assist would cast the spell when no rule gives one: a spell
// it casts, with a cooldown of 15 sec or less and no area.
func (d *SpellData) AssistFallback(s *Spell) bool {
	return d.AssistCasts(s) && max(s.RecoveryTime, s.CategoryRecoveryTime) <= 15000 && !s.IsAffectingArea()
}
