# Engravement: notes

Engravement is Runemaster (class 32) spec 61: two weapons, Weapon Engravings on both, and Runic Brand's mark that Runeblade blows up. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/runemaster`, which the other Runemaster specs share ([Riftblade](riftblade-notes.md), [Glyphic](glyphic-notes.md)). Every talent's status is in `sim/runemaster/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionRunemaster*.cpp`), not yet checked by players.

The proc chances and the numbers in `values_test.go` match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/runemaster.json` in the server's source).

## What every Runemaster spec shares

| Spell or talent | How the sim plays it |
|---|---|
| Weapon Engravings | One on each weapon, for the whole fight. Each rolls on every direct hit of the character's, whichever weapon it is on (live-2026-12-20, `RunemasterEngravingRollsForDamageHand`): swings, spells, what other spells and talents cast, and copies such as Icebound Momentum's. Damage over time rolls none, nor do the engravings' own hits and Genesis's release. The same engraving on both weapons rolls once |
| Which engravings | Ice and Air for Engravement, Air for Riftblade and Ice for Glyphic before the fight. A rotation that casts another puts it on the main hand first, then on the off hand |
| Fire 653022 | Firebrands stack and explode together 3 sec after the first one. The explosion crits with the spell crit chance |
| Ice 653264 | Its hit, and Icebound Momentum: 1% of all damage again for each of eight stacks |
| Air 653222 | 30% of the hit again, more with Forbidden Engraving and Ignis, then Runelord, 10% attack speed, and 10% cast speed for each weapon with it |
| Earth 653218 | Its hit on every enemy near |
| Water 653213 and Arcane 653265 | Water deals nothing: raid bosses have no mana. Arcane deals its hit, and not what it makes of healing |
| Runic Tattoos | The ones switched on in the planner. **Water is the one to have**: with Fire instead, Engravement and Glyphic run out of mana and deal a third as much or less, and Riftblade's best rotation deals a fifth less. Air has nothing for damage by itself, and makes Wind Walker work |
| Wind Walker 807376 | With Runic Tattoos: Air on, every 5 sec takes 5% of what's left of the cooldowns of Glacial Rune and the other Runes |
| Palm Sigils | Fire, Frost and Arcane need Runeshroud, or what lets the character do without it. Any direct hit of a spell uses one up, a copy's too, as on the server |
| Phase Out 500671 | Gives Runeshroud until the character's next hit |
| Runeshroud 500288 | "Start in stealth" in the settings has the fight begin in it, until the character's next hit. It holds its swings until then, or for 3 sec |
| What copies a hit | The copy takes the hit as dealt, which PvE Power has already scaled, and isn't scaled by it again (live-2026-12-20) |

## Engravement's own

| Talent or spell | How the sim plays it |
|---|---|
| Runic Brand 712299 | A hit for each weapon, and a mark that one Runeblade blows up, or three with Leyborn |
| Elemental Mastery 806711 | Each hit of Runic Brand has a 33% chance to put one of four spells in Primordial Blast's place, even while that is on its cooldown. **The server gives the four no attack power or spell power**, though their tooltips name 43.5% (and 151% for Stratus), so they deal less than the blast itself |
| Power Overwhelming 707876 | Resets Runic Brand. The server's buff for a sure crit has no duration, so it's gone before the brand is cast |
| Stone Savant 520917 | Two swings at once, whose own crits don't bring more |
| Primordial Strength 301149 | 30% of attack power as spell power |

## The rotation

The default rotation is the server's rules for spec 61 (`CoARotationData.h`), which put Fire in place of Ice and never cast Zenith, Convergence, Ley Power, Fists of Power or Runic Tempest. On the test character, in level 60 leather from dungeons and crafting with two one-handed weapons, Runic Tattoos: Water and Etching of the Leylines, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 2,740 | 2,600 |
| Every cooldown, Fist of the Ancients, Runic Brand, Runeblade, Primordial Blast, Glacial Rune, Elemental Burst | 6,100 | 6,060 |

With the second rotation, Fire and Air deal about half as much as Ice and Air: Ice rolls on Icebound Momentum's copies too, five times as often as when only its own weapon's hits rolled it.

## For players to check

- A training dummy log against the sim for the same build.
- How often each engraving goes off, Icebound Momentum's copies included.
- What Ignis, Lithos, Hydros and Stratus hit for.
