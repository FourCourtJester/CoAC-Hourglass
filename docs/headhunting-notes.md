# Headhunting: notes

Headhunting is Barbarian (class 12) spec 1, which throws spears and axes. It runs on the generic player with the code in `sim/barbarian`. [Brutality's notes](brutality-notes.md) have what every Barbarian spec shares: Energy, being Enraged, Born in Blood, weapon strikes and where each spec stands. Every talent's status is in `sim/barbarian/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## Where it stands

Out of melee reach all fight: Gutspiller, Berserker Axe, Throw Weapon and Impaling Spear can't be cast from any closer than 5 yards past it. So it never swings, and Smash, Barbaric Whirl, Ancestral Strike and Headbutt, which are in its default rotation, are never cast.

Its thrown weapon goes by itself at the weapon's speed, between casts. Spears don't restart it, as they do a swing ([combat rules](combat-rules.md#swing-timers-and-casts)). In the game Throw is a button with half a second's cast and no GCD, so a player gets a few less of them.

## The Spears

Headhunter's, Barbed, Impaling and Maiming Spear share a 6 sec cooldown, and Javelin Toss counts as a Spear without one. What a Spear brings:

| Talent | On | What |
|---|---|---|
| You Want Axe? 560564 | Casting one while Enraged | All three charges of Berserker Axe, half their Energy for three of them, and an enrage until the third |
| Puncture Wounds 805997 | A crit | A bleed, 208 and 5.5% of ranged attack power three times |
| Legacy of the Amani 706804 | A hit, 25% | 40% of it again |
| Frothing Savage 705234 | One of the character's bleeds on the target | 15% more crit chance, and for Berserker Axe |
| Furious Berserker 707389 | A crit of Barbed Spear | Born in Blood |

Spear Thrower has 30% of Throw Weapon's casts ready them again.

## The rest

| Spell or talent | How the sim plays it |
|---|---|
| Berserker Axe 503413 | Two axes, 4% of the target's armor each, up to 20%. Three charges, one back every 8 sec (from its text: the server reads charges from the client's files) |
| Gutspiller 806887 | Six ticks, which can crit, and Guts Spilled every 6 sec |
| Guts Splatter 560586 | While Gutspiller is on the target, the character's spells ignore a fifth of its armor. Auto attacks don't |
| Impaling Spear 503092 | A tenth less for each enemy before in its line, then the shattering around where it lands |
| Gurubashi Technique 705198 | The next Throw Weapon is Rapid Throw: no cast, no cost, three throws and Born in Blood |
| Berserker 561397 | From a ranged crit while Enraged, 15 sec. Each ranged spell that hits has a 20% chance of a Berserker Throw, and each makes the next one 2% likelier |
| Deep Fury 705240 | A second off Unbridled Rage for each direct Physical hit, each axe's too, so it's nearly always up |

## The rotation

The default rotation is the server's rules for spec 1. They have neither Unbridled Rage nor Onslaught, which Berserker Axe needs, so it's never cast. On the test character, in level 60 leather from dungeons and crafting with a throwing axe and every talent:

| Rotation | Rage Whirling, Furious Berserker | The other choices, Hunting for Sport |
|---|---|---|
| The default | 1,780 | 1,760 |
| The same, with Unbridled Rage on cooldown | 3,400 | 3,530 |
| Every cooldown, then Gutspiller, Headhunter's Spear, Berserker Axe, Spite, Berserker Rush, Throw Weapon | 3,770 | 3,990 |
| The same, with Impaling Spear | 4,020 | 4,270 |

## Not played yet

- The flight of what it throws: it lands as it's cast.
- Savagery and Thick Skull: nothing hurts the character.

## For players to check

- A training dummy log against the sim for the same build, most of all how often Berserker Axe and Berserker Throw hit.
- How many Throws fit between the other spells.
- Whether You Want Axe? ends with its third cheaper Berserker Axe.
