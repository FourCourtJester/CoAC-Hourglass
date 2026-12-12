# Vanguard: notes

Vanguard is Guardian (class 18) spec 21, a tank: Heavy Blow, Hammer of the Law and a shield. Its code is in `sim/guardian`. What it shares with the other Guardian specs is in [Gladiator's notes](gladiator-notes.md). It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

**Nothing attacks the character in the sim**, so nothing that follows a block, a parry or a hit taken is played: Retaliation, Shield Unit, Spiked Reinforcement, most of Paragon's stacks and of Reprisal's openings. A real tank deals more than this.

## How it plays

| Talent or spell | How the sim plays it |
|---|---|
| Heavy Blow 803129 | Adds half the defense rating, and a fifth of Stamina with Shieldlord's Strength |
| Hammer of the Law 704418 | Off the global cooldown. With Wreck Formation, half of melee crits have it ready again |
| Wreck Formation 803126 | Also 10% attack power for 15 sec with each Standard of Valiance |
| Valiant Knight 582937 | A crit of an ability has the next Pulverize free, for 25% more |
| Valorous Strikes 524932 | One more swing from a fifth of them |
| Paragon 706514 | Three stacks from each Heavy Blow. They run out after 10 sec, so without blocks they never reach ten |
| High Guard 707621 | From Raise Shield, which asks for Tower Formation |

## The rotation

The default rotation is the server's rules for spec 21 (`CoARotationData.h`). On the test character, in level 60 leather from dungeons and crafting, with a 2.7 sec sword, a shield and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default, in Assault Formation | 670 | 720 |
| Assault Formation: Jagged Reinforcement once, Standard of Supremacy kept up, Chivalry, Hammer of the Law, Heavy Blow, Reprisal, Pulverize with Valiant Knight, Grand Entrance, Ram, Glorious Arena, Pulverize | 1,260 | 1,570 |
| Tower Formation, with Raise Shield and Standard of Valiance | 980 | 1,170 |

## For players to check

- A training dummy log against the sim for the same build.
- How often Paragon Smash comes while tanking.
