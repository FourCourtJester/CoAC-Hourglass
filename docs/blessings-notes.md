# Blessings: notes

Blessings is Sun Cleric (class 27) spec 98, a healer. It shares its code, and the rules of Dawn and the Vows, with [Piety](piety-notes.md); start there. The sim measures its damage only, which says little about the spec. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| The Gavels | With the weapon the character holds. The generic player has a caster swing none, so there are no auto attacks between them |
| Heaven's Appraisal 300353 | The character is in Holy Form all along: Gavel of Grace gives a tenth of its mana, and Gavel of Wrath strikes five more enemies for 60% |
| Battle Cleric 300347 | Paragon every minute, with Gavels that have no cooldown and deal half as much again |
| Blessing of Absolution 503505 | On the character itself, which Bless is on too: a burst on the enemies in front |
| Bless 804247 | On from the start, for the mana |
| What heals bring | Nothing: no heal is cast |

## The rotation

The default rotation is the server's rules for spec 98 (`CoARotationData.h`), most of which wait for someone hurt. On the test character, in level 60 cloth from dungeons and crafting, with a mace, a shield and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 510 | 460 |
| Dawn, Conquest, Dawnfall, Paragon with Dawn and Radiance on cooldown, Blessing of Absolution, Gavel of Grace, Horusath Blast, Sunflare | 860 | 840 |

## For players to check

- A training dummy log against the sim for the same build.
