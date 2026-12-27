# Primalist spells

How the CoAC server casts the Primalist's spells, and how Hourglass builds Grovekeeper's (spec 58)
abilities from Masterwork's spell export. This doc is based on the server source
(Conquest-of-AzerothCore/azerothcore-wotlk-coa, `master`, 2026-12-05) and checked against Primal
Ekawa (Draenei, level 60). The code is in `sim/primalist/spells.go` and
`sim/primalist/abilities.go`. The tests are in
`sim/primalist/abilities_test.go`.

## The rules

### Ranks

A spell in the sim is the rank of its first rank at the character's level (`Ranks` in the export).
A spell with no ranks, such as a triggered spell, is used as it is.

### Which spells a modifier changes

A character's passive spells change its abilities through their ADD_FLAT_MODIFIER and
ADD_PCT_MODIFIER auras (`SpellMods`, `sim/coac/spellmods.go`), as the server's
`SpellInfo::IsAffectedBySpellMod` matches them:

- A modifier with a class mask changes the spells of its family whose family flags share a bit
  with the mask.
- A modifier with no class mask changes the spells its SpellAffect.dbc rows name (`spellAffects`).
  A negative row names every rank of the chain starting at that spell. 32 of the 54 maskless
  modifier effects in the web data have rows; Ekawa's talents have none.
- The rest is in the server's code, not its data: the Reach talents, a few routings by spell family
  (families 31, 33 and 34), and class scripts. `SpellMods` returns those maskless modifiers apart,
  changing nothing.

### GCD

The GCD is the spell's StartRecoveryTime with any GLOBAL_COOLDOWN modifiers, kept between 1 and
1.5 sec.

Haste shortens it only when all of these hold (`Spell::TriggerGlobalCooldown`):

- the spell is in GCD category 133,
- its GCD is 1.5 sec,
- it isn't a melee or ranged attack.

The Primalist's GCDs are 1.25 sec, so haste never shortens them. The core's
`CastConfig.GCDIgnoresHaste` covers this. Cast times are still hasted.

### Cooldowns

A spell has its own cooldown (RecoveryTime), its category's cooldown (CategoryRecoveryTime), or
both. Both go through the COOLDOWN modifiers. Spells of the same category share one timer:

- Seismic Crash, Seismic Spike and Seismic Wave are category 89, 6 sec.
- Primal Rush's 20 sec is its category's (613).

### Costs

Rage costs are in tenths in the data. Mana costs are a percentage of base mana. COST modifiers
apply to both.

### Coefficients

A coefficient comes from the spell's `spell_bonus_data` row, or its first rank's if it has none:

- direct damage uses `direct` (spell power) and `ap` (attack power),
- periodic damage uses `dot` and `ap_dot`.

With no row, a spell uses its effect's EffectBonusMultiplier of spell power. A spell of damage
class none gets nothing. BONUS_MULTIPLIER modifiers scale the coefficient.

The Primalist's Physical spells of the magic damage class use Nature spell power. In the sim
that's plain spell power.

### Damage modifiers

The DAMAGE modifiers multiply direct damage, and the DOT modifiers multiply periodic damage. The
talents' MOD_DAMAGE_PERCENT_DONE auras (79) multiply damage by school, or all damage for mask 127.

### Hit, crit and armor

Spells of the magic damage class roll spell hit and spell crit, and crit for 150%, whatever their
school. Armor counts against the Physical ones.

Melee-class spells (Wildclaw) use the melee special attack table.

### Periodic damage

Periodic damage doesn't crit.

An aura with SpellAttr5 START_PERIODIC_AT_APPLY (0x200) ticks when it's applied as well as on its
period: duration / amplitude + 1 ticks. The ticks are:

- Geode Barrage: 3 stones.
- Seismic Crash: 5 ticks.
- Earthquake: 4 ticks.

### Off hand Wildclaw

The main hand's spell gives its off hand spell (504240) a bonus. As with the off hand's damage,
the game halves that bonus.

## Grovekeeper's abilities

| Ability | Rank at 60 | Model |
| --- | --- | --- |
| Geode Barrage | 502776 | 2.5 sec cast, 12% base mana. If it lands, 3 stones (803138) at once and every 0.5 sec. Each stone rolls its own hit and crit, using the Barrage's value and the stone's coefficients (0.36 SP, 0.09 AP). Each stone that hits gives 3 to 8 Rage (802885). |
| Seismic Crash | 503264 | Gives 20 Rage when cast. If it lands, 5 Physical ticks over 1 sec, snapshotted at cast, with armor counting. |
| Seismic Spike | 582532 | Physical damage to up to 5 enemies, and 4 Rage for each one it hits. |
| Stoneshard | 681536 | 2 sec cast, 40 Rage, Physical damage. |
| Wildclaw | 520566 | 30 Rage. Main hand normalized weapon damage + 123. If it lands and the character dual wields, an off hand strike of normalized damage + 81 × 0.5. |
| Earthquake | 520745 | 2 sec cast, 25 Rage. Nature damage to up to 12 enemies around the target: 4 ticks over 9 sec, no hit roll, no crits. Each tick is the damage worked out at cast. |
| Therazane's Rage | 503736 | Off the GCD. Gives Rage and a share of maximum mana at once, then Rage every second and mana every 2 sec for 10 sec (503735). |
| Seismic Wave | 572878 | 35 Rage. Nature damage to up to 8 enemies within 10 yd of Ekawa. It centers on her, not on a target. |
| Primal Rush | 502724 | Gives 20 Rage, then Nature damage to up to 5 enemies. No coefficient. |

**Grove Training** (92150, learned): a melee hit that lands has a 10% chance to give Aftershock
(301086). Aftershock makes the next Geode Barrage or Earthquake instant and 75% cheaper. A cast
that starts while it's up spends it.

### The Rage scripts

Three Rage gains come from the server's scripts, not from the spells' own data.
`AscensionPrimalistSeismicResources.cpp` gives two of them:

- On the cast of Seismic Crash, the script casts 681355: 20 Rage.
- For each enemy that Seismic Spike hits without a miss, it casts 681356: 4 Rage.

`AscensionPrimalistTalents.cpp` gives the third. When a Geode Barrage stone (803138) hits an enemy
without a miss, the script casts 802885. It casts it once for each stone's spell, so each stone that
lands gives Rage. 802885's Energize rolls 30 to 80, which is 3 to 8 Rage, 5.5 on average. A Barrage
whose 3 stones land gives about 16.5 Rage. Its tooltip says "Generates 30 to 80 Rage" because the
server counts Rage in tenths.

The sim reads all three amounts from Masterwork's data (`server.scriptSpells`, Masterwork
`844d468`).

The same script makes Seismic Smash (300693) give Thane's Rage (804124) and Aftershock. Seismic
Smash isn't modeled yet.

## Tuning

Every spec deals what two auras leave of its damage, its class's and its own (`sim/coac/tuning.go`).
The Primalist's take 15% off and give Grovekeeper 7% back, so it deals 91% of what its spells say.

The 12/5 log doesn't show the cut. Lesser Spirit Charge hit for 833, where the formula gives about 825
before tuning and 750 after it; Grove Guardian's ticks were 1,224 to 1,459, and the sim's are 1,209
before and 1,098 after. The server has had the auras since September 2026 and its own test runs measure
them on other classes, so the sim follows its code. Something worth about 11% may be missing from the
sim instead. A new dummy log would tell ([dummy-fight.md](dummy-fight.md)).

The DPS and damage below were measured before the sim applied tuning: take 9% off them.

## Talents

The code is in `sim/primalist/talents.go`, the tests in `talents_test.go`. Each
talent is played only if the character has learned it.

### Which spells proc a talent

The server's rules (`SpellMgr::CanSpellTriggerProcOnEvent`):

- The talent's `spell_proc` row must match the event: its ProcFlags, its SchoolMask if it has
  one, and its SpellTypeMask (1 for damage, 2 for heals). A row with a HitMask of 0 takes normal
  hits, crits and absorbs.
- A row with a family mask takes only the spells of the family that its mask matches. That
  includes ticks: Earthquake's ticks don't proc the Seismic talents.
- A triggered spell procs nothing unless the row has PROC_ATTR_TRIGGERED_CAN_PROC (2), or the
  spell has SPELL_ATTR3_NOT_A_PROC:
  - The Geode stones (803138) and the off hand Wildclaw (504240) have it, so they proc.
  - Nature's Fury's strike (300743) and Hammer of Life's damage (807651) don't, so they proc
    only Grove Training, whose row has the attribute.
  - The sim marks those two with `ProcMaskSuppressedProc`.
- A row's Chance of 0 means the spell's own ProcChance.

### Ekawa's talents

| Talent | Proc | Effect |
| --- | --- | --- |
| Stonefaced (706201) | A Seismic spell that lands, once a cast, at its finish | 2 stacks of Earth's Rage (806068): 3% melee haste a stack, up to 5, for 8 sec. |
| Shaman Training (805445) | Main hand Wildclaw lands | A stack of Bioerosion (575848) on the target: 4% less armor a stack, up to 5, for 20 sec. |
| Nature's Fury (300742) | 20% of the auto attacks that land | A strike (300743) of normalized main hand damage + 1, on the melee special table, that gives 5% of maximum mana. |
| Primal Strikes (706171) | A Physical spell's crit, not an auto attack's | 3 Rage (560970). |
| Earth's Guidance (706138) | 20% of the Seismic spells' damage, ticks included | 1 sec off Seismic Crash's and Spike's cooldown (681357). |
| Earthmother's Precision (555723) | Seismic Crash's damage, ticks included | Earthmother's Precision (555724) on the target for 15 sec: 3% more chance for spells of every school, Physical included, to hit it. |
| Hammer of Life (803973) | An auto attack or melee spell that lands and deals damage | 20% of the damage again as Nature damage (807651) to up to 3 enemies around the character. It rolls spell hit, can't crit, and ignores the character's and the target's modifiers. |
| Primordial Earth (806536) | A melee crit, from an auto attack or a melee spell. Crits at the same moment, like both hands' Wildclaws, count once. Nature's Fury's strike and Hammer of Life don't count. | A Spirit of Life (572853) that casts Lesser Spirit Charge (572830) at once, as the character's spell: Nature damage of 404 + 20% of Nature spell power and attack power (`primalist_life_spirit_scaling`) to up to 5 enemies near her. It rolls her spell hit, can't crit (`primalist_life_spirit_metadata`, since live-2026-12-19), takes her modifiers, and procs nothing. Its heal isn't played. |
| Douse (807558) | A Seismic spell's hit that lands, ticks included. Its row has PROC_ATTR_TRIGGERED_CAN_PROC. | Frost damage (807559) of 8% of attack power; `AscensionPrimalistDouse.cpp` sets its base to 0. It rolls spell hit and crit, takes her modifiers, and procs nothing. Also Doused (803514) on the target for 10 sec: 76 less of every magic resistance and 2% more damage taken from every school but Physical (the script makes the data's -2% a +2%). |
| Neptulon's Wrath (807467) | Cast: 60 sec cooldown, 19% of base mana. Then, for 15 sec (537250), a direct hit that lands, not a triggered spell's. | Froststorm damage (537252) of 35% of her total melee attack power when she cast it (`AscensionPrimalistNeptulonWrath.cpp`). It rolls spell hit and crit, takes her modifiers, and procs nothing. Exhaustion (573255) for 60 sec keeps her from casting it again. The raid's copy of the buff isn't played. |
| Grove Guardian (503721) | Cast: 60 sec cooldown, 125 mana and a GCD; a grove on the ground for 20 sec | The tooltip says 504 (+45% of attack power) Nature damage every 5 sec to enemies in the grove (504824). In the 12/5 log the grove's aura went back on the dummy about every half second, which starts its 5 sec over, and it ticked once a grove: 20.0 sec after the cast, as the grove ended (4 ticks for 5 casts, 1,224 to 1,459, no crits). The sim plays that one tick, which can't miss or crit. Its root, and the allies' heal and speed, aren't played. |
| Ancient of War (504222) | Cast: 150 sec cooldown, for 20 sec | 20% crit for the party, her included (AuraModCritPct on a party area aura), and Hammer of Life's share 30% larger, 20% to 26%: effect 1's flat modifier of Hammer of Life's value, which `primalist_ancient_war_metadata` makes a percent. The slower movement isn't played. |
| Running on Instinct (300744) | Primal Rush passes through allies | Rush heals up to 5 allies in its path (301203), and each gives her Running on Instinct (572029, not in Masterwork's data): 5% more damage from Wildclaw's main hand, Seismic Spike, Seismic Wave and Seismic Crash's ticks for 20 sec. The tooltip says it stacks to 5, but the 12/5 log never has a second stack, even when Rush went through 5 Spirits of Life. The sim gives one stack a Rush, which assumes allies in its path. |
| Protective Roar (802782) | Cast: 120 sec cooldown and a GCD | 20 Rage. The party's 10% maximum health for 12 sec isn't played. |
| Power Hammer (303014) | Passive | 10% more Rage from auto attacks, 25% with a two-handed main hand (303030, `AscensionPrimalistPowerHammer.cpp`). The game scales the Rage after the cap of twice the damage's Rage, before counting it in tenths (`RageBarOptions.RageFromDamageDealtMultiplier`). |

Notes:

- **Seismic cooldowns with Earth's Guidance.** The server keeps a cooldown for each spell of a
  category, and a cast puts the category's cooldown on all of them. Earth's Guidance shortens
  Crash's and Spike's but not Seismic Wave's. So with the talent, the sim gives Wave its own timer,
  and a cast of any Seismic spell sets both timers.
- **Hammer of Life and PvE Power.** The server's PvE Power hook scales every spell's damage to a
  creature (`Unit::CalculateSpellDamageTaken`), Hammer of Life's custom value included. The
  damage it takes a share of is already scaled, so PvE Power counts twice. The heal (806073)
  isn't played.
- **Lesser Spirit Charge against the 12/5 log.** Every hit was 833 before resists, with Primal
  Instinct (232 attack power, 20% more with Bountiful Boons) and Earthen Endurance up. The formula
  gives about 825 with those buffs, and 741 without them. The log had 150 spirits from 159 melee
  crits, which is how the sim counts them.
- **Earth's Rage at 5 stacks** gives the Mountain buff (680472) only with Call of the Mountain
  (680406). That's a Mountain King talent (spec 60), so no Grovekeeper gets it.
- **Earthmother's Precision** works through a per-school spell hit bonus on the target
  (`PseudoStats.SchoolBonusSpellHitRatingTaken`). Its aura is SPELL_AURA_MOD_ATTACKER_SPELL_HIT_CHANCE
  (186). The client data's misc mask is 126 (every school but Physical), but the server widens it
  to every school as it loads the spell (AscensionPrimalistPrecision.cpp; `serverMiscValues` in
  sim/coac/spells.go). The server adds it in `Unit::MagicSpellHitResult`. So it helps every spell
  that rolls spell hit, the Physical ones included (Seismic Crash and Spike, Geode Barrage's
  stones, Stoneshard). It doesn't help the melee attacks (Wildclaw, Nature's Fury's strike).

On the dummy over 180 sec fights, Ekawa's default rotation does about 1,255 DPS with her saved
sheet's talents and Shadowhide Claw. Her 12/6 addon link adds Douse, Neptulon's Wrath, Grove Guardian, Ancient of War,
Running on Instinct and Protective Roar: about 1,572 DPS over the 12/5 log's 301 sec.

## Gear uses

No item is coded by hand. `coac.ApplyGearUses` (`sim/coac/simuses.go`) reads each use on her gear
from its spell's data, and `coac.ApplyGearProcs` does the same for the gear's procs. A use is one
of four kinds the sim plays:

- **A stat buff** for a while (Haste, Might of Quel'thalas): the spell's auras read as stats.
- **Damage** to the target (Smokey's Lighter, Dynamite): every effect is school damage, or a
  periodic damage aura on the target. The damage is the effect's value at her level, plus its
  coefficients from `spell_bonus_data`, else the effect's bonus multiplier of spell power. It rolls
  the table of its damage class: melee or ranged hit and crit, spell hit and crit, or always hits
  for a spell of no class. A periodic aura ticks its duration out, from a snapshot when it lands.
- **A proc aura** for a while (Shadowhide Infusion): a PROC_TRIGGER_SPELL aura whose trigger is a
  damage spell. It casts the trigger on the events its proc rule takes.
- **A periodic aura** for a while (Goblin Dragon Gun, Cloak of Fire, Rothide): PERIODIC_TRIGGER_SPELL
  auras whose triggers are damage spells. Each casts its trigger on the target every period, the
  first one period in.

Each use is a major cooldown, as the sim's trinkets are: the default rotation's first rule,
Autocast Other Cooldowns, uses it when it's ready. Of the 285 use spells on Masterwork's items, the
sim plays 90: 47 stat buffs, 24 damage, 7 proc auras and 12 periodic auras. The rest are summons,
heals, mana, conjures, speed, protection and scripted spells. `TestEveryGearUse` plays every one of
them on a bare character and checks each is cast and each damage use deals damage.

**The proc rule** (`coac.ProcRule`, `sim/coac/simproc.go`) follows the server's
`SpellMgr::CanSpellTriggerProcOnEvent`. It reads the aura's `spell_proc` row, else the spell's own
proc flags and chance. It checks, in order:

1. The event's proc flags: an auto attack, a periodic tick, or a spell's hit by its damage class.
2. The spell type: a hit that deals damage is a damage event, one that deals none is neither.
3. The hit mask: a mask of 0 takes hits that land (normal, crit, absorb).
4. The school mask and the spell family mask.
5. Triggered spells proc it only when the row's attributes allow it (0x2).

Then it rolls the chance, or the procs per minute from the weapon's speed, and keeps the row's
internal cooldown.

**Cooldowns.** A use's cooldowns are picked as the server's `Player::AddSpellAndCategoryCooldowns`
does. The item's own cooldown, category and category cooldown (ItemSpellCooldown,
ItemSpellCategory and ItemSpellCategoryCooldown, which Masterwork exports) come first. The
spell's are used when the item sets neither cooldown. A category cooldown is shared by the
category's uses: 119 of the data's 188 trinket uses are in category 1141, which locks the others for 20 sec (10 sec
for some). Each of
the 90 uses the sim plays gets its cooldown from the data. Of the 364 uses in the data, 10 have
none at all; the server would let them be used every global cooldown. They're novelties (the
Brewfest Steins) and uses with charges, and the sim gives them 2 min (`AssumedUseCooldown`).
Ekawa's Shadowhide Claw (item 1388591) is on 2 min; the other one in the data (450572) is on
5 min.

**Shadowhide Infusion**, Ekawa's (312915 at her item level, 303084, 316915 and 320915 at the
others), lasts 15 sec. Its `spell_proc` row takes abilities of every damage class that land and
deal damage, at 100%. Wildclaw's off hand and Geode Barrage's stones count, as they did in the 12/5
log. Auto attacks, periodic ticks and triggered spells (Hammer of Life, Neptulon's Wrath's hits,
Douse) don't. Each one strikes with Shadowhide Strike (312916): Shadow damage of the melee class,
plus 8.4% of spell power and of attack power. Against the log, the sim gets about 23 strikes a use
to the log's 20, and averages 482 to 599, short by about as much as her other hits, from the attack
power the sim doesn't have yet. The 12/5 log only bounds its cooldown: her two uses were 187 sec
apart.

## The rotation

The server's rotation for Grovekeeper is spec 58's rules in `CoARotationData.h`. Its `.rotation`
chat command and its bots use them (`CoARotationAssist.cpp`). It goes down the rules in order and
casts the first spell that's ready and whose condition holds. If no rule gives a spell, it casts the
highest level damage spell that's ready, with a cooldown of 15 sec or less and no area.

The sim's rotation is in `sim/primalist/rotation.go`. With the modeled spells, the rules
are:

0. Autocast Other Cooldowns: the gear's uses, Shadowhide Claw's for Ekawa. The server's rules have
   no items, so this is the sim's. A player presses it when it's ready.
1. Therazane's Rage.
2. Grove Guardian.
3. Neptulon's Wrath.
4. Geode Barrage, with Aftershock up.
5. Seismic Wave.
6. Seismic Crash, with no Seismic Crash on the target.
7. Wildclaw.
8. Earthquake, with no Earthquake on the target.
9. Ancient of War.
10. Seismic Spike.
11. Geode Barrage.
12. Primal Rush.
13. Protective Roar.
14. Stoneshard, the fallback at level 60.

The rules the sim leaves out:

- Hand of the Earthmother below 65% health. It's a heal.
- Sacred Grove, Primal Awakening, Primal Instinct and the rules after Protective Roar: heals and
  buffs. The class buffs (Primal Instinct, Earthen Endurance, the Boons) come from the link's
  `<spell>s` keys as pre-buffs, not casts (see `masterwork-import.md`, Class buffs).

The `.rotation` command only casts spells that damage an enemy they target. It never casts a
charge or a spell placed on the ground. So it never casts eight of the rules' spells:

- Therazane's Rage, Neptulon's Wrath, Ancient of War and Protective Roar, which do no damage
  themselves.
- Grove Guardian, Seismic Wave and Earthquake, which don't target an enemy. Wave centers on
  Ekawa, and the grove and Earthquake are placed on the ground.
- Primal Rush, which is a charge.

The sim has both rotations:

- **`DefaultRotation`** keeps those eight, as a player pressing their own buttons would. The sim
  uses it when the player gives no rotation (`core.DefaultRotationAgent`).
- **`AssistRotation`** is what the command itself casts.

Ekawa on a training dummy, her saved sheet, 180 sec fights:

| Rotation | DPS | Notes |
| --- | --- | --- |
| Default | about 1,255 | Geode Barrage is always castable (Nature's Fury refills mana), so Primal Rush and Stoneshard rarely get a turn, and Seismic Spike rarely does. |
| Assist | about 890 | No Therazane's Rage, Seismic Wave, Earthquake or Shadowhide Claw. |
| Crash before Wave | about 1,290 | The default with rules 4 and 5 swapped. A test, not a preset: the site's presets are the server's alone. |

Rule 4 costs the default rotation. Seismic Wave comes before Seismic Crash, and they share a
cooldown. Geode Barrage's Rage means Wave can almost always be paid for, so it takes Crash's turns:
about 21 Waves and 4 Crashes a fight. On one target a Crash does about 2,280 damage and a Wave
about 615.

With Crash moved before Wave, it's about 14 Crashes and 11 Waves a fight. Earth's Guidance gives
Wave its own timer, so Wave still gets the turns Crash's shorter cooldown leaves. That's
for one target. With more enemies, Wave hits up to 8 of them and Crash hits one.

## Open questions

These need checking against a combat log. The 12/5 log settled Therazane's Rage (the data is
right, the tooltip isn't), Earthquake's ticks (at 0, 3, 6 and 9 sec) and Hand of a God (Seismic
Wave cost 33 with it and Environmentalist; since live-2026-12-08 the server limits Hand of a God
to Hand of the Earthmother, so Seismic Wave costs 38).

- **Geode Barrage's hit rolls.** The Barrage rolls hit, then each stone rolls again. The server may
  roll only one of these.
- **Overlapping casts.** Recasting Geode Barrage or Earthquake while the last one still ticks
  replaces it, and the old one's remaining ticks are lost.

## Not modeled yet

- **Earthshaping** (680441) isn't Grovekeeper's. Its level 10 passive (92149) belongs to
  Geomancy (spec 95).
- **Heals and movement:** Seismic Wave's heal, Primal Rush's rush, and Therazane's Rage's
  INTERRUPT_REGEN aura (94).
- **Every talent's status** is in `sim/primalist/coverage.go`: played, no damage, or
  not yet. `TestEveryTalentHasAStatus` fails for a talent in a test character's link that isn't
  listed there.
