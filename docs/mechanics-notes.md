# Mechanics: notes

Mechanics is Tinker (class 28) spec 50: the Mechsuit, Makeshift Dynamite and a Scrapmaw. What it shares with the other Tinker specs, and where the numbers come from, is in [Demolition's notes](demolition-notes.md). It is **Alpha**: not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Scrap | The character starts with 100: Scrapper gathers that much in 5 sec, out of combat. The suit takes five a second |
| Build: Mechsuit 801384 | On for as long as there's Scrap. With Combat Crafter that's the whole fight |
| Gatling Gun 500213 | On Scrap Shot's button in the suit: four rounds over 2 sec, less with haste, each with one Scrap. Auto Shot waits for it, as on the server |
| What Scrap Shot's cast brings | The Gatling Gun and each of its rounds bring Machine Synergy, Junker and Master Technician too, and a Mechanical Arm. Its rounds gather the Scrap, not the cast, and it counts towards Boomshot |
| Gear Grind 680975 | On Makeshift Dynamite's button, and it uses one of its charges |
| Overload 707403 | Two strikes more for 30% each. Every Mechanical Arm adds 3% to the chance |
| Blazewrought Titan 681001 | At its last stack, every direct hit of an ability's deals 30% more as Fire to two enemies |
| Arclight Core 704449 | The pet's abilities and zaps set it off, not its swings |
| Activate Jets 801389 | Not played: its blast comes from a fall, and there's nothing to fall from |
| Scrapmaw | Its swings, Drill Smash and Missile Swarm. Not its Flamethrower and Flame Jets |

## The rotation

The default rotation is the server's rules for spec 50 (`CoARotationData.h`). On the test character, in level 60 leather from dungeons and crafting with a gun, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 3,060 | 3,000 |
| Nanobot Recharger, a Beacon, the Mechsuit, Upgrade!, Overclocked Machine, Air Strike, Deathball, Laser Beam, Gatling Gun, Gear Grind, Sticky Bomb | 3,240 | 3,240 |

## For players to check

- A training dummy log against the sim for the same build.
- Whether the Mechsuit lasts a whole fight.
- How often the Clockwork Guardians come.
