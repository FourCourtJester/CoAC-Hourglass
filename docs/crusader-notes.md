# Crusader: notes

Crusader is Templar (class 19) spec 24: a two-hander, Argent Blade, and Scourgebane from nearly every hit. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/templar`, which the other Templar specs share ([Zealot](zealot-notes.md), [Oathkeeper](oathkeeper-notes.md)). Every talent's status is in `sim/templar/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionTemplar*.cpp`), not yet checked by players.

The rolls of the spells, what every kind of Oath adds to them, the proc chances and five whole strikes match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/templar.json` in the server's source). `values_test.go` holds the numbers.

## What every Templar spec shares

### The Oath Chain

Righteous Lunge, Holy Cleave, Condemn, Vindication and Divine Fury each grant an Oath of their own kind. The chain runs out 15 sec after its **first** Oath, and takes them all with it: more Oaths don't renew it. The chain counts to ten, but the server's scripts go on giving Oaths after that, up to ten of each kind, so the sim does too. Deep Meditation makes it 20 sec, and Titanstrike adds 3. Oathkeeper's Keeping the Oath is the exception: there each Oath starts the chain's time again, and after ten Oaths no more come until it runs out (ADR 1714).

Chastise, Blade of Faith, Righteous Upheaval, Reckoning and Righteous Tempest are Oath Breakers. They can only be cast during a chain, count every Oath held, and take them.

| Oath from | What it does while held | For an Oath Breaker | For Blade of Faith's ticks |
|---|---|---|---|
| Righteous Lunge | 5% more damage from abilities | 35% more, its own 5% counted | 30% more |
| Condemn | 3% crit chance | 30% more | 25% more |
| Holy Cleave | Abilities strike one more enemy | 30% more, from a hidden spell, 805136 | 25 more damage |
| Vindication, Divine Fury | 20% chance of Zealotry from abilities | 30% more | 25% more |
| Retribution (talents) | 5% more crit damage | 30% more | 30% more |

Those are for one Oath, and ten of them are ten times as much. They add up with each other, but for Blade of Faith, where Righteous Lunge's and Retribution's are added, then multiplied by Condemn's and Vindication's.

### Condemn

It stacks three times, or four with Tyr's Blessing. Each Oath of Righteous Lunge held as Condemn is cast has every stack raise what Condemn, Righteous Lunge, Holy Cleave and Vindication deal to that target by 5%, until it's cast again. With seven of them and four stacks, that's 140% more. It comes from the spells' data, and no tooltip says it.

### Spells

| Spell | How the sim plays it |
|---|---|
| Righteous Lunge, Holy Cleave | The flat damage is raised by the weapon's percent, as the server goes through them in order |
| Titanstrike 806835 | Below 35% health |
| Blade of Faith 803880 | Ten ticks that can crit, with the crit chance as it's cast |
| Librams | One is up at a time. Consecration strikes for each hit of an ability, and of Zealotry |
| Testament of Hope 1397742 | The copies swing as often as the character does as they come, for half its weapon's damage and a level 60 creature's own attack power |

## Crusader's own

| Talent or spell | How the sim plays it |
|---|---|
| Scourgebane 801832 | From a fifth of all direct hits, never from itself, and with every Argent Blade. It always crits the undead |
| Warrior of Dawn 560648 | From a tenth of melee hits: the next Argent Blade at once, for half the Energy. One that comes from the Argent Blade using it up stays for the next |
| Scarlet Hammer 807035 | In Argent Blade's place after one that used Warrior of Dawn, on the same button. Argent Blade's own cooldown goes on meanwhile. The target's armor counts 10% less for 30 sec |
| Righteous Tempest 807274 | Six strikes in 5 sec, with the Oaths held as it starts. The character swings meanwhile but casts nothing |
| Aggramar's Rage 560650 | Crit chance for Holy spells alone, as on the server |
| Radiant Blade 524822 | Half as much again for all that Righteous Lunge's Oath does, what it adds to Oath Breakers too |
| Testament of Strength 300514 | Three Titanstrikes on any target, 4 sec apart |

## The rotation

The default rotation is the server's rules for spec 24 (`CoARotationData.h`). It casts Oath Breakers whenever it can, has no Condemn while one is ticking, and no cooldown but Divine Force. On the test character, in level 60 leather from dungeons and crafting, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 2,860 | 2,790 |
| Cooldowns and Librams, Titanstrike, Argent Blade, Condemn again at seven Oaths, Blade of Faith and High General's Chastise from eight, Chastise at ten, Righteous Lunge | 3,860 | 3,870 |

## Not played yet

- Crusader's Brand: it answers the target's own hits, and the sim's boss doesn't attack the character.
- Divine Charge: it's for outdoors.

## For players to check

- A training dummy log against the sim for the same build.
- How hard Righteous Lunge hits a target whose Condemn was renewed with several Oaths of Righteous Lunge held.
- Whether an eleventh Oath counts.
- Whether Scarlet Hammer can be cast while Argent Blade is on cooldown.
- Whether auto attacks go on during Righteous Tempest.
