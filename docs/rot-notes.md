# Rot: notes

Rot is Venomancer (class 29) spec 54: damage over time, Mushrooms and Fungarians. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/venomancer`, which the other Venomancer specs share ([Stalking](stalking-notes.md), [Fortitude](fortitude-notes.md), [Vizier](vizier-notes.md)). Every talent's status is in `sim/venomancer/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionVenomancer*.cpp`), not yet checked by players.

The spells' damage and the proc chances match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/venomancer.json` in the server's source). `values_test.go` holds the numbers.

## What every Venomancer spec shares

| Spell or talent | How the sim plays it |
|---|---|
| The forms | The character fights all along in the Spider or Beetle Form switched on in the planner, else in its spec's: Spider Form for Stalking, Beetle Form for Fortitude, neither for Rot and Vizier (Rot's Weaver Form is a talent of its own). A spider has Energy and a beetle Rage, and both swing; a form's spells need it. The travel forms change nothing |
| The Venoms | Two are active as the fight starts: Blight Venom, and Adrenal Venom, or Weakening Venom for a character without it. Each cast rolls for both |
| Curse of Shadra | A bite or Serpent's Fang on a cursed target deals a quarter of its damage again |
| Envenomed Weapons | The jets of the character's own damage, and not of the raid's |
| The Pheromones | The one switched on in the planner stays on, and is never cast |

## Rot's own

| Talent or spell | How the sim plays it |
|---|---|
| Wilt, Spore, Blight Venom | In Weaver Form haste has them tick faster, and they last as long |
| Spore 572869 | Grows a Mushroom every 10 sec while it lasts, two in its 21 sec, each bursting 2 sec later. A Spore cast again starts the count over. Wilt and Spore tick for a fifth of spell power |
| Decay 800910 | Wilt, Spore and a Mushroom on each of the five enemies it strikes |
| Fungal Assailant 504344 | Its hit, then a Fungarian for 20 sec: it swings every 2 sec for 35 times a level scale, plus 11% to 14% of spell power, and its Cloud of Rot deals 572 times the level scale, 565 at level 60, to five enemies every 2 sec. Venoxis' Rage, the swarm of Spider Lord and Lethargy raise the Cloud. It is the server's summon formulas (ADR 0036) |
| Fungic 706455 | Two shares at most. A third takes the place of the first |
| Fungal Growth 804987 | Raises damage over time, the Venoms' too, and Mycosis by 20% a stack |
| Intoxicating Venoms 706023 | Spore for 4 sec longer with Blight Venom, and one more enemy with Adrenal Venom |
| Venom Saturation 804984 | Above 50% health. The data has it count always, which the server doesn't |
| Infestation 706030 | A fifth off what's left of two cooldowns, from each tick that rolls it: Fungal Assailant comes about every 30 sec |
| Sepsis Bloom 504867 | Takes off the character's poisons and deals what they had left, 6 sec later |

## The rotation

The default rotation is the server's rules for spec 54 (`CoARotationData.h`), which cast Venom Bolt before Fungal Assailant, Decay and Mycosis, and so hardly ever cast those. On the test character, in level 60 cloth from dungeons and crafting, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 5,440 | 5,360 |
| Serpent Lord's Ring, Fungal Assailant, Mycelial Ring and Sepsis Bloom on cooldown, Wilt and Spore kept up, then Serpent's Fang, Mycosis, Decay, Venom Bolt | 6,640 | 6,540 |

The server raises all a Venomancer deals by its class tuning, which the numbers have.

## For players to check

- A training dummy log against the sim for the same build.
- How often Fungal Assailant comes back with Infestation.
