# Fortitude: notes

Fortitude is Venomancer (class 29) spec 52: a beetle with Rage, for a tank. It shares its code, its Venoms and its forms with [Rot](rot-notes.md); start there. The sim measures its damage only. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Rage | From swings, Claw Strike, Catalyst and Hive Instinct |
| Exposed Flesh 92144 | From Molt alone, for nothing attacks the character |
| Hivebreak 572038 | Brings every Venom the character has active, as the server does |
| Barbed Stinger 803196 | Thrown, then ripped out after nine seconds at least: it deals half as much more for each second |
| Expulsion 807598 | A second longer for each stack of Exposed Flesh it takes |
| Spider Lord 704264 | Scarabs from Hivebreak, Carapace Crash and swings. They hit for a twentieth of the attack power |

## The rotation

The default rotation is the server's rules for spec 52 (`CoARotationData.h`). On the test character, in level 60 leather from dungeons and crafting, with a two-handed sword and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,190 | 1,290 |
| Catalyst, Hive Instinct, Locust Swarm, Barbed Stinger and Molt on cooldown, Expulsion kept up, then Impale, Hivebreak, Chitin Rush, Venomtip Poison kept up, Claw Strike, Carapace Crash | 1,410 | 1,430 |

## For players to check

- A training dummy log against the sim for the same build.
