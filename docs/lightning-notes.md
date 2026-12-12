# Lightning: notes

Lightning is Stormbringer (class 16) spec 15: a caster that builds Static with Shock and spends it on Call Lightning and Arm of Thorim. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/stormbringer`, which [Wind](wind-notes.md) shares. [Maelstrom](maelstrom-notes.md) has its own, in `maelstrom.go`. Every talent's status is in `sim/stormbringer/coverage_specs.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionStormbringer*.cpp`), not yet checked by players.

The values come from the spell export, and match the server's own test runs (`apps/coa-gameplay-test/conformance/classes/stormbringer.json`) within 2%, for every spell that deals damage. Where a share of spell power is only in those runs, the code says so.

## Static

Static goes to 100. Shock brings 20, Electrocute 20, Forked Lightning 5 for each enemy, a tick of Volt 2 and Charge 100. What a talent gives back for a spender comes just after the spender has taken its own.

At level 60, Discharge needs 20 Static though the server's table of costs doesn't list that rank: the spell asks for an aura the server only puts up from 20 (`CasterAuraSpell`).

## The class's spells

| Spell | How the sim plays it |
|---|---|
| Shock 504634 | The hit, then two ticks of 10% of it each, 15% with Voltaic Bursts, which nothing changes again |
| Electrocute 501428 | Only below 35% of the target's health, or with Electrocutioner |
| Conjure Storm 501420 | A hit, then six ticks on the ground. Cast over itself it only lasts longer, as on the server |
| Eye of the Storm 807585 | Four hits, a second apart, and a bigger one at the end |
| Body of Lightning 500041 | On the character itself: 15% of its mana, 1% more a second, and a hit with all the damage it deals, at most every 0.1 sec |
| Atmospheric Pressure 803565 | 3% more spell hit. The character stands within the 20 yards it reaches |
| Storm Ascendance 681110 | 20% more magic damage, 30% with Power Surge, for every school and not only Nature. 10 Static from a damaging spell, at most once a second |
| Thunder King 804591 | 5 Static a second. Call Lightning strikes two more enemies, for 70% of the one before each (the text says three, but the server counts the target among them). Each crit of a spell the character casts deals a Thunder Fist and brings Raging Storm, 3% haste, up to ten times |
| **Raging Storm 800014** | **It never ends on the server**, not even with Thunder King: its duration is none, and nothing takes it off. The sim keeps it for the fight |
| Storm Chaser 300612 | The server doesn't use it up, so every Call Lightning in its 10 sec is faster |
| Waterfall 806412 | Half a second off every cooldown of the class's spells for each crit |

## Lightning's own

| Talent or spell | How the sim plays it |
|---|---|
| Arm of Thorim 567520 | 20 ms longer to cast and 0.12% stronger for each Static there is as it begins. Superconductor adds 1% for each there is as it lands |
| Electrocutioner 92096 | 5% from each damaging spell. Each Static raises that by a twentieth, to 30% with a hundred. It has Electrocute ready, for any target, and the cast uses it up |
| Never Strikes Twice? 804828 | A quarter of the Electrocutes strike again, still with what Electrocutioner gives |
| Electrical Charge 704149 | 1% haste for each second the character stands still. At twenty, Charged Conduit: 25% more haste for 10 sec, with nothing using Static up. Then it starts over. The fight starts with none |
| Thorim's Gift 570173 | Three ticks of 15% of Arm of Thorim's hit |
| Flux Arc 705643 | 15% of a Call Lightning again, to its target and the other enemies that Forked Lightning or Arm of Thorim marked |
| Lightning Rod 300609 | Volt on one more enemy |
| Thunder Wave 705692 | One Forked Lightning in twenty brings it: half as much again to a target with Volt, which then lasts its full time again |
| Lightning Cage 560030 | 50 Static, and 20 more from each damaging spell for 30 sec |
| Sparks 301298 | 3% more crit chance on the target, and 10% more Nature damage, which its text doesn't name |
| Thundershocker 300610 | 30% more damage for the 4 sec after Eye of the Storm. A raid boss can't be rooted, but the damage is an effect of its own, which the server still puts on it |
| Thunderous 804827 | 150% more damage from the crits of every school but Physical, over the half that a spell's crit adds |

## The rotation

The default rotation is the server's rules for spec 15 (`CoARotationData.h`). They cast neither Storm Ascendance, Thunder King, Lightning Cage nor Body of Lightning, and they save Arm of Thorim and Call Lightning for a hundred Static. On the test character, in level 60 cloth from dungeons and crafting with a wand, Shocking Aegis and Call of the Storm, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 5,700 | 5,830 |
| Every cooldown, Charge below 20 Static, Volt kept up, Arm of Thorim and Call Lightning during Charged Conduit, Arm of Thorim with 80 Static, Call Lightning, Electrocute, Shock, then Discharge for mana | 8,410 | 8,300 |

**If Raging Storm ended with Thunder King, the second would deal about 7,660.**

## For players to check

- A training dummy log against the sim for the same build.
- Whether Raging Storm's haste stays after Thunder King ends.
- Whether Storm Chaser stays after a Call Lightning.
- Whether a raid boss takes more damage after Eye of the Storm with Thundershocker.
- What Arm of Thorim deals with a hundred Static and Superconductor: about 19,000 on the test character.
