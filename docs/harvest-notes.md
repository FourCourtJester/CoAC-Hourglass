# Harvest: notes

Harvest is Reaper (class 30) spec 56: a two-handed scythe, Slaughter and Doomrend. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/reaper`, which the other Reaper specs share ([Soul](soul-notes.md), [Domination](domination-notes.md)). Every talent's status is in `sim/reaper/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionReaper*.cpp`), not yet checked by players.

The shares of attack power and the proc chances match the server's own data and what its conformance runs measured (`apps/coa-gameplay-test/conformance/classes/reaper.json` in the server's source). `values_test.go` holds the numbers.

## What every Reaper spec shares

| Spell or talent | How the sim plays it |
|---|---|
| Runic Power | A bar of 100 that starts empty. Reap, Dirge, and the spells that take Soul Infusion fill it |
| Soul Fragments and Reaped Souls | Three fragments make a soul, and three souls bring Soul Infusion |
| The spells that need Soul Infusion | They take every soul they need only when they hit an enemy. Harvest Time leaves them half the time |
| Reliquary of the Lost 500631 | A bolt for each Reaped Soul: the first after 1.5 sec, then one every 1.75 sec |
| Withering Touch 573071 | The armor it takes, and 10% more Magic damage taken. That part is a spell of its own (573076), which the server puts up with it and the spell export does not link |
| Painbringer 680995 | Masochistic Rage for 5 sec, or 3 sec longer when it's up |
| Spectre Stride, Sinister Litany and what else needs Underwalk | Not played: the character doesn't enter it in a fight |
| The Rites | The one switched on in the planner stays on, and is never cast |

## Harvest's own

| Talent or spell | How the sim plays it |
|---|---|
| Extinction 573039 | From any direct Physical damage: 5%, and 10% more for each Reaped Soul. It comes free with Slaughter |
| Crimson Death 705414 | A Slaughter that comes again gives its Reaped Soul too |
| Redshade 524735 | Reap's button turns to Thresh, then to Bloodshatter |
| Shudder Scythe 805708 | Takes Murder's button and its rules: five strikes, each with a Soul Fragment |
| Crimson Thirst 807415 | Shudder Scythe has its damage and never uses it up, as on the server |
| Darkrend Scythe 805205 | A new stack doesn't have the bleed last any longer, so the stacks end together |
| Blood Frenzy 707899 | With Harvest Time: a hit every 0.75 sec, and one more at its end. Twice as long with Deathbringer |
| Crimson Wraith 504560 and Spectre Strength 804671 | Every crit's bonus up by 20%, and 10% armor penetration, which the character sheet leaves out |
| Hemorrhage 705432, Executioner 500542, Unbound 706785 | Only under the health they name |

## The rotation

The default rotation is the server's rules for spec 56 (`CoARotationData.h`), which never cast Harvest Time, Masochistic Rage or Ghastly Screech. On the test character, in level 60 leather from dungeons and crafting with a two-handed sword, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 2,680 | 2,540 |
| Every cooldown when ready, Withering Touch kept up, Murder for Ruin, then Doomrend, Slaughter, Wraithblade, Murder, Reap | 3,870 | 4,080 |

## For players to check

- A training dummy log against the sim for the same build.
- How often Extinction comes with three Reaped Souls.
