# Oathkeeper: notes

Oathkeeper is Templar (class 19) spec 22: a tank, whose Oath Breakers leave the Oaths. Its code is in `sim/templar`. What it shares with the other Templar specs, the Oath Chain first of all, is in [Crusader's notes](crusader-notes.md). It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

The sim has nothing attack the character, so it's only this spec's damage, and less of it than a tank deals: what follows a parry, a dodge, a hit taken or a heal never comes.

## How it plays

| Talent or spell | How the sim plays it |
|---|---|
| Keeping the Oath 92109 | Oath Breakers count the Oaths and leave them, until the chain runs out. Each Oath starts the chain's time again, up to ten Oaths; after the tenth no more come until it runs out (ADR 1714). The damage it delays isn't played |
| Reckoning 572741 | Costs nothing, and gives 15 Energy for each enemy struck |
| Lorescribe 804927 | 35% of Agility as Holy spell power, which all of the Templar's damage counts. The character sheet has it on a line of its own, for Holy alone. Each Oath Breaker takes 4 sec off the Librams' cooldowns |
| Faith Guard 705259 | A line of Holy power from each Chastise while a Libram is up |
| Eternal Blessing 705300 | 15% more Holy damage, and a strike around the character from each Oath Breaker |
| Duty Calls 705286 | 2% more damage of every school, Physical too, for each of five Oaths granted |
| Lightkeeper 560835 | A burst around the target from any tick. Its text says Condemn's, but its data has Blade of Faith's too |

## The rotation

The default rotation is the server's rules for spec 22 (`CoARotationData.h`). They have no Libram and no Eternal Blessing, and cast Oath Breakers from the first Oath. On the test character, in level 60 leather from dungeons and crafting, with a two-hander and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,440 | 1,460 |
| Cooldowns and Librams, Titanstrike, Condemn to three stacks, Blade of Faith from five Oaths, Righteous Lunge to five, Chastise, Reckoning | 1,850 | 1,810 |

## Not played yet

- Sacred Swing and Conviction: they follow a parry or a dodge.
- Armor of Faith: it answers Staffguard breaking.
- Disciplined Blows: it answers healing, and nobody is hurt.

## For players to check

- A training dummy log against the sim for the same build.
- How many Chastises fit in one chain.
