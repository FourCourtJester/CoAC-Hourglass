# Accursed: notes

Accursed is Bloodmage (class 20) spec 27: claws and fangs in Accursed Form, blood magic out of it. What it shares with the other Bloodmage specs, and where the numbers come from, is in [Sanguine's notes](sanguine-notes.md). It is **Alpha**: not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Accursed Form 562572 | Thirty seconds, and the cooldown of thirty starts as it ends, as on the server. Aortic Assault and Hemoburst make it longer |
| The Hunter and the Hunted 807487 | Bloodgale goes off by itself as the form ends |
| Blood Shards 804849 | From direct Shadow damage, and Reave's copies count. Veinburst launches them all |
| Reave 800490 | The character stands behind the target, so it always deals at least double |
| Aortic Assault 806212 | Six strikes in 3 sec, and up to nine with Relentless |
| Ultra Instinct 704654 | 3% harder crits for each, where the data has 5%: the server changes it |
| Corrupted Blood 704692 | Only on a Humanoid or a Beast. The sim's usual target is a Demon |
| Darkcasting 706247 | Not played: the character would have to walk over the orbs |

## The rotation

The default rotation is the server's rules for spec 27 (`CoARotationData.h`), which **never enter Accursed Form**, and so cast none of the spec's claws. On the test character, in level 60 leather from dungeons and crafting with a staff, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,180 | 1,210 |
| Blood Tap, Bloodsurge, Taldaram's Torment kept up, Veinburst, Hemoburst, Final Embrace, Accursed Form, then Aortic Assault, Reave, Bloodfang Bite and Ravenous Strike in it, Bloodbolt and Bloodmoon Blast out of it | 1,990 | 2,020 |

Against a Humanoid the second one deals 2,160.

## For players to check

- A training dummy log against the sim for the same build.
- How many strikes an Aortic Assault has with five Relentless.
