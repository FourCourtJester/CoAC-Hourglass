# Archery: notes

Archery is Ranger (class 21) spec 28, the bow: Quick Shot and Toxic Dart build Advantage, and Precision Shot, Skullpiercer, Serrated Shot and Skirmish spend it. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/ranger`, which the other Ranger specs share ([Brigand](brigand-notes.md), [Farstrider](farstrider-notes.md)). Every talent's status is in `sim/ranger/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionRanger*.cpp`), not yet checked by players.

The base damage of the spells, their shares of attack power and the proc chances match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/ranger.json` in the server's source). `values_test.go` holds the numbers.

## What every Ranger spec shares

### Focus

100 at most, 120 with Endurance Training, and 12 a second, which haste doesn't change. The sim plays it on its energy bar.

### Advantage

Five at most. A spell that spends it needs at least one, takes them all, and is raised by each:

| Spell | For each Advantage |
|---|---|
| Skullpiercer, Woodland Arrow, Emerald Arrow, Neurotoxin Arrow | 30% damage |
| Precision Shot | 40% damage |
| Quills | 50% damage, and an enemy more |
| Assault | 25% damage |
| Incendiary Shot | 20% damage |
| Serrated Shot, Skirmish, Dirty Blades | 4 sec |
| Uncover Weakness | 5 sec |
| Whipvine Arrow | An enemy more |

It's one bonus that grows, so five add five times as much. A spell that misses spends none. **Sharpshooter** 582855 adds a flat 25 to each one's share, Assault's aside, so Skullpiercer's 30% becomes 55%. The server adds the same 25 to the seconds, where it's 25 ms (live-2026-12-20).

### Elude

The fight starts in Elude, as a Ranger would pull, unless "Start in stealth" is off in the settings. The first attack ends it. Flank needs it, or Onslaught or Marked for Death, which stand in for it. Woodland Adept brings it back during the fight, with what Elusive Character and Lethal Cunning give.

### The quivers

One at a time. Archery and Farstrider start with the Poison Quiver and Brigand with the Skirmisher's, unless the planner has Light Quiver switched on. A rotation can change it.

| Quiver | What |
|---|---|
| Skirmisher's 801069 | 10% Physical damage, 10% crit damage |
| Poison 800260 | Each ranged spell that hits leaves a poison, three stacks at most. Auto Shot doesn't |
| Searing 500103 | A ranged spell that hits burns once for each cast, 15% of the hit as Fire to its target and three near it, however many it hits (live-2026-12-20) |
| Light 800261 | 10% haste, 15% off every cost |
| Hunting 800262 | 20% damage and 10% crit chance against beasts and dragonkin |

### The bow

Anyone who knows Auto Shot shoots 33% faster than the bow says (`AscensionAutoShotHaste.cpp`), which no tooltip mentions. Haste and that third quicken the cast of its shots too, and spell haste doesn't. Archery and Farstrider stand out of melee reach all fight, so Wild Strike, Flank and the other strikes are never cast.

### Spells

| Spell | How the sim plays it |
|---|---|
| Skullpiercer 501721 | 25% of ranged attack power and 10% of melee (its script) |
| Toxic Dart 807330 | Ranged haste quickens its ticks and shortens it as much, so it ticks as often. Skirmisher quickens them by 30% more without shortening it |
| Serrated Shot 575836 | Ticks once as it lands |
| Rusty Shiv 561315 | A fifth of everything the character deals to the target over 10 sec, at once when they're up. The sim won't cast another while one is gathering |
| Instinct 801434 | Attack power from the Agility there is as it's cast |

The damage that's a share of other damage (Rusty Shiv, Rapid Strikes, Dirty Blades, Pierced, Incendiary Arrows' splash, Searing Quiver) takes no modifier, crit or PvE Power of its own: it's a share of the hit as dealt (live-2026-12-20).

## Archery's own

| Talent or spell | How the sim plays it |
|---|---|
| Masterful Archery 680469 | All five stacks as the fight starts, for the time spent waiting in Elude |
| Light Arrows 681292 | An archer stands past 40 yards all fight, so Precision Shot always has it |
| Headshots Only 680931 | Each tick of Serrated Shot or Toxic Dart is a stack, ten at most |
| Pierced 705033 | 15% of the crit at once, then 35% over 4 sec. A new one takes the last one's place. What raises bleeds doesn't raise it (live-2026-12-20) |
| Studded Arrows 300706 | A percent of Quick Shot's damage, which the server puts right from its data |
| Hunting Shot 801191 | Three enemies, and an Advantage for each |
| Deadshot 520227 | The last fifth of the fight, or when Silent, But Deadly allows it |

## The rotation

The default rotation is the server's rules for spec 28 (`CoARotationData.h`). They spend five Advantage on whichever of Serrated Shot and Skullpiercer there's Focus for first, so Precision Shot never gets any, and they don't have Skirmish. On the test character, in level 60 leather from dungeons and crafting with a bow and every talent:

| Rotation | Guise, Light Arrows, One Shot, One Kill | Lethal Cunning, Masterful Archery, Silent, But Deadly |
|---|---|---|
| The default | 1,460 | 1,200 |
| Instinct, Toxic Dart, Deadshot, Precision Shot at five Advantage, Rusty Shiv, Quick Shot | 2,430 | 1,840 |
| The same, with Skirmish kept up and Brutal Shot under it | 3,100 | 2,640 |

## Not played yet

- The flight of the arrows: they land as they're cast.

## For players to check

- A training dummy log against the sim for the same build, most of all Precision Shot with ten stacks of Headshots Only.
- How fast a bow shoots with no haste from gear: a 3.0 sec one should every 2.26 sec.
