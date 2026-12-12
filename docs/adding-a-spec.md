# Adding a spec to the sim

How Grovekeeper and Wildwalker were built, as steps to repeat for the next spec. Each spec ends with
its abilities and talents in the sim, every talent in the coverage list, a page on the site
labelled Alpha, and a notes file that says what the sim plays and what it doesn't.

Working alongside others? Read [contributing.md](contributing.md) first: it covers setup,
claiming a class, branches and the shared files. Grovekeeper and Wildwalker are full class
packages (`sim/primalist`); specs since Maelstrom are built on the generic player instead, with
`sim/stormbringer` as the template.

Until then, every spec already has a page: the generic agent (`sim/coac/generic`) loads the
character, so players can build and share a rotation. Simming a spec replaces that page with one that
plays all of the spec.

## 0. Start from the spec map and the generic player

[spec-map.md](spec-map.md) lists all 70 specs with their server role, primary stat and power,
and how much hand work each needs. It sorts every talent and spell into what the data alone plays
and what needs code. Regenerate it after a data update or when a spec's status changes
(`specStatus`, which each class fills in `sim/coac/webdata/specstatus_<class>_test.go`):

```
cd sim && go test --tags=with_db ./coac/webdata -run TestSpecMap -update
```

The generic player already fights with what the data plays, for every spec:

- **Bars:** mana, energy and rage, from the class's power and the spec's rules.
- **Auto attacks:** melee for a Strength or Agility spec. A spec whose rules cast Auto Shot
  shoots its ranged weapon instead. Throw, Shoot, Auto Shot and Wand are these attacks, so no rotation casts them.
- **Tuning:** the class's and the spec's tuning auras, which the server balances damage with
  (`sim/coac/tuning.go`). A spec's own code must not apply them again.
- **Damage spells:** every damage spell the character has, with its talents' spell modifiers,
  costs, GCD, cooldowns and dots (`coac.Caster.DamageSpell`).
- **Self auras:** stances, forms and buffs put up their aura (`coac.Caster.SelfAura`). That
  covers their stats and damage-done percent, and a shapeshift ends the others.
- **Talents and gear:** the talents' stats and damage-done auras, and the gear's procs and
  on-use effects.
- **The server's rules, minus the out-of-fight ones:** a rule whose spell only summons,
  resurrects, creates an item and the like (`coac.Spell.OutOfFight`) is skipped with a note.
  Maelstrom's Windride is one.

`TestEverySpecFights` in `sim/coac/generic` sims every spec and logs its DPS and casts. Run it
first to see what a spec already does. A spec's own package then adds what the map marks as needing
code: procs, scripts, resources and charges. It builds on the same `coac.Caster` and
`coac.Ability`, so what the generic player gets right carries over.

## 1. Survey the tree

Dump the tree with what the sim needs, from Masterwork's spell export:

```
cd sim && SPEC=60 go test ./coac/webdata -run TestSpecDump -v > /tmp/spec.txt
```

`CLASS` sets the class (default 31, the Primalist). For each talent it prints the rank spells and
tooltip. For each rank spell, and the spells its effects trigger, it prints:

- The effects: type, aura, value, misc, trigger, period and class mask.
- The cooldown and the category, which a shared cooldown uses.
- The cast time and the duration.
- The proc row, the coefficients (`bonus`) and the server scripts.

The first line lists the rank spells for the coverage test.

Then read the scripts it names in the server source, under `src/server/coa/` in the server
checkout. They are `AscensionPrimalist*.cpp` for the Primalist. The scripts are where the export
and the game differ:

- **Masks:** a script can rewrite a spell's class mask.
- **Base points:** it can rewrite a spell's base points.
- **Charges:** it can add charges, which the export only has in the tooltip.
- **Effects:** it can apply an effect the data calls a dummy, or not.

Write what you find in `docs/<spec>-notes.md` (see `docs/wildwalker-notes.md`). For each ability
and talent, give the rule as the server plays it, with spell IDs and numbers. Sort the talents:

- **Modeled:** the sim plays them.
- **Not yet:** pets, and buffs another system has to supply.
- **No damage:** roots, interrupts and healing debuffs.

## 2. Data rules to check for every spell

These were each wrong at least once:

- **Weapon damage order:** `SpellEffects.cpp` runs a spell's effects in order. NORMALIZED_WEAPON_DMG
  and WEAPON_DAMAGE add a fixed bonus, and WEAPON_PERCENT_DAMAGE multiplies the weapon damage so
  far. A spell with `AscensionFlatAfterWeaponPercent` applies the percent to the weapon only.
- **Per-level growth:** the server zeroes the per-level growth on some ranks. Play
  `ModValue(i, Effect(i).Value())` there.
- **Base scaling:** `AscensionScalingBase.cpp` scales some spells' values by level, 0.98743 at 60.
  The list is in `sim/coac/scalingbase.go`. When the server's `AscensionScalingBaseData.h`
  changes, update the list.
- **Script rewrites:** add a script's mask rewrites to `serverClassMasks`, its base point
  rewrites to `serverBasePoints`, its misc value rewrites to `serverMiscValues`, and an aura it
  turns into periodic damage to `serverPeriodicDamage`, all in `sim/coac/spells.go`. The
  class's `Ascension<Class>Contracts.cpp` holds many of these.
- **Runic Power:** a spell's Runic Power cost is in its data, and `coac.Ability.RunicPower`
  reads it. The generic player charges it on a class with a Runic Power bar.
- **Proc rows:** a talent procs only from what its `spell_proc` row takes: the flags, the phase,
  the hit mask, the family and mask, and the chance. Read the row; the tooltip only describes it.
  Spells another spell casts (triggered) don't proc talents unless the row says they do.
- **Buff modifiers:** the modifiers of a non-passive buff (a talent's proc aura) are read with
  `coac.BuffMods`.
- **Restoring charges:** SPELL_EFFECT 187 restores a spell's charges.

## 3. The code

A class lives in `sim/<class>/`, and a spec's parts go next to the class's. For the Primalist:

| File | What goes in it |
| --- | --- |
| `specs.go` | `Register<Spec>`, the spec ID and its options (the proto has a message per spec) |
| `abilities.go` | The class abilities, shared by every spec; a spec's change to one is gated in place |
| `specabilities.go` | The spec's own abilities, in a struct embedded in `spells`, registered before the talents |
| `spectalents.go` | The spec's proc talents and what they cast, in `specProcs`, registered after `registerTalents` |
| `talents.go` | The class talents and the proc helpers: `talentProc` (reads the row), `procCandidates` |
| `coverage.go` | A status for every talent rank spell |

How to write the parts:

- **Gating:** gate every part on `p.Coac.Learned(id)`. A character without the talent builds
  nothing for it.
- **Spell values:** build a spell from its data with the `coac.Ability` helpers
  (`p.Ability(firstRank)`, `SpellConfig`, `Damage`, `Coefficients`, `Ticks`). They apply the
  cost, GCD, cooldown, cast-time and damage modifiers. A plain damage spell needs only
  `p.DamageSpell(p.Ability(firstRank))`. Don't hand-write a number the data has.
- **Triggered spells:** for a spell another one casts, pass its config through `triggered()`.
  That removes the cost, cooldown and GCD, and keeps it out of the rotation.
- **Proc candidates:** add every new damage spell to `procCandidates`, so the talent procs see it.
- **Stat buffs:** use a dynamic stat dependency (`NewDynamicMultiplyStat` with
  `EnableDynamicStatDep`). `MultiplyStat` only works while the character is being built.
- **Charges:** keep charges by hand, with `StartDelayedAction`. Keep the pending action, so you
  can cancel it when the charges fill.

A **new class** needs four things first:

1. Its proto messages: the class and spec enums in `common.proto`, the Player field in
   `api.proto`, and a `<class>.proto`.
2. A package modelled on `sim/primalist`.
3. A `sim/register_<class>.go` that adds its `RegisterAll` to the sim, as
   `sim/register_primalist.go` does.
4. A `coac.Caster` embedded in the class's struct (`coac.NewCaster`), as `sim/primalist` and
   `sim/coac/generic` do. It holds the spell modifiers and gives the `Ability` helpers.

The default rotation needs no work: `DefaultRotation` builds one from the server's rotation rules
(`CoARotationData.h`) for any spec.

### A class on the generic player

A class can also be code on the generic player (`generic.RegisterSpec`), with no proto messages of its own. `sim/coac/classkit` has what such a class needs, so it isn't written again for each one:

| In the kit | What it does |
| --- | --- |
| `Kit` | The character's spells and talents: `Has`, `Value`, `Duration`, `Chance`. A class embeds it and fills in its hooks (`MoreDamage`, `MoreCrit`, `CostShare`, `AfterCast`) |
| `Strike` | A damaging spell: what a hit deals, whom it reaches, and what it brings. `Fire` is for one the character casts, `Free` for one something else does |
| `Periodic`, `Rolling` | Damage over time, whose ticks keep their pace when it's cast again, and a debuff that deals a share of a hit |
| `Copy` | Damage that's a share of another hit's, which nothing changes again |
| `Buff`, `Debuffs`, `Raised`, `Hasted`, `Gives` | Auras, and what they do for each stack |
| `Charges`, `Sooner`, `Ready` | Charges that come back one at a time, and cooldown cuts |
| `Give`, `UseUp` | Buffs that the next cast of a spell uses up |
| `Stealth` | A stealth that a fight can begin in, and that attacks end. Its swings wait for the opener. List `startInStealth` (`web/src/spec/options.ts`) only for specs that can use it |
| `MainStrike`, `OffStrike`, `Both` | Strikes with each hand, and casts that strike with both |
| `Creature`, `CreatureHit`, `Handled` | What a creature of the character's deals, and what the character gives its blows |

Its tests can use `sim/coac/classtest`: `Class` builds a character of a spec in level 60 gear, `Priority` gives it a rotation, and `Run` says what it did in a fight.

Put a class's own rules in its package, through the hooks. Change the kit only for a rule the server has for every class.

## 4. Coverage and tests

- **Coverage:** give every rank spell from the dump a status in `coverage.go`, and add the spec to
  `TestEverySpecTreeTalentHasAStatus`. The test fails on a talent without a status.
- **Build and sim tests:** build the test character as the spec, once taking one talent from each
  choice pair and once with every talent, and sim both. Check:
  - Each talent's numbers against the data: the value, the duration and the stacks.
  - Each proc's uptime, which shows a proc that never fires.
  - That DPS moves the right way as the parts go in.
- **Test data:** the sim tests' fixture (`coactest.EkawaData`) holds only the spells Grovekeeper
  and Wildwalker use. A new spec's spells need adding to it, or the test loads the full export
  with `webdata.Load()` and `coac.SimData()`, as `TestSpecDump` does.
- **Scratch tests:** delete them (`zz_*_test.go`) before committing.

## 5. The site

- **Spec entry:** add it to your class's file, `web/src/spec/classes/<class>.ts` (copy
  `ranger.ts` for a new class), with status `Alpha` and its options. With no presets it starts
  from the server's rotation. `specs.ts` collects the class files into `SIM_SPECS` by itself.
- **On the generic player:** a spec with no package of its own can go out too, with
  `protoClass: 'ClassCoac'` and `specField: 'coacGeneric'`. It fights with what step 0 lists, and
  its page should say what that leaves out.
- **Spec test:** add a check to `web/src/spec/classes/<class>.test.ts`.

A spec stays Alpha until players have checked it against what they see in game.

## 6. Wrap up

- **README:** add the spec to the README's table, with its class's other rows.
- **Notes:** rewrite the notes file as built, covering what's played, what isn't, and where the
  sim and the tooltip differ.
- **In-game checks:** list what players should check in `NEEDS.md`.
- **Checks:** run `gofmt -l`, `go vet --tags=with_db ./<class>` and `go test --tags=with_db ./...`
  in `sim`, and `npm run typecheck` and `npm test` in `web`.

## Next: Mountain King (spec 60)

Step 1 is done: [mountain-king-notes.md](mountain-king-notes.md) has every talent's data, its script
and a suggested build order. The tree has 40 talents. Where to start:

- **Mountain Giant first.** Mountain Giant 680395 grants Aftershock from auto attacks (20%). The
  sim's Aftershock (`AftershockID` 301086 in `abilities.go`) needs reworking so Mountain Giant and
  Seismic Smash can both grant it.
- **Server scripts:**

  | Script | Talents |
  | --- | --- |
  | `AscensionPrimalistQuakingThane.cpp` | Quake 803974, Mountain Hammer 681130, Quaking Thane 561193 |
  | `AscensionPrimalistJudgement.cpp` | Judgement of the Three Hammers' hammers |
  | `AscensionPrimalistShattering.cpp` | Shattering 520469 |
  | `AscensionPrimalistSeismicResources.cpp` | Seismic Smash 300693 |
  | `AscensionPrimalistMountainAvatar.cpp` | Mountain Avatar 707616, Earthen Avatar 680421 |
  | `AscensionPrimalistMountainFury.cpp` | Mountain Fury 806185 |
  | `AscensionPrimalistMountain.cpp` | Call of the Mountain 680406 |
  | `AscensionPrimalistTalents.cpp` | Earthen Avatar, Primal Guardian 300728 |

  The rest have no script and are played from their data.
- **Tank parts:** much of the tree runs on avoidance and parry: Spiritbound, Mountain Mover, Stone
  Skin's parry scaling and King of the Mountain. On a dummy nothing attacks, so these need the
  sim's boss to swing at the player, or a setting like Grovekeeper's Effective healing.
