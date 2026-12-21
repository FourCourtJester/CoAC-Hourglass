# Godblade: notes

Godblade is Cultist (class 25) spec 42, a melee spec whose strikes deal Shadow damage. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/cultist`, mostly `godblade.go`. Every talent's status is in `sim/cultist/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionCultist*.cpp`), not yet checked by players.

Insanity, the tuning auras, the coefficients, the Presences, the tentacles and the class tree are shared with Corruption: see [corruption-notes.md](corruption-notes.md).

## The rotation

The default rotation is the server's rules for spec 42 (`CoARotationData.h`): Hammer of Twilight and Entropic Slam at 100 Insanity, then Netherstrike, Gaze of C'Thun, Blade of the Empire and the tentacles.

Waiting for 100 Insanity brings Total Madness, in which Hammers are free for 10 sec, so Hammer of Twilight is about 40% of the damage. No rule casts Rift, Voidborne, End Times, Eldritch Obelisk, Vision of Doom or a Presence: players have to add them. On the test character, with every talent, the default deals about 2,000 DPS. With the cooldowns at the top and a Presence, it depends on when Hammer of Twilight is cast:

| Hammer of Twilight at | DPS |
|---|---|
| 40 Insanity, as soon as it's ready | 2,380 |
| 60 to 80 | 2,710 to 2,730 |
| 100, for Total Madness | 2,630 |

Shadow of the Void is why: it needs more than 40 Insanity when a hit lands, and gives back 5% of maximum mana each time. Spending every 40 at once loses its mana and some of its damage.

## The spells

| Spell | How the sim plays it |
|---|---|
| Blade of the Empire 500720 | 3 charges, one back every 6 sec (the data has them only in the tooltip). 20 Insanity |
| Hammer of Twilight 805116 | 195% of normalized weapon damage, then 169. The percent doesn't raise the 169 |
| Entropic Slam 804152 | 130%, then 98, on everyone in front |
| Netherstrike 806222 | 125%, then 441. Below 35% health, or any target with Voidseeker's buff 561288, which it uses |
| Rift 806250 | The next Hammer that deals damage deals 80% of it again (807083) to its target and up to 8 enemies in front. A Hammer that misses keeps Rift |
| Tentacle of N'Zoth 572103 | Thoughtseize 806596, 4 ticks, cast by the Cultist. It takes Tentacle of C'Thun's place |
| Eldritch Obelisk 560321 | Tentacles deal 100% more for 20 sec, 125% with Twilight Domination. The sim keeps everyone beside it |
| Voidborne 681104 | 25% more damage and crit, and 1 Insanity every half second |
| End Times 805115 | Blade, Netherstrike and Hammer cost half the mana |

## The procs

| Talent | On | What |
|---|---|---|
| Voidforged Edge 704871 | Auto attacks | 10, 20 or 30% of the damage again (707750) |
| Shadow of the Void 574318 | Melee hits above 40 Insanity | 10% Shadow damage, 5% of maximum mana |
| Voidseeker 560320 | Melee hits, 10% | Netherstrike's cooldown, and the next at any health |
| Encroaching Presence 300280 | Melee crits | 3 sec off Rift and Gaze |
| Shadow Strikes 707640 | Blade of the Empire, 30% | An extra main hand swing |
| Hysterical Momentum 300275 | Blade of the Empire | 3% melee haste, 3 stacks |
| Touch of the Void 680508 | Hammer of Twilight | The target takes 10% more magic damage, 15 sec |
| Hand of N'Zoth 704869 | Hammer, Slam and Gaze | A charge of Blade of the Empire |

The damage that's a share of another hit (Voidforged Edge, Rift) takes no modifier, resist or crit of its own, and PvE Power, which the hit it copies already has, doesn't scale it again (live-2026-12-20).

## Where the planner's data differs

Eye of N'Zoth 802728 gives 10% crit chance to the tentacles only.

## Not played yet

- Presence of N'Zoth's back tentacles (see Corruption's notes), and so part of Teachings of Mythrax.
- Casting during a channel. Godblade has none of its own.

## For players to check

- A training dummy log against the sim for the same build, above all for the 40% and 12% tuning auras.
- Whether Voidforged Edge shows 30% of your auto attacks in a raid.
- Whether Shadow of the Void gives its mana on every hit.
- Whether a refunded Blade of the Empire charge comes at once while another is coming back.
