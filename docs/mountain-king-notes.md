# Mountain King: research notes

Step 1 of [adding-a-spec.md](adding-a-spec.md) for Mountain King (Primalist spec 60). These notes come from the
dump (`SPEC=60 go test ./coac/webdata -run TestSpecDump -v`) and the server scripts in
`src/server/coa/AscensionPrimalist*.cpp`. Nothing here is built yet.

The tree has 40 talents. Mountain King is a tank: much of it is avoidance, armor, threat and damage taken, and the
sim can't play that until the boss swings at the player (or a setting stands in for it).

## What the class code already has

`sim/primalist` already builds Seismic Spike (804433), Seismic Crash (803981), Primal Rush (500696), Earth's Rage
(806068, from Grovekeeper's Blessed by the Earth) and Aftershock (301086). Rock Barrier (503630) and Geode (804002)
are only listed in coverage and `untaken.go`.

## New abilities

| Talent | Spell | What the data says |
|---|---|---|
| Quake | 803974 | 2 charges, 8 s recharge (category 1119). Normalized weapon damage (e0 type 121) + 13 Nature (e2), 0.2 SP / 0.1 AP. Applies 520463 (−20% melee and ranged haste, 10 s). Script `spell_ascension_quaking_thane` |
| Mountain Hammer | 681130 | 60 s (category 162). 49 Physical, 0.355 SP / 0.155 AP, 5 s stun. Casting it grants Thane's Rage when Quaking Thane is taken |
| Earthen Avatar | 680421 | 180 s cooldown, lasts 20 s: +15% damage dealt (a79), +20% melee haste (a138), −20% damage taken (a87). The tooltip says 15% damage taken, the data says 20% |
| Mountain Fury | 806185 | 45 s, lasts 4 s, ticks every 2 s. Each tick: 806186, 892 Physical to up to 12 targets, 0.65 SP / 0.17 AP. The tooltip adds +125% of Stamina, which isn't in the bonus row, so it is a script. Each pull gives 807434 (−2% damage taken, 3 s, 5 stacks) |
| Seismic Smash | 300693 | 8 s, shares category 89 with Spike and Crash. 94 Physical (+16 die), the tooltip adds 22% AP + 50% Stamina. `AscensionPrimalistSeismicResources.cpp` grants Thane's Rage (804124) and Aftershock (301086) on cast |
| Judgement of The Three Hammers | 520466 | 60 s, lasts 15 s. Direct damage has a 20% chance to fire 520467: 3 hammers over 2 s, each 520468 (100 Physical, 0.325 SP / 0.278 AP). Damage takes Mountain Hammer's modifiers. Script `aura_ascension_primalist_judgement` |

**Thane's Rage (804124)** lasts 15 s. Its effects are e0 a137 Stamina (value 0) and e1 a268 (AP from 20% of
Stamina). `aura_ascension_thanes_rage` sets the +10% of Strength as Stamina. A metadata hook turns e0 into a flat
stat mod.

## Passives and procs

| Talent | Spell | What it does in the data |
|---|---|---|
| Mountain Giant (level 10) | 680395 | Auto attacks: 20% chance for Aftershock (301086). Aftershock today comes only from Grovekeeper's code: rework `AftershockID` first, so that both this and Seismic Smash can grant it |
| King of the Mountain (level 20) | 570183 | Parry, dodge and haste rating +15% of Strength (a220), AP +30% of Stamina |
| Stone Skin (level 30) | 806583 | Bleed immunity. Every 3 s it refreshes 573308, a damage mod (value 0, set by script) on Geode Barrage, Geode and the Seismics that scales with parry rating |
| Call of the Mountain (level 40) | 680406 | Dummy. `aura_ascension_mountain_threshold` (`AscensionPrimalistMountain.cpp`) casts 680472 when Earth's Rage reaches 5 stacks and removes it below 5: +5% parry, −5% damage taken, +5% damage |
| Mountain Avatar (level 50) | 707616 | Geode Barrage or Geode damage: 5% chance for Earthen Avatar for 5 s (712446), or +5 s if it is already up (712465) |
| Unyielding Form | 706161, 707808 | +3/6% parry and dodge, +25/50% armor from mail and plate |
| Seismically Efficient | 680413 | +5 rage on Seismic Crash, +2 on Seismic Spike (a107 misc 3, values 50 and 20) |
| Stone Soldier | 570157, 570225 | +30/60% off-hand damage (a122), +3/6% hit |
| Spiritbound | 681364 | Dodge or parry: +5 rage (521452) and −1 s on the three Seismics (681365) |
| Blessed by the Earth | 300695 | Primal Rush and Quake damage grant Earth's Rage. Already played for Grovekeeper; Quake needs adding to its spell list |
| Bash | 680964 | Auto attacks: 30% chance for 680949, 100% weapon damage and a 1 s stun |
| Tilling the Earth | 680409, 681375 | Bash chance +3/6%, expertise +5/10 |
| Everythings A Nail | 680405 | Mountain Hammer +50% damage |
| Hammer Time! | 681435 | Mountain Hammer hits up to 5 targets |
| Thane's Guidance | 680410 | Each auto attack takes 1 s off Mountain Hammer and Primal Rush (680411). `spell_ascension_thanes_guidance` |
| Stonebound | 680415 | Boon of the Turtle and Earth's Rage +50% |
| Mountain Thane | 680404, 681479 | +5/10% Stamina, Earth's Rage stacks +1/2 |
| Earthbreaker | 560147 | +10% melee haste, more Geode threat |
| Primal Guardian | 300728 | When Earthen Avatar, Bearskin (800094) or Rock Barrier (503630) ends, casts 503716 (+10% melee haste and parry, 15 s) (`AscensionPrimalistTalents.cpp`, `OnAuraRemove`) |
| Earthenforged Barrier | 680408 | Rock Barrier: +50% armor, −25% cost while it is up |
| Rock Solid | 681363 | Rock Barrier +5 charges |
| Quakeformer | 680419 | Wildclaw and Seismic casts: 25% chance to restore a Quake charge (680420, type 187) |
| Resources of the Earth | 560548 | +4% crit; crits give Replenishment (raid mana) |
| Mountain Mover | 805643 | Dodge or parry: a stack (10 s, max 5). Wildclaw spends them for −10% rage and +5% damage each |
| Improved Ursoc's Bellow | 560505 | Ursoc's Bellow +40% |
| Fury of the Earthmother | 680412 | Geode damage: 15% chance to add a Rock Barrier charge and 1 s |
| Earthmother's Protection | 560298 | Hand of the Earthmother −50% rage while Rock Barrier is up |
| Legacy of the Bronzebeards | 680424 | Earthen Avatar's effects doubled (a108 +100%) |
| Shattering | 520469 | Each Three Hammers hit: +1% crit chance and crit damage, 10 s, 10 stacks (520729) |
| Quaking Thane | 561193 | Thane's Rage when Quake hits 5 targets, or on a Mountain Hammer cast |
| Earthmaker | 560150 | Seismics −3 s cooldown. Seismic and Quake damage takes 1 s off Earthen Avatar (560151) |
| Earth Destroyer | 560508 | Mountain Fury −20 s cooldown, +4 s duration |

## Suggested order

1. Aftershock rework, then Seismic Smash, Quake, Mountain Hammer and Earthen Avatar (these plus Seismic Spike and
   Crash make the damage rotation).
2. The damage passives: King of the Mountain, Stone Soldier, Bash and Tilling the Earth, Thane's Guidance, Earthmaker,
   Quakeformer, Mountain Thane and Stonebound, Call of the Mountain, Thane's Rage and Quaking Thane, Legacy of the
   Bronzebeards, Mountain Avatar.
3. Judgement of The Three Hammers with Shattering; Mountain Fury with Earth Destroyer.
4. Tank parts (Unyielding Form, Spiritbound, Mountain Mover, Primal Guardian's parry, Rock Barrier, Stone Skin):
   these need the boss to attack the player. Until then, list them in coverage as not played.
