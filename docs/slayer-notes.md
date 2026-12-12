# Slayer: notes

Slayer is Felsworn (class 14) spec 8: strikes with both weapons, Dancing Blades from their crits, and an Inner Demon that Azzinoth's Assault keeps up. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/felsworn`, which the other Felsworn specs share ([Infernal](infernal-notes.md), [Tyrant](tyrant-notes.md)). Every talent's status is in `sim/felsworn/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionFelsworn*.cpp`), not yet checked by players.

The spells' damage, with no more than their usual stats and with a lot of one, and the proc chances match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/felsworn.json` in the server's source). `values_test.go` holds the numbers.

## What every Felsworn spec shares

| Spell or talent | How the sim plays it |
|---|---|
| Felfury | Six at most. Felheart gives 1% haste for each |
| Inner Demon 804216 | Takes all the Felfury, for 5 sec each and 10% more damage. Cast again while it's up, it adds to what's left, up to 30 sec; what other spells add can go past that |
| Twin Slice 547211 | A strike with each hand, worth a Felfury. The off hand has half its weapon's damage, before talents |
| Sargeron Smite 501321 | 20 Energy for each hit. With Inner Demon it strikes again for all of its damage, for 20 more |
| Chaos Rush, Fel Torpedo | Three charges, 10 sec apart. The sim has the character dash to and fro by its target and lose no time |
| Banes | One at a time on a target, each worth a Felfury. Bane of Betrayal counts what its target casts, so it's never cast |
| Sunder 705121 | Its first blast and the fire it leaves. The other two land farther out than the sim's enemies stand |
| Blood of Mannoroth, Annihilation, Immolation Aura | They cost the character health, which the sim doesn't count |

## Slayer's own

| Talent or spell | How the sim plays it |
|---|---|
| Azzinoth's Assault 803475 | Adds 3 sec to Inner Demon, so cast often enough it never ends |
| Annihilan Strike 572804 | Surely crits above 75% health. With Whirling Vengeance its targets take twice the damage for 15 sec after Fury Unleashed, which only the data says |
| Dancing Blades 92087 | The off hand on five enemies for each crit of a melee ability, Immolation Aura left out |
| Twin Fury 801892 | A Felfury for each hand's crit, so up to two a cast |
| Fury of the Illidari 561216 | Two charges, 90 sec apart, with Inner Demon up. Its strikes have the weapons' damage alone, without what Twin Slice adds |
| Felcaked Blades 574145 | 75% of an auto attack's crit again. The Agility counts twice for Twin Slice's main hand, as the server's script works out |
| Scars of Suffering 570158 | Attack power against its target. The sim gives it to the character while any enemy has it |
| Reckless Assault 804610 | Nothing: raid bosses can't be slowed |

## The rotation

The default rotation is the server's rules for spec 8 (`CoARotationData.h`). They have no Inner Demon, Twin Slice or Immolation Aura. On the test character, in level 60 leather from dungeons and crafting, with two 2.7 sec swords and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 2,000 | 1,940 |
| Blood of Mannoroth, Annihilation and Felhoof Charge on cooldown, Immolation Aura kept up, Inner Demon at six Felfury, Fury of the Illidari below three, Chaos Rush for Pit Lord's Rage, Annihilan Strike, Fury Unleashed, Sargeron Smite with Nether Champion, Azzinoth's Assault, Twin Slice | 4,640 | 5,370 |

Nether Champion's side is better by a lot, once Sargeron Smite is cast for it.

## For players to check

- A training dummy log against the sim for the same build.
- Whether Azzinoth's Assault really keeps Inner Demon up for a whole fight.
- Whether Immolation Aura pulses for 265 with 311 attack power, as measured: it's a tenth of the damage.
