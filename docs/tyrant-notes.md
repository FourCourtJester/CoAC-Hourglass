# Tyrant: notes

Tyrant is Felsworn (class 14) spec 9, a tank with a two-hander in each hand. Its code is in `sim/felsworn`. What it shares with the other Felsworn specs, Felfury and Inner Demon first of all, is in [Slayer's notes](slayer-notes.md). It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

**Nothing attacks the character in the sim**, so nothing that follows a dodge, a parry or a hit taken is played: Betrayer, Vengeance Is Mine, Illidari Training, Demonic Fortitude and Tyrannical Resolve. A real tank deals more than this, less the 10% that Agonizing Presence takes while it's up.

## How it plays

| Talent or spell | How the sim plays it |
|---|---|
| Carve 800206 | 2.5 sec, 1.5 with Quick Carving, in which the character doesn't swing. The whole channel deals 329% of each weapon's damage at level 60, a tenth less for each enemy after the first |
| Hellfire Carver 707444 | The next Fel Fireball is instant, and strikes ten more enemies |
| Doomscarring 685321 | Strikes for each hand of Twin Slice, so twice a cast |
| Burning Hatred 805239 | Six Felfury, and half of melee damage again for 15 sec |
| Felspill 706267 | A tenth of attack power from three enemies for each Felfury |
| Straight to the Nether 560503 | 20% of Carve's and Sargeron Smite's damage again, with Inner Demon |
| Expose 300474 | 10% more damage from the class's spells, not from auto attacks, and 3% crit chance while it's up |
| Dark Lord 300470 | 5% more damage all the time, as nothing hurts the character |

## The rotation

The default rotation is the server's rules for spec 9 (`CoARotationData.h`), which have neither Carve, Sargeron Smite nor Twin Slice. On the test character, in level 60 leather from dungeons and crafting, with two two-handed swords and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,570 | 1,540 |
| Blood of Mannoroth, Annihilation, Demonic Will and Burning Hatred on cooldown, Inner Demon at four Felfury, Tyrant's Gaze, Bane of Fire kept up, Sargeron Smite, Twin Slice | 2,990 | 2,720 |

Against one enemy Sargeron Smite is worth more Felfury than Carve, which takes the time of two or three casts.

## For players to check

- A training dummy log against the sim for the same build.
- Whether auto attacks really stop during Carve.
- Whether Doomscarring strikes twice for each Twin Slice. The server's own measurement says so.
