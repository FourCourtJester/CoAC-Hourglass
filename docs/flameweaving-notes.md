# Flameweaving: notes

Flameweaving is Pyromancer (class 24) spec 37, a healer. The sim plays the damage it deals when it casts damaging spells; nobody is hurt in the sim, so its healing isn't there. Its code is in `sim/pyromancer`. What it shares with the other Pyromancer specs, Heat and Embers first of all, is in [Incineration's notes](incineration-notes.md). It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## How it plays

| Talent or spell | How the sim plays it |
|---|---|
| Cleansing Flames 681145 | The damage of its ticks and their Heat, 5 more with Unfathomably Hot! |
| Flamecasting | Up to two more stacks |
| Talents that heal, shield or dispel | Not played. `sim/pyromancer/coverage.go` says so for each |

## The rotation

The server's rules for spec 37 (`CoARotationData.h`) are for healing, so the default rotation has little damage: Flare Bolt, Flames of Neltharion and auto attacks, for 380 DPS. With Eruption and Draconic Invocation on cooldown, Blaze kept up, Lava Shard, Explode, Meteor and Flare Bolt, it deals 660 on the test character in level 60 cloth with every talent.

## For players to check

- A training dummy log against the sim for the same build, casting damage only.
