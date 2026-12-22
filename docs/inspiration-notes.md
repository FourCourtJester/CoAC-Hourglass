# Inspiration: notes

Inspiration is Guardian (class 18) spec 20: Ballads in place of Pulverize and Broad Sweep, and Sounds of War from nearly everything. It's a support spec, and **the sim plays what it deals itself**: nothing it gives its allies is in its number. Its code is in `sim/guardian`. What it shares with the other Guardian specs is in [Gladiator's notes](gladiator-notes.md). It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## How it plays

| Talent or spell | How the sim plays it |
|---|---|
| Inspiring Leader 505344 | The Ballad of the Conqueror and of the Dragonslayer on Pulverize's and Broad Sweep's buttons, of the best rank the level allows |
| Tempo 92107 | 2% crit chance a stack. The third Ballad takes them for a Sound of War |
| Harrowing Melody 572821 | Asks for Line Formation. The next Ballad, or three with Legion Commander, are free, sure to crit and deal 150% more |
| Hero's March 801774 | A Sound of War for each swing |
| Battle Drums 803683 | A Sound of War for each of the character's hits, up to five a second, as the drums give their buff again once it's used up |
| Into The Fray 704525 | A swing for each Sound of War but those of Hero's March, Song of Battle and Battle Drums |
| Echoes of War 704539 | The next cast's first hit echoes 15% of what it dealt, 20% with War Drums |
| Strength In Unison 300860 | 1% haste for each other character in the raid, so nothing for a character simmed alone |
| Banners, Inspiring Presence, Champion's Presence | Free picks. The character has what they give its allies too. A Banner switched on in Masterwork is up from the start, and its 5% is counted on the sheet |
| Dissonance 505202 | 2% more Magic damage from the target, as the server has it |

## The rotation

The default rotation is the server's rules for spec 20 (`CoARotationData.h`), which neither leave Assault Formation nor cast Hero's March, Song of Battle or Harrowing Melody. On the test character, in level 60 leather from dungeons and crafting, with a 2.7 sec sword, a shield, every talent, both Banners, Dissonance and Inspiring Presence:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 730 | 820 |
| Line Formation, Jagged Reinforcement, both Banners and Standard of Supremacy once, every cooldown, Harrowing Melody, the Ballad of the Conqueror while it's stronger, Voice of an Angel, Ram, Reprisal, Glorious Arena, the Ballad | 1,440 | 1,440 |

Line Formation all fight beats Assault Formation by a fifth: three Ballads that surely crit are worth more than 10% crit chance.

## For players to check

- A training dummy log against the sim for the same build.
- How many Sounds of War Battle Drums brings. The server's drums can give five a second.
- Whether both Banners can be up at once.
