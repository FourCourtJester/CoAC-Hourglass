# Importing a Masterwork build

Hourglass imports a character from the Masterwork Gear Planner's share link and sends stat weights back
in the same format. This document defines that import: what the link holds, how Hourglass reads each
part, and what the sim must gain to use it. Most of what the link carries has no equivalent in
wowsims, because Conquest of AzerothCore (CoAC) replaces the classes, talents and level of 3.3.5.

Source of truth: Masterwork's `parseBuild` and `serializeBuild` (`src/planner/build.ts`) and the
helpers it calls. Hourglass must read links exactly as Masterwork does. If the two disagree,
Masterwork is right and this document is updated.

## The link

A share link is a query string, after `#/?` in the planner's address. Primal Ekawa, a Draenei
Grovekeeper (the pilot's character, 2026-12-05):

```
n=Primal%20Ekawa&c=31&r=11&s=58
&g=1519807.1388557.1154734-15272.1519802+31153.1154707-15272+20025.1519808+20010.292333+20012.220805.1154764-15272.261198+20023.1544935.298385.18467.1388591.248442+20034.248442+23799.241662+992452
&t=6235-1_6238-1_6240-1_6242-1_6246-1_6262-1_6289-1_6298-2_6305-1_6509-2_6590-2_6654-1_7105-1_7107-1_7108-1_7322-1_7323-1_7326-1_7327-1_7334-1_7335-1_7796-1_7843-2_7844-2_9687-1_11184-1_11243-1_12208-1_12360-1_12567-1_29230-1_29233-1_29252-1_29350-1_29362-1_29383-1_30254-1_30346-2_30628-2_30785-1_30949-1_30966-1_30967-1_31209-1_29233d-1
```

(Line breaks added; the link is one line.) Here:

- `g`: the third slot, `1154734-15272`, is Black Dragonscale Shoulders of Critical Might (roll 15272).
  The fourth, `1519802+31153`, is Timbermaw Fur Cloak with Draconic Might (enchant spell 31153).
  That enchant and the ranged weapon's Radley's Scope (992452) left the data in 2026-12-25+3, as
  nothing in the game gives their recipes. The link still loads; the two just don't count, and the
  site says so.
  Hedgecutter is in both hands, with Crusader and Strength.
- `t`: 44 talents. They spend all 26 class tree points and all 25 spec tree points, and break no
  rule. They include Grovekeeper's Presence (11243), the level 20 track pick. Earthmother's Precision
  (29233) is learned, and its debuff is switched on (`29233d-1`, dropped). The signature (Stone Grip)
  and the spec passive (Grove Training) aren't in the link; the import adds them.
- No `k` (consumables) and no `w` (weights).

| Key | Holds | Format | Hourglass |
|---|---|---|---|
| `n` | Character name | Text, at most 24 characters | Label in results only |
| `c` | Class | CoAC class ID (12 to 32; Primalist is 31) | Picks the class |
| `r` | Race | The game's race ID (see Races) | Picks the race and its racials |
| `s` | Spec | CoAC spec ID (Grovekeeper is 58) | Picks the spec and its rotation |
| `g` | Gear, rolls and enchants | See Gear | Equipment |
| `t` | Class talents, spec talents, support track, conditionals, debuffs, class buffs | See Talents | Talents and class buffs; conditionals and debuffs dropped |
| `k` | Consumables | See Consumables | Consumables |
| `w` | Stat weights | `code` + number, joined by `_` | Ignored: Hourglass works out its own and writes them on return |
| `x` | Rolls with no ID, by name | Legacy | Not supported: only the latest Masterwork data has roll IDs |
| `v` | Data version | Masterwork's `dataVersion`, last in the link (written since Masterwork `ef6963f`, on its branch `claude/focused-gates-6yll1d` as of 2026-12-05); a link may shorten it | Warns when it isn't the data Hourglass loaded |

**Opening Hourglass with a link.** Masterwork's "Sim this build" button opens the spec's page with
the share link URI-encoded in the query: `<spec>/?masterwork=<link>` (the query, as Hourglass
keeps its own settings in the hash). Every CoA spec has a page; its path is the spec's name,
lowercased, with each run of other characters turned into `-` and accents dropped
(`grovekeeper/`, `moon-guard/`). The site root takes the same query, `?masterwork=<link>`, and
sends it on to the page for the link's spec (`s`), so one URL works for every spec. On load the page reads it after the saved settings and any
hash, puts it on the Character tab as if pasted, and takes it out of the address, so that a reload
keeps whatever character the player loads next (`takeMasterworkLink`, `coac_character_tab.ts`).

Links from before 2026-12-04 (no `g`, one parameter per slot, `e` for enchants, `:` and `,`
separators) are dropped by Masterwork in the release after the short links. Hourglass does not read
them.

### Gear (`g`)

Slots in this fixed order, split by `.`, trailing empties dropped:

```
head . neck . shoulder . back . chest . wrist . hands . waist . legs . feet .
finger1 . finger2 . trinket1 . trinket2 . mainHand . offHand . ranged
```

Each slot is `item-roll+enchant`, with `-roll` and `+enchant` left out when there are none:

- `item`: the game's item ID.
- `roll`: the game's random property ID ("of the Tiger"). Its stats are in Masterwork's
  `randomEnchants`.
- `enchant`: the **spell ID** of the enchant (Masterwork's `enchants[].id`), not the
  SpellItemEnchantment ID wowsims uses. A `+` may arrive as a space; read it back as `+`.
- Shirt and tabard are not in the link. Gems are not either: no CoAC item in the current data has a
  socket.

### Talents (`t`)

One map of key to value, written `key-value` joined by `_`. The link does not say which tree a talent
is in: Hourglass sorts the entries using the class's `talents` in Masterwork's data.

| Key | Value | Meaning |
|---|---|---|
| `<id>` | Rank, 1 to 5 | A talent learned at that rank |
| `<id>b` | 1 | A conditional is on. Dropped (see Conditionals) |
| `<id>d` | 1 | The talent's debuff is kept up on the target. Dropped (see Conditionals) |
| `<spell>s` | 1 | A class stance or buff is on, by its first rank's spell. A pre-buff (see Class buffs) |

Each `<id>` falls into one of these groups, by its talent record:

| Group | How to tell | Rules (as Masterwork and the server apply them) |
|---|---|---|
| Class tree | No `spec`, no `choiceGroup` | Unlocks once the points spent in the tree on talents that unlock sooner reach its `unlock`. `talentPoints.class` points (26 at 60). |
| Spec tree | `spec` is the build's spec, no `choiceGroup` | Same unlock rule. `talentPoints.spec` points (25 at 60). |
| Signature | `signature` lists the spec | Always learned at rank 1 at least, free, even when absent from the link. |
| Granted | `automatic` | Learned for free once all its `requires` are learned. Never in the link. |
| Support track | `choiceGroup` set | One option per tier (a tier is one `choiceGroup`, ordered by `level`). If a link picks two, the first counts. |

Grovekeeper's support track, for reference:

| Level | Tier | Options |
|---|---|---|
| 20 | 127887 | Grovekeeper's Presence, Vitality Surge |
| 30 | 735421 | Infused With Power, Protector's Hand |
| 40 | 856162 | Douse, Flourishing Growth |
| 50 | 856163 | Neptulon's Wrath, Primal Awakening |

A tier whose options are all cast buffs is shown with the conditionals in Masterwork, not in the
track. Switching one of those on is what picks it, and Masterwork writes both keys: `<id>-1` (the
pick) and `<id>b-1` (the buff on). Hourglass reads the `<id>` key like any pick; a `b` key alone
picks nothing, in Masterwork as in Hourglass. None of Grovekeeper's tiers is buff-only (Douse has no
stat effects, so tier 856162 is a normal choice).

If a link picks two options of one tier, the option that comes first in the data counts, whatever
order the link lists them in.

A link that breaks the tree rules still opens in Masterwork. Hourglass imports it the same way and
lists what it breaks.

### Conditionals (`<id>b`) and debuffs (`<id>d`): dropped

In Masterwork these switch static stats on: count this buff in the totals, assume this debuff is up.
A sim plays the fight out instead, so Hourglass drops both:

- A learned cast buff (Primal Awakening, Ancient of War) is something the rotation may use; the sim
  casts it and works out the uptime.
- A proc buff is modeled as a proc.
- A form bonus (Golem Form) counts while the rotation is in the form.
- A learned debuff talent (Earthmother's Precision, +3% spell hit) counts while the rotation keeps
  the debuff up.

Every `b` and `d` key is ignored. A track pick switched on as a buff still arrives as its `<id>` key
(see Talents).

### Class buffs (`<spell>s`): pre-buffs

The class's stances and long self buffs (Primal Instinct, Earthen Endurance, the Boons) are the
class's `buffs` in Masterwork's data, shown with its conditionals. The player casts them before the
pull and keeps them up, so the sim never casts them: it applies those the link switches on before
the fight starts, as Masterwork counts them.

- **One per group.** A buff lists the exclusive `groups` it's in (the Boons share one). Of the buffs
  switched on that share a group, only the first in the data counts (Masterwork's
  `activeClassBuffs`), whatever order the link lists them in.
- **Boosts.** A buff's `boosts` are talents that make it stronger while learned: so many points or
  percent more of its effects at each rank. The boosts on all its effects come first, then those on
  one; each step adds the points, then the percentages, and rounds toward zero (Masterwork's
  `boostedBuffEffects`). Bountiful Boons at rank 2 makes Primal Instinct's 232 attack power 278.
- **The sheet** counts the buff's effects under `Conditional`, as Masterwork does, but not an effect
  Masterwork marks unmodelled.
- **The sim** builds the stats the same way, and also reads the buff spell's own auras that
  Masterwork's effects don't list, with the boosts on all effects: a cost cut (MOD_POWER_COST_SCHOOL_PCT,
  Boon of the Hawk's 10%, which adds to Environmentalist's 5% as the server sums them), damage done
  (MOD_DAMAGE_PERCENT_DONE) and Rage from damage (MOD_RAGE_FROM_DAMAGE_DEALT, Boon of the Bear's).
  Haste percentages multiply, one source at a time, in the sim and the sheet, as in game and in
  Masterwork (`9debdfb`); a slow of x% divides by 1 + x%.

The import keeps them in `CoacPlayer.class_buffs`, by first rank's spell.

### Consumables (`k`)

Item IDs in this fixed order, split by `.`, trailing empties dropped:

```
flask . battle . guardian . food . mainHand . offHand
```

`mainHand` and `offHand` are weapon oils or stones. A flask replaces both elixirs; if a link has
both, the flask wins. Stacking follows the server's `spell_group` (1 battle, 2 guardian, 1001 Well
Fed). Effects are in Masterwork's `consumables`.

### Stat weights (`w`), the return trip

Hourglass sends weights back as a Masterwork link: the imported link, character for character, with
only `w=` replaced (added if the link had none). It is not rebuilt from what the sim read, so
everything the sim drops (conditionals, debuff switches, rolls by name, keys Hourglass doesn't know,
such as ones Masterwork adds later) comes back as it was. Codes are Masterwork's `WEIGHT_CODES`
(`src/planner/statLines.ts`), which never change:

```
str agi sta int spi dps mhd ohd rgd ap rap exp arp sp spp hit crit has pve pvp res
hp mp arm hpr mpr def dod par blk bv rho rfi rna rfr rsh rar
```

`mhd`, `ohd` and `rgd` are new: Hourglass proposed them on 2026-12-08 (see "Changes Masterwork
needs", item 7).

Only codes in that table are written, in its order, each to 3 significant digits
(`str2.35_hit1.5_crit0.00123`); weights that round to zero are left out, and with none left `w=` is
taken out. A link without `w=` gets it where Masterwork writes it, before `t`, `k` and `x`. A second
`w=` is taken out (Masterwork reads the first).

Units: Masterwork multiplies a weight by the stat's points on the item (`itemScore`), so a weight is
per point of rating, not per percent. Some codes cover several item stats at once, so the sim gives
one value for the group:

- `hit` covers hit rating and melee, ranged and spell hit rating; `crit` and `has` likewise.
  For a spec that both fights and casts, like Grovekeeper, the weight is the combined value.
- `sp` covers spell power and spell damage. Healing power (`spellHealing`) has no code; only 5
  items carry it.
- Weapon DPS has a weight per slot, per point of the weapon's own DPS (its tooltip's damage per
  second): `mhd` for the main hand (a two-hander too), `ohd` for the off hand, `rgd` for the ranged
  slot (bow, gun, crossbow, thrown, wand). A point is worth more on the main hand: the off hand's
  white hits do half damage, and most strikes use the main hand. For Ekawa, 2.93 DPS on the main hand
  and 1.04 on the off hand; her bow weighs 0, as she never shoots it. `dps`, one weight for any
  weapon, isn't written.
- `pve` is almost always zero: PvE Power is capped at 495, which a geared character passes easily,
  and more so with each new tier. It's in the weights for completeness; at zero it's left out.

### How the weights are measured

`coac.Weights` (sim/coac/weights.go), the site's Weights tab, measures each weight the way the core
measures stat weights: a baseline sim, then one with 20 points of the line's item stat added and one
with 20 taken away (200 for armor and mana, 5 DPS on the slot's weapon for weapon DPS), each with half the run's iterations, the same seed and
test-level RNG, so each iteration's difference from the baseline is the stat's alone. The weight is
the mean difference per point over both sides; its error is the standard error of that mean. A weight
is what more of the stat is worth, so:
- A stat the character has less than 20 of (a weapon with less than 5 DPS) is measured with the step
  added only: she can't drop below none, and negative spell penetration, say, would put back a
  resistance already beaten.
- A stat whose step added gives the baseline back exactly (capped, as PvE Power at 495, or nothing
  the character uses) is worth 0, whatever taking the step away would cost.

It measures the lines that can add damage (`DamageWeights`): every measured line but stamina,
resilience, PvP power, health, armor, health regen, the avoidance and block lines and the
resistances. Those go back as zero, so they're left out of `w=`. A weapon slot with no weapon in it
(an off hand with a two-hander, a shield or a held item) isn't measured either. The point added is
the line's `Measure` stat (`WeightLine.Delta`); for a weapon slot, the sim's bonus DPS for that slot
(`WeightLine.WeaponSlot`), which it adds to the weapon's damage over its speed.

## Races

The link uses the game's race IDs. wowsims numbers its `Race` enum differently, so Hourglass keys
races by the game's IDs and drops the wowsims enum.

| Game ID | Race | wowsims `Race` |
|---|---|---|
| 1 | Human | 5 |
| 2 | Orc | 7 |
| 3 | Dwarf | 3 |
| 4 | Night Elf | 6 |
| 5 | Undead | 10 |
| 6 | Tauren | 8 |
| 7 | Gnome | 4 |
| 8 | Troll | 9 |
| 10 | Blood Elf | 1 |
| 11 | Draenei | 2 |

## The data the import needs

The link holds IDs only. Reading it needs the data Masterwork built the link from: Spellbook's
`data/items.json` (the `coac-spellbook` submodule, at a pinned tag), which Masterwork reads too:

- `characters.classes`: specs, talents (ranks, spell IDs, effects, tree rules), base stats (CoAC's
  level-60 ones) and the class's adjustment to each race's stats (`raceStats`), rating
  conversions at level 60, crit per point, regen, proficiencies.
- `characters.races`: racials.
- `items`, `randomEnchants`, `enchants`, `consumables`, `itemSets`.

Hourglass carries its own cut of that file (`sim/coac/webdata`, see Updating the data). Talent and
item IDs only line up if both sites read the same data, so the link says which data it was made
with (`v`).

## What wowsims has today, and the gaps

| Part | wowsims 3.3.5 today | Gap |
|---|---|---|
| Class, spec | `Class` enum of the 10 standard classes; one `oneof spec` message per spec | 21 CoAC classes and their specs. Key by CoAC ID, not by an enum per spec. |
| Race | Own `Race` enum, standard racials in Go | Game race IDs; CoAC's racials from the data |
| Level | `CharacterLevel = 80`, level 80 rating conversions, level 83 boss | Level 60. Per-class rating conversions from the data. CoAC hit caps: 17% spell, 9% melee (28% dual wield). |
| Items | Built-in database of wrath items; `ItemSpec` is `id`, `enchant`, `gems` | CoAC items from the data, passed at run time; a `roll` field for random properties; no gems |
| Item stats | wowsims `Stat` list | Add PvE Power (0.05% damage done per point, capped at 495 for +24.75%), PvP Power, separate spell damage and healing, and separate melee/ranged/spell hit, crit and haste ratings |
| Item procs and on-use | Hand-written per item in Go | Not in Masterwork's data yet. Needs each item's spell IDs and trigger type. |
| Enchants | Keyed by SpellItemEnchantment ID | Keyed by the enchant's spell ID; proc enchants need their proc spell |
| Talents | Wowhead string per tree position (`talents_string`) | Talent ID and rank map; class tree, spec tree, signature, granted, support track |
| Consumables | `Consumes` enums of wrath flasks, elixirs and food | Item IDs; effects from the data; `spell_group` stacking |
| Weights out | Stat weights and a Pawn export | Masterwork `w=` codes, in Masterwork's units |

## The import in the sim

Built on 2026-12-05 in `sim/coac` (Go, so the WebAssembly sim and `go test` both have it):

- `ParseLink` reads a link (the page's address or its query string) as `parseBuild` does.
- `Link.Player` reads it against Masterwork's data (`LoadData`, the `characters` part of
  `items.json`): it checks the class, spec and race, resolves every talent the character has, applies
  the flask rule, and returns a `CoacPlayer`, the tree rules the build breaks, and whether the link's
  `v=` names other data than the data loaded.
- `ReplaceWeights` writes the return link.
- `talents.go` ports Masterwork's tree rules (`learnedRanks`, `trackTalents`, `activeTalents` and the
  checks behind `problems`). The planner's editing rules (adding or giving back a rank) aren't ported:
  Hourglass only reads builds.
- The tests port Masterwork's `build.test.ts`, `talents.test.ts`, `talentTree.test.ts` and
  `consumables.test.ts` (the link and rule parts), and check the Grovekeeper with the real Primalist
  data (`sim/coac/testdata/primalist.json`, from Masterwork 11d210d).

Where Hourglass reads a link differently from Masterwork, on purpose:

- Rolls stay as the game's IDs (Masterwork turns them into suffix names); the item data checks them.
- An enchant on an empty slot is dropped: it does nothing in a sim.
- Junk Masterwork's JavaScript happens to read (`0x10`, ` 5`, broken `%` escapes) is left out.

The player message, `proto/coac.proto`. It takes the place of `race`, `class`, `equipment`,
`consumes`, `talents_string` and the per-spec `oneof` for CoAC characters:

```proto
message CoacPlayer {
  string name = 1;
  int32 class_id = 2;          // CoAC class ID (c)
  int32 spec_id = 3;           // CoAC spec ID (s)
  int32 race_id = 4;           // the game's race ID (r)
  string data_version = 5;     // Masterwork dataVersion the IDs come from

  repeated CoacItem gear = 6;  // the 17 slots, in Masterwork's GEAR_SLOTS order; id 0 for empty

  // Talent ID -> rank of every talent the character has: bought in the class and spec trees, the
  // spec's signature, those granted, and the pick in each tier of the support track. Conditionals
  // (<id>b) and debuffs (<id>d) are dropped.
  map<int32, int32> talents = 7;

  repeated int32 consumables = 8;    // item IDs, in Masterwork's consumable slot order; 0 for empty

  // The class stances and buffs switched on (<spell>s), one per exclusive group, by their first
  // rank's spell: applied before the fight as pre-buffs.
  repeated int32 class_buffs = 10;
}

message CoacItem {
  int32 id = 1;
  int32 roll = 2;     // random property ID, 0 for none
  int32 enchant = 3;  // enchant spell ID, 0 for none
}
```

`talents` holds what the character has, not what the link lists: the signature and granted talents
are worked out from the class data with Masterwork's rules, so a link reads the same in both.

## Changes Masterwork needs

Requested on 2026-12-05. Items 1 to 3 and the spell export are on Masterwork's branch
`claude/focused-gates-6yll1d` (`0d3ad4b`), not yet on `main`.

1. Done: the data version in the link (`v=`).
2. Done: each item's spells and their triggers (on use, on equip, chance on hit), with proc rates
   (`spells[].proc`, and `procs` for equip spells that proc).
3. Done: each enchant's proc spells and their rates (`enchants[].procs`).
4. Done (`9d362c6`): a "Sim this build" button that opens Hourglass with the build's link in
   `?masterwork=`, which Hourglass reads on load.
5. Done: the spell export, `public/data/spells.json` (`docs/spell-export.md`), with the base
   abilities, their ranks by level, the custom resources, the server tables and rotation rules.
6. Done (`9debdfb`): haste multiplies, as the server works it out (`Unit::ApplyCastTimePercentMod`
   and `ApplyAttackTimePercentMod`, for each aura and for the rating), slows dividing. Hourglass's
   sheet does the same; with Boon of the Hawk on the test link both show 20.24% spell haste.
7. Requested 2026-12-08: weapon DPS weights per slot. Three new weight lines and codes, after
   `weaponDps` in `WEIGHT_CODES`: `mainHandDps` (`mhd`), `offHandDps` (`ohd`), `rangedDps` (`rgd`).
   Each scores the DPS of the weapon in its slot (a two-hander in the main hand), so `itemScore`
   needs the slot the item is scored for: a one-hander scores by `mhd` in the main hand picker and by
   `ohd` in the off hand's. `weaponDps` stays (a code never changes) for a weight typed by hand; when
   a slot has no weight of its own, `weaponDps` scores it, as it does any weapon today.

## Item stats in the sim

`sim/coac/stats.go` maps each of Masterwork's item stats to the sim's stats, and lists those it
leaves out and why:

- `hitRating`, `critRating` and `hasteRating` count for melee and spells both, as on the server. The
  melee and spell forms count for theirs only.
- `attackPower` counts for melee and ranged attack power, `spellDamage` as spell power.
- Left out: ranged-only ratings (the sim's ranged attacks use the melee stats), healing power,
  health regeneration, PvP Power and the avoidance ratings (no incoming damage is modeled).
- A stat Masterwork adds later is an error, not dropped without a word.

Each weight is measured by a point of one item stat (`WeightLines`): the general rating for `hit`,
`crit` and `has`, so their weights are what a point of hit, crit or haste rating on an item is worth.
`pvp`, `hpr` and `rho` (holy resistance) aren't measured: they do nothing in a raid boss fight, so
they stay out of the link. Weapon DPS is measured per slot, by adding damage to that slot's weapon.

## The character sheet

`sim/coac/gear.go` and `sheet.go` work out a link's character as the game's character sheet shows it,
out of combat and unbuffed, the way Masterwork's `statTotals` (src/planner/totals.ts) does, which
follows the server's StatSystem.cpp. `Data.Character(link, spells)` does it all:

1. **Gear** (`Data.Equip`). Each slot's item, its roll and its enchant are looked up in items.json.
   What isn't found or doesn't fit is left out and listed (`GearProblem`): an unknown item, a roll the
   item can't have, an item that rolls with no roll given, an unknown enchant (225080), an enchant
   for another slot. Random suffixes (stats scaled by the item) aren't read yet; CoAC's data has
   none.
2. **What the gear adds** (`Data.Gear`): items' stats, armor and resistances; each roll's
   enchantments (Ekawa's "of Critical Might", 15272: +5 Strength, +4 crit rating); enchants' stats;
   and set bonuses. Set pieces are counted by the item's own set ID, as the server does. A set bonus
   or an item's equip spell whose effects are all stats (`EquipSpellStats`: MOD_STAT, MOD_RATING,
   attack power, resistances, spell power for all schools...) counts as stats. Anything else is left
   for the sim to play (`GearTotals.Spells`): procs, uses, Crusader.
3. **Talents and racials** (`TalentEffects`, `RacialEffects`): the effects Masterwork records for
   each learned rank and each racial, those always on. Cast buffs, procs, forms, debuffs and
   conditionals don't show on the sheet and aren't counted. The class buffs switched on
   (`ClassBuffEffects`) are, with their boosts, under `Conditional`.
4. **The sheet** (`ComputeSheet`): primary stats ((base + race + the class's adjustment for the
   race, at least 0, + gear) × base percentages + points,
   × percentages), health and mana (Stamina 10 a point and Intellect 15 a point past the first 20),
   armor (+2 per Agility), attack power by the class or the class it follows (Primalist: druid out
   of form, Strength × 2 - 20), crit from Agility and Intellect by the class's curves, ratings over
   the class's rating per 1%, haste rating and haste bonuses multiplied, expertise in whole points,
   mana regeneration, PvE Power capped at 495.

Beyond Masterwork's totals: set bonuses and all-stat equip spells are counted, and hit, spell crit,
haste, expertise and armor penetration come out as percentages. Dodge, parry and block are left
out.

Primal Ekawa (the test link, `TestEkawaSheet`):

| | |
|---|---|
| Strength / Agility / Stamina / Intellect / Spirit | 302 / 115 / 260 / 99 / 68 |
| Health / Mana | 6606 / 3029 |
| Armor | 3416 |
| Attack power / ranged | 805 / 326 |
| Melee crit | 23.36% (9.21 base and Agility, 11.14 from 156 rating, 3 Keen Senses) |
| Melee hit | 13.7% (5.7 from 57 rating, 6 Ancient Power, 1 Grovekeeper's Presence, 1 Heroic Presence) |
| Spell hit / crit | 15.13% / 16.89% |
| Haste, melee / spell | 6.21% / 5.47% |
| Expertise | 24 (60 rating) |
| Armor penetration | 1.31% (5 rating) |
| Mana per 5 sec, out of casting / casting | 33.9 / 6 |
| PvE Power | 495 (the cap) |

The fixtures are cut from Masterwork's data by `tools/coac_fixtures.py`, Grovekeeper's spells
(`grovekeeper_spells.json`) included. `primalist_server.json` is read from the server source by
`tools/coac_server_tables.py` instead, to check the export against.

## The character in the sim

A Grovekeeper player carries the imported character on `Player.coac`. The sim reads it against the
Masterwork data set with `coac.UseData` (`sim/coac/simstats.go`) and builds it from that data, not
from the WotLK tables:

1. **Gear** (`Data.SimGear`, `sim/coac/simgear.go`): each item goes straight into the character's
   `core.Equipment`, with its roll and its stat-only equip spells folded into its stats, and its
   enchant. It never goes through the sim's item database: that is keyed by item ID, and a CoAC
   item's stats depend on its roll. Item types, armor, weapon types, hands and damage come from the
   item's inventory type, class and subclass. Set bonuses that are only stats are added to the
   character; everything else (procs, uses, Crusader) is listed for the sim to play.
2. **Base stats and conversions** (`Character.ApplyBase`, in the class's constructor): the class's
   and race's base stats (with the class's adjustment for the race), health and mana; attack power and ranged attack power by the class's
   formulas; crit from Agility and Intellect by the class's curves; Spirit regeneration by the
   class's coefficient (`Unit.SpiritRegenCoefficient`). `Character.CoacClass` turns off what the
   WotLK tables would add instead: the WotLK racials, Draenei's party Heroic Presence and the WotLK
   Intellect-to-spell-crit rate.
3. **Talents and racials** (`Character.ApplyEffects`, in `ApplyTalents`): points as stats or
   ratings, percentages as stat multipliers (of the base and the gear only, for a base percentage),
   shares of one stat as stat dependencies, haste bonuses as speed multipliers. The effects it can't
   model are kept on the agent (`Primalist.Unmodeled`); Ekawa has none.

`sim/primalist` is the class and its four specs: mana and Rage both, and dual
wield auto attacks. `TestEkawaMatchesTheSheet` builds Ekawa in the sim and checks every stat in the
table above. They match, except that the sim keeps the fractions the server truncates from each
primary stat: Strength 302.5, so attack power 806 rather than 805. With auto attacks alone, Ekawa does about 98 DPS against the test boss and gains about 3.5
Rage a swing.

The gear's procs (`ApplyGearProcs`, `sim/coac/simprocs.go`, in the agent's `Initialize`). No item
is coded by hand: each proc is read from the data.

- **Chance on hit.** A weapon's chance on hit, its own or its enchant's, is rolled on its own hand's
  hits; another item's on every melee or ranged hit. The rate is the one Masterwork exports: procs
  per minute, a flat chance, or the server's normalized weapon chance. An item spell with no rate
  rolls its spell's chance, and 100 or more means the weapon chance. Strikes a proc makes don't
  proc again (the server casts them triggered).
- **Equip procs.** An equip spell whose effects are PROC_TRIGGER_SPELL or
  PROC_TRIGGER_SPELL_WITH_VALUE auras fires on the damage events its spell_proc row takes
  (`ProcRule`), with that row's chance or procs per minute, and its cooldown. A row's blanks take
  the spell's own values, as `SpellMgr::LoadSpellProcs` does. A WITH_VALUE aura's value is the cast
  spell's first effect: Witching Hourglass gives 105 haste rating (86 at 60 on the normal one) for
  10 seconds, at most every 45 seconds, on a magic-class spell's hit. Triggered hits roll it only
  when its row has PROC_ATTR_TRIGGERED_CAN_PROC or its aura has SPELL_ATTR3_CAN_PROC_FROM_PROCS
  (`Aura::IsProcTriggeredOnEvent`). The server takes that attribute off a list of Worldforged
  auras (Ancient Whetstone among them) but leaves it on Spark of Infernus, Dive's Manual and
  Stormwitch Staff, so triggered hits roll those three (live-2026-12-19.2).

What a proc casts decides how it is played (`ProcKind`):

| Kind | What it is | Example |
|---|---|---|
| damage | School damage, health leech, weapon damage (flat, normalized or a percent), or a damage over time | Fiery War Axe's Fireball |
| stats | A stat buff on the character, at the character's level (`Spell.ValueAt`) | Crusader's Holy Strength: 100 Strength at 60 |
| proc, periodic | An aura on the character that procs or ticks a spell | |
| extra attacks | Main hand swings; an extra attack can't give another | Hand of Justice |
| armor | Armor off the target, flat (AuraModResistance) or a percent (CoA's ignore-armor aura, 338), stacking to the spell's stacks | Annihilator's Puncture Armor |

A stun, root, slow, fear or silence beside a strike is left out, and the strike is played. Over the
web data, `TestEveryGearProc` plays about 250 damage procs, 65 stat buffs, 9 armor debuffs, 5 extra
attacks and 7 auras. A spell that hits with "weapon damage" and isn't a ranged weapon spell (by the
server's `IsRangedWeaponSpell`) strikes with the main hand, as Inferno Gavel's thrown hammer does;
with no weapon it strikes unarmed, for 1 to 2 damage plus attack power.

Not played, and so listed in `UnmodeledGear`:

- Heals, mana, absorbs, summons and pet buffs.
- A proc that only slows, stuns or debuffs the target's attack (Howling Blade, Curse of Stalvan).
- A proc on damage the wearer takes, such as a shield's: nothing hits the character in the sim.
- An equip proc with no proc flags anywhere (Holy Gauntlets, Ancient Whetstone): the server never
  fires those.
- Equip auras that aren't procs: speed, skill and other passive auras.
- For Ekawa: the neck's slow (312827, nothing against a boss) and Crusader's "QA aura" (968895, a
  dummy aura).

An armor debuff with no damage part goes on without a hit roll.

Still to come: the abilities (once Masterwork exports them), consumables, and where the
sim gets the data outside tests: embedded in the binary, or sent with the request.

## Rotations for any spec

`coac.RotationUnit` (`sim/coac/rotation.go`) builds a spec's default rotation from the data alone.
It follows the server's rotation rules (`server.rotationRules`, from `CoARotationData.h`) in order,
with each rule's condition as an APL value, the same way the server's `ChooseSpell` does
(`CoARotationAssist.cpp`):

- **Rank:** each rule casts the character's best learned rank of the spell by that name.
- **Spells talents teach or swap:** the learned spells include the server's two generic tables, which
  Masterwork exports in `spells.json`:
  - `server.taughtAbilities` (`AscensionTaughtAbilityData.h`, 24 rows): a spell a spec learns while
    it knows another, from a level on. For example, a Mechanics Tinker learns Build: Mechsuit.
  - `server.talentReplacements` (`AscensionTalentReplacementData.h`, 29 rows): a talent that puts
    its own spell, ranked by level, in place of a class spell. For example, Warbringer replaces
    Flames of Xoroth. `Character.CastReplacements` follows the server's
    `SynchronizeTalentReplacements`. A rule naming either spell casts the replacement. Rows whose
    parent is an aura on the player (the Runemaster's runes, the Stalker's Trap Launcher) hold
    only while the aura is up, so the rotation leaves them out.
- **Spells that tick:** a spell with periodic damage or healing waits until its own copy is off
  the target.
- **Fallback:** when no rule casts, the rotation falls back to the highest level learned spell with
  a cooldown of 15 sec or less and no area. It leaves out any spell a rule already tries with the
  same condition.

`Build` reports the rules it left out, and why:

- **Not learned:** the character doesn't have the spell.
- **No sim spell:** the spec's code hasn't built the spell yet.
- **The `.rotation` command doesn't cast it:** this applies to the assist rotation only.
- **Its condition never holds:** for example, a self-heal below a health threshold.

Two rotations come out of it:

- **Default rotation:** every rule. It starts with Autocast Other Cooldowns for the gear's uses.
- **Assist rotation:** what the server's `.rotation` command casts. These are the spells
  `SpellData.AssistCasts` (`sim/coac/assist.go`) passes. That function ports the command's
  `Allowed`: a spell must deal damage, not be positive, and take an enemy unit as its explicit
  target. It can't be passive, auto-repeat, a charge or other manual effect, or aimed at a place or
  object. A spell's positivity follows the server's: `spell_custom_attr` (`server.customAttributes`)
  is ORed in, then each effect that isn't positive marks the spell negative, unless the table marks
  it positive. Envenom deals damage, but the table marks it positive, so the assist rotation leaves
  it out.

A spec's code only registers its spells. The Primalist's `DefaultRotation` and `AssistRotation`
come from this builder, and Grovekeeper's matches the hand-built list it replaced, condition for
condition.

The server does a few things the data doesn't carry, so the port can't follow them:

- `SpellMgr`'s hardcoded spell corrections aren't exported. They're C++ (`ApplySpellFix` blocks in
  `SpellInfoCorrections.cpp`, and flags `LoadSpellInfoCustomAttributes` sets), not a table. About
  ten touch CoA spells.
- Some classes' scripts swap or teach spells in their own code, outside the two tables: the
  Templar, Bloodmage, Pyromancer and Venomancer. Their rules for those spells don't resolve until
  each class's sim code adds them.

None of these changes a Grovekeeper rule today. They're worth asking Masterwork for if a spec's
assist rotation stops matching the game.

### Coverage

`docs/rotation-coverage.md` lists every spec's rules against the web data. Each spec is read with
every talent of its trees, and with every talent replacement, including those that need an aura. It
gives each rule's spell, whether the assist rotation casts it, and whether it ticks. The test
`TestRotationCoverage` fails when the data changes the report; to rewrite it, run:

```bash
go test ./sim/coac/webdata -run TestRotationCoverage -update
```

Then read the diff. On the server's data of 2026-12-06, 1,564 of the 1,571 rules resolve. The seven
that don't:

- Ballad of the Conqueror (Guardian): the server lists it among its unresolved trainer spells.
- Divine Fury (Templar), Crimson Maw (Bloodmage), Echo of Nozdormu ×3 (Pyromancer) and Widow's
  Kiss (Venomancer): their class scripts handle these.

## Updating the data

The sim carries one cut of Spellbook's data for every class, so a link of any class reads the same
IDs. The data is the `coac-spellbook` submodule, pinned to one of Spellbook's data tags. To move it
to a new tag (`data-<dataVersion>`), from the repository's root:

```bash
git submodule update --init coac-spellbook
```

```bash
git -C coac-spellbook fetch --tags && git -C coac-spellbook checkout data-<dataVersion>
```

```bash
python3 tools/coac_webdata.py
```

```bash
python3 tools/coac_fixtures.py "$(cat sim/coac/testdata/ekawa.link)"
```

Both read the submodule unless `--spellbook <checkout>` names another. Commit the submodule's
new pin with what the tools wrote.

The first writes `sim/coac/webdata` (every class, race, item, enchant and item set; every class's
spells, talents, server rows and rotation rules; the gear's spells; all they trigger) and the site's
spell names and icons (`web/public/data`). The second cuts the tests' fixtures from the same data.
The cut keeps the data's `dataVersion` and `release`. `release` is the live server tag's date
and a build count (`2026-12-05.2+2`); Spellbook's `data/manifest.json` names the server build it came
from (`source.serverTag`, `source.serverCommit`), as its `docs/updating-data.md` explains.

`--server <server checkout>` reads `server.rotationRules`, `server.talentReplacements` and
`server.taughtAbilities` from the server's source, for a `spells.json` older than release
`2026-12-05.2+2` that lacks them. The rotation rules then need Spellbook's npm packages (`npm ci`
in the checkout). Then run
the tests; a failing one names
what changed, and `docs/rotation-coverage.md` shows which rules it moved.

## Open questions

1. Settled: the in-game addon writes a Masterwork link (`src=addon`, with the class token and race
   name), which Masterwork and Hourglass both read.
