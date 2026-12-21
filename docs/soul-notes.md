# Soul: notes

Soul is Reaper (class 30) spec 55: a weapon in each hand, Dirge and Deathchaser. What it shares with the other Reaper specs, and where the numbers come from, is in [Harvest's notes](harvest-notes.md). It is **Alpha**: not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Dirge 801328 | A strike with each hand, and a Soul Fragment for each that hits. It needs both weapons, and deals 85% more with a dagger in either hand |
| Deathchaser 805190 | Four ticks in a second, which can crit (live-2026-12-20). With Chasing Death it goes on for 5 sec under 20% health |
| Soulrot 805196 | A stack for each tick of Deathchaser. It ends 15 sec after the first, whatever is added, with a fifth of the attack power more for each stack (live-2026-12-20). The end can crit |
| Ghostly Weapon 803997 | Two charges. A quarter of each melee hit, and of each tick of Deathchaser (live-2026-12-20), again as Frost damage, which brings nothing more |
| Endbringer 800922 | Dirge deals more and gives three Reaped Souls. Gravesite's blasts come from direct crits for as long |
| The End Is Near 680996 | The double casts Dirge and Murder in turn for 12 sec, one every 1.25 sec, and swings. Since live-2026-12-20 it has the character's attack power (252 at least), weapons and chance to hit. Its Dirge strikes with the off hand only when the character has one, and its Murder crits as often as the character's Shadow spells. Its swings miss 19% more often with two weapons, and the off hand's deal half |
| Purgatory 504046 | Two stacks at most, from each Soul Infusion |
| Weakened Souls 92146 | Shadow and Frost damage, from Soulrend. Since live-2026-12-20, Murder, Wraithblade, Soulrend and Soulslam deal 30% of their damage again (807085), once a cast, to an enemy with the character's Soulrot |
| Shade 573038 | Underwalk in the middle of the fight, as [Harvest's notes](harvest-notes.md) have it, every three minutes. A rotation has to cast it |
| Anima Ambusher 705424, Apparition 705389 | For Spectre Stride: five ticks of 25% of its hit, and 30% more damage |

## The rotation

The default rotation is the server's rules for spec 55 (`CoARotationData.h`), which never cast Ghostly Weapon or Endbringer. On the test character, in level 60 leather from dungeons and crafting with a one-handed sword and a dagger, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 2,980 | 2,920 |
| Every cooldown when ready, Withering Touch and Soulrend kept up, then Wraithblade, Deathchaser, Murder when it's free, Dirge | 3,950 | 3,720 |

## For players to check

- A training dummy log against the sim for the same build, with and without a dagger.
- How hard the double of The End Is Near hits, its swings included.
- How hard Soulrot hits as it ends.
