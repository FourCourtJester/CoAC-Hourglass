# Piety: notes

Piety is Sun Cleric (class 27) spec 46: Holy and Fire spells, the Solar Flares they launch, and Dawn, which turns to Sunrise or Sunset. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/suncleric`, which the other Sun Cleric specs share ([Valkyrie](valkyrie-notes.md), [Seraphim](seraphim-notes.md), [Blessings](blessings-notes.md)). Every talent's status is in `sim/suncleric/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionSunCleric*.cpp`), not yet checked by players.

The spells' damage, with no spell power and with more, and the proc chances match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/sun_cleric.json` in the server's source). `values_test.go` holds the numbers.

## What every Sun Cleric spec shares

| Spell or talent | How the sim plays it |
|---|---|
| Solar Power | Twenty at most, which Dawn takes. None comes while Dawn is up, nor from a cast that used one of its charges |
| Dawn 804584 | For ten casts that deal damage, or fifteen with Guiding Glow. Charges left as it runs out are Solar Power again. Ending it early isn't played |
| Vows | One at a time: the fight begins with Vow of Radiance, or Vow of the Valkyr for Valkyrie, and a rotation can cast another. A cast under Dawn fulfils the Vow at most once a second |
| Vow of Radiance | A quarter of each direct hit again, half for one that fulfils it, and 2 Solar Power. No modifier changes the copy, but PvE Power raises it a second time, as on the server |
| Vow of the Eclipse | 5% of each hit a tick, on top of what already burns, every 3 sec for 18 sec. More hits don't make it last longer |
| Vow of Grace | Mana for each hit, 2 Solar Power every 2 sec, and half costs while Dawn is up |
| Vow of Light | Heals for the damage taken, so it brings nothing |
| What takes over time | Solar Flares from Dawnfall and Sun Down's ground, and the Hammer of Kings, bring no Vow. Radiance's bursts do |
| Radiance, Hegemony | Dawn gives 6 sec of Radiance, or 6 sec more |
| Pure Light, Fortuitous | Always on: nothing hurts the character |
| Judgement Day, Suncharged | Nothing: raid bosses are immune to being knocked out |
| Devotions | The ones switched on in the planner stay on, and are never cast |
| By day | The server gives Photosynthetic 3% more haste and Stand Against Darkness its 10% Holy damage from 6 a.m. to 6 p.m. of its own time. The sim's fights are at night |

## Piety's own

| Talent or spell | How the sim plays it |
|---|---|
| Sunrise and Sunset 92135 | The first Holy or Fire spell after Dawn decides, and counts with it; Dawn ends the one that's up. A spell of both, such as Radiant Flame, is Holy unless Sunrise is locked out. Each locks itself out for 230 sec once it starts. Sunrise raises Holyfire damage too, and so does Sunset |
| Struck by the Sun 300723 | 30% of Intellect as spell power for Holy and Fire spells (its aura 174), with the hit rating |
| Sunflare 502396 | 2.5/3.5 of spell power, and Grace's share on top |
| Sun Ray 504764 | In Sunflare's place: no cast time and no global cooldown |
| Radiant Flame 560867 | A channel of 4 sec that hits five times, the first at once, each with a charge of Dawn. With Scorch Marks it hits as often in half the time, for nothing |
| Day Cycles 300361 | A tenth off what's left of the cooldown, every second |
| Herald of Dawn 804630 | The second Dawnsear has none of Spears of Glory's damage. It and Solar Flares carry Dawn from the cast that set them off, without using a charge |
| Sun Down 572752 | It strikes 1.9 sec after the cast, and leaves three Solar Flares |
| Flames of the Father 806458 | Only while the character's own Vow of the Eclipse burns the target. In a raid others' Fire does it, so it's worth more there |

## The rotation

The default rotation is the server's rules for spec 46 (`CoARotationData.h`). They cast Dawn last of all, and Radiant Flame isn't in them. On the test character, in level 60 cloth from dungeons and crafting, with every talent, before live-2026-12-19.2 raised Dawnsear, Rapture and Sunflare's spell power and made Struck by the Sun spell power (these are now out of date):

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 3,450 | 2,580 |
| Dawn, Solar Invocation: Conquest, Dawnfall, Paragon with Dawn, Radiance, New Day and Solar Concord on cooldown, then Sun Down, Horusath Blast, Dawnsear with Herald of Dawn, Rapture, Dawnsear with Spears of Glory, Radiant Flame with Scorch Marks, Sunflare | 5,350 | 2,570 |
| The same without New Day, with Vow of Grace | 3,940 | 3,770 |

The choices differ by mana: City of Light gives back what the spells cost, and without it Vow of Grace has to.

## For players to check

- A training dummy log against the sim for the same build.
- Whether the copy of Vow of Radiance is really raised twice by PvE Power: it's a quarter of the damage.
- Whether Sun Ray has no global cooldown.
- How often Horusath Blast comes in Sunrise with Solar Concord, Day Cycles and Moment of Triumph: some thirty times in five minutes.
