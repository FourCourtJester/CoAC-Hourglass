# Vizier: notes

Vizier is Venomancer (class 29) spec 101, a healer. It shares its code and its Venoms with [Rot](rot-notes.md); start there. The sim measures its damage only, which says little about the spec. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Extraction 805884 | Twice the Intellect and the Spirit for 15 sec. What crits of healing give back isn't played |
| Mycelial Replenishment 706021 | 20% crit chance for 20 sec, and mana at once |

## The rotation

The default rotation is the server's rules for spec 101 (`CoARotationData.h`), whose heals wait for someone hurt. On the test character, in level 60 cloth from dungeons and crafting, it does 590 DPS with the first talent of each choice and 640 with the others, from Serpent's Fang, Venom Bolt and Blight Venom.
