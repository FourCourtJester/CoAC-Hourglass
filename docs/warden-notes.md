# Warden: notes

Warden is Starcaller (class 26) spec 45, a melee spec of Intellect. It runs on the generic player with the code in `sim/starcaller`. [Sentinel's notes](sentinel-notes.md) have what every Starcaller spec shares: Scattered Stars, the costs, the Aspects and what procs what. Every talent's status is in `sim/starcaller/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## It swings its weapon

The generic player reads a spec of Intellect as one that stands back, so Warden's code turns its melee auto attacks on and keeps its bow quiet.

Lunar Combatant adds the character's whole Arcane spell power to every roll of the weapon's damage (`StatSystem.cpp`), auto attacks and strikes alike, half in the off hand. That's most of a swing, and Aspect of the Warden then strikes three times more for all of it, 135% of it with Aspect Mastery and Moonblessed Aspects.

## The spells

| Spell | How the sim plays it |
|---|---|
| Astral Blade 805563 | Its target takes 15% more from the character's spells and Aspect of the Warden's strikes, but not its auto attacks, for 5 sec, 12 with Astral Onslaught. A crit strikes again for 40% and 20% with Maiev's Guard |
| Warden's Blade 806816 | 150% of the weapon. In Aspect of the Warden it brings Warden's Strike 805511, the weapon's normalized damage and a little more; the 40% less healing it puts on the target isn't played. In Aspect of the Stars it raises Lunar Lance by 25%, in Aspect of the Moonwell it gives 30% of maximum mana |
| Umbral Blade 681565 | The target and up to seven more, each a fifth less, and every star on them. The server hands the cast's damage to a second spell that adds a little of its own (18, and a roll of 1 to 24), which the sim keeps |
| Starsunder 802473 | With Pulverizing Blade, each of the five after Warden's Blade deals a tenth of Intellect more than the one before, as long as they come within 4 sec of each other |
| Bonds of Justice 680705 | A boss isn't pulled, but takes the damage after 8 sec |
| Avatar of Vengeance 680822 | 25% Intellect for 30 sec, so spells that cost a share of mana cost more too |

## The procs

| Talent | On | What |
|---|---|---|
| Stellar Amplification 801143 | A star's damage, 15% | Astral Blade is ready and free |
| Infused Blades 807160 | Astral Blade, 30% | It's ready again, with its mana back |
| Astral Blessing 801145 | Every crit | 1 sec off Warden's Blade |
| Shadowsong's Mandate 805439 | Crits while it's up, 40%, always with Highest Order | Warden's Blade, whatever its cooldown. Its hit, and its Warden's Strike, proc all the rest but the Mandate |
| Warden's Precision 680212 | Warden's Blade | Two blades, half a second apart. Another Warden's Blade before the second makes it two again |
| Scattering Blades 806738 | Warden's Blade | Aspect of the Warden 10% more often for 8 sec |
| Lunar Charge 680215 | The first attack after Shooting Star | 450 damage. What the distance run adds isn't counted |

Warden's Precision's blades also strike with the weapon: the spell has a weapon damage effect, which its text doesn't mention. They're physical and Arcane at once: armor doesn't reduce them, and bonuses to Arcane damage raise them.

## The rotation

The default rotation is the server's rules for spec 45. They don't cast Shadowsong's Mandate, Bonds of Justice or Sentinel Glaive before the fillers, and Starsunder comes after Lunar Lance. On the test character, with a two-hander, cloth of spell power and Intellect and every talent:

| Rotation | Astral Finesse, Astral Combatant, Lunar Anomaly | Astral Onslaught, Maiev's Guard, Moonlit Lancer |
|---|---|---|
| The default | 2,590 | 3,060 |
| With Shadowsong's Mandate | 3,020 | 3,460 |

## For players to check

- The same build with Umbral Blade, Avatar of Vengeance or Shadowsong's Mandate, which the log below has none of.
- Whether a Warden's Blade that Shadowsong's Mandate brings also brings its two blades, as the server's code has it.

## Checked against a player's log

Three minutes on a training dummy (2027-01-01), against the sim with the same gear and talents: the size of every hit is within about 2%. That's auto attacks with Lunar Combatant, Aspect of the Warden's strikes, Astral Blade, Starsunder, Lunar Lance and its stars, Second Moon, Fan of Knives, Warden's Blade, Warden's Strike, Warden's Precision and Maiev's Guard. Casts and crits depend on the player and on luck.
