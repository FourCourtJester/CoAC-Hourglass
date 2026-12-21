# Incineration: notes

Incineration is Pyromancer (class 24) spec 38: burns, the Embers their ticks make, and Explode. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/pyromancer`, which the other Pyromancer specs share ([Draconic](draconic-notes.md), [Flameweaving](flameweaving-notes.md)). Every talent's status is in `sim/pyromancer/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionPyromancer*.cpp`), not yet checked by players.

The rolls, the shares of spell power and the proc chances match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/pyromancer.json` in the server's source). `values_test.go` holds the numbers.

## What every Pyromancer spec shares

### Heat and Embers

A hundred Heat is an Ember, and what's over a hundred stays. A character holds five Embers; one more is lost, but still brings what gaining one does.

| Spell | Heat |
|---|---|
| Flare Bolt, Kindle, Pillar of Flame on each enemy | 20 |
| Cinderheart, Destroyer's Maw | 30 |
| Meteor | 50 |
| Each tick of Ignite, Firefall on each enemy, Dragon Leap with Heated | 10 |
| Eruption | 150 over its 15 sec |
| Lava Shard | An Ember |
| Draconic Invocation | All five Embers, without what gaining one brings |

### Spells

| Spell | How the sim plays it |
|---|---|
| Blaze 572160 | Ticks as it's cast, then every 3 sec. The server has it deal 15% more with The Dark Iron Legacy |
| Lava Shard 503237 | Physical damage, so the talents for Fire and spell crit damage do nothing for it |
| Eruption 800103 | 20% more Fire damage, and its Heat. A rotation has to cast it |
| Draconic Breath 680369 | Two seconds of channeling that nothing else can be cast in, then its damage |
| Proc chances | The talent's own, as the server's scripts roll them |

## Incineration's own

| Talent or spell | How the sim plays it |
|---|---|
| Infernus 92124 | Each Lava Shard starts it again |
| Scorched 680962 | 30% of an Explode's crit, with what's left of the last one added to it |
| Fired Up! 704823 | Explodes are instant, and 40% of Embers spent come back (70% with Roasted Alive) |
| Pyroclasm 520019 | Takes the burns off the target and deals twice their full damage (a pool at its last refill), and its own damage |
| Sulfuron Blast, Pyroclastic Flow, Flames of the Firelord | From the ticks of the burns, each at its own chance |
| Destroyer's Legacy 704815 | Strikes enemies near one with Blaze, not that one |

## The rotation

The default rotation is the server's rules for spec 38 (`CoARotationData.h`). They cast Explode at three Embers only, and never Eruption, Fired Up! or Draconic Invocation. On the test character, in level 60 cloth from dungeons and crafting, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 2,770 | 2,930 |
| Eruption, Fired Up! and Draconic Invocation on cooldown, Ignite and Blaze kept up, Lava Shard, Explode, Meteor, Flare Bolt | 4,250 | 4,240 |

Since live-2026-12-19.2 Pyroclasm counts the burns' full damage, not what they had left. With every talent,
Ignite and Blaze kept up, then Lava Shard, Explode and Flare Bolt, Pyroclasm whenever Ignite is up goes from
2,405 to 2,561 a second; without it, 2,030. The tables above are from before.

## For players to check

- A training dummy log against the sim for the same build.
- Whether Scorched really keeps what the last one had left.
- Whether Fired Up! gives 40% of Embers back, over a few dozen Explodes.
