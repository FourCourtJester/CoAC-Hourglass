# Defiance: notes

Defiance is Knight of Xoroth (class 17) spec 17, a tank with a shield and Hellfire Imps. It shares its code, and the rules of Demonfire and the Pestilences, with [War](war-notes.md); start there. The sim measures its damage only. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Shieldgore 806874 | In Infernal Strike's place: Fire damage, with the character's block value |
| Hellfire Imps | Each swings every 2 sec for a quarter of the character's level and 10.5% of its attack power, 20% either way, and hits as often as the character does (ADR 0028 of live-2026-12-20). Hellfire Reprimand's Firebolt, after a swing that lands, deals 40% of Strength and can't crit. The Abyssal swings for 3.25 times as much, and its Firebolts for 2.4 |
| Call: Hellfire Imp 804883 | One imp for 12 sec, three with Imp Gang Boss. With Impcaller it's gone, and each Shieldgore brings one for 10 sec |
| Implosion 524897 | Harder for each Demonfire, with an imp for each |
| Hellfire Bellows 520292 | 20 Rage and a 15 sec cooldown, which the server gives it as it loads it, and 3 sec less for each Demonfire. It deals no more for them |
| Legion's Presence 804879 | 10% more damage, and two and a half times the imps' Firebolts. It doesn't raise their swings, on the server either |
| Hellfire Resolve 573035 | Strength from block rating: half of the gear's |
| What attacks on the character bring | Nothing: Brimstone Buckler, Demonfire Retaliation, Pestilent Retaliation, Forgefiend's Bulwark. A tank in a raid has more damage than this |

## The rotation

The default rotation is the server's rules for spec 17 (`CoARotationData.h`). On the test character, in level 60 leather from dungeons and crafting, with a mace, a shield and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,230 | 900 |
| Burning Rage, Demon Heart below two Demonfire, Unleash Pestilence, Legion's Presence, Curse of Xoroth, Call: Hellfire Abyssal and Call: Hellfire Imp on cooldown, Implosion and Skulltaker at six Demonfire, Shieldgore, Sever, Chainwhip, Meatsaw, Flesh Hook | 1,820 | 1,550 |

## For players to check

- A training dummy log against the sim for the same build.
