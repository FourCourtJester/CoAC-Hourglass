# Invention: notes

Invention is Tinker (class 28) spec 51, a healer. The sim plays the damage it shares with the other Tinker specs, with its own ZIGGI-6K, and no healing. What they share, and where the numbers come from, is in [Demolition's notes](demolition-notes.md). It is **Alpha**: not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Nanobot Swarm 801709 | On an ally who stands by the boss, as a tank does: its damage every 4 sec for a minute. A rotation has to cast it |
| Combat Symbiosis 805305 | The character has it on itself, which the server allows: 20% haste for 15 sec, or twenty attacks. A rotation has to cast it |

The default rotation is the server's rules for spec 51 (`CoARotationData.h`), which are nearly all heals. On the test character, in level 60 cloth from dungeons and crafting with a gun and every talent, that deals 620, and Air Strike, Deathball, Sticky Bomb and Scrap Shot with the mana spells 750.
