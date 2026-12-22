# Time: notes

Time is Chronomancer (class 22) spec 31, a healer. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/chronomancer`, mostly `time.go`. Every talent's status is in `sim/chronomancer/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionChronomancerTime.cpp` and `AscensionChronomancerRipple.cpp`), not yet checked by players.

The coefficients, the damage over time rules, Time Out! and the class tree are shared with the other specs: see [infinite-notes.md](infinite-notes.md).

## What the sim measures

Its damage, as for Grovekeeper. The site has nowhere to show healing yet, so the talents that only heal say so on the Talents tab. A higher number here isn't by itself a better healer.

Besides the class's spells, that damage is Aeon of Oblivion's, which turns two heals on the enemy:

| Spell | How the sim plays it |
|---|---|
| Epoch 504575 | Deals all it heals for, overhealing too, to an enemy near the ally (583921). The heal is worked out in full: spell power, Sands of Life's Spirit, the class's 20% less healing, Carbon Dating, Shimmer, its crits. The damage then takes no modifier of the character's or the target's, and doesn't crit again |
| Ripple 806296 | With Eternity Warper, 10 pulses in its 5 sec channel, on up to 10 enemies (560387) |

The other Aeons can be cast, for Shimmering Shard and Through The Aeons, but do nothing else. The fight starts in the Aeon switched on in Masterwork, if there is one.

## The rotation

The default rotation is the server's rules for spec 31 (`CoARotationData.h`). Its heals wait for an ally below 25% or 65% health. Nobody in the sim is hurt, so they're left out, and what's left is Wand of Time, Decomposition, Unmake and Discordance: about 220 DPS on the test character with every talent.

With Aeon of Oblivion before the pull, then Ripple and Epoch, it's about 470, and about 600 when the Aeon is cast again whenever it's ready, for Shimmer and the mana of Through The Aeons. Mana is the limit.

## The procs and passives

| Talent | How the sim plays it |
|---|---|
| Sands of Time 804488 | Each Epoch takes 20% off the next one's cast time and GCD, 5 stacks. The cast after the fifth takes them all |
| Endless Sands 806338, Timeless 706131 | Epoch's stacks, each 3% off every spell's mana |
| Ideal Time 807036 | Every 30 sec, everything crits until something the character casts has. Damage over time put up meanwhile always crits, and doesn't use it up |
| A Ripple In Time 706096 | A crit of something the character casts, Epoch's heal too, takes 1 sec off Ripple |
| Nozdormu's Gaze 807691 | Time Out! gives 30% of maximum mana at once and 3% every half second: 66% in all, against 75% without it. The server has the 2% come off the ticks, though the spell data says the damage reduction |

## Not played yet

- Healing.
- Epic Recovery, which casts Epoch on two allies more. With Aeon of Oblivion those would strike too, but the sim has no allies to heal.

## For players to check

- A training dummy log of Epoch and Ripple with Aeon of Oblivion up.
- Whether Epoch's damage is larger than its heal: the sim has PvE Power raise the damage, not the heal.
