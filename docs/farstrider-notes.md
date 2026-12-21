# Farstrider: notes

Farstrider is Ranger (class 21) spec 29, a falconer with a bow. It runs on the generic player with the code in `sim/ranger`. [Archery's notes](archery-notes.md) have what every Ranger spec shares: Focus, Advantage, Elude, the quivers, the bow and Rusty Shiv. Every talent's status is in `sim/ranger/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## Falconstrike

Every fifth Quick Shot within 15 sec, or a Horn, has Quick Shot's button cast Falconstrike. It costs 30 Focus where Quick Shot costs 40, deals 121% of the bow's damage and 78 as Nature, gives an Advantage and brings a War Falcon for 6 sec. The spell's data has 3,197% there, which the server puts right as it loads. It has a 6 sec cooldown, and Quick Shot can't be cast while a ready Falconstrike cools down.

Highlander counts the Dream Flowers: every crit grows one, once a second at most, and Forest Herald adds its own. The third makes the next Falconstrike free.

## War Falcons and Dragonhawks

They're creatures of level 60 that take some of the Ranger's power (live-2026-12-20). A War Falcon strikes every 2 sec for 34 to 51 and 2 sec of its attack power: its own 252 and 22% of the Ranger's melee or ranged attack power, whichever is more. A Dragonhawk takes 28%. Falcon's Call's falcons strike for three and a half times the weapon damage and no attack power. The Ranger's hit chance takes from their 8% miss, and the Ranger's melee haste, not Auto Shot's, quickens them. They crit 5% of the time and nothing of the Ranger's raises that, and their strikes go against the target's armor. The sim shows their strikes as Falcon's Call.

A War Falcon dives on every enemy as it comes, with Falcon Rush 800295: about 75 at level 60 and 24% of its attack power. Pecking deals 100 and 28% of its attack power. A Dragonhawk gives the Ranger 1 Focus a second, and a quarter of its hits and Peckings strike with Dragonhawk Strike 705895 for 52% of its attack power. The spell and its proc 803504 aren't in the spell export, so the sim takes it as Physical against armor, on the spell table's 17% miss less the Ranger's hit chance. The server caps the War Falcons at six, which the sim doesn't.

| What brings them | How many, how long |
|---|---|
| Falcon's Call 804715 | One for each enemy, eight at most, 12 sec |
| Falconstrike, and Forest Fighter when it crits | One each, 6 sec |
| Falcon's Aid 705075 | One from 10% of ticks, 6 sec |
| Phoenix Plumes 705074 | One from Skullpiercer or Woodland Arrow with five Advantage, 6 sec |
| Dragonhawk Tamer 573056 | A Dragonhawk from each Horn, 15 sec |

Falcon Charmer keeps the War Falcons 3 sec longer. Their hits bring Coordination (1% crit chance and crit damage, ten times), Pecking, and Guidance's 1% for each one out.

## The spells

| Spell | How the sim plays it |
|---|---|
| Horn of Perseverance 800088, Horn of Endurance 806359 | 3 Focus a second for 30 sec. Perseverance also takes 10% off every cost. Horn of War and Horn of Alacrity are in the server's rules and data, but no Ranger of level 60 learns them |
| Woodland Arrow 806368 | Takes 2 sec off the Horns' cooldowns, and 2 more for each Advantage |
| Emerald Arrow 804712 | Its flare burns everyone near the target once for each Advantage, every 2 sec |
| Thalassian Brand 560805 | Its damage, and 300 ranged attack power for the character against the target |
| Thread The Needle 524831 | A third off the cast time and the Focus of the next spell that spends Advantage, for each crit, three times |

## The rotation

The default rotation is the server's rules for spec 29. They cast Skullpiercer at four Advantage, so Woodland Arrow, which comes after it, rarely gets any. Emerald Arrow comes after Quick Shot, and Uncover Weakness takes whatever Advantage there is. On the test character, in level 60 leather from dungeons and crafting with a bow and every talent:

| Rotation | Emerald Arrow, Guidance | Falcon Diving, Wingman |
|---|---|---|
| The default | 1,440 | 1,300 |
| Instinct, a Horn, Falcon's Call, Thalassian Brand, Toxic Dart, then Skullpiercer at five Advantage, Rusty Shiv and Quick Shot | 1,790 | 1,620 |
| The same, with Woodland Arrow | 2,400 | 2,250 |
| The same, with Emerald Arrow | 2,310 | |

## Not played yet

- Backstep: the sim's Ranger doesn't leap back.
- The flight of the arrows: they land as they're cast.

## For players to check

- A training dummy log against the sim for the same build.
- How hard a War Falcon hits, and how often.
