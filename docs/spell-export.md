# Spell export for Hourglass

What Hourglass needs from Masterwork's data update to simulate CoAC's spells. Masterwork already
extracts the client's DBC files from the MPQs (`scripts/dbc/`) and reads `Spell.dbc`,
`SpellDuration.dbc`, `SpellRadius.dbc` and `SpellRange.dbc` (`scripts/extract/clientData.ts`). This
export writes what it reads into a generated file, as `items.json` is: derived data is committed,
the DBC files never are.

## Why the client

CoAC's own spells (the 8xxxxx IDs: every Primalist ability and talent) exist only in the client's
Spell.dbc. The server's `spell_dbc` table has none of them. The server holds the rest of what
the sim needs about them: coefficients, proc rules and which ones run C++ scripts (see Server
tables).

## The file

`public/data/spells.json`, written by `npm run update` with the same `dataVersion` as `items.json`:

```json
{
  "schemaVersion": 1,
  "dataVersion": "ac842f3ea785ec6e",
  "spells": { "800145": { ... } },
  "server": { "bonus": [ ... ], "proc": [ ... ], "scripts": [ ... ], ... }
}
```

## Which spells

Start from these, and add every spell they lead to, recursively:

| Start from | Where |
|---|---|
| Every rank of every talent of every class (class tree, spec trees, signature, granted, support track) | CharacterAdvancement, as Masterwork reads it now |
| Racials | As Masterwork reads them now |
| Item spells (on use, on equip, chance on hit) | `item_template` `spellid_1..5` with `spelltrigger_1..5` |
| Enchant spells (combat proc, equip, use) | SpellItemEnchantment effect types 1, 3 and 7 |
| Consumable and item set spells | As Masterwork reads them now |

A spell leads to:

- `EffectTriggerSpell` of each effect (trigger spell effects, and the trigger auras 4, 23, 42, 226,
  227, 231).
- The spell an aura or effect names in `EffectMiscValue` where the effect type means a spell ID
  (learn spell 36, and the like).
- `casterAuraSpell`, `targetAuraSpell`, `excludeCasterAuraSpell`, `excludeTargetAuraSpell`.
- Any spell named in the server tables below for a spell already in the set (`spell_linked_spell`
  both ways, `spell_proc`).

Covering every class now, not only Primalist, keeps the export from changing shape when the sim adds
classes. If the file grows too large, split it by class later.

## Each spell

Every field of `SpellEntry` in the server's `src/server/shared/DataStores/DBCStructure.h`, under its
name there in camelCase. The three-per-spell effect fields (`Effect`, `EffectBasePoints`,
`EffectDieSides`, `EffectApplyAuraName`, `EffectAmplitude`, `EffectTriggerSpell`,
`EffectMiscValue`, `EffectSpellClassMask`, `EffectBonusMultiplier`, `EffectDamageMultiplier`, and
the rest) as arrays of 3. 96-bit masks (`SpellFamilyFlags`, `EffectSpellClassMask`) as arrays of
three 32-bit numbers. Strings in English only. Fields at zero may be left out.

Resolved alongside the raw indices, so the sim doesn't need the lookup DBCs:

| Field | From | Value |
|---|---|---|
| `castTime` | `CastingTimeIndex` → SpellCastTimes.dbc | `{ base, perLevel, min }` in ms |
| `duration` | `DurationIndex` → SpellDuration.dbc | `{ base, perLevel, max }` in ms (-1 for permanent) |
| `range` | `rangeIndex` → SpellRange.dbc | `{ minHostile, maxHostile, minFriend, maxFriend }` in yards |
| `radius` | `EffectRadiusIndex` → SpellRadius.dbc | per effect, in yards |
| `text` | Masterwork's tooltip renderer | The rendered tooltip, for the sim's UI |

## Server tables

Rows from the world database Masterwork builds, for the spells in the file (a spell ID that's
negative in a table means the same spell; keep the sign):

| Key | Table | What the sim uses it for |
|---|---|---|
| `bonus` | `spell_bonus_data` | Spell power and attack power coefficients |
| `proc` | `spell_proc` | Proc rules: chance, PPM, cooldown, which hits and spells trigger it |
| `procEvent` | `spell_proc_event` | Older proc rules, where `spell_proc` has none |
| `scripts` | `spell_script_names` | Which spells run C++ scripts. Hourglass reads those scripts in the server source. |
| `linked` | `spell_linked_spell` | Spells cast or applied together |
| `groups` | `spell_group`, `spell_group_stack_rules` | Which buffs stack |
| `overrides` | `spell_dbc` | Server rows that add to or replace client spells |

In the current world package there are 519 `spell_bonus_data` rows, 149 `spell_proc` rows and 776
`spell_script_names` rows for 8xxxxx spells, and no `spell_proc_event` or `spell_dbc` rows for them.

## Not in the export

The server also changes spells in C++ (`SpellInfoCorrections.cpp` and CoAC's own code under
`src/server`), and scripted spells do their work there. Those aren't data; Hourglass reads them from
the server source.

## Also needed in `items.json`

Each item's spells, for procs and on-use effects: `spellid_1..5`, `spelltrigger_1..5`,
`spellcharges_1..5`, `spellppmRate_1..5`, `spellcooldown_1..5`, `spellcategory_1..5` and
`spellcategorycooldown_1..5` from `item_template`, for the slots that have a spell. And each enchant's
SpellItemEnchantment effects (type and spell), for enchants that proc. Both are already requested
(see `masterwork-import.md`).
