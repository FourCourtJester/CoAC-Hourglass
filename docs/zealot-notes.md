# Zealot: notes

Zealot is Templar (class 19) spec 23: two one-handers, and an off hand that strikes with Zealotry after nearly everything. Its code is in `sim/templar`. What it shares with the other Templar specs, the Oath Chain first of all, is in [Crusader's notes](crusader-notes.md). It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## How it plays

| Talent or spell | How the sim plays it |
|---|---|
| Zealotry 801450 | 80% of the off hand's weapon damage, normalized, as Holy damage. The server halves an off hand's Physical damage only, so Zealotry has the whole of it. It comes from every off hand hit, each Vindication, and a fifth of abilities' hits for each of Vindication's Oaths |
| Calm Combatant 705281 | Half of attack power as Holy spell power, which all of the Templar's damage counts. The character sheet has it on a line of its own, for Holy alone |
| Divine Fury 500689 | In Vindication's place after ten Zealotries, on the same button, for nothing |
| Righteous Upheaval 572027 | 10% more for each Zealotry of the chain, or 20% with Holy Upheaval, and what the Oaths add, all added up |
| Blessing of Aggramar 300502 | An Oath Breaker at ten Oaths gives Blade of Faith its full time again, with the damage it had. So one cast at ten Oaths can stay up all fight. Its data also makes Righteous Upheaval free |
| Might of Aggramar 803163 | Condemn and Blade of Faith cast while it's up tick up to twice as often |
| Iron Penance 523712 | For the Templar's Physical spells. The server leaves auto attacks out |
| Heaven's Finest 806516 | Twice the Energy for 8 sec at six stacks, again and again while they last |
| Unbroken Creed 804932 | An auto attack for each stack when an Oath Breaker or Divine Fury comes |
| Norgannon's Wrath 524739 | Lands 1.5 sec after the cast. The character goes on fighting meanwhile |
| Devotion of Khaz'goroth 560096 | 10% melee haste, always up, and half a second off the Librams for each swing that hits |

## The rotation

The default rotation is the server's rules for spec 23 (`CoARotationData.h`). They have no Blade of Faith, no Libram and no Force of Golganneth. On the test character, in level 60 leather from dungeons and crafting, with two 2.7 sec maces and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 2,020 | 1,940 |
| Cooldowns and Librams, Blade of Faith and Righteous Upheaval at ten Oaths, Righteous Lunge to five, Condemn at five, Condemn to three stacks, Vindication | 4,470 | 4,500 |

Over a quarter of the second is one Blade of Faith that Blessing of Aggramar keeps up for the whole fight, so it's the first thing to check in game.

## For players to check

- A training dummy log against the sim for the same build.
- Whether Blessing of Aggramar keeps a strong Blade of Faith's damage as it renews it.
- Whether Zealotry hits for 80% of the off hand's whole weapon damage, or of the half a swing has.
- Whether Vindication brings Zealotry each time. A player's report in the server's source says only the off hand's swings do, and its scripts say Vindication does too.
