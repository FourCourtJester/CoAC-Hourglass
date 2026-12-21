# Stalking: notes

Stalking is Venomancer (class 29) spec 53: a spider with Energy, whose bites leave Brood Marks for three spells to take. It shares its code, its Venoms and its forms with [Rot](rot-notes.md); start there. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Energy | 10 a second, beside the mana, with what the talents add |
| Swings | The weapon's own, at its speed. The export doesn't say how fast a spider bites |
| Brood Marks | From each hit of Venom Fang, Widow's Kiss and Nerubian Sting, and each cast of Withering Venom. One to five multiply the spell that takes them by 1.25, 1.6, 2.05, 2.6 and 3.5 |
| Withering Venom 707090 | Its second tick deals twice the first, its third three times, up to fifteen: seven ticks are 28 times the first |
| Widow's Kiss 504705 | On Venom Fang's button after two of them |
| Skulk 800843 | "Start in stealth" in the settings has the fight begin in it. Venom Fang ends it, as does any attack the data doesn't allow in stealth. It gives Tunneling 800906: the next Venom Fang costs nothing and deals 300% more. Bugging 706026 gives 30% Magic damage in it and for 4 sec after |
| Acidfang 806603 | Taken by the next Rotfang, Withering Venom or Facemelter: 2% off the time between ticks and 1% off how long it lasts for each |
| Brood Lord 707668 | Spiderlings from crits on a webbed target, for 8 sec, and every bite of theirs brings the Venoms. A Spiderling bites for 15 times a level scale, plus 5% to 7.5% of attack power or of 1.4 times spell power, whichever is more (ADR 0036) |
| Nature Against Nature 680871 | Raises Venom Fang, Widow's Kiss and Widowmaker for each Nerubian Sting on the target |
| Serpent Lord 805104 | Withering Venom's damage and Miasma. The character stays in melee range, so it has none of the 30% for a target past ten yards: standing back would be worth more |

## The rotation

The default rotation is the server's rules for spec 53 (`CoARotationData.h`). On the test character, in level 60 cloth from dungeons and crafting, with a dagger and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 6,640 | 6,720 |
| Noxious Empowerment and Contagion on cooldown, Withering Venom kept up, at five Brood Marks Rotfang and Facemelter kept up and Widowmaker, four stacks of Nerubian Sting, Venom Fang, Hive Instinct when out of Energy | 7,550 | 7,840 |

It's the strongest of the new specs. Half of it is Withering Venom and Widowmaker, whose numbers are the server's own.

## For players to check

- A training dummy log against the sim for the same build.
- What the last ticks of a Withering Venom deal.
- How fast the spider swings.
