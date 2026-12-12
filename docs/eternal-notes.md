# Eternal: notes

Eternal is Bloodmage (class 20) spec 99, a tank: Rotclaw, the Howls and the bats they call. What it shares with the other Bloodmage specs, and where the numbers come from, is in [Sanguine's notes](sanguine-notes.md). The sim plays its damage, and nothing that needs attacks on the character. It is **Alpha**: not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Eternal Curse 800157 | On all along, with the tenth of the damage it takes off |
| Rotclaw 804197 | Two charges. With Iron Claws and Bloodmoon Strength it stacks three times and ticks every half second, as the server's runs measured, **which makes it over half of the spec's damage** |
| Call of the Darkwing 801958 | One or two bats, each of which bites once |
| The Howls | Shadow Howl, Wicked Howl and Blood Howl are cast for the damage and the bats that the talents give them |
| Blood Plague 575335 | Not played: the sim's target has no disease |

## The rotation

The default rotation is the server's rules for spec 99 (`CoARotationData.h`), which cast Rotclaw only when its bleed is gone, and never Monstrous Howl. On the test character, in level 60 leather from dungeons and crafting with two one-handed swords, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,350 | 1,350 |
| Eternal Resolve, Monstrous Howl, Blood Tap, Animated Blood, Rotclaw whenever there's a charge, the Howls, Bloodfang Bite, Ravenous Strike | 2,580 | 2,580 |

## For players to check

- A training dummy log against the sim for the same build.
- What three stacks of Rotclaw tick for, and how often.
