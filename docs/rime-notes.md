# Rime: notes

Rime is Necromancer (class 23) spec 36, a Frost caster that freezes its target with Ice Barrage and shatters it
with Glacial Impact, spending Runic Power. It runs on the generic player (`sim/coac/generic`). Its own code is in
`sim/necromancer/rime.go`, and every spec-tree talent's status is in `sim/necromancer/coverage.go`. It is
**Alpha**: built from the spell export and the server scripts, not yet checked by players.

## The rotation

The default rotation is the server's rules for spec 36 (`CoARotationData.h`), in order: Ice Barrage, Glacial
Impact, Lichfrost, then the cooldowns and utility (Glacial Tap, Death's Due, Greater Razorice and the minion
spells), then the wand.

- The minion spells (Animate, Raise and the Champions) summon minions, which the sim doesn't play yet, so they
  deal no damage.
- Harvest Plague isn't in the server's rules. Put at the top, the test character runs out of mana and does less
  than half the damage (334 DPS against 979).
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

## Other spells and talents

- **Lich Form 500981:** up from the start (it lasts until cancelled): more Frost damage, and Runic Power every
  5 sec. The rotation doesn't cast it.
- **Death's Due 807796:** a curse that, at its end, deals its second effect's value and twice spell power in
  Shadowfrost to a target below 20% health.
- **Glacial Tap 805369:** Runic Power, for mana.
- **Frozen Power 301303, Curse of the Lich 300240, Chilling Presence 300958:** Frost crit damage, Frost crit
  chance, and crit for the caster. The raid's share of Chilling Presence isn't simmed.
- **Spell modifiers:** the rest of the "changes to them" talents (see `coverage.go`).

## Not played yet

| Talent | What it needs |
|---|---|
| Tundra Warriors 92122, Death and Ice 560012 | Buff Undead minions |
| Refreshing Chill 300940, Frigid Winds 504357, Ner'zhul's Blessing 803797, Raising the Kirin Tor 805649 | Procs from Command spells, which need minions |
| Giant Bones 805427, Army of the North 561138 | Summon Rotting Frost Giants (Army also grants Runic Power) |
| Raise: Skeletal Mage 500331, Grave Mages 807937 | The Skeletal Mage and its Command |
| Dominion of Frost 537208 | Procs from minion crits |
| Blood and Ice 561164 | Scales with Skeletal Warriors and Rogues |
| Champion of Kel'thuzad 704676 | Champion spells' cooldowns during Lich Form |
| Crown's Call 805429 | Its Intellect is counted by the character sheet; its minion part isn't simmed |
| Harrowing Winds 705745 | Splash damage to other enemies; the sim fights one target |

No damage in the sim: Heartchill 801739 (an interrupt), Necrotic Chains 801733 and Command: Bonefreeze 504489
(crowd control).

The class tree's talents use the spec map's status, except Glacial Tap and Death's Due, which Rime's code plays.

## For players to check

- Whether the test character's mana problems are the character's gear or the sim: it often has nothing to cast.
- How often Permafrost and Soulfreeze proc in game, and whether Permafrost's charges go to Ice Barrage, Glacial
  Impact and Lichfrost as the sim spends them.
- Whether a volley cast with Permafrost up counts as on a Frozen target for its whole length.
- Whether Glacial Impact always crits at 10 Frozen Bodies, and whether the stacks are spent.
- Runic Power from Lich Form, Soulfreeze and Glacial Impact over a fight.
