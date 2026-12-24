# Wind: notes

Wind is Stormbringer (class 16) spec 13: a caster with Aeroblast, Gale and Updraft, and an Air Elemental at its side. What it shares with Lightning (Static, the class's spells and where the numbers come from) is in [Lightning's notes](lightning-notes.md). Its own code is in `sim/stormbringer/wind.go` and `elemental.go`. It is **Alpha**: not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Aeroblast 501455 | In Call Lightning's place. It strikes again for 40% of its hit a second later, which nothing changes |
| Updraft 570166 | In Conjure Storm's place. Two charges, one back every 10 sec. It ticks at once, then every 3 sec, or 2.1 with Quickdraft. Cast over itself it only lasts longer |
| Gale 570141 | Three charges, one back every 10 sec, and another for each Aeroblast with Evergale |
| Kiss of the Clouds 501446 | Only for what Gift of Air gives the Air Elemental: 20% more damage and 15% haste for 30 sec |
| Unshackle 706625 | 25% more damage and 30% haste for the Air Elemental, a fifth better with Unbound Elementalist. Wrath of Al'Akir adds 3 sec for every spell that uses Static up, Unshackle itself too, so it's up most of a fight |
| Hurricanes 300839 | 15% more damage for the character, for 15 sec |
| Skyfall 804830 | 2,683 and all the character's spell power, as the Air Elemental next hits |
| Nimbus 704212 | Unshackle again |
| Aurat Scripts 712431 | 5% for each stack of Invigoration, and a 15% chance from each of the Air Elemental's hits for the next Gale to deal three times as much |
| Comforting Winds 704209 | 2% haste for each other's hits, up to five times |

## The Air Elemental

It stands at range and casts Windpelt 806016 every 2 sec, and swings at nothing. It's there from the start.

- **None of the character's stats reach it.** Windpelt's tooltip has shares of spell power and Intellect, but the server gives a Stormbringer's pet neither, nor its crit or hit. Windpelt deals 86 before its buffs, misses a raid boss 17% of the time and crits 5%. The server's test runs measured it so.
- The character's talents do change its spells: Power the Elements raises Windpelt by a fifth.
- Every hit of its own brings a stack of Invigoration, which doesn't last longer for it, 2 Static with Storm Bond, and Comforting Winds. Its Updraft's ticks count as hits.
- With Aeromancy it casts an Updraft of its own whenever the character does. The server has it cast the first rank, 26 a tick, with no spell power. It's worth more for the Static and Invigoration its ticks bring than for its damage.

## The rotation

The default rotation is the server's rules for spec 13 (`CoARotationData.h`). They name Flurry, Tailwind, Surge of Might and Tempest's Call, which the spec's tree doesn't have, and never cast Unshackle, Nimbus, Storm Ascendance or Thunder King. On the test character, in level 60 cloth from dungeons and crafting with a wand, Shocking Aegis and Call of the Storm, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,690 | 1,780 |
| Every cooldown but Kiss of the Clouds, Charge below 20 Static, Updraft kept up, Aeroblast with 70 Static, Gale, Shock, then Discharge for mana | 2,610 | 2,620 |

Kiss of the Clouds costs more in Static than Gift of Air brings. The table was measured while Raging Storm still outlasted Thunder King. Now that it ends with it, the second deals about 2,470.

## For players to check

- A training dummy log against the sim for the same build, with the Air Elemental's damage apart.
- What a Windpelt deals, with little spell power and with a lot.
- How long Unshackle lasts with Wrath of Al'Akir.
