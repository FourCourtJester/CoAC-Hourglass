# Brigand: notes

Brigand is Ranger (class 21) spec 30, a melee spec with two daggers or a polearm. It runs on the generic player with the code in `sim/ranger`. [Archery's notes](archery-notes.md) have what every Ranger spec shares: Focus, Advantage, Elude, the quivers and Rusty Shiv. Every talent's status is in `sim/ranger/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## Its weapons

Brigand swings its weapons and holds a bow for its shots, which it can fire at any distance.

| Held | What changes |
|---|---|
| A dagger in either hand | Flank deals 300% of the weapon instead of 150%, Assault 175% instead of 100%, and Marked for Death works |
| A polearm | 35% more from Skullpiercer and Flank (Ambuscade), 50% more from bleeds (Trueshot Lodge Training), Beatdown four times as often, Tip of the Spear, and Skewer can be cast |
| A weapon in the off hand | Wild Strike hits with it too, with half the rank's bonus (live-2026-12-20), 50% harder with Trueshot Lodge Training |

## The spells

| Spell | How the sim plays it |
|---|---|
| Wild Strike 501732 | Two Advantage with Ravager. Wild Man adds two enemies, who take as much as the first: the server doesn't lower it |
| Sucker Punch 681235 | Assault's button casts it after every second crit of Skullpiercer or Assault (Dirty Fighter), whatever the target's health, for 25 Focus and no Advantage. It gives all five |
| Viper's Bite 803104 | Four strikes a quarter second apart, each with a second one on a bleeding target. They're Nature damage on a poisoned one |
| Outmaneuver 557325 | Marks the target for 8 sec and counts the melee hits on it. Decoy Strike 557328, which a rotation casts by itself, deals 30% more for each |
| Hookshot 800360 | On a bleeding target, Hooked 803852 can follow for 5 sec, which a rotation casts by itself |
| Dirty Blades 680276 | 70% of each auto attack again, 80% with Pilfering |
| Barbed Quills 800077 | Its bleed, and 2 sec more for what ticks on Quills' target. What Quills spreads to other enemies isn't counted |

Dastardly counts the target as above 80% health for the first fifth of the fight and below 20% for the last.

## Weapon coatings

The Bushcraft profession's, from the planner's weapon slots. Each goes off from 30% of the hits with the weapon it's on, abilities' too.

| Coating | What it does |
|---|---|
| Burning Toxin 570245, Nerve Venom 570244 | 39 and 10% of attack power as Fire damage, and 18 and 5% as Nature. **Polearm Craft** 707885 has them go off from 55% of a polearm's hits, for 25% more: the server counts it for these two alone |
| Jagged Edge 567592 | Bleeds deal 30% more for 10 sec. It doesn't add to Where It Hurts: the server counts the stronger of the two |
| Oil Dip 567737 | The character's Fire damage is 50% more for 10 sec |
| Freezing Toxin 570227 | Nothing: raid bosses can't be slowed |

Over five minutes on the test character with daggers, Burning Toxin and Jagged Edge together are worth 8 to 9%, Jagged Edge alone 5%, Burning Toxin 2 to 4%, Nerve Venom 1 to 2%, and Oil Dip alone next to nothing. An archer's go on the blades it never swings, so they do nothing.

## The rotation

The default rotation is the server's rules for spec 30. They never cast Dirty Blades, and fill with Quick Shot, which costs less Focus than Wild Strike and gives half its Advantage. On the test character, in level 60 leather from dungeons and crafting and with every talent:

| Rotation | Polearm: Skewer, Pilfering | Polearm: Viper's Bite, Polearm Craft | Daggers: the first | Daggers: the second |
|---|---|---|---|---|
| The default | 2,260 | 1,960 | 1,890 | 1,590 |
| Flank, Instinct, Onslaught, Toxic Dart, Assault, Skullpiercer at four Advantage, Rusty Shiv, Wild Strike | 2,890 | 2,810 | 2,380 | 2,270 |
| The same, with Dirty Blades and Ravage kept up | 3,080 | 3,080 | 2,570 | 2,510 |
| With Serrated Shot kept up instead | 3,460 | 3,470 | 2,770 | 2,690 |

Both weapon sets are of the same item level.

## Not played yet

- 'Tactical' Advantage: a raid boss can't be knocked out, and the sim doesn't cast Knockout or Bushwhack for the debuff alone.
- Quick-Witted and Briar Veil: nothing attacks the character.

## For players to check

- A training dummy log against the sim for the same build, with each weapon set.
- Whether Wild Man's extra enemies take less damage, as its text says, or the same.
- Whether Knockout or Bushwhack puts up 'Tactical' Advantage on a raid boss.
