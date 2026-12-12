# Mountain King: notes

Mountain King is Primalist (class 31) spec 60: a tank with a weapon in each hand. It runs on the Primalist's own player, as [Grovekeeper](primalist-spells.md), [Wildwalker](wildwalker-notes.md) and [Geomancy](geomancy-notes.md) do, with the class's spells and talents. Its own code is in `sim/primalist`: `mountain.go`, `mountaintalents.go` and `charges.go`. Every talent's status is in `coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionPrimalist*.cpp`), not yet checked by players.

The values come from the spell export, and the shares of attack power, spell power and Stamina match the server's own test runs (`apps/coa-gameplay-test/conformance/classes/primalist.json`) within 2%.

The sim plays its **damage**. Nothing attacks the character, so armor, avoidance, threat and what avoided attacks bring do nothing.

## The spells and talents

| Talent or spell | How the sim plays it |
|---|---|
| Quake 505157 | Normalized main hand damage and Nature damage, so armor doesn't count. 2 charges, one back every 8 sec. Quakeformer brings one back from a quarter of Wildclaws and Seismic casts |
| Raging Earth 706622 | Three ticks over 6 sec. A new Quake's fissure takes the last one's place |
| Seismic Smash 300693 | 22% of attack power and half of Stamina, from the server's script. It gives Thane's Rage first, so its own damage has it, and Aftershock |
| Thane's Rage 804124 | 10% of Strength as Stamina, then 20% of Stamina as attack power, for 15 sec. Quaking Thane gives it from Mountain Hammer, and from a Quake on 5 enemies |
| Aftershock 301086 | The next Geode Barrage or Earthquake is instant and costs a quarter. A fifth of auto attacks bring it (Mountain Giant) |
| Earth's Rage 806068 | One for each enemy Primal Rush or Quake damages, up to 5, or 7 with Mountain Thane. 3% haste each, 4% with Stonebound (the server drops the half). 5 are Call of the Mountain |
| Earthen Avatar 680421 | 15% damage and 20% melee haste, 30% and 40% with Legacy of the Bronzebeards. Earthmaker has it ready a second sooner for each enemy a Seismic spell or Quake damages, Seismic Crash's ticks too |
| Mountain Avatar 707616 | 5% of the hits of Geode Barrage's stones and Geodes give 5 sec of it, or 5 sec more |
| Judgement of The Three Hammers 520466 | For 15 sec a fifth of direct hits hurls three hammers over 2 sec. More that come while they fly have them fly longer, at the same pace. Mountain Hammer's damage talents count for them. Nothing procs from them but Shattering |
| Shattering 520469 | The text says crit chance and damage, and the spell raises all damage, not crit damage |
| Mountain Fury 806185 | Strikes as it's cast and every 2 sec after, 125% of Stamina in each. It isn't a channel on the server, so the character fights on |
| Bash 680964 | A main hand swing's damage again, from either hand's auto attacks |
| King of the Mountain 570183 | The 30% of Stamina as attack power comes from another spell (570270) that the server puts up with it, which the export doesn't link. Masterwork's character sheet doesn't count it either |
| Stone Skin 806583 | The chance to parry, as the fight starts and with Call of the Mountain and Primal Guardian, as more damage from Geode Barrage, Geode and the Seismic spells |
| Primal Guardian 300728 | 10% melee haste for 15 sec once Earthen Avatar or Rock Barrier runs out |

## The rotation

The default rotation is the server's rules for spec 60 (`CoARotationData.h`), which never cast Earthen Avatar, Mountain Fury, the Three Hammers or Seismic Smash. On the test character, in level 60 leather from dungeons and crafting with two one-handed maces, Boon of the Bear, Grove Instinct and Earthen Endurance, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,020 | 1,000 |
| Earthen Avatar, Therazane's Rage, Protective Roar, Primal Totem, Wildheart, the Three Hammers and Mountain Fury on cooldown, Seismic Crash, Earthquake kept up, Geode Barrage with Aftershock, Quake, Primal Rush, Mountain Hammer, Wildclaw | 1,530 | 1,470 |

Against one enemy Seismic Crash beats Seismic Smash, which costs 40 Rage where Crash gives 20 or more. Auto attacks are a sixth of the damage and Mountain Fury another.

The test character's leather is for Agility. A Mountain King's own gear has Strength and Stamina, which the spec turns into haste and attack power, so its numbers there will differ.

## Not played yet

- Spiritbound and Mountain Mover, which need the character to dodge and parry.
- Threat, stuns, the enemies' slower swings from Quake, and the damage that the cooldowns take off.
- Primal Guardian after Bearskin.

## For players to check

- A training dummy log against the sim for the same build.
- Whether a second Quake's fissure takes the first one's place or burns beside it.
- The attack power on the character sheet with and without King of the Mountain.
