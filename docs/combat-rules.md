# Combat rules at level 60

How the CoAC server resolves a level 60 character's attacks on a raid boss, and how Hourglass models
it. Read from the server source (Conquest-of-AzerothCore/azerothcore-wotlk-coa, `master` at
862cd4e, 2026-12-05). Hourglass follows the server; where this document and the server disagree,
the server is right and this document is updated.

## The server runs vanilla rules at 60

Two world settings, both on by default (`worldserver.conf.dist`, `WorldConfig.cpp`):

- `ClassicPlus.CombatRules = 1`: "Use the vanilla 1.12 combat rules for combat that involves vanilla
  levels (attack table against creatures, crushing blows, armor, spell resistance and spell hit).
  Level 61-80 content keeps the WotLK rules." It applies when the attacker is a player at 60 or
  below and the creature is 63 or below (`ClassicPlusCombat::IsClassicContext`).
- `CoA.MonsterResistance.Enable = true`: creatures resist magic by a flat, level-based amount
  (see Magic resistance).

So the WotLK attack table wowsims was built on does not apply. The rules below come from
`src/server/game/Entities/Unit/ClassicPlusCombat.h` and `Unit.cpp`.

The defaults Hourglass uses: the character is level 60 (maximum weapon skill 300), the boss is level
63 (defense skill 315), and the character attacks from behind.

## Weapon skill decides the melee table

A character's weapon skill is 5 per level (300 at 60), plus racials and gear, per hand
(`Unit::GetWeaponSkillValue`). The boss's defense is 5 per level (315). Most of the table depends on
the gap between them. "Capped skill" below is the weapon skill, at most 300.

| Outcome | Rule (server) | At 300 skill | At 305 skill |
|---|---|---|---|
| Miss | 5% + 0.1% per point of gap, or 0.2% per point when the gap is over 10 (`CreatureMissChance`) | 8% | 6% |
| Miss, hit ignored | With a gap over 10, the first 1% of hit does nothing (`IgnoredHitChance`) | 9% hit to cap | 6% hit to cap |
| Miss, dual wield | +19% on auto attacks with an off-hand weapon (`MeleeSpellMissChance`) | 28% hit to cap | 25% |
| Dodge | 5% - expertise; if that is above 0, +0.1% per point of gap (`CreatureAvoidanceChance`) | 6.5% | 6.0% |
| Parry (front only) | 5% - expertise; if above 0, +0.6% per point of capped gap when that gap is over 10, else +0.2% per point | 14% | 14% |
| Glancing (auto attacks) | 10% + 2% per point of capped gap, at most 40% (`GlancingChance`) | 40% | 40% |
| Glancing damage | Uniform between low = 1.3 - 0.05 × gap (0.01 to 0.91) and high = 1.2 - 0.03 × gap (0.2 to 0.99), on the uncapped gap (`GlancingDamageRange`) | 55% to 75% | 80% to 90% |
| Block (front only) | 5% + 0.1% per point of gap, at most 5% | 5% | 5% |
| Crit | Minus 0.2% per point of capped gap; plus 0.04% per point when skill is above 315 (`CreatureVictimCritModifier`) | -3% | -3% |

Order of the roll for auto attacks: miss, dodge, parry, glancing, block, crit, hit
(`RollMeleeOutcomeAgainst`). Glancing is not rolled when crit is 100% or more. Special attacks
(abilities) take the same miss, dodge, parry and crit rules, with no dual-wield penalty and no
glancing; their crit takes the same -3% (`SpellTakenCritChance`).

Expertise lowers dodge and parry by 0.25% per point (`GetExpertiseDodgeOrParryReduction`), before
the weapon skill gap is added. Once expertise takes dodge to 0, the gap adds nothing.

"Caster" classes (Priest, Mage, Warlock, by their legacy class; Sun Cleric counts as Paladin) have a
lower glancing damage range: low 0.7 less (cap 0.6) and high 0.3 less. Primalist's legacy class is
Druid, so it uses the normal range.

What changes from wowsims (level 80 against 83): miss 8% (same before the ignored 1%), dodge 6.5%
(was 6.5%), parry 14% (same), glancing 40% (was 24%), glancing damage about 65% (was 75%), crit
-3% (was -4.8%). Weapon skill didn't exist in wowsims' WotLK model.

## Spell hit

`Unit::MagicSpellHitResult`: against a creature 3 or more levels higher, hit chance is
94% - (level gap - 2) × 11 (`Rate.MissChanceMultiplier.TargetCreature = 11`): 83% against a level 63
boss, so 17% spell hit to cap. Same as wowsims.

## Spell crit

No reduction against higher-level creatures for magic spells. wowsims took 2.1% off; Hourglass
doesn't.

## Armor

`Unit::CalcArmorReducedDamage`, classic branch:

- Damage reduction = armor / (armor + 85 × attacker level + 400): 5,500 at 60. At most 75%.
- Armor penetration removes a share of at most min((armor + 85 × boss level + 400) / 3, armor):
  (armor + 5,755) / 3 against a level 63 boss.

wowsims used the WotLK constant (5,882.5 at level 60 under the WotLK formula). A level 63 boss
with the server's class stats (`creature_classlevelstats`, level 63, warrior class) has 4,641 armor
before its `ArmorModifier`: 4,641 for Molten Core and Blackwing Lair bosses (Ragnaros, Nefarian),
6,033 for most of Zul'Gurub and Ahn'Qiraj (modifier 1.3). Hourglass's default raid boss has 4,641.

## Magic resistance

With `CoA.MonsterResistance.Enable` (`Unit::GetEffectiveResistChance`), a creature resists magic
damage of every school but physical:

- Resistance = the creature's own resistance in that school + 1 × its level
  (`CoA.MonsterResistance.PerLevel`), less the attacker's spell penetration.
- Average resist = resistance / 5 / 100 (`CoA.MonsterResistance.PerPercent = 5`), at most 75%. A
  level 63 boss with no resistance of its own resists 12.6% on average.
- Each hit is resisted in 10% steps around that average, as in WotLK (`Unit::CalcAbsorbResist`),
  damage over time included. wowsims already rolls it this way.
- Spells that would be all-or-nothing (binary) and deal damage are partially resisted instead
  (`MagicSpellHitResult`).

Spell penetration therefore matters against every boss: each 5 points is 1% more magic damage, up
to the boss's level-based resistance.

## Ratings at 60

Masterwork's class data (from the client's rating tables) gives the same conversions for every
CoAC class:

| Rating | Per 1% (or per point) |
|---|---|
| Melee and ranged hit | 10 |
| Spell hit | 8 |
| Crit (melee, ranged, spell) | 14 |
| Melee haste | 7.6923 |
| Ranged and spell haste | 10 |
| Expertise | 2.5 per point |
| Armor penetration | 3.8182 |
| Defense | 1.5 per point |
| Dodge, parry | 13.8 |
| Block | 5 |
| Resilience | 85 |

## PvE Power

`src/server/coa/AscensionPvePower.cpp` and `AscensionPvpPowerPolicy.h`, from level 60:

- Power is the PvE Power on equipped, unbroken items, at most 495.
- Damage a player (or their pet) deals to a creature: × (1 + 0.05% × power), +24.75% at the cap.
  Melee, spells and damage over time alike (except damage over time that deals a percentage of
  health).
- Healing and absorbs in instances (not potions): × (1 + 0.02% × power), +9.9% at the cap.
- Damage taken from creatures: × (1 - 0.05% × power).

The scaling truncates to whole points of damage, as the server's other damage steps do.

## Base scaling

`AscensionScalingBase.cpp` scales the value of some spells' effects by the caster's level, after the
level's points and the roll and before the spell's modifiers. For a player, or a unit a player owns,
the value is multiplied by 0.0267291844060354 + 0.0048541098014737 × level + 0.0001859597762293 ×
level², which is 0.98743 at 60. Only the spells and effects listed in `AscensionScalingBaseData.h`
scale; the sim keeps that list in `sim/coac/scalingbase.go` and applies it in `Spell.RollAt`.

## Two resources

Every CoAC class runs on two resources. The Primalist's are mana (its power type) and Rage:

- The server treats Rage as an active power for the Primalist (`primalist_resources` in
  AscensionPrimalistSecondary.cpp answers yes to `HasActivePowerType(POWER_RAGE)`), so the native
  Rage rules apply as they do for a warrior: melee auto attacks give Rage, Rage decays out of
  combat, the bar holds 100.
- Rage from a swing (`Unit::RewardRage`): the damage's rage is damage / c × 7.5, with
  c = 0.0091107836 × level² + 3.225598133 × level + 4.2652911, 230.6 at 60 (453.3 at 80, which
  the sim had). The swing gives (damage's rage + speed factor) / 2, at most twice the damage's
  rage. The speed factor is the weapon's unhasted speed × 3.5 for the main hand and × 1.75 for the
  off hand, in whole points, doubled on a crit. Rage is counted in tenths.
- Spells cost one or the other (Seismic Wave 40 Rage; Hand of a God's 5 off covers only Hand
  of the Earthmother since live-2026-12-08; Terrasurge 45, Mountain Hammer 20, Totemic Smash 35), and some give Rage
  (Primal Strike 3, Primal Rush 20, Protective Roar 20).

In the sim a character can have both bars: the mana bar (`EnableManaBar`) and then the rage bar
(`EnableRageBar`), which leaves Rage as the current bar so swings give it; spending and regaining
mana don't look at the current bar.

## Swing timers and casts

Read from `Player::Update`, `Spell::_cast` (`IsAutoActionResetSpell`) and `Unit::Update` in live-2026-12-25.

- Nobody swings during a cast or a channel. The swing timer runs on, and a swing that comes due waits
  for the end.
- A spell restarts every weapon's swing timer, in full, once its effects are done (a channel, as it
  starts) if the data gives it interrupt flag 0x08, unless
  - another spell triggered it;
  - it has attribute 2 0x00020000 (Steady Shot, Sixfold Shot), or no cast time and attribute 6
    0x02000000; or
  - it has a cast time that something made instant.

  An instant can restart them too: Seismic Wave, Headhunter's Spear.
- A spell with attribute 2 0x00020000 pauses the melee timers instead for as long as it's cast or
  channeled, and Auto Shot goes on through the cast. A channel pauses the ranged timer as well.
- When a fight starts, the off hand waits half of the main hand's swing. After that, each hand's swing
  holds the other back to at least 0.2 sec later.
- Throw and Shoot aren't on a swing timer: they're buttons, with the weapon's speed for a cooldown.
  Nothing restarts them, but they can't be used during a cast or channel.

- Wand is not Auto Shot (`Unit::SetCurrentCastedSpell`, `Unit::_UpdateAutoRepeatSpell`). Any spell cast
  by hand stops it, an instant or an item included, and it stays off until it's pressed again. Its timer
  runs on meanwhile, and restarts like the others. The first shot comes at least 0.5 sec after pressing.

In the sim, a wand shoots only with the "Use wand" setting on (`use_wand`, off by default). It's then
pressed whenever the rotation has nothing to cast (`AutoAttacks.pressWand`).

`coac.Spell.Swings` reads the rest from a spell's data and `core.SwingEffect` plays it, for
players only. It leaves out that a melee swing restarts the ranged timer and a shot the melee ones: no
spec has both going.

## In the sim

- `sim/core/classic_combat.go` ports `ClassicPlusCombat.h` and the classic parts of `Unit.cpp`;
  `classic_combat_test.go` checks the numbers in this document.
- An attack table uses these rules when a player or pet at 60 or below attacks a creature at 63 or
  below (`AttackTable.Classic`). Its miss, dodge, parry, block, glancing and crit read the weapon
  skill of the hand the attack uses (`Unit.WeaponSkill`).
- Weapon skill is 5 per level plus `PseudoStats.BonusMHWeaponSkill`, `BonusOHWeaponSkill` and
  `BonusRangedWeaponSkill`. Nothing in CoAC's data raises weapon skill (checked 2026-12-05: no item,
  racial or exported spell has a weapon skill aura; CoAC's racials give expertise instead), so it
  stays 300 and has no weight.
- PvE Power is a stat (`stats.PvePower`), from gear, with a weight like any other; a pet uses its
  owner's.
- Glancing damage is picked uniformly in its range, as on the server.
- The default raid boss is level 63 with 4,641 armor (`DefaultRaidBossLevel`, `DefaultRaidBossArmor`).

## Not modeled yet

- Creatures attacking the character (tank sims) still use wowsims' WotLK rules.
- Crushing blows, and creatures below level 10.
- Battleground and level-scaling rules (`AscensionBattlegroundCombat`, `LocalLevelScaling`).
- Gear and racials in the sim: the import reads them (`sim/coac`), but the sim doesn't load items
  yet.
- The stock wowsims classes keep their level 80 base stats and talents. Their stored test results
  were already out of date in the upstream fork and now differ further; they stay as they are until
  the CoAC classes replace them.
