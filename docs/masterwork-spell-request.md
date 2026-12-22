# Request from Hourglass: the rest of the spell export

> **Now Spellbook's.** The data export moved from Masterwork to Spellbook
> ([CoAC-Spellbook](https://github.com/FourCourtJester/CoAC-Spellbook)), which Hourglass reads at a
> pinned tag through the `coac-spellbook` submodule. The files below are now Spellbook's
> `data/items.json` and `data/spells.json`, and a request for more data goes to Spellbook. This
> page is the requests as they were made to Masterwork.

Hourglass (FourCourtJester/CoAC-Hourglass, the CoAC raid sim) reads Masterwork's
`public/data/spells.json`. The first export has every talent's spell, but a character casts much
more than its talents. The sim can't model the Primalist (class 31) / Grovekeeper (spec 58) until
the three additions below are in.

## Done

Delivered on 2026-12-05 in Masterwork `0d3ad4b` (`dataVersion` `7b61dd7725c1b3be`, server
`ff9bf9b`, the live tag): 12,209 spells, with `server.classSpells` (852 rows), `server.progression`
(2,711) and `server.resources`. Hourglass checked every row against the server source at that
commit, for all 21 classes, and found no differences. The rest of this page is the request as sent.

## Next request: spells the server's scripts cast (2026-12-05)

Delivered on 2026-12-06 in Masterwork `844d468` on `claude/focused-gates-6yll1d` (`dataVersion`
`536e394838315141`, server `3d83ca2`, the live tag `live-2026-12-05.2`). It holds 19,458 spells and
12,223 `server.scriptSpells` rows. The three Rage spells check out against the scripts. 802885
gives 3 to 8 Rage for each Geode Barrage stone that hits, not once a cast. The request below
guessed wrong about that. The rest of this section is the request as sent.

The export now follows every link the data names. But CoAC's C++ scripts cast spells that no table
or Spell.dbc field points to, so the closure never reaches them. For Primalist, the 72
`src/server/coa/AscensionPrimalist*.cpp` files name 40 spell IDs that aren't in the export, among
them the three that give Rage:

| Spell | What casts it | What the sim needs it for |
|---|---|---|
| 802885 | Geode Barrage's first hit each cast (`AscensionPrimalistTalents.cpp`) | Rage per cast |
| 681355 | Seismic Crash on cast (`AscensionPrimalistSeismicResources.cpp`) | Rage (the tooltip says 20) |
| 681356 | Seismic Spike, each hostile target hit (same file) | Rage (the tooltip says 4 a target) |
| 681354 | Lithic Lance (`AscensionPrimalistLithicLance.cpp`) | The Lance's cooldown |
| 804124 | Seismic Smash on cast, and the Quaking Thane talent (`AscensionPrimalistQuakingThane.cpp`) | Thane's Rage, its buff |
| 532562, 680450, 680846 | Earthshaping's helper auras (Earthquake, Eruption, Stoneshard) | What each stack does |

The rest: 224861, 500811, 503716, 504369, 504853, 560146, 560179, 563262, 572029, 572830, 572908,
573364, 574301, 574304, 574306, 680427, 680430, 680673, 681251, 681264, 681280, 704098, 706200,
707293, 800179, 800186, 801242, 803299, 806070, 806071, 806694, 840002.

### What to add

- **Source:** every `.cpp` and `.h` under `src/server/coa/` at the manifest's `serverCommit`, with
  comments stripped. Leave out the three data headers already read (`AscensionCustomClassData.h`,
  `AscensionSpellProgressionData.h`, `AscensionCustomResourceData.h`).
- **Seed:** every whole number of 5 to 7 digits that is a Spell.dbc ID. Most numbers in those files
  aren't spells (masks, timers, item and NPC entries), and keeping only Spell.dbc IDs drops them.
  Across all classes the files name about 27,000 distinct numbers, 21,000 of them not in the export
  yet; expect the filter to drop most of those.
- **In `spells.json`:**
  - the seeded spells, as full entries, with the usual closure and server rows;
  - under `server.scriptSpells`, the files each seeded ID was found in, as
    `{ "spellId": 802885, "files": ["AscensionPrimalistTalents.cpp"] }`. Hourglass uses it to find
    the script that casts a spell.

### Checks

- `spells["802885"]`, `spells["681355"]`, `spells["681356"]` and `spells["804124"]` are present.
- `server.scriptSpells` has a row for 802885 naming `AscensionPrimalistTalents.cpp`.
- Every `server.scriptSpells` ID is in `spells`.

Once it's pushed, tell Hourglass the branch and the commit.

## Where things stood

On branch `claude/focused-gates-6yll1d` at `68a5b6f`, `public/data/spells.json` was still the export
from `32717a6`:

- 8,444 spells, `dataVersion` `7d4474de12439fac`.
- The `server` keys are `bonus`, `groups`, `linked`, `overrides`, `proc`, `procEvent`, `ranks`,
  `scripts`.
- Geode Barrage (500402) is missing, and so is Seismic Wave rank 7 (572878).
- There are no `classSpells`, `progression` or `resources` keys.

If this work is done already, it hasn't been pushed, or the data hasn't been regenerated. Please run
`npm run update` and push.

## What to add

All three come from C++ headers in the server source
(Conquest-of-AzerothCore/azerothcore-wotlk-coa), read at the manifest's `serverCommit`. Hourglass
checked against `862cd4e`. Each header is one `constexpr std::array` of brace-delimited rows, so a
regular expression over `{...}` reads it. Cover every class, not only Primalist, so the file's shape
stays the same as the sim adds classes.

### 1. Base abilities: `ClassSpells`

- **Source:** `ClassSpells` in `src/server/coa/AscensionCustomClassData.h`. Rows are
  `{classId, requiredLevel, spellId}`; Primalist has 42 of them. Read `ClassSpells` only: the
  header's `LegacyGeneratedClassSpells` and `ObsoleteClassSpells` are spells the server takes away,
  not grants, and `ClassProficiencies`, `StarterKits` and `LiveStarterItems` are other things.
- **In `spells.json`:**
  - every `spellId`, as a full spell entry in `spells`;
  - the rows themselves under `server.classSpells`, as
    `{ "classId": 31, "requiredLevel": 1, "spellId": 500402 }`.
- **Why:** a class learns most of its abilities by level, not from talents. None of Primalist's base
  abilities are in the export: Geode Barrage (500402), Earthquake, Wildclaw, Seismic Crash, Hand of
  the Earthmother and the rest.

### 2. Ranks by level: `Ranks`

- **Source:** `Ranks` in `src/server/coa/AscensionSpellProgressionData.h`. Rows are
  `{classId, firstSpellId, spellId, requiredLevel}`; Primalist has 150 of them. Use the world
  database's `spell_ranks` too, which is already exported under `server.ranks`.
- **In `spells.json`:**
  - every `spellId`, as a full spell entry;
  - the rows under `server.progression`, as
    `{ "classId": 31, "firstSpellId": 805462, "spellId": 572878, "requiredLevel": 58 }`.
- Keep ranks above level 60 as well. They cost little, and the sim picks the rank by level.
- **Why:** the talent data holds only rank 1. From level 58, Seismic Wave is 572878, not the talent's
  805462.

### 3. Custom resources: `AscensionCustomResourceData.h`

- **Source:** the five tables in `src/server/coa/AscensionCustomResourceData.h`. Primalist's
  Earthshaping is aura 680441, up to 15 stacks, built by casting Geode Barrage and others.
- **In `spells.json`:** each table's rows under `server.resources`, under the struct's field names in
  camelCase. Write enum values as their names (`"Cast"`, `"AuraStacks"`).

| Key | Array | Fields |
|---|---|---|
| `displays` | `ResourceDisplays` (32) | classId, spellId, displayMaximum, name |
| `thresholds` | `ResourceThresholdRules` (7) | classId, resourceSpellId, amount, thresholdSpellId |
| `gains` | `ResourceGainRules` (181) | classId, firstSpellId, lastSpellId, resourceSpellId, amount, mutation, event, requiredAuraSpellId, forbiddenAuraSpellId, chancePercent |
| `nativePowerGains` | `NativePowerGainRules` (7) | classId, firstSpellId, lastSpellId, powerType, internalAmount, event, requiredAuraSpellId, forbiddenAuraSpellId, amountSpellId |
| `costs` | `ResourceCostRules` (75) | classId, firstSpellId, lastSpellId, resourceSpellId, amount, consumption, preserveCostAuraSpellId, preserveCostChancePercent |

- Fields with a default (`event = Cast`, `chancePercent = 100`, the aura IDs `= 0`) may be missing
  from a row. Write the default when they are.
- Add every spell ID these tables name to `spells`. Where a row gives a `firstSpellId` to
  `lastSpellId` span, add each ID in the span that is in Spell.dbc.

## The usual rules apply to the new spells

New spells go into the same recursive closure as the rest: trigger spells, aura spells, linked
spells, `spell_proc` spells and other ranks of a chain. They also get the same server rows (`bonus`,
`proc`, `scripts` and so on) and the same resolved fields (`castTime`, `duration`, `range`, `radius`,
`text`). The cap for the seeds is `characters.level` (60).

## Checks

A test in `scripts/extract/spellExport.test.ts`, or a quick look at the file, should confirm:

- `spells["500402"]` (Geode Barrage) and `spells["572878"]` (Seismic Wave rank 7) are present.
- `server.classSpells` has 42 rows with `classId` 31, from `{31, 1, 81}` to `{31, 60, 809938}`.
- `server.progression` has 150 rows with `classId` 31, among them
  `{ firstSpellId: 805462, spellId: 572878, requiredLevel: 58 }`.
- `server.resources.displays` has a Primalist row with spell 680441 and a maximum of 15.
- `spells.json` and `items.json` share one `dataVersion`.

Once it's pushed, tell Hourglass the branch and the commit.
