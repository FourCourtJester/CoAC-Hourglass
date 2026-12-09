# Hourglass: CoA Hourglass Raid Sim

A combat sim for Conquest of AzerothCore (CoAC) characters, forked from oomshroom/wowsims335
(wowsims WotLK with 3.3.5 items and procs; MIT). It runs in the browser (Go compiled to
WebAssembly, no backend) and pairs with the Masterwork Gear Planner
(github.com/FourCourtJester/CoAC-Masterwork).

## The loop

1. Build a character in Masterwork, or import it there from the game.
2. Open the build's share link in Hourglass (see `docs/masterwork-import.md`).
3. Pick the rotation and the fight, and run.
4. Read the results: DPS with its spread, damage by ability, uptimes, a cast timeline, stat weights.
5. Hourglass hands back the imported link unchanged except for `w=`, which holds the new weights.
   Open it in Masterwork to score gear with them.

## Pilot: Primalist / Grovekeeper

Class 31 (client token WILDWALKER), spec 58 (LIFE). Decided 2026-12-05:

- **Simmed as DPS.** Grovekeeper is a melee healer using Strength and crit, and most of its damage
  turns into healing by itself. The sim's main output is damage per second. Healing done is reported
  beside it but isn't the target.
- **Strength and crit.** Many of the spec's effects are crit procs, so the proc engine and crit are
  the first things to get right.
- **Mana is tracked.** Mana runs out first, though a good rotation shouldn't run out. The sim models
  mana and reports when (or whether) the character runs dry.
- **Fight: one raid boss, single target.** No adds, no movement, no incoming damage model.
- **Conditionals and debuff switches are dropped.** Buffs, procs, forms and debuffs come from the
  rotation, not from Masterwork's switches.

## CoAC rules the sim needs

- **Level 60**, not 80, with the server's vanilla 1.12 combat rules: weapon skill against the
  boss's defense sets miss, dodge, parry, glancing and crit; classic armor; CoAC's flat magic
  resistance. Hit caps at 300 weapon skill: 17% spell, 9% melee, 28% dual wield. All in
  `docs/combat-rules.md`.
- **PvE Power**: each point adds 0.05% damage done, up to 495 points (+24.75%). The server also
  adds 0.02% healing per point in instances (+9.9%) (see `docs/combat-rules.md`). Points past 495 do
  nothing. A level 60 epic carries about 38, and new tiers carry more, so a geared character is
  nearly always past the cap and PvE Power's weight is nearly always zero. It's still a weight, for
  completeness: the sim gives it zero past the cap, as it does hit past the hit cap.
- CoAC's classes, specs, talents (class tree, spec tree, signature, granted, support track), races,
  items, enchants and consumables, as Masterwork reads them.

## Next steps

1. The `CoacPlayer` message and the link import. Done (2026-12-05): `sim/coac` reads a link against
   Masterwork's data, resolves the talents with Masterwork's rules, and writes the return link
   (`ReplaceWeights`); Masterwork's link and talent tests are ported. Gear too (2026-12-05):
   `sim/coac/gear.go` and `sheet.go` load items, rolls, enchants and set bonuses and work out the
   character sheet as Masterwork's totals do (see docs/masterwork-import.md, "The character sheet").
   Still to do: consumables.
2. Level 60 and the CoAC stats in the core. Done (2026-12-05): the server's classic combat rules,
   level 60 ratings, classic armor, CoAC's monster resistance, PvE Power as a stat, and Masterwork's
   item stats mapped to the sim's (`sim/coac/stats.go`). Weapon skill stays at 300: nothing in
   CoAC's data raises it.
3. Primalist class and Grovekeeper spec, starting from its abilities and its crit procs. The
   character is in (2026-12-05): `sim/primalist` and `sim/primalist/grovekeeper` build the imported
   character from Masterwork's data, with mana and Rage and dual wield auto attacks, and its stats
   match the character sheet (docs/masterwork-import.md, "The character in the sim"). The export's
   base abilities, ranks and Earthshaping are in (Masterwork 0d3ad4b) and read by
   `sim/coac/classspells.go`; next, the abilities as sim spells.
4. A hard-coded rotation on a single-target boss; then the same as a priority list (wowsims' APL).
5. Stat weights out, as a Masterwork link.
6. Check the numbers against combat logs from the server.
7. The site. Done (2026-12-08): a React, TypeScript and Vite app in `web/`, on Masterwork's
   versions and look, replaces wowsims' pages. It lists CoAC's 21 classes and their specs; a spec's
   page loads a Masterwork link (or a cached character) and runs the sim in a web worker
   (`sim/wasm`). The 10 WotLK classes' sim code is gone.

## Spell data

Checked 2026-12-05 against the server's world database package (`data/coa-world`):

- On the server, and public: spell coefficients (`spell_bonus_data`, 519 rows for CoAC's 8xxxxx
  spells), procs (`spell_proc`, 149 rows), and which spells run C++ scripts
  (`spell_script_names`, 776 rows, e.g. `spell_ascension_witch_hunter_ability`). The scripts are in
  the server source.
- Only in the game client: the spell records themselves (Spell.dbc: effects, base points, costs,
  cast times, cooldowns, durations, proc chances). The server's `spell_dbc` table has none of the
  8xxxxx spells.

So the sim needs a spell export from the client. Masterwork's data update already reads the client
DBC files straight from the MPQs and never commits them, and now also writes `spells.json` for the
sim (defined in `docs/spell-export.md`).

The first export (2026-12-05, Masterwork `32717a6`: 8,444 spells) has every Grovekeeper talent
spell and what it triggers, with the server's coefficients, procs and scripts. It lacks:

- The base abilities a class learns by level (Geode Barrage, Wildclaw, Seismic Crash, Hand of the
  Earthmother, Earthquake...): most of Grovekeeper's damage. The server lists them in
  `ClassSpells` (`src/server/coa/AscensionCustomClassData.h`).
- The ranks spells gain by level: at 60, Seismic Wave is rank 7 (572878), not the talent's rank 1.
  The server lists them in `Ranks` (`AscensionSpellProgressionData.h`).
- Earthshaping, Primalist's custom resource (aura 680441, up to 15 stacks), and the spells that
  build it (`AscensionCustomResourceData.h`).

The second export (2026-12-05, Masterwork `0d3ad4b`, `dataVersion` `7b61dd7725c1b3be`: 12,209
spells, from the server's live tag `live-2026-12-04`, `ff9bf9b`) adds all three for every class, under
`server.classSpells` (852 rows), `server.progression` (2,711) and `server.resources`. Every row
matches `tools/coac_server_tables.py` run on the server source at that commit, for all 21 classes;
the tests check Primalist's (`TestExportHasTheServerRows`).

What the talents do, read from the export and the server source: Hammer of Life turns 20% of melee
damage into healing and 30% into damage to nearby enemies (aura 354, `ASCENSION_PROC_PERCENT_EVENT`,
scripted). Many talents work through C++ scripts (`spell_script_names`), which Hourglass reads in
the server source.

## Open questions

1. The character export addon: should it write a Masterwork link directly? It will live in
   Masterwork and ship as that repo's release.
2. Should Masterwork drop, or show as unknown, an enchant its data no longer has? Primal Ekawa's
   link carried 225080 on the gloves: Enchant Gloves - Superior Agility (+15 Agility), in
   Masterwork's data until the refresh of 2026-12-04 (d67fb6e) took it out. Masterwork keeps the ID
   in the slot but shows nothing, so the link still held it
   (re-enchanted with Greater Agility, 20012, the same day). Hourglass drops an enchant its data
   doesn't have and lists it (`GearUnknownEnchant`). A `v=` in the link would have flagged this.
3. Masterwork's item sets list the original item IDs (Black Dragon Mail: 15050, 15051, 15052,
   16984), while CoAC's copies (1154707, 1154734, 1154764) point to the set by its ID. The server
   counts an item for the set its own ItemSet names (AddItemsSetItem, Item.cpp), and so does
   Hourglass: Ekawa has 3 pieces, +10 hit and +28 crit rating. Masterwork's totals don't count set
   bonuses at all.
4. Radley's Scope (992452, on the ranged weapon) is +8 hit rating in Masterwork's data, which
   Hourglass counts for melee and spells too. On the server it may be ranged hit only; the
   character sheet will tell.

## In progress elsewhere

- Masterwork has the data version in the link, item spells with proc rates, enchant procs and the
  spell export, with the base abilities, ranks and resources, on its branch
  `claude/focused-gates-6yll1d` (`0d3ad4b`, 2026-12-05), not yet on `main`.
- A 5-minute single-target combat log from the server, to check the sim against (coming the evening
  of 2026-12-05).
