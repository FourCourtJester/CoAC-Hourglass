# Rime: notes

Rime is Necromancer (class 23) spec 36, a Frost caster that freezes its target with Ice Barrage and shatters it
with Glacial Impact, spending Runic Power. It runs on the generic player (`sim/coac/generic`). Its own code is in
`sim/necromancer/rime.go`, and every spec-tree talent's status is in `sim/necromancer/coverage.go`. It is
**Alpha**: built from the spell export and the server scripts, not yet checked by players.

## The rotation

The default rotation is the server's rules for spec 36 (`CoARotationData.h`), in order: Ice Barrage, Glacial
Impact, Lichfrost, then the cooldowns and utility (Glacial Tap, Death's Due, Greater Razorice and the minion
spells), then the wand.

- Command: Undead and Army of the North aren't in the server's rules: put them in for the talents that answer them.
- Harvest Plague isn't in the server's rules. Put at the top, the test character runs out of mana and does less
  than half the damage (330 DPS against 937).
- Greater Razorice is cast once: it's an aura on the caster's raid, which the generic player now counts as one
  on the caster (`sim/coac/selfaura.go`).

## Runic Power

The sim keeps Runic Power beside mana: 100, more with Runic Reservoir. Lichfrost's energize, Glacial Impact
(Freeze Dry), Soulfreeze's ticks, Lich Form every 5 sec and Glacial Tap grant it, through their spell modifiers
(Bone Legion's +50% reaches Lichfrost's energize so). Ice Barrage costs 30.

## Frozen

- **Ice Barrage 801760:** after its cast, a volley of frost every quarter second (faster with Deathly Chill),
  then Frozen 804328 on its target for 4 sec.
- **Permafrost 704681:** Necromancer spells may grant 2 charges; Ice Barrage, Glacial Impact and Lichfrost spend
  one when cast, and treat the target as Frozen. A volley cast with Permafrost up counts as on a Frozen target.
- **Glacial Impact 704355:** cast only on a Frozen target (or with Permafrost). Its value and spell power, more
  per stack of Frozen Bodies and by the caster's Frost crit chance. It always crits at 10 Frozen Bodies, and with
  Glacier Lord 560852 on a Frozen target.
- **Crit against a Frozen target:** the server's class scripts 20000 and 20001 (crit chance and crit damage, for
  the spells of their mask) are read from the talents' auras.

## Procs

The server's frost damage scripts (`AscensionNecromancerEvents.cpp`), on the caster's Frost damage:

| Talent | How the sim plays it |
|---|---|
| Soulfreeze 572023 | On a Frozen target, a chance to cast Soulfreeze 801724: 3 ticks, each with Runic Power |
| Master Lich 560848 | Soulfreeze's ticks stack Frost damage taken from the caster on the target |
| Icecrown 531135 | A chance of a stack of crit chance taken on the target |
| Frozen Bodies 707562 | A crit grants a stack: Glacial Impact damage per stack |
| Arch Lich 707588 | A crit refunds a share of maximum mana |

## Minions and Commands

Rime raises the minions [animation-notes.md](animation-notes.md) describes, with 3 Life Force. By default the fight
starts with three Skeletal Rogues up, the first Raise in the rules.

| Talent | What the sim plays |
|---|---|
| Raise: Skeletal Mage 500331, Grave Mages 807937 | A mage that stays at range; 2 Life Force, or 1 |
| Tundra Warriors 92122 | 25% of spells give the minions 4% crit for 10 sec, three times at most |
| Refreshing Chill 300940, Frigid Winds 504357 | 20% of Commands, or 25%, reset Ice Barrage and make the next one instant |
| Ner'zhul's Blessing 803797 | Every third Command, the next Lichfrost crits |
| Raising the Kirin Tor 805649 | 40% of Commands give 10 Runic Power |
| Giant Bones 805427 | A Rotting Frost Giant for as long as Unholy Frenzy lasts |
| Army of the North 561138 | Six Rotting Frost Giants of 30 sec and 30 Runic Power with each, over 15 sec in which the minions' hits all crit |
| Dominion of Frost 537208 | A minion's crit has Unholy Frenzy ready 3 sec sooner, once a second |
| Blood and Ice 561164 | Ice Barrage deals 8% more for each Skeletal Warrior and Rogue |
| Death and Ice 560012 | 10% crit for the minions while a mage is up |
| Champion of Kel'thuzad 704676 | The Champions are ready twice as fast |
| Crown's Call 805429 | 10% or 20% more Frost damage from the minions |
| Harrowing Winds 705745 | Half of Glacial Impact's damage again to the enemies near its target, which may bring Soulfreeze |

The minions' Frost crits also give Frozen Bodies.

## Other spells and talents

- **Lich Form 500981:** up from the start (it lasts until cancelled): more Frost damage, and Runic Power every
  5 sec. The rotation doesn't cast it.
- **Death's Due 807796:** a curse that, at its end, deals its second effect's value and twice spell power in
  Shadowfrost to a target below 20% health.
- **Glacial Tap 805369:** Runic Power, for mana.
- **Frozen Power 301303, Curse of the Lich 300240, Chilling Presence 300958:** Frost crit damage, Frost crit
  chance, and crit for the caster. The raid's share of Chilling Presence isn't simmed.
- **Spell modifiers:** the rest of the "changes to them" talents (see `coverage.go`).

No damage in the sim: Heartchill 801739 (an interrupt), Necrotic Chains 801733 and Command: Bonefreeze 504489 (crowd control).

The class tree's talents, and numbers, are in [necromancer-notes.md](necromancer-notes.md).

## For players to check

- Whether the test character's mana problems are the character's gear or the sim: it often has nothing to cast.
- How often Permafrost and Soulfreeze proc in game, and whether Permafrost's charges go to Ice Barrage, Glacial
  Impact and Lichfrost as the sim spends them.
- Whether a volley cast with Permafrost up counts as on a Frozen target for its whole length.
- Whether Glacial Impact always crits at 10 Frozen Bodies, and whether the stacks are spent.
- Runic Power from Lich Form, Soulfreeze and Glacial Impact over a fight.
