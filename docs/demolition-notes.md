# Demolition: notes

Demolition is Tinker (class 28) spec 49: bombs, rockets and the Napalm they leave. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/tinker`, which the other Tinker specs share ([Mechanics](mechanics-notes.md), [Invention](invention-notes.md)). Every talent's status is in `sim/tinker/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionTinker*.cpp`), not yet checked by players.

The shares of attack power and spell power are the server's own table (`AscensionTinkerData.h`), and the proc chances match what its conformance runs measured (`apps/coa-gameplay-test/conformance/classes/tinker.json` in the server's source). `values_test.go` holds the numbers.

## What every Tinker spec shares

| Spell or talent | How the sim plays it |
|---|---|
| The Sentry Turret | There from the start: it lasts five minutes, and casting it again takes it down. It shoots every 2 sec, **which is an estimate**: the server's scripts don't say how fast it is |
| The mechanical pet | There from the start, the one the server's rotation builds: Rusthound, Scrapmaw or ZIGGI-6K, with the abilities the spell export has. It swings every 2 sec, and its attack power is 40% of the character's ranged attack power and Intellect |
| What the devices cast | Counts the character's own attack power and spell power, as on the server, and the devices' own crit chance |
| The gun's augmentation | On before the fight: Tracer for Demolition, or Explosive without that talent, and Piercing for the others |
| Nanobot Recharger 803552, Replenishment Beacon 560750 | The mana. The Beacons share three charges |
| Deathball 500236 | Three, from 25 yd away, which makes them deal 62.5% more. Each Build spell takes 2 sec off its cooldown |
| The Modules and Bionics | The one switched on in the planner stays on, with Modulator's 20% more, and is never cast |
| Gazlowe's Wisdom 803074 | Two Shrapnel Mines from each Sticky Bomb that goes off, for a minute. Remote Detonation 801798 sets them all off: 264, 25% of attack power and 38.5% of spell power each. The default rotation doesn't cast it |
| Aether Augmentation 653130 | A rotation can cast it, for the rest of the fight, in the place of the gun's own: 40 and 15.5% of spell power with each ranged hit. Innate Brilliance has the Scrap Shot after every fourth deal 15% more. **Function Over Form adds nothing to its damage on the server**, though its text says it makes the augmentation better: it raises what it does for damage taken and against Mechanicals |

## Demolition's own

| Talent or spell | How the sim plays it |
|---|---|
| Napalm 92138 | From the character's own direct Fire damage, and it raises that alone, not the devices' |
| Tracer Augmentation 653245 | A mark for each ranged hit, up to five, or ten with Rocket Barrage. They go off at once when the first one's time ends |
| Rocket Barrage 805314 | From each Bomb Toss on a target with ten marks |
| Firepot Drone 500600 | Its landing only: what it drops on the way falls short of the target |
| Spider Bombs | They take 2 sec to reach the target, and a Heavy one 4 sec |
| Rockadier 801827 | Six shots, or ten with Rocket Barrage, dealt again to up to ten enemies |
| Oil-Spill Pylon 707257 | Under every enemy |

## The rotation

The default rotation is the server's rules for spec 49 (`CoARotationData.h`), which spend most of the fight out of mana and hardly ever cast a Spider Bomb. On the test character, in level 60 leather from dungeons and crafting with a gun, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,310 | 1,310 |
| Nanobot Recharger kept up and a Beacon whenever there's a charge, every cooldown, the free Bomb Toss, Spider Bomb, Sticky Bomb, Bomb Toss, Rocket Launcher | 2,790 | 2,800 |

## For players to check

- A training dummy log against the sim for the same build.
- How fast the Sentry Turret shoots.
- How much mana is left at the end of a long fight.
