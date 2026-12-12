# Gladiator: notes

Gladiator is Guardian (class 18) spec 19: a one-hander and a shield, Centurion Strike, and crits that add up to Favor. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/guardian`, which the other Guardian specs share ([Inspiration](inspiration-notes.md), [Vanguard](vanguard-notes.md)). Every talent's status is in `sim/guardian/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionGuardian*.cpp`), not yet checked by players.

The weapon strikes' shares of attack power, Grand Entrance's bleed and what the talents change match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/guardian.json` in the server's source). `values_test.go` holds the numbers.

## What every Guardian spec shares

| Spell or talent | How the sim plays it |
|---|---|
| Formations | The fight begins in the one switched on in the planner. A rotation can change it. Assault Formation gives 10% crit chance and 10% more crit damage; Tower Formation takes 10% of all damage |
| Ram 802284 | Adds the shield's block value, and has the target's armor count 4% less for each of five stacks |
| Reprisal 800316 | Two charges, 6 sec apart. It asks for a block, which never comes as nothing attacks the character, or for a talent that allows it |
| Glorious Arena 300983 | A stack of Peril a second. Pulverize takes them for a tenth of attack power each, and a tenth of what's left of the cooldown. The fifth takes them all for a stun that raid bosses ignore, so don't wait for five |
| Grand Entrance 802870 | Lands 2 sec after the cast, and armor does nothing for it. The character goes on fighting meanwhile, which the leap may not allow in game |
| Press the Attack 801219 | Ten strikes in 5 sec, for 10 Energy each, while the character casts nothing else |
| Jagged and Weighted Reinforcement | One of them on the shield for the fight, once the rotation casts it: 10% more crit damage, or 10% more attack power for 10% slower swings |
| Standards | One stands at a time. Supremacy gives 10% more damage from Physical crits. Valiance strikes as it's planted and every 2 sec, as a level 60 creature would, with 4% of the character's attack power |

## Gladiator's own

| Talent or spell | How the sim plays it |
|---|---|
| Centurion Strike 802286 | With a sword, three more swings; an axe, a sure crit for 25% more bonus; a mace, half the armor; a polearm, the same blow again |
| Glory 92106 | Every third stack has the next Ram deal 150% more, and with Heroism brings two free Broad Sweeps or Pulverizes |
| Calculated Strike 705341 | 2% of the weapon's damage for each Energy there was before the cast: a Broad Sweep at 100 Energy strikes for twice the weapon's damage more |
| Favor 704322 | Crits of swings and abilities. The swing after the twentieth deals five times the weapon's damage more |
| Upper Hand 802295 | Two more swings from a fifth of them, and none from those |
| Momentum 504531 | 2 sec off Chivalry for each hit of a swing or an ability |
| Sword, Axe and Mace Training, One-Handed Mastery | With that weapon in hand |
| Spear Throw 500463 | Never cast: it asks for 8 yards between the character and its target |

## The rotation

The default rotation is the server's rules for spec 19 (`CoARotationData.h`). They have no Chivalry, Final Verdict or Reinforcement. On the test character, in level 60 leather from dungeons and crafting, with a 2.7 sec sword, a shield and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,890 | 1,950 |
| Weighted Reinforcement once, Standard of Supremacy kept up, Chivalry, Grand Entrance, Final Verdict, Ram, Centurion Strike, Reprisal, Broad Sweep | 2,710 | 2,710 |

## For players to check

- A training dummy log against the sim for the same build.
- Whether Calculated Strike counts the Energy before Broad Sweep's cost, as the server's script does.
- Whether a Guardian can cast or swing during Grand Entrance's leap.
