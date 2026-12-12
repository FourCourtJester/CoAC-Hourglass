# Seraphim: notes

Seraphim is Sun Cleric (class 27) spec 48, a tank with a shield. It shares its code, and the rules of Dawn and the Vows, with [Piety](piety-notes.md); start there. The sim measures its damage only. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Dawnbreak 504580 | The character's block value is added to its damage. A second later Solar Eclipse bursts |
| Dawn's Arrival 503690 | 40% of Dawnbreaks have the Gavels ready, and the next one has no cooldown |
| Hammer of Kings 804751 | Four strikes in 12 sec on every enemy near, which bring no Vow. Any crit takes a second off its cooldown |
| Justicar's Wrath 806980 | Its target takes 10% more damage from spells. Adjudicator deals half of it again to each enemy, or three quarters to a lone one |
| Holy Strength 561159 | All of the character's Strength as spell power |
| Valiance 680643 | The fight's first auto attack strikes twice |
| What attacks on the character bring | Nothing: Angelic Presence, Protector of the Flame, Sunflare Aegis, Sacred Vessel, Dawnguard. A tank in a raid has more damage than this |

## The rotation

The default rotation is the server's rules for spec 48 (`CoARotationData.h`). They have no Hammer of Kings. On the test character, in level 60 leather from dungeons and crafting, with a mace, a shield and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,240 | 1,180 |
| Dawn, Conquest, Dawnfall, Paragon with Dawn and Radiance on cooldown, Hammer of Kings, Justicar's Wrath, Dawnbreak, Horusath Blast, Gavel of Grace, Solar Nova | 1,560 | 1,580 |

## For players to check

- A training dummy log against the sim for the same build.
