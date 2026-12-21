# Accursed: notes

Accursed is Bloodmage (class 20) spec 27: claws and fangs in Accursed Form, blood magic out of it. What it shares with the other Bloodmage specs, and where the numbers come from, is in [Sanguine's notes](sanguine-notes.md). It is **Alpha**: not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Accursed Form 562572 | Thirty seconds, and the cooldown of thirty starts as it ends, as on the server. Aortic Assault and Hemoburst make it longer |
| The Hunter and the Hunted 807487 | Bloodgale goes off by itself as the form ends |
| Blood Shards 804849 | From direct Shadow damage, and Reave's copies count, and from the character's Shadow ticks, two on a crit. Veinburst launches them all. Inhumane's and Bloodchaser's are the basic kind. Bloodmoon 807787's stronger ones aren't played |
| Reave 800490 | The character stands behind the target, so it always deals at least double |
| Aortic Assault 806212 | Six strikes in 3 sec, and up to nine with Relentless |
| Ultra Instinct 704654 | 3% harder crits for each, where the data has 5%: the server changes it |
| Rage 504241 and Barely Human 504254 | 40% of attack power as spell power and 30% armor penetration |
| Dark Pact 560256 | 4 Rage every 5 sec. The character still holds no more than 100 |
| Corrupted Blood 704692 | Only on a Humanoid or a Beast. The sim's usual target is a Demon |
| Darkcasting 706247 | Not played: the character would have to walk over the orbs |

## The rotation

The default rotation is the server's rules for spec 27 (`CoARotationData.h`), which **never enter Accursed Form**, and so cast none of the spec's claws. On the test character, in level 60 leather from dungeons and crafting with a staff, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,620 | 1,670 |
| Blood Tap, Bloodsurge, Taldaram's Torment kept up, Veinburst, Hemoburst, Final Embrace, Accursed Form, then Aortic Assault, Reave, Bloodfang Bite and Ravenous Strike in it, Bloodbolt and Bloodmoon Blast out of it | 2,090 | 2,120 |

Against a Humanoid the second one deals 2,260.

## For players to check

- A training dummy log against the sim for the same build.
- How many strikes an Aortic Assault has with five Relentless.
