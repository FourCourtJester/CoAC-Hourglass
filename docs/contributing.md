# Contributing a class

How to pick up a class and sim its specs alongside the other people and agents working on
Hourglass, without stepping on each other. It's written for an agent (Claude Code or similar)
as much as for a person: read it all before starting.

The how-to for one spec is [adding-a-spec.md](adding-a-spec.md). This file covers everything
around it: setup, claiming work, branches, the files everyone touches, and what a finished
pull request looks like.

## 1. What Hourglass is

Hourglass is a combat simulator for [Conquest of AzerothCore](https://coa-core.org/) (CoAC),
a heavily custom WotLK server with its own classes. It's a fork of wowsims (`sim/core` is
wowsims' engine, rescaled to level 60), with:

- **`sim/coac`**: CoAC's data (spells, items, talents, the server's rotation rules), the
  character sheet, and helpers that build sim spells from the spell data (`coac.Ability`,
  `coac.Caster`).
- **`sim/coac/generic`**: the **generic player**. It plays every spec from the data alone:
  damage spells, dots, talents' stats and spell modifiers, gear procs, and the server's
  default rotation. Every spec already fights on it, badly where the spec needs scripts.
- **One package per class** (`sim/primalist`, `sim/stormbringer`, `sim/necromancer`): a
  spec's own code, for what the data can't play. That's mostly the server's C++ scripts,
  procs, resources and buffs.
- **`web/`**: the site (React and Vite). The sim runs in the browser as WebAssembly, and the
  site is deployed to GitHub Pages on every push to `master`.

Characters come from the **Masterwork** gear planner as links. The game data comes from
**Spellbook**, the data the CoAC sites share, pinned to a tagged version in the
`coac-spellbook` submodule. The data Hourglass reads (`sim/coac/webdata/*.json.gz`) is cut
from it and committed here, so you need neither site to work, and a plain clone without the
submodule builds and tests. **The maintainers handle everything to do with Masterwork and
Spellbook.** If your spec needs something there, say so in your pull request and they'll pass
it on: a question about links, or turning on "Sim this build" for the spec, goes to
Masterwork; missing or wrong data (a spell, an item, a server row) goes to Spellbook.

### Other sites

| Site | What Hourglass takes from it |
|---|---|
| [Masterwork](https://fourcourtjester.github.io/CoAC-Masterwork/) | The share links: their format and the talent rules (`docs/masterwork-import.md`) |
| [Spellbook](https://github.com/FourCourtJester/CoAC-Spellbook) | The game data (the `coac-spellbook` submodule), and the icons and site logos the site links to |
| [Vanguard](https://fourcourtjester.github.io/CoAC-Vanguard/) | Nothing; it's linked from the top bar |

Don't change either of the first two from here.

The source of truth for how a spell behaves is **the server's code**, not the tooltip and
not the spell data. The data says what a spell is; the server's scripts often change it.

## 2. Setup

You need Go 1.24 or later (`go.mod` says 1.21), Node 22 and git.

```bash
git clone https://github.com/FourCourtJester/CoAC-Hourglass.git
```

The server source is public. Clone it next to the repo and leave out the history's blobs,
since it's large:

```bash
git clone --filter=blob:none https://github.com/Conquest-of-AzerothCore/azerothcore-wotlk-coa.git coa-server
```

The CoA scripts are under `coa-server/src/server/coa/` (about 800 files named
`Ascension<Class><Thing>.cpp`). The server's default rotation per spec is `CoARotationData.h`.

Check that everything builds and passes before you change anything:

```bash
cd sim && go test --tags=with_db ./...
```

```bash
cd web && npm ci && npm run -s typecheck && npm test -s
```

`make test` runs both. `make web-dev` runs the site locally.

## 3. Claiming a class

**Work by class, not by spec.** A class's specs share a package (`sim/<class>/`) and the
class tree's talents, so two people on two specs of one class would collide constantly.

Each class has a GitHub issue labelled `class`. To claim one:

1. Pick an issue that has nobody assigned. The issue says which specs to do first.
2. Assign yourself, or comment "Claimed" if you can't, before writing any code.
3. When you stop for good, unassign yourself and leave a comment saying where you got to, what's
   on the branch, and what's left.

Don't start on a class someone else holds. If you finish yours, claim another the same way.

## 4. Branches, commits and pull requests

- **Branch:** `class/<class>`, in lowercase with hyphens: `class/cultist`,
  `class/knight-of-xoroth`. Branch from the latest `master`.
- **One pull request per class**, into `master`, once every spec of the class is done, titled
  `Sim <Class> as Alpha` and saying `Closes #<issue>` for the class's issue. A small, separate
  pull request is fine for shared fixes (see section 5).
- **Never merge your own pull request, and don't turn on auto-merge.** A maintainer reviews
  and merges, because a merge into `master` deploys the live site.
- **Keep your branch current by merging**: `git fetch origin && git merge origin/master`.
  Don't rebase or force-push a branch that's been pushed.
- **CI** (`.github/workflows/run_tests.yml`) runs `make test` and `make web` on every pull
  request. It has to be green.
- **Commits:** say what changed for the sim in plain words. No model names or IDs in commits,
  code or docs.
- **Don't run prettier or gofmt over files you didn't otherwise change.** Reformatting
  someone else's file turns a one-line merge into a conflict. Do gofmt your own Go files.
- **Scratch tests:** name them `zz_*_test.go` and delete them before committing. They're
  useful for dumping spells and running one spec over and over.

## 5. Shared code: the places you'll collide

Most of your work is in `sim/<class>/` and `docs/<spec>-notes.md`, which nobody else touches.
The lists every class joins are split into a file per class, so they're yours too:

- `sim/register_<class>.go`: adds your class's `RegisterAll` to the sim.
- `sim/coac/webdata/specstatus_<class>_test.go`: your specs' lines in `specStatus`.
- `web/src/spec/classes/<class>.ts`: your specs' site entries, and `<class>.test.ts` beside it
  for their checks. `specs.ts` picks the file up by itself.

These files are shared, so keep changes to them small:

| File | Why you'd touch it | How to keep merges easy |
| --- | --- | --- |
| `sim/coac/**`, `sim/coac/generic/**`, `sim/core/**` | The data or the generic player gets something wrong for every spec, not just yours | Fix it in its own commit, with a test. If it's more than a few lines, open it as its own small pull request so others get it soon. |
| `sim/coac/spells.go` server tables (`serverClassMasks`, `serverBasePoints`, `serverMiscValues`, `serverPeriodicDamage`) | A server script rewrites a spell as it loads it (`OnLoadSpellCustomAttr`, often in `Ascension<Class>Contracts.cpp`) | Add rows, don't reorder. Name the server file in a comment. |
| `docs/spec-map.md` | Generated | Never hand-edit or hand-merge it. After any merge, regenerate it: `cd sim && go test --tags=with_db ./coac/webdata -run TestSpecMap -update`. |
| `README.md` | The spec table | One row per spec, with your class's other rows. |
| `proto/` | Rarely. A spec on the generic player needs no proto changes. | Ask in your pull request first. |

If you change how a shared helper behaves, run the **whole** Go suite, not just your package.
`TestEverySpecFights` in `sim/coac/generic` sims all 70 specs and catches panics in any of them.

## 6. Doing a spec

Follow [adding-a-spec.md](adding-a-spec.md). Since Maelstrom, a new spec is built **on the
generic player**, not as a full class package like `sim/primalist`. Copy `sim/stormbringer`
as the template:

- **`<spec>.go`**: `RegisterAll()` calls `generic.RegisterSpec(specID, ...)`. The spec's
  type implements `generic.Spec` (`Initialize`, `Reset`, `TalentStatus`). `Initialize` runs
  **before** the generic player registers the rest of the character's spells, and the generic
  player skips any spell ID the spec has already registered. So register what you need to
  change, and leave the rest to the generic player.
- **`coverage.go`**: a `generic.TalentCoverage` for every talent in the spec's tree, keyed by
  a rank's spell ID: `generic.Modeled`, `NotYet`, `NoDamage` or `Setting`, each with a short
  note players see on the Talents tab.
- **`coverage_test.go`**: copy Stormbringer's and change the class ID and spec. It fails if
  any talent in the tree has no status.
- **`<spec>_test.go`**: sims the spec with talents and checks its parts work. Copy
  `maelstrom_test.go`.
- **`docs/<spec>-notes.md`**: copy `maelstrom-notes.md`. It covers the rotation, each
  mechanic as the server plays it (spell IDs, numbers, the server file), what isn't played
  yet, and a **"For players to check"** list of what you weren't sure of.

Start every spec from the spec map's row ([spec-map.md](spec-map.md)) and a run of
`TestEverySpecFights`, to see what already works. Then dump the tree:

```bash
cd sim && SPEC=41 CLASS=25 go test --tags=with_db ./coac/webdata -run TestSpecDump -v > /tmp/spec.txt
```

Add `TREE=class` to dump the class tree instead.

### Lessons so far

These each cost hours once:

- **The server rewrites spells as it loads them.** Check `Ascension<Class>Contracts.cpp` and
  `grep -rn "<spell id>" coa-server/src/server` for every spell your spec plays. For example,
  Harvest Plague's data is a leech with a dummy effect; the server makes it periodic damage.
- **A dummy effect hides a spell from the generic player** (`generic.Plays` is false). The
  spec has to register it itself if a script gives it a meaning.
- **Coefficients come from the server**, not the tooltip: the `spell_bonus_data` rows and the
  scripts. Set them per spell, as `sim/necromancer/coefficients.go` does.
- **Read the proc row** (`spell_proc`) before modelling a proc talent. The tooltip only
  describes it; the row says what triggers it and how often.
- **Don't double-count.** A talent's crit or stat aura may already be applied by
  `sim/coac/spellstats.go` or the spell modifiers. Check before adding it by hand.
- **Nil aura arrays panic.** `core.AuraArray.Get` on a talent's array that was never built
  (the talent isn't taken) panics. Guard with `!= nil`.
- **The server's default rotation can starve spells.** If an always-castable spell is high
  in `CoARotationData.h`, nothing below it is ever cast. Note it in the spec's notes rather
  than changing the default; players can reorder it on the site.

### Ready for a pull request when

Every spec of the class meets these:

- Every talent in the spec's tree has a status, and the coverage test passes.
- The spec sims with no talents, with one talent from each choice, and with every talent, and
  its DPS moves the right way as parts go in.
- `docs/<spec>-notes.md` is written, including what isn't modelled and what players should
  check.
- The spec is `**alpha**` in `specstatus_<class>_test.go`, `docs/spec-map.md` is regenerated,
  its entry (status `Alpha`) and test are in `web/src/spec/classes/`, and the README has a row.
- Scratch tests are deleted.
- These pass:

  ```bash
  cd sim && gofmt -l <class> && go vet --tags=with_db ./<class>/... && go test --tags=with_db ./...
  ```

  ```bash
  cd web && npm run -s typecheck && npm test -s
  ```

- The pull request says, for each spec, what's played, what isn't and the DPS you see on the
  test character, and anything Masterwork or Spellbook needs (under a **Masterwork** or
  **Spellbook** heading).

Every spec ships as **Alpha** and stays that way until players who know the spec have checked
it in game.

## 7. Help

Ask on your class's issue. The maintainers read them.
