# Ancestry: notes

Ancestry is Barbarian (class 12) spec 3: Frost damage, a Tankard and an Honored Ancestor. It runs on the generic player with the code in `sim/barbarian`. [Brutality's notes](brutality-notes.md) have what every Barbarian spec shares: Energy, being Enraged, Born in Blood, weapon strikes and where each spec stands. Every talent's status is in `sim/barbarian/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## The Tankard

Ten Fill Levels fill it. The fight starts with it full, and it fills by one:

- every 2 sec;
- with each Ancestral Combat;
- from 15% of melee hits (Drinking Frenzy);
- from a Frost crit, once a second (Cold Brew).

Keg Smash, Ale of The God-King and Ramhorn Rage empty it, and their cooldown is a tenth shorter for each Fill Level that was in it: with a full one there's none. Breath of The North can only be cast in the 5 sec after. The Finest Ale has Ale leave it full. Ice Cold Bubbles gives each Fill Level 4% Frost damage.

## The Honored Ancestor

It's there from the start. It's a creature of the character's level, with a creature's damage: 34 to 51 and 2 sec of 252 attack power every 2 sec, about 78 (`AscensionSummonDamage.cpp`). Its text says it scales with Agility and attack power, but the server has no such thing yet. Only Ancestral Fury's haste, Drunken Frenzy and Ale of The God-King change it.

Ale of The God-King adds 25 and 20% of the character's attack power as Frost to its next ten hits, or twenty with Rage of the North, on up to three enemies. With a full Tankard that The Finest Ale keeps, Ale has no cooldown at all; the sim only casts it again once the last one is used up, since it costs a GCD.

It whirls for 15 damage and a swing of its weapon (`spell_ascension_barbarian_ancestral_whirl`, live-2026-12-19.2) whenever the character does, and for Ancestral Combat and Keg Smash with their talents.

## The rest

| Spell or talent | How the sim plays it |
|---|---|
| Keg Smash 572331 | Physical damage to the target, and Frost to it and up to four near it |
| Ancestral Combat 801782 | A quarter of direct Physical hits, from whatever dealt them, bring a whole main hand attack as Frost: 100% of the weapon, where the spell's data has 83% |
| Frost Giant's Fury 805812 | 10% melee haste after Breath of The North, 30% with a two-hander |
| Frostbite 705158 | 30% of the breath again over 6 sec |
| Hodir's Revenge 705214 | 50% more from the character for 6 sec after Frozen Tankard hits |
| Ramhorn Rage 805804 | An enrage of 3 sec that each auto attack makes 2 sec longer, 15 in all |
| Thane's Grip 803798 | A two-hander in each hand, for 8% less Physical damage (Titan's Grip 49152) |
| Icebound Ancestry 705216 | Only the crit chance: a raid boss can't be stunned, so it's never Frozen |

## The rotation

The default rotation is the server's rules for spec 3. They have neither Unbridled Rage, Ramhorn Rage nor War Cry, and cast Breath of The North before Keg Smash, which works out: it's cast whenever it can be. On the test character, in level 60 leather from dungeons and crafting with every talent:

| Rotation | Thane's Grip, two two-handers | Thane's Guard, a sword and a shield |
|---|---|---|
| The default | 1,410 | 1,170 |
| The same, with Unbridled Rage on cooldown | 1,580 | |
| Every cooldown, Frozen Tankard, Ale, Keg Smash, Breath, Smash, Headhunter's Spear, Barbaric Whirl, Ancestral Strike | 2,180 | 1,720 |

## Not played yet

- Ale of The God-King for another player, with Rage of the North: the sim has no allies.
- Ancestral Evolution: nothing attacks the character.

## For players to check

- A training dummy log against the sim for the same build.
- How hard the Honored Ancestor hits, and whether it grows with Agility or attack power as its text says.
- Whether Keg Smash's Frost damage hits its target besides those near it.
