# Geomancy: notes

Geomancy is Primalist (class 31) spec 95: a caster of earth magic that builds Earthshaping with its Seismic spells and Geode Barrage and spends it on Terrasurge. It runs on the Primalist's own player, as [Grovekeeper](primalist-spells.md) and [Wildwalker](wildwalker-notes.md) do, with the class's spells and talents. Its own code is in `sim/primalist`: `earthshaping.go`, `geomancy.go` and `geotalents.go`. Every talent's status is in `coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionPrimalist*.cpp`), not yet checked by players.

The values come from the spell export, and the shares of spell power match the server's own test runs (`apps/coa-gameplay-test/conformance/classes/primalist.json`) within 2%. Its Physical spells roll as magic does, with spell hit, spell crit and spell power, but armor counts against them.

It fights at range: it swings no weapon, can't reach with Wildclaw, and shoots its wand between casts.

## Earthshaping

Each stack is 1% spell haste, 10% more damage from Terrasurge, 5% from Stoneshard and Earthquake, one more Magma Geode from Eruption and, with Blessing of Therazane, 5% more crit damage. Up to 15 for 20 sec, **which more of them don't make longer**: only Nature's Will does, by 4 sec for each Seismic spell.

| What generates it | Stacks |
|---|---|
| Seismic Crash, Seismic Tremor, Lithic Lance | 2 |
| Seismic Spike, a stone of Geode Barrage that lands, a crit of Seismic Spike or Crash with Rupturer | 1 |

Generating it also rolls for Lithic Lance (20%) and Cataclysm (10%), but **not with 15 stacks already**: the server asks for room. Dream wants 10 or more.

## The spells and talents

| Talent or spell | How the sim plays it |
|---|---|
| Seismic Tremor 681114 | A hit, and ticks with 55% of spell power that step up every 2 ticks: 55%, 85%, 115%, then 145% of the whole (since live-2026-12-20; they grew evenly from 30% to 170% of the spell's value, with no spell power). 1 Rage from each that deals damage, 3 with Trembling Rage |
| Terrasurge 574162 | Its armor cut is half for 10 sec. Therazane's Might has it crit any target with Seismic Tremor |
| Geomolding 560169 | 10% more damage and 3 more Rage for the next Terrasurge, up to ten times: 75 Rage for twice the damage |
| Heavy Earth 706160 | Terrasurge takes all the Earthshaping. For 8 sec Stoneshard and Geode Barrage's stones deal 5% of their damage again for each, and there's no new Earthshaping. It refreshes Golem Form. Since live-2026-12-20 the copy doesn't count PvE Power a second time |
| Lithic Lance 681251 | In Geode Barrage's place for one cast: instant, for 2% of base mana and not 12 |
| Eruption 802335 | Two Magma Geodes and one more for each Earthshaping, 0.2 sec apart. It isn't a channel on the server, so the character casts on |
| Magma Fissure 803829 | The next Geode Barrage, Terrasurge, Stoneshard or Earthquake is instant. A Lithic Lance doesn't use it up |
| Volcanic Blast 681480 | 40% of any Physical or Nature crit again as Fire damage, ticks' too, which nothing raises. Since live-2026-12-20 it doesn't count PvE Power a second time |
| Rockslide 560154 | Stoneshard again half a second later for nothing. The second one can bring a third |
| Journey To The Core 560510 | A crag 3 sec after a fifth of Seismic Tremor's hits and ticks |
| Crushing the Earth 300697 | Half of the armor penetration rating as spell power, worked out every 2 sec |
| Therazane's Blessing 560156 | The ticks of Seismic Tremor, Seismic Crash and Earthquake crit |

Wildwalker's Earthshaker lets Earthquake's ticks crit too, by the server's mask, though its text only names the Seismic spells. The sim has that now as well.

## The rotation

The default rotation is the server's rules for spec 95 (`CoARotationData.h`), which cast Geode Barrage and Stoneshard before anything that spends Earthshaping, and never Eruption or Golem Form. On the test character, in level 60 cloth from dungeons and crafting with a wand, Boon of the Hawk, Grove Instinct and Earthen Endurance, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,780 | 1,740 |
| Golem Form, Therazane's Rage, Protective Roar, Primal Totem and Wildheart on cooldown, Seismic Tremor kept up, Lithic Lance, then Eruption, Magma Fissure and Terrasurge with 12 Earthshaping, Seismic Crash, Stoneshard, Geode Barrage, Grove Guardian, Earthquake | 3,540 | 3,500 |

Terrasurge is a fifth of that, at about 20,000 a cast. Geomolding and Heavy Earth are worth next to nothing against one target: the one makes Terrasurge cost as much as two Stoneshards, the other takes the Earthshaping away for a while.

## Not played yet

- Golem Form's armor, and everything that only guards the character.
- The rush of Primal Rush: its damage counts, and the character is taken to be back at range at once.

## For players to check

- A training dummy log against the sim for the same build.
- What Terrasurge deals with 15 Earthshaping and 10 Geomolding on a target with Seismic Tremor.
- Whether the character can cast while Eruption throws its geodes.
- How often Lithic Lance and Cataclysm come at 15 Earthshaping: on the server's code, never.
