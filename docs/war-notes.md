# War: notes

War is Knight of Xoroth (class 17) spec 18: blows with a two-handed weapon that build Demonfire, and spenders that take all of it. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/xoroth`, which the other Knight specs share ([Hellfire](hellfire-notes.md), [Defiance](defiance-notes.md)). Every talent's status is in `sim/xoroth/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionXoroth*.cpp`), not yet checked by players.

The spells' damage, what each Demonfire adds and the proc chances match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/knight_of_xoroth.json` in the server's source). `values_test.go` holds the numbers.

## What every Knight of Xoroth spec shares

| Spell or talent | How the sim plays it |
|---|---|
| Demonfire | Six at most. A spender takes all of it, and gives it back if every one of its hits misses, is dodged or is parried |
| What each Demonfire adds | Skulltaker and Implosion their whole damage again, Flames of Xoroth half of it, Hellmaw a fifth, Warbringer 18%, Melt 4% less armor, Hellrider a fifth more haste and time |
| Pestilences | One at a time, the fight beginning with the spec's: Death for War, Apocalypse for Hellfire, War for Defiance. Conquest and Famine only hinder |
| Demon's Blood | A stack and 3 Rage for each Physical melee hit, swings too. It never runs out in a fight |
| Hellrider, Hellstriker | Crits add 2 sec, up to its whole time, and come often enough that one cast lasts the fight |
| Dread | Ten stacks turn the next Meatsaw into Annihilation |
| Marks | The ones switched on in the planner stay on, and are never cast |
| Mounted Combat | Nothing: the character doesn't ride in the fight |
| Rage | 100, or 10 or 20 more with Ragefist |

## War's own

| Talent or spell | How the sim plays it |
|---|---|
| Skulltaker 803900 | 70% of the weapon's damage and 136 more, seven times over with six Demonfire. Decimation makes it crit, for twice the crit's bonus: three times a hit, where it was four (ADR 0028 of live-2026-12-20) |
| Brimstone Bludgeon 800710 | Sever's button: every enemy near, and the whole effect of the Pestilence. With Gorged it strikes again after a second, and its cooldown is 12 sec longer; the second blow leeches once, however many enemies it hits |
| Demonic Blade 704957 | Each spender renews the two Gores. A free Meatsaw follows once they're used or run out |
| Boundless Fury, Murderous Might | The data has Boundless Fury twice and Murderous Might for two spells only. The sim plays the server's: once, and for every spender |
| Burning Blade 524920 | Six melee crits and one more for each Demonfire, swings too. Attacks that don't crit keep its charges |
| Hellknight 800702 | Five stacks all along. Its global cooldowns stop at the server's least, 1 sec |

## The rotation

The default rotation is the server's rules for spec 18 (`CoARotationData.h`). They cast Skulltaker with any Demonfire, and never Unleash Pestilence, Decimation, Burning Blade or Hellrider. On the test character, in level 60 leather from dungeons and crafting, with a 3.5 sec two-handed sword and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 2,600 | 2,600 |
| Burning Rage, Demon Heart below two Demonfire, Unleash Pestilence, Hellrider once, Decimation, Burning Blade and Skulltaker at six Demonfire, Sever, Meatsaw (Annihilation), Gore, Chainwhip, Infernal Strike, Flesh Hook | 4,370 | 4,350 |

## For players to check

- A training dummy log against the sim for the same build.
- Whether Hellrider really lasts a whole fight with Hellstriker.
- Skulltaker with six Demonfire: it's nearly half of the damage.
