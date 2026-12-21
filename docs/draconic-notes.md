# Draconic: notes

Draconic is Pyromancer (class 24) spec 39: Echo of Nozdormu in Explode's place, Aspects that strike again, and cooldowns that come back early. Its code is in `sim/pyromancer`. What it shares with the other Pyromancer specs, Heat and Embers first of all, is in [Incineration's notes](incineration-notes.md). It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## How it plays

| Talent or spell | How the sim plays it |
|---|---|
| Echo of Nozdormu 567590 | On Explode's button. Each takes 5% of every **whole** cooldown off what's left of it, as the server does (`ReduceShareOfFullCooldown`) |
| Black Magic 520381 | Likewise, 3% of the whole cooldown of Draconic Invocation and Essence of Malygos, for Heat made, once a second |
| Aspect of Time 503864 | 45% of the hit, a third of the time. Each strike that lands has a third of a chance for each of the three more left in its pool, and each that comes is a share of the one before, until the pool is spent or none is on its way (since live-2026-12-20): 0.81 strikes for each Echo. Aspect's Blessing makes the first sure |
| Dragon's Wrath 802173 | With every direct hit. Nothing resists it |
| Wild Magic 804103 | Half the time, part of a Dragon's Wrath again, for mana |
| Legacy of Deathwing 520823 | From 30% of Embers spent: Destroyer's Maw at once, for nothing |
| Aspect of Magic 681362 | Intellect for each Dragon's Wrath, and crit chance for each Ember spent |
| Aspect of Earth 803712 | Every third Echo of Nozdormu brings the volcano, whose hits make Heat and give mana |
| Draconic, the form | Always on |

## The rotation

The default rotation is the server's rules for spec 39 (`CoARotationData.h`). On the test character, in level 60 cloth from dungeons and crafting, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 4,770 | 4,530 |
| Eruption, Aspect's Blessing and Draconic Invocation with no Ember left, Blaze kept up, Destroyer's Maw, Lava Shard, Echo of Nozdormu, Meteor, Dark Iron Legacy, Firefall, Flare Bolt | 9,370 | 7,650 |

The second is twice any other spec's, so look at it before trusting it. It comes from the cooldowns: Black Magic and Echo of Nozdormu together bring Draconic Invocation back every 20 sec instead of every 2 or 3 minutes, and each brings five more Echoes. Every step of that is what the server's scripts do. It is from before live-2026-12-20, and it doesn't come out the same now.

## For players to check

- A training dummy log against the sim for the same build.
- How often Draconic Invocation comes back in a long fight with Black Magic. The sim says every 20 sec or so.
- How often Aspect of Time strikes for one Echo of Nozdormu. The sim says 0.81 times.
