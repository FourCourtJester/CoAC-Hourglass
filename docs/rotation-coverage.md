# Rotation coverage

Written by `go test ./sim/coac/webdata -run TestRotationCoverage -update` from the web data
(dataVersion `e4569de16cda0754`). Do not edit by hand.

Each spec's rotation rules from the server (`server.rotationRules`), resolved against the data at
the data's level, as `coac.RotationUnit` builds the default rotation. A spec is read with every
talent of its trees, so a rule resolves when any build can cast it. For a spec to get its
default rotation in the sim, its class's code has to build each resolved spell; an unresolved
rule names a spell the data has no class spell or talent for.

- **Assist:** the server's `.rotation` command casts it (`SpellData.AssistCasts`).
- **Ticks:** the rotation waits for its own copy to end on the target.
- **Never:** the condition never holds in the sim (the player's own health).

1571 rules for 70 specs; 1555 resolve to a spell.

## Summary

| Class | Spec | Rules | Resolved | Assist | Fallback | Unresolved |
|---|---|---:|---:|---:|---|---|
| Barbarian | Brutality (2) | 15 | 15 | 9 | Decapitate (573228) |  |
| Barbarian | Headhunting (1) | 21 | 21 | 15 | Gutspiller (806887) |  |
| Barbarian | Ancestry (3) | 15 | 15 | 6 | Throw Weapon (572614) |  |
| Witch Doctor | Voodoo (5) | 26 | 26 | 7 | Hexfire (573026) |  |
| Witch Doctor | Brewing (6) | 26 | 26 | 1 | Malefic Wrath (572336) |  |
| Witch Doctor | Shadowhunting (4) | 24 | 24 | 4 | Spirit Eclipse (811117) |  |
| Felsworn | Slayer (8) | 20 | 20 | 5 | Azzinoth's Assault (803475) |  |
| Felsworn | Infernal (7) | 14 | 14 | 8 | Bane of Chaos (706420) |  |
| Felsworn | Tyrant (9) | 22 | 22 | 4 | Twin Slice (547211) |  |
| Witch Hunter | Boltslinger (10) | 24 | 24 | 9 | Heartseeking Bolt (807284) |  |
| Witch Hunter | Houndmaster (11) | 23 | 23 | 6 | Quickdraw (806851) |  |
| Witch Hunter | Black Knight (97) | 23 | 23 | 5 | Darkslayer (681203) |  |
| Witch Hunter | Inquisition (12) | 24 | 24 | 7 | Purifier's Edge (802434) |  |
| Stormbringer | Lightning (15) | 26 | 26 | 7 | Shock (504634) |  |
| Stormbringer | Wind (13) | 26 | 26 | 3 | Shock (504634) |  |
| Stormbringer | Maelstrom (14) | 28 | 28 | 7 | Stormflow (572866) |  |
| Knight of Xoroth | War (18) | 23 | 23 | 7 | Skulltaker (803900) |  |
| Knight of Xoroth | Hellfire (16) | 17 | 17 | 6 | Skulltaker (803900) |  |
| Knight of Xoroth | Defiance (17) | 23 | 23 | 4 | Skulltaker (803900) |  |
| Guardian | Vanguard (21) | 21 | 21 | 5 | Pulverize (573292) |  |
| Guardian | Inspiration (20) | 26 | 25 | 5 | Pulverize (573292) | Ballad of the Conqueror |
| Guardian | Gladiator (19) | 23 | 23 | 5 | Centurion Strike (802738) |  |
| Templar | Zealot (23) | 24 | 23 | 7 | Vindication (573324) | Divine Fury |
| Templar | Oathkeeper (22) | 21 | 21 | 6 | Holy Cleave (573049) |  |
| Templar | Crusader (24) | 14 | 14 | 6 | Holy Cleave (573049) |  |
| Bloodmage | Sanguine (26) | 25 | 25 | 8 | Bloodbolt (578305) |  |
| Bloodmage | Accursed (27) | 25 | 24 | 7 | Bloodbolt (578305) | Crimson Maw |
| Bloodmage | Fleshweaver (25) | 28 | 28 | 5 | Bloodbolt (578305) |  |
| Bloodmage | Eternal (99) | 22 | 22 | 3 | Bloodbolt (578305) |  |
| Ranger | Archery (28) | 16 | 16 | 7 | Quick Shot (572732) |  |
| Ranger | Brigand (30) | 16 | 16 | 8 | Ravage (803864) |  |
| Ranger | Farstrider (29) | 27 | 27 | 13 | Emerald Arrow (806924) |  |
| Chronomancer | Infinite (32) | 25 | 25 | 7 | Discordance (582760) |  |
| Chronomancer | Time (31) | 19 | 19 | 3 | Discordance (582760) |  |
| Chronomancer | Artificer (33) | 23 | 23 | 6 | Discordance (582760) |  |
| Necromancer | Death (34) | 28 | 28 | 7 | Lichfrost (501978) |  |
| Necromancer | Rime (36) | 28 | 28 | 5 | Ice Barrage (501997) |  |
| Necromancer | Animation (35) | 30 | 30 | 6 | Lichfrost (501978) |  |
| Pyromancer | Incineration (38) | 25 | 22 | 7 | Flames of Neltharion (572622) | Ascension of Ragnaros, Ascension of Thaurissan, Ascension of Executus |
| Pyromancer | Flameweaving (37) | 25 | 22 | 3 | Flames of Neltharion (572622) | Ascension of Ragnaros, Ascension of Thaurissan, Ascension of Executus |
| Pyromancer | Draconic (39) | 30 | 24 | 10 | Flames of Neltharion (572622) | Echo of Nozdormu, Echo of Nozdormu, Echo of Nozdormu, Ascension of Ragnaros, Ascension of Thaurissan, Ascension of Executus |
| Cultist | Godblade (42) | 22 | 22 | 4 | Hammer of Twilight (806830) |  |
| Cultist | Corruption (41) | 30 | 30 | 10 | Hammer of Twilight (806830) |  |
| Cultist | Dreadnought (96) | 23 | 23 | 3 | Hammer of Twilight (806830) |  |
| Cultist | Heretic (40) | 24 | 24 | 5 | Hammer of Twilight (806830) |  |
| Starcaller | Moon Guard (100) | 15 | 15 | 5 | Moon Arrow (803925) |  |
| Starcaller | Sentinel (44) | 14 | 14 | 5 | Moon Arrow (803925) |  |
| Starcaller | Moon Priest (43) | 26 | 26 | 5 | Moon Arrow (803925) |  |
| Starcaller | Warden (45) | 9 | 9 | 5 | Moon Arrow (803925) |  |
| Sun Cleric | Piety (46) | 25 | 25 | 12 | Gavel of Grace (807987) |  |
| Sun Cleric | Valkyrie (47) | 23 | 23 | 8 | Gavel of Grace (807987) |  |
| Sun Cleric | Blessings (98) | 21 | 21 | 2 | Gavel of Grace (807987) |  |
| Sun Cleric | Seraphim (48) | 19 | 19 | 4 | Gavel of Grace (807987) |  |
| Tinker | Demolition (49) | 28 | 28 | 4 | Bomb Toss (547209) |  |
| Tinker | Invention (51) | 22 | 22 | 0 | Sticky Bomb (502564) |  |
| Tinker | Mechanics (50) | 31 | 31 | 5 | Mechsuit: Combustion (803444) |  |
| Venomancer | Rot (54) | 24 | 24 | 7 | Hivebreak (572038) |  |
| Venomancer | Stalking (53) | 22 | 21 | 7 | Rotfang (807605) | Widow's Kiss |
| Venomancer | Fortitude (52) | 23 | 23 | 6 | Hivebreak (572038) |  |
| Venomancer | Vizier (101) | 25 | 25 | 5 | Hivebreak (572038) |  |
| Reaper | Harvest (56) | 26 | 26 | 7 | Reap (573303) |  |
| Reaper | Soul (55) | 22 | 22 | 7 | Reap (573303) |  |
| Reaper | Domination (57) | 23 | 23 | 6 | Reap (573303) |  |
| Primalist | Wildwalker (59) | 19 | 19 | 8 | Stoneshard (681536) |  |
| Primalist | Mountain King (60) | 20 | 20 | 7 | Stoneshard (681536) |  |
| Primalist | Geomancy (95) | 23 | 23 | 9 | Stoneshard (681536) |  |
| Primalist | Grovekeeper (58) | 29 | 29 | 7 | Stoneshard (681536) |  |
| Runemaster | Glyphic (62) | 20 | 20 | 10 | Glyphic Ruin (572120) |  |
| Runemaster | Engravement (61) | 10 | 10 | 6 | Runic Brand (712307) |  |
| Runemaster | Riftblade (63) | 12 | 12 | 5 | Elemental Burst (502834) |  |

## Rules by spec

### Barbarian: Brutality (2)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Crush | Ready | 501009 |  |  |
| 2 | Smash | Ready | 501034 | yes |  |
| 3 | Decapitate | Ready | 573228 | yes |  |
| 4 | Break | MissingDebuff Break | 560934 |  |  |
| 5 | Ancestral Strike | Ready | 802450 | yes |  |
| 6 | Barbaric Whirl | Ready | 500453 |  |  |
| 7 | Brutal Swing | Ready | 501001 | yes |  |
| 8 | Onslaught | Ready | 801758 |  |  |
| 9 | Headbutt | Ready | 520711 | yes |  |
| 10 | Killing Spree | Ready | 850043 |  |  |
| 11 | Storm of Steel | Ready | 800637 | yes |  |
| 12 | Headhunter's Spear | Ready | 503406 | yes |  |
| 13 | Whirling Advance | Ready | 504916 |  |  |
| 14 | Throw | Ready | 2764 | yes |  |
| 15 | Throw Weapon | Ready | 572614 | yes |  |

### Barbarian: Headhunting (1)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Ancestral Roar | SelfHealth 65 (self only) (never) | 501062 |  |  |
| 2 | Gutspiller | MissingDebuff Gutspiller | 806887 | yes | yes |
| 3 | Berserker Axe | Ready | 503413 | yes |  |
| 4 | Barbed Spear | Resource energy 80 | 560558 | yes |  |
| 5 | Headhunter's Spear | HasAura Unbridled Rage | 503406 | yes |  |
| 6 | Headhunter's Spear | HasAura You Want Axe? | 503406 | yes |  |
| 7 | Headhunter's Spear | HasAura Onslaught | 503406 | yes |  |
| 8 | Headhunter's Spear | HasAura Battle Vigor | 503406 | yes |  |
| 9 | Barbed Spear | Ready | 560558 | yes |  |
| 10 | Headhunter's Spear | Ready | 503406 | yes |  |
| 11 | Throw Weapon | Ready | 504217 | yes |  |
| 12 | Smash | Ready | 501034 | yes |  |
| 13 | Barbaric Whirl | Ready | 500453 |  |  |
| 14 | Ancestral Strike | Ready | 802450 | yes |  |
| 15 | Impaling Spear | Ready | 503092 |  |  |
| 16 | Berserker Rush | Ready | 561013 |  |  |
| 17 | Hodir's Wrath | Ready | 800152 |  |  |
| 18 | Maiming Spear | Ready | 806892 | yes |  |
| 19 | Headbutt | Ready | 520711 | yes |  |
| 20 | Whirling Advance | Ready | 504916 |  |  |
| 21 | Throw | Ready | 2764 | yes |  |

### Barbarian: Ancestry (3)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Breath of The North | Ready | 802391 |  |  |
| 2 | Ale of The God-King | Ready | 573064 |  |  |
| 3 | Keg Smash | Ready | 572331 | yes |  |
| 4 | Smash | Ready | 501034 | yes |  |
| 5 | Onslaught | Ready | 801758 |  |  |
| 6 | Hodir's Wrath | Ready | 800152 |  |  |
| 7 | Barbaric Whirl | Ready | 500453 |  |  |
| 8 | Break | MissingDebuff Break | 560934 |  |  |
| 9 | Clanlord's Totem | Ready | 804737 |  |  |
| 10 | Ancestral Strike | Ready | 802450 | yes |  |
| 11 | Warband | Ready | 560883 |  |  |
| 12 | Headhunter's Spear | Ready | 503406 | yes |  |
| 13 | Tavern Brawl! | Ready | 804456 |  |  |
| 14 | Frozen Tankard | Ready | 807809 | yes |  |
| 15 | Headbutt | Ready | 520711 | yes |  |

### Witch Doctor: Voodoo (5)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Hex of Malice | MissingDebuff Hex of Malice | 504608 | yes | yes |
| 2 | Hexfire | Ready | 573026 | yes |  |
| 3 | Shadow Puppets | Ready | 501087 | yes |  |
| 4 | Spirit Idol | Mana 15 | 500961 |  |  |
| 5 | Bad Juju | Ready | 501181 | yes |  |
| 6 | Malefic Wrath | Ready | 572336 | yes |  |
| 7 | Mimic Ward | Ready | 707162 |  |  |
| 8 | Veil of Darkness | Ready | 802100 | yes |  |
| 9 | Mojo Cauldron | Ready | 807908 |  |  |
| 10 | Big Bad Voodoo | Ready | 802719 |  |  |
| 11 | Greater Resourceful Wuju | Ready | 800195 |  |  |
| 12 | Rite of the Loa | Ready | 575025 |  |  |
| 13 | Allcure Elixir | Ready | 804049 |  |  |
| 14 | Mana Jinx | Ready | 801925 |  |  |
| 15 | Spiritual Recall | Ready | 583092 |  |  |
| 16 | Resourceful Wuju | Ready | 578344 |  |  |
| 17 | Shadowflare | Ready | 501146 |  |  |
| 18 | Spirit in a Bottle | Ready | 501212 |  |  |
| 19 | Stasis Ward | Ready | 801678 |  |  |
| 20 | Concoct Rejuvenating Mojo | Ready | 572415 |  |  |
| 21 | Reclaim Soul | Ready | 803624 |  |  |
| 22 | Power Wuju | Ready | 707676 |  |  |
| 23 | Brew Stew | Ready | 807056 |  |  |
| 24 | Brew Cocktail | Ready | 807076 |  |  |
| 25 | Shoot | Ready | 3018 | yes |  |
| 26 | Wand | Ready | 5019 |  |  |

### Witch Doctor: Brewing (6)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Spirit in a Bottle | TargetHealth 25 | 501212 |  |  |
| 2 | Potion Toss | TargetHealth 25 | 573435 |  |  |
| 3 | Spirit in a Bottle | TargetHealth 65 | 501212 |  |  |
| 4 | Potion Toss | TargetHealth 65 | 573435 |  |  |
| 5 | Loa's Brew | TargetHealth 65 | 501205 |  |  |
| 6 | Spirit Idol | Mana 15 | 500961 |  |  |
| 7 | Spirit Link Idol | Ready | 706369 |  |  |
| 8 | Mimic Ward | Ready | 707162 |  |  |
| 9 | Arcane Brew | Ready | 801689 |  |  |
| 10 | Mojo Cauldron | Ready | 807908 |  |  |
| 11 | Big Bad Voodoo | Ready | 802719 |  |  |
| 12 | Greater Resourceful Wuju | Ready | 800195 |  |  |
| 13 | Rite of the Loa | Ready | 575025 |  |  |
| 14 | Allcure Elixir | Ready | 804049 |  |  |
| 15 | Mana Jinx | Ready | 801925 |  |  |
| 16 | Spiritual Recall | Ready | 583092 |  |  |
| 17 | Resourceful Wuju | Ready | 578344 |  |  |
| 18 | Shadowflare | Ready | 501146 |  |  |
| 19 | Spirit in a Bottle | Ready | 501212 |  |  |
| 20 | Stasis Ward | Ready | 801678 |  |  |
| 21 | Concoct Rejuvenating Mojo | Ready | 572415 |  |  |
| 22 | Reclaim Soul | Ready | 803624 |  |  |
| 23 | Power Wuju | Ready | 707676 |  |  |
| 24 | Shoot | Ready | 3018 | yes |  |
| 25 | Brew Stew | Ready | 807056 |  |  |
| 26 | Wand | Ready | 5019 |  |  |

### Witch Doctor: Shadowhunting (4)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Spirit Idol | Mana 15 | 500961 |  |  |
| 2 | Shadowflare | MissingDebuff Shadowflare | 501146 |  |  |
| 3 | Spirit Eclipse | AuraStacks Spirit 5 | 811117 | yes |  |
| 4 | Spirit Glaive | Ready | 562719 |  |  |
| 5 | Veil of Darkness | Ready | 802100 | yes |  |
| 6 | Mimic Ward | Ready | 707162 |  |  |
| 7 | Reclamation | Ready | 572383 | yes |  |
| 8 | Mojo Cauldron | Ready | 807908 |  |  |
| 9 | Big Bad Voodoo | Ready | 802719 |  |  |
| 10 | Greater Resourceful Wuju | Ready | 800195 |  |  |
| 11 | Rite of the Loa | Ready | 575025 |  |  |
| 12 | Allcure Elixir | Ready | 804049 |  |  |
| 13 | Mana Jinx | Ready | 801925 |  |  |
| 14 | Spiritual Recall | Ready | 583092 |  |  |
| 15 | Resourceful Wuju | Ready | 578344 |  |  |
| 16 | Spirit in a Bottle | Ready | 501212 |  |  |
| 17 | Stasis Ward | Ready | 801678 |  |  |
| 18 | Concoct Rejuvenating Mojo | Ready | 572415 |  |  |
| 19 | Reclaim Soul | Ready | 803624 |  |  |
| 20 | Power Wuju | Ready | 707676 |  |  |
| 21 | Brew Stew | Ready | 807056 |  |  |
| 22 | Brew Cocktail | Ready | 807076 |  |  |
| 23 | Shoot | Ready | 3018 | yes |  |
| 24 | Wand | Ready | 5019 |  |  |

### Felsworn: Slayer (8)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Annihilan Strike | Ready | 572804 | yes |  |
| 2 | Azzinoth's Assault | Ready | 803475 | yes |  |
| 3 | Felbane | Ready | 525001 |  |  |
| 4 | Fury of the Illidari | Ready | 561216 |  |  |
| 5 | Manaburn | Ready | 805248 | yes |  |
| 6 | Blood of Mannoroth | Ready | 802075 |  |  |
| 7 | Bane of Betrayal | MissingDebuff Bane of Betrayal | 712483 | yes | yes |
| 8 | Illidari Intuition | Ready | 501329 |  |  |
| 9 | Slayer's Pact | Ready | 803343 |  |  |
| 10 | Bane of Power | Ready | 707902 |  |  |
| 11 | Consume Magic | Ready | 800353 |  |  |
| 12 | Enslave Elemental | Ready | 954534 |  |  |
| 13 | Betray | Ready | 804220 |  |  |
| 14 | Demonfire Pact | Ready | 800031 |  |  |
| 15 | Man'ari Intuition | Ready | 523483 |  |  |
| 16 | Cripple | Ready | 704371 |  |  |
| 17 | Legionfel Pact | Ready | 804764 |  |  |
| 18 | Bane of Fire | Ready | 707901 |  |  |
| 19 | Vengeful Pact | Ready | 803885 |  |  |
| 20 | Fel Fireball | Ready | 501288 | yes |  |

### Felsworn: Infernal (7)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Inner Demon | AuraStacks Felfury 6 | 804216 |  |  |
| 2 | Ruin | HasAura Sculptor of Doom | 501298 | yes |  |
| 3 | Bane of Fire | MissingDebuff Bane of Fire | 707901 |  |  |
| 4 | Blood of Mannoroth | Ready | 802075 |  |  |
| 5 | Sargeron Smite | AuraStacks Inner Demon 1 | 501321 | yes |  |
| 6 | Fel Fireball | Ready | 501288 | yes |  |
| 7 | Ruin | Ready | 501298 | yes |  |
| 8 | Felwrath | Ready | 520693 | yes |  |
| 9 | Infernal | Ready | 560284 |  |  |
| 10 | Consume Magic | Ready | 800353 |  |  |
| 11 | Throw | Ready | 2764 | yes |  |
| 12 | Twin Slice | Ready | 547211 | yes |  |
| 13 | Shoot | Ready | 3018 | yes |  |
| 14 | Wand | Ready | 5019 |  |  |

### Felsworn: Tyrant (9)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Inner Demon | AuraStacks Felfury 4 | 804216 |  |  |
| 2 | Felbane | Ready | 525001 |  |  |
| 3 | Felrend | Ready | 563268 |  |  |
| 4 | Burning Hatred | Ready | 805239 |  |  |
| 5 | Tyrant's Gaze | Ready | 805240 | yes |  |
| 6 | Manaburn | Ready | 805248 | yes |  |
| 7 | Blood of Mannoroth | Ready | 802075 |  |  |
| 8 | Bane of Betrayal | MissingDebuff Bane of Betrayal | 712483 | yes | yes |
| 9 | Illidari Intuition | Ready | 501329 |  |  |
| 10 | Slayer's Pact | Ready | 803343 |  |  |
| 11 | Bane of Power | Ready | 707902 |  |  |
| 12 | Consume Magic | Ready | 800353 |  |  |
| 13 | Enslave Elemental | Ready | 954534 |  |  |
| 14 | Betray | Ready | 804220 |  |  |
| 15 | Demonfire Pact | Ready | 800031 |  |  |
| 16 | Man'ari Intuition | Ready | 523483 |  |  |
| 17 | Cripple | Ready | 704371 |  |  |
| 18 | Legionfel Pact | Ready | 804764 |  |  |
| 19 | Bane of Fire | Ready | 707901 |  |  |
| 20 | Vengeful Pact | Ready | 803885 |  |  |
| 21 | Fel Fireball | Ready | 501288 | yes |  |
| 22 | Inner Demon | Ready | 804216 |  |  |

### Witch Hunter: Boltslinger (10)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Heartseeking Bolt | Ready | 807284 | yes |  |
| 2 | Witchbane | Ready | 574320 | yes |  |
| 3 | Darkslayer | Ready | 681203 | yes |  |
| 4 | Damnation | Ready | 520217 | yes |  |
| 5 | Shadow Trap | Ready | 680376 |  |  |
| 6 | Tormentor | MissingDebuff Tormentor | 501349 | yes | yes |
| 7 | Burrow Bolt | Ready | 802269 | yes |  |
| 8 | Witching Shroud | Ready | 805770 |  |  |
| 9 | Dark Aura | Ready | 680585 |  |  |
| 10 | Holy Water Tonic | Ready | 802826 |  |  |
| 11 | Scourge Trap | Ready | 681564 |  |  |
| 12 | Brand of the Condemned | Ready | 562573 |  |  |
| 13 | Knight's Edict | Ready | 523488 |  |  |
| 14 | Caltrops | Ready | 503679 |  |  |
| 15 | Witching Edict | Ready | 707687 |  |  |
| 16 | Brand of the Damned | Ready | 807710 |  |  |
| 17 | Pommel Smash | Ready | 680515 | yes |  |
| 18 | Charming Conversation | Ready | 804667 |  |  |
| 19 | Vicious Mockery | Ready | 802013 |  |  |
| 20 | Dark Regeneration | Ready | 500094 |  |  |
| 21 | Bola Throw | Ready | 501342 | yes |  |
| 22 | Auto Shot | Ready | 75 |  |  |
| 23 | Inquisitor's Edict | Ready | 707355 |  |  |
| 24 | Shadowblast | Ready | 680269 | yes |  |

### Witch Hunter: Houndmaster (11)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Dark Regeneration | Ready | 500094 |  |  |
| 2 | Unleash the Hounds | Ready | 807933 |  |  |
| 3 | Decimate | Ready | 804194 |  |  |
| 4 | Houndmaster's Call | Ready | 802273 |  |  |
| 5 | Caltrops | Ready | 503679 |  |  |
| 6 | Quickdraw | AuraStacks Sixfold Shot 5 | 806851 | yes |  |
| 7 | Shadowblast | Ready | 680269 | yes |  |
| 8 | Quickdraw | Ready | 806851 | yes |  |
| 9 | Darkslayer | Ready | 681203 | yes |  |
| 10 | Shadow Trap | Ready | 680376 |  |  |
| 11 | Witching Shroud | Ready | 805770 |  |  |
| 12 | Dark Aura | Ready | 680585 |  |  |
| 13 | Holy Water Tonic | Ready | 802826 |  |  |
| 14 | Scourge Trap | Ready | 681564 |  |  |
| 15 | Brand of the Condemned | Ready | 562573 |  |  |
| 16 | Knight's Edict | Ready | 523488 |  |  |
| 17 | Witching Edict | Ready | 707687 |  |  |
| 18 | Brand of the Damned | Ready | 807710 |  |  |
| 19 | Pommel Smash | Ready | 680515 | yes |  |
| 20 | Charming Conversation | Ready | 804667 |  |  |
| 21 | Bola Throw | Ready | 501342 | yes |  |
| 22 | Auto Shot | Ready | 75 |  |  |
| 23 | Inquisitor's Edict | Ready | 707355 |  |  |

### Witch Hunter: Black Knight (97)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Noctis Blade | Ready | 680615 | yes |  |
| 2 | Pommel Smash | Ready | 680515 | yes |  |
| 3 | Shadow Trap | Ready | 680376 |  |  |
| 4 | Witchblight | Ready | 681220 |  |  |
| 5 | Knight's Seal | Ready | 680498 | yes |  |
| 6 | Desecrate | Ready | 681211 |  |  |
| 7 | Chains of Darkness | Ready | 680521 |  |  |
| 8 | March of the Black King | Ready | 681217 |  |  |
| 9 | Gaze of the Black Knight | Ready | 802138 |  |  |
| 10 | Burrow Bolt | Ready | 802269 | yes |  |
| 11 | Witching Shroud | Ready | 805770 |  |  |
| 12 | Dark Aura | Ready | 680585 |  |  |
| 13 | Holy Water Tonic | Ready | 802826 |  |  |
| 14 | Scourge Trap | Ready | 681564 |  |  |
| 15 | Brand of the Condemned | Ready | 562573 |  |  |
| 16 | Knight's Edict | Ready | 523488 |  |  |
| 17 | Caltrops | Ready | 503679 |  |  |
| 18 | Witching Edict | Ready | 707687 |  |  |
| 19 | Brand of the Damned | Ready | 807710 |  |  |
| 20 | Charming Conversation | Ready | 804667 |  |  |
| 21 | Vicious Mockery | Ready | 802013 |  |  |
| 22 | Dark Regeneration | Ready | 500094 |  |  |
| 23 | Bola Throw | Ready | 501342 | yes |  |

### Witch Hunter: Inquisition (12)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Flourish | Ready | 805365 |  |  |
| 2 | Stake | Ready | 681350 |  |  |
| 3 | Fiery Judgement | Ready | 803369 | yes |  |
| 4 | Purifier's Edge | Ready | 802434 | yes |  |
| 5 | Dusk Blade | SelfHealth 65 (never) | 802258 | yes |  |
| 6 | Hunt | Ready | 802006 |  |  |
| 7 | Dawn Blade | Ready | 574343 | yes |  |
| 8 | Dusk Blade | Ready | 802258 | yes |  |
| 9 | Torchlight | Ready | 503662 | yes |  |
| 10 | Shadow Trap | Ready | 680376 |  |  |
| 11 | Death Trap | Ready | 681563 |  |  |
| 12 | Smite Evil | Ready | 803364 |  |  |
| 13 | Darkslayer's Lantern | Ready | 802139 |  |  |
| 14 | Witching Shroud | Ready | 805770 |  |  |
| 15 | Dark Aura | Ready | 680585 |  |  |
| 16 | Holy Water Tonic | Ready | 802826 |  |  |
| 17 | Scourge Trap | Ready | 681564 |  |  |
| 18 | Brand of the Condemned | Ready | 562573 |  |  |
| 19 | Knight's Edict | Ready | 523488 |  |  |
| 20 | Caltrops | Ready | 503679 |  |  |
| 21 | Witching Edict | Ready | 707687 |  |  |
| 22 | Brand of the Damned | Ready | 807710 |  |  |
| 23 | Pommel Smash | Ready | 680515 | yes |  |
| 24 | Charming Conversation | Ready | 804667 |  |  |

### Stormbringer: Lightning (15)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Discharge | Mana 40 | 807259 |  |  |
| 2 | Charge | Ready | 804826 |  |  |
| 3 | Volt | MissingDebuff Volt | 501409 | yes | yes |
| 4 | Arm of Thorim | AuraStacks Static 100 | 567520 | yes |  |
| 5 | Electrocute | Ready | 501428 | yes |  |
| 6 | Call Lightning | AuraStacks Static 100 | 501395 | yes |  |
| 7 | Conjure Storm | MissingDebuff Conjure Storm | 501420 |  | yes |
| 8 | Eye of the Storm | Ready | 807585 | yes |  |
| 9 | Shock | Ready | 504634 | yes |  |
| 10 | Veering Winds | Ready | 574356 |  |  |
| 11 | Conjure Thunderkeg | Ready | 807849 |  |  |
| 12 | Calm the Storm | Ready | 572303 |  |  |
| 13 | Call of the Lightning | Ready | 575845 |  |  |
| 14 | Razorwind | Ready | 806223 |  |  |
| 15 | Stabilizing Pressure | Ready | 572399 |  |  |
| 16 | Windride | Ready | 804724 |  |  |
| 17 | Atmospheric Pressure | Ready | 803565 |  |  |
| 18 | Stormbreaker | Ready | 705669 |  |  |
| 19 | Aether Current | Ready | 531512 |  |  |
| 20 | Call of the Wind | Ready | 503323 |  |  |
| 21 | Barometric Pressure | Ready | 803563 |  |  |
| 22 | Conjure Thunder Ale | Ready | 808073 |  |  |
| 23 | Call of the Storm | Ready | 578315 |  |  |
| 24 | Forked Lightning | Ready | 582304 | yes |  |
| 25 | Discharge | Ready | 807259 |  |  |
| 26 | Wand | Ready | 5019 |  |  |

### Stormbringer: Wind (13)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Discharge | Mana 40 | 807259 |  |  |
| 2 | Charge | Ready | 804826 |  |  |
| 3 | Aeroblast | AuraStacks Static 50 | 501455 | yes |  |
| 4 | Updraft | AuraStacks Static 70 | 570166 |  | yes |
| 5 | Gale | Ready | 570141 | yes |  |
| 6 | Flurry | Ready | 707543 |  |  |
| 7 | Shock | Ready | 504634 | yes |  |
| 8 | Body of Lightning | Ready | 500041 |  |  |
| 9 | Windsurf | Ready | 500042 |  |  |
| 10 | Surge of Might | Ready | 520083 |  |  |
| 11 | Tempest's Call | Ready | 560567 |  |  |
| 12 | Invigorating Winds | Ready | 705661 |  |  |
| 13 | Tailwind | Ready | 804035 |  |  |
| 14 | Skyfall | Ready | 804830 |  |  |
| 15 | Veering Winds | Ready | 574356 |  |  |
| 16 | Conjure Thunderkeg | Ready | 807849 |  |  |
| 17 | Calm the Storm | Ready | 572303 |  |  |
| 18 | Call of the Lightning | Ready | 575845 |  |  |
| 19 | Razorwind | Ready | 806223 |  |  |
| 20 | Stabilizing Pressure | Ready | 572399 |  |  |
| 21 | Windride | Ready | 804724 |  |  |
| 22 | Atmospheric Pressure | Ready | 803565 |  |  |
| 23 | Stormbreaker | Ready | 705669 |  |  |
| 24 | Aether Current | Ready | 531512 |  |  |
| 25 | Call of the Wind | Ready | 503323 |  |  |
| 26 | Wand | Ready | 5019 |  |  |

### Stormbringer: Maelstrom (14)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Discharge | Mana 40 | 807259 |  |  |
| 2 | Torrential Wrath | AuraStacks Static 40 | 503359 | yes |  |
| 3 | Charge | Ready | 804826 |  |  |
| 4 | Stormflow | Ready | 572866 | yes | yes |
| 5 | Shock | Ready | 807111 | yes |  |
| 6 | Call Lightning | Ready | 503359 | yes |  |
| 7 | Brine | Ready | 807111 | yes |  |
| 8 | Body of Lightning | Ready | 500041 |  |  |
| 9 | Invigorating Winds | Ready | 705661 |  |  |
| 10 | Cloudburst | Ready | 801838 |  |  |
| 11 | Stormcloud | Ready | 801859 |  |  |
| 12 | Eye of the Storm | Ready | 807585 | yes |  |
| 13 | Deluge | Ready | 807716 |  |  |
| 14 | Drown | Ready | 572764 | yes |  |
| 15 | Veering Winds | Ready | 574356 |  |  |
| 16 | Conjure Thunderkeg | Ready | 807849 |  |  |
| 17 | Calm the Storm | Ready | 572303 |  |  |
| 18 | Call of the Lightning | Ready | 575845 |  |  |
| 19 | Razorwind | Ready | 806223 |  |  |
| 20 | Stabilizing Pressure | Ready | 572399 |  |  |
| 21 | Windride | Ready | 804724 |  |  |
| 22 | Atmospheric Pressure | Ready | 803565 |  |  |
| 23 | Stormbreaker | Ready | 705669 |  |  |
| 24 | Aether Current | Ready | 531512 |  |  |
| 25 | Call of the Wind | Ready | 503323 |  |  |
| 26 | Barometric Pressure | Ready | 803563 |  |  |
| 27 | Conjure Storm | MissingDebuff Conjure Storm | 501420 |  | yes |
| 28 | Wand | Ready | 5019 |  |  |

### Knight of Xoroth: War (18)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Infernal Strike | Ready | 501518 | yes |  |
| 2 | Meatsaw | Ready | 578119 |  |  |
| 3 | Gore | Ready | 680944 | yes |  |
| 4 | Skulltaker | Ready | 803900 | yes |  |
| 5 | Sever | Ready | 501505 | yes |  |
| 6 | Warbringer | Ready | 802586 |  |  |
| 7 | Flesh Hook | Ready | 501490 | yes |  |
| 8 | Chainwhip | Ready | 503365 | yes |  |
| 9 | Demon Heart | Ready | 805669 |  |  |
| 10 | Dreadsteed Portal | Ready | 804774 |  |  |
| 11 | Hellbound Leash | Ready | 804168 |  |  |
| 12 | Hellfire Advance | Ready | 804788 |  |  |
| 13 | Mark of Rivendare | Ready | 803670 |  |  |
| 14 | Imprison | Ready | 801067 |  |  |
| 15 | Drag Through Hell | Ready | 804773 |  |  |
| 16 | Melt | Ready | 803334 |  |  |
| 17 | Mark of Blaumeux | Ready | 707696 |  |  |
| 18 | Dreadrider's Stomp | Ready | 804702 |  |  |
| 19 | Hellfire Trample | Ready | 804704 |  |  |
| 20 | Hell's Forge | Ready | 804683 |  |  |
| 21 | Flames of Xoroth | Ready | 802586 |  |  |
| 22 | Mark of Korth'azz | Ready | 707345 |  |  |
| 23 | Throw | Ready | 2764 | yes |  |

### Knight of Xoroth: Hellfire (16)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Demon Heart | MissingAura Demonfire | 805669 |  |  |
| 2 | Flames of Xoroth | AuraStacks Demonfire 6 | 573448 |  |  |
| 3 | Skulltaker | AuraStacks Demonfire 6 | 803900 | yes |  |
| 4 | Seeking Flame | Ready | 560668 | yes |  |
| 5 | Suffuse | SelfHealth 65 (self only) (never) | 801063 |  |  |
| 6 | Infernal Strike | Ready | 501518 | yes |  |
| 7 | Meatsaw | Ready | 578119 |  |  |
| 8 | Flames of Xoroth | Ready | 573448 |  |  |
| 9 | Chainwhip | Ready | 503365 | yes |  |
| 10 | Doom | Ready | 802602 |  |  |
| 11 | Hellmaw | MissingDebuff Hellmaw | 573336 | yes | yes |
| 12 | Mark of Rivendare | Ready | 803670 |  |  |
| 13 | Melt | Ready | 803334 |  |  |
| 14 | Mark of Blaumeux | Ready | 707696 |  |  |
| 15 | Dreadrider's Stomp | Ready | 804702 |  |  |
| 16 | Hellfire Trample | Ready | 804704 |  |  |
| 17 | Flesh Hook | Ready | 501490 | yes |  |

### Knight of Xoroth: Defiance (17)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Sacrificial Circle | SelfHealth 45 (never) | 805677 |  |  |
| 2 | Suffuse | SelfHealth 65 (self only) (never) | 801063 |  |  |
| 3 | Flesh Hook | Ready | 501490 | yes |  |
| 4 | Call: Hellfire Imp | Ready | 707666 |  |  |
| 5 | Flames of Xoroth | Ready | 520292 |  |  |
| 6 | Shieldgore | Ready | 806874 | yes |  |
| 7 | Implosion | Ready | 524897 |  |  |
| 8 | Chains of Xoroth | Ready | 706756 |  |  |
| 9 | Chainwhip | Ready | 503365 | yes |  |
| 10 | Curse of Xoroth | MissingDebuff Curse of Xoroth | 804169 | yes | yes |
| 11 | Demon Heart | Ready | 805669 |  |  |
| 12 | Dreadsteed Portal | Ready | 804774 |  |  |
| 13 | Hellbound Leash | Ready | 804168 |  |  |
| 14 | Hellfire Advance | Ready | 804788 |  |  |
| 15 | Mark of Rivendare | Ready | 803670 |  |  |
| 16 | Imprison | Ready | 801067 |  |  |
| 17 | Drag Through Hell | Ready | 804773 |  |  |
| 18 | Melt | Ready | 803334 |  |  |
| 19 | Mark of Blaumeux | Ready | 707696 |  |  |
| 20 | Dreadrider's Stomp | Ready | 804702 |  |  |
| 21 | Hellfire Trample | Ready | 804704 |  |  |
| 22 | Hell's Forge | Ready | 804683 |  |  |
| 23 | Mark of Korth'azz | Ready | 707345 |  |  |

### Guardian: Vanguard (21)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Hammer of the Law | Ready | 707713 | yes |  |
| 2 | Heavy Blow | Ready | 503125 | yes |  |
| 3 | Pulverize | Ready | 573292 | yes |  |
| 4 | Shoulder The Burden | Ready | 572904 |  |  |
| 5 | Spiked Reinforcement | Ready | 653131 |  |  |
| 6 | Cavalry Charge | Ready | 804691 |  |  |
| 7 | Fire Protection | Ready | 582535 |  |  |
| 8 | Poised Reinforcement | Ready | 653278 |  |  |
| 9 | Call To Arms | Ready | 804723 |  |  |
| 10 | Standard of Spellwarding | Ready | 500547 |  |  |
| 11 | Standard of Supremacy | Ready | 800346 |  |  |
| 12 | Shield of Denial | Ready | 707704 | yes |  |
| 13 | Standard of Might | Ready | 706805 |  |  |
| 14 | Standard of Valiance | Ready | 803936 |  |  |
| 15 | Weighted Reinforcement | Ready | 653277 |  |  |
| 16 | Heroic Resolve | Ready | 504910 |  |  |
| 17 | Broad Sweep | Ready | 504182 |  |  |
| 18 | Honor | Ready | 301232 |  |  |
| 19 | Reprisal | Ready | 802744 | yes |  |
| 20 | Jagged Reinforcement | Ready | 653279 |  |  |
| 21 | Standard of Recovery | Ready | 500260 |  |  |

### Guardian: Inspiration (20)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Ram | AuraStacks Tempo 2 | 573211 | yes |  |
| 2 | Harrowing Melody | Ready | 572821 |  |  |
| 3 | Reprisal | Ready | 802744 | yes |  |
| 4 | Standard of Valiance | Ready | 803936 |  |  |
| 5 | Inspiring Presence | Ready | 705352 |  |  |
| 6 | Glorious Arena | Ready | 300983 |  |  |
| 7 | Pulverize | Ready | 573292 | yes |  |
| 8 | Ballad of the Conqueror | Ready | not found |  |  |
| 9 | Broad Sweep | Ready | 504182 |  |  |
| 10 | Ram | Ready | 573211 | yes |  |
| 11 | Voice of an Angel | Ready | 704420 |  |  |
| 12 | Battle Drums | Ready | 803683 |  |  |
| 13 | Shoulder The Burden | Ready | 572904 |  |  |
| 14 | Linebreaker | Ready | 806220 |  |  |
| 15 | Jagged Reinforcement | Ready | 653279 |  |  |
| 16 | Fire Protection | Ready | 582535 |  |  |
| 17 | Poised Reinforcement | Ready | 653278 |  |  |
| 18 | Call To Arms | Ready | 804723 |  |  |
| 19 | Standard of Spellwarding | Ready | 500547 |  |  |
| 20 | Standard of Supremacy | Ready | 800346 |  |  |
| 21 | Advance | Ready | 503350 |  |  |
| 22 | Shield of Denial | Ready | 707704 | yes |  |
| 23 | Standard of Might | Ready | 706805 |  |  |
| 24 | Weighted Reinforcement | Ready | 653277 |  |  |
| 25 | Heroic Resolve | Ready | 504910 |  |  |
| 26 | Honor | Ready | 301232 |  |  |

### Guardian: Gladiator (19)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Ram | Ready | 573211 | yes |  |
| 2 | Centurion Strike | Ready | 802738 | yes |  |
| 3 | Pulverize | TargetAura Peril | 573292 | yes |  |
| 4 | Broad Sweep | Ready | 504182 |  |  |
| 5 | Reprisal | Ready | 802744 | yes |  |
| 6 | Glorious Arena | Ready | 300983 |  |  |
| 7 | Standard of Supremacy | Ready | 800346 |  |  |
| 8 | Grand Entrance | Ready | 802870 |  |  |
| 9 | Pulverize | Ready | 573292 | yes |  |
| 10 | Shoulder The Burden | Ready | 572904 |  |  |
| 11 | Spiked Reinforcement | Ready | 653131 |  |  |
| 12 | Cavalry Charge | Ready | 804691 |  |  |
| 13 | Fire Protection | Ready | 582535 |  |  |
| 14 | Poised Reinforcement | Ready | 653278 |  |  |
| 15 | Call To Arms | Ready | 804723 |  |  |
| 16 | Standard of Spellwarding | Ready | 500547 |  |  |
| 17 | Standard of Might | Ready | 706805 |  |  |
| 18 | Standard of Valiance | Ready | 803936 |  |  |
| 19 | Weighted Reinforcement | Ready | 653277 |  |  |
| 20 | Heroic Resolve | Ready | 504910 |  |  |
| 21 | Honor | Ready | 301232 |  |  |
| 22 | Jagged Reinforcement | Ready | 653279 |  |  |
| 23 | Standard of Recovery | Ready | 500260 |  |  |

### Templar: Zealot (23)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Titanstrike | Ready | 806835 |  |  |
| 2 | Righteous Upheaval | AuraStacks Righteous Upheaval 30 | 572027 |  |  |
| 3 | Righteous Upheaval | AuraStacks Oath Chain 10 | 572027 |  |  |
| 4 | Righteous Upheaval | TargetHealth 25 | 572027 |  |  |
| 5 | Divine Fury | Ready | not found |  |  |
| 6 | Testament of Faith | SelfHealth 45 (self only) (never) | 501606 |  |  |
| 7 | Condemn | MissingDebuff Condemn | 567539 | yes | yes |
| 8 | Vindication | AuraStacks Oath: Condemn 3 | 573324 | yes |  |
| 9 | Condemn | AuraStacks Oath: Holy Cleave 2 | 567539 | yes | yes |
| 10 | Condemn | Ready | 567539 | yes | yes |
| 11 | Vindication | Ready | 573324 | yes |  |
| 12 | Auto Attack | Ready | 6603 |  |  |
| 13 | Righteous Lunge | Ready | 570233 | yes |  |
| 14 | Glory | Ready | 801481 |  |  |
| 15 | Norgannon's Wrath | Ready | 524739 |  |  |
| 16 | Divine Force | Ready | 807805 |  |  |
| 17 | Testament of Hope | Ready | 1397742 |  |  |
| 18 | Righteous Custodian | Ready | 572808 |  |  |
| 19 | Testament of Resolve | Ready | 804228 |  |  |
| 20 | Spiritual Ascension | Ready | 500758 |  |  |
| 21 | Gift of Fervor | Ready | 572629 |  |  |
| 22 | Harmonic Disposition | Ready | 560653 |  |  |
| 23 | Gift of Zeal | Ready | 300923 |  |  |
| 24 | Throw | Ready | 2764 | yes |  |

### Templar: Oathkeeper (22)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Benediction | SelfHealth 65 (self only) (never) | 578276 |  |  |
| 2 | Temple Guardian | SelfHealth 65 (self only) (never) | 803792 |  |  |
| 3 | Condemn | MissingDebuff Condemn | 567539 | yes | yes |
| 4 | Blade of Faith | MissingDebuff Blade of Faith | 803880 | yes | yes |
| 5 | Righteous Lunge | Ready | 570233 | yes |  |
| 6 | Sacred Swing | Ready | 572769 |  |  |
| 7 | Holy Cleave | Ready | 573049 | yes |  |
| 8 | Chastise | Ready | 503141 | yes |  |
| 9 | Profound Enlightenment | Ready | 680953 |  |  |
| 10 | Barrier of Light | Ready | 805417 |  |  |
| 11 | Reckoning | Ready | 572741 |  |  |
| 12 | Divine Force | Ready | 807805 |  |  |
| 13 | Testament of Hope | Ready | 1397742 |  |  |
| 14 | Righteous Custodian | Ready | 572808 |  |  |
| 15 | Titanstrike | Ready | 806835 |  |  |
| 16 | Testament of Resolve | Ready | 804228 |  |  |
| 17 | Spiritual Ascension | Ready | 500758 |  |  |
| 18 | Gift of Fervor | Ready | 572629 |  |  |
| 19 | Harmonic Disposition | Ready | 560653 |  |  |
| 20 | Gift of Zeal | Ready | 300923 |  |  |
| 21 | Throw | Ready | 2764 | yes |  |

### Templar: Crusader (24)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Titanstrike | Ready | 806835 |  |  |
| 2 | Argent Blade | Ready | 807268 | yes |  |
| 3 | Condemn | MissingDebuff Condemn | 567539 | yes | yes |
| 4 | Righteous Lunge | Ready | 570233 | yes |  |
| 5 | Blade of Faith | MissingDebuff Blade of Faith | 803880 | yes | yes |
| 6 | Divine Force | Ready | 807805 |  |  |
| 7 | Righteous Custodian | Ready | 572808 |  |  |
| 8 | Testament of Resolve | Ready | 804228 |  |  |
| 9 | Spiritual Ascension | Ready | 500758 |  |  |
| 10 | Gift of Fervor | Ready | 572629 |  |  |
| 11 | Holy Cleave | Ready | 573049 | yes |  |
| 12 | Harmonic Disposition | Ready | 560653 |  |  |
| 13 | Gift of Zeal | Ready | 300923 |  |  |
| 14 | Throw | Ready | 2764 | yes |  |

### Bloodmage: Sanguine (26)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Vampiric Fang | AuraStacks Thirst 10 | 553272 | yes |  |
| 2 | Atherann's Anguish | AuraStacks Thirst 7 | 680680 |  |  |
| 3 | Malediction | AuraStacks Thirst 7 | 800776 | yes |  |
| 4 | Valanar's Vengeance | AuraStacks Thirst 5 | 572795 | yes |  |
| 5 | Taldaram's Torment | MissingDebuff Taldaram's Torment | 802580 | yes | yes |
| 6 | Animated Blood | Ready | 573357 |  |  |
| 7 | Bloodmoon Blast | Ready | 501614 | yes |  |
| 8 | Greater Sanguinary Offering | Ready | 680299 |  |  |
| 9 | Malediction | Ready | 800776 | yes |  |
| 10 | Scarlet Delirium | Ready | 803688 |  | yes |
| 11 | Fleshcraft | Ready | 801952 |  |  |
| 12 | Blood Feast | Ready | 706605 |  |  |
| 13 | Blood Covenant | Ready | 1200012 |  |  |
| 14 | Slaughterhouse Offering | Ready | 1108493 |  |  |
| 15 | Bloodsoaked Offering | Ready | 572403 |  |  |
| 16 | Hypovolemic Shock | Ready | 572412 |  |  |
| 17 | Blood Tap | Ready | 707900 |  |  |
| 18 | Sanguinary Offering | Ready | 707339 |  |  |
| 19 | Bloodthorns | Ready | 501667 |  |  |
| 20 | Claw Sweep | Ready | 500444 |  |  |
| 21 | Sanguine Rupture | Ready | 572907 |  |  |
| 22 | Vampyr Bite | Ready | 803585 |  |  |
| 23 | Shoot | Ready | 3018 | yes |  |
| 24 | Bloodbolt | Ready | 578305 | yes |  |
| 25 | Wand | Ready | 5019 |  |  |

### Bloodmage: Accursed (27)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Taldaram's Torment | MissingDebuff Taldaram's Torment | 802580 | yes | yes |
| 2 | Aortic Assault | HasAura Accursed Form | 807785 |  |  |
| 3 | Aortic Assault | Ready | 807785 |  |  |
| 4 | Reave | Ready | 802469 | yes |  |
| 5 | Lunge | Ready | 500126 |  |  |
| 6 | Crimson Maw | Ready | not found |  |  |
| 7 | Bloodfang Bite | Ready | 572551 | yes |  |
| 8 | Ravenous Strike | Ready | 501679 | yes |  |
| 9 | Animated Blood | Ready | 573357 |  |  |
| 10 | Claw Sweep | Ready | 500444 |  |  |
| 11 | Veinburst | Ready | 504819 | yes |  |
| 12 | Bloodmoon Blast | Ready | 501614 | yes |  |
| 13 | Blood Tap | Ready | 707900 |  |  |
| 14 | Bloodbolt | Ready | 578305 | yes |  |
| 15 | Greater Sanguinary Offering | Ready | 680299 |  |  |
| 16 | Scarlet Delirium | Ready | 803688 |  | yes |
| 17 | Fleshcraft | Ready | 801952 |  |  |
| 18 | Blood Feast | Ready | 706605 |  |  |
| 19 | Blood Covenant | Ready | 1200012 |  |  |
| 20 | Slaughterhouse Offering | Ready | 1108493 |  |  |
| 21 | Bloodsoaked Offering | Ready | 572403 |  |  |
| 22 | Hypovolemic Shock | Ready | 572412 |  |  |
| 23 | Sanguinary Offering | Ready | 707339 |  |  |
| 24 | Bloodthorns | Ready | 501667 |  |  |
| 25 | Vampyr Bite | Ready | 803585 |  |  |

### Bloodmage: Fleshweaver (25)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Fleshcraft | TargetHealth 25 | 801952 |  |  |
| 2 | Fleshcraft | TargetHealth 45 | 801952 |  |  |
| 3 | Sanguine Mend | TargetHealth 45 | 504085 |  |  |
| 4 | Sanguine Mend | TargetHealth 65 | 504085 |  |  |
| 5 | Vampyr's Kiss | MissingDebuff Vampyr's Kiss | 504281 | yes | yes |
| 6 | Infuse | Ready | 681403 | yes |  |
| 7 | Blood Tap | Ready | 707900 |  |  |
| 8 | Crimson Tide | MissingDebuff Crimson Tide | 504134 |  | yes |
| 9 | Heartbreak | Ready | 572895 | yes |  |
| 10 | Red Thirst | Ready | 520493 |  |  |
| 11 | Greater Sanguinary Offering | Ready | 680299 |  |  |
| 12 | Purify Blood | Ready | 680679 |  |  |
| 13 | Hemal Excision | Ready | 803681 |  |  |
| 14 | Shadow Howl | Ready | 806177 |  |  |
| 15 | Blood Feast | Ready | 706605 |  |  |
| 16 | Blood Covenant | Ready | 1200012 |  |  |
| 17 | Slaughterhouse Offering | Ready | 1108493 |  |  |
| 18 | Bloodsoaked Offering | Ready | 572403 |  |  |
| 19 | Hypovolemic Shock | Ready | 572412 |  |  |
| 20 | Sanguinary Offering | Ready | 707339 |  |  |
| 21 | Bloodthorns | Ready | 501667 |  |  |
| 22 | Claw Sweep | Ready | 500444 |  |  |
| 23 | Sanguine Rupture | Ready | 572907 |  |  |
| 24 | Vampyr Bite | Ready | 803585 |  |  |
| 25 | Lunge | Ready | 500126 |  |  |
| 26 | Shoot | Ready | 3018 | yes |  |
| 27 | Bloodbolt | Ready | 578305 | yes |  |
| 28 | Wand | Ready | 5019 |  |  |

### Bloodmage: Eternal (99)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Rotclaw | MissingDebuff Rotclaw | 503484 |  | yes |
| 2 | Bloodfang Bite | Ready | 572551 | yes |  |
| 3 | Claw Sweep | Ready | 500444 |  |  |
| 4 | Night Hunter's Howl | Ready | 501682 |  |  |
| 5 | Greater Sanguinary Offering | Ready | 680299 |  |  |
| 6 | Scarlet Delirium | Ready | 803688 |  | yes |
| 7 | Fleshcraft | Ready | 801952 |  |  |
| 8 | Shadow Howl | Ready | 806177 |  |  |
| 9 | Blood Feast | Ready | 706605 |  |  |
| 10 | Blood Covenant | Ready | 1200012 |  |  |
| 11 | Slaughterhouse Offering | Ready | 1108493 |  |  |
| 12 | Bloodsoaked Offering | Ready | 572403 |  |  |
| 13 | Hypovolemic Shock | Ready | 572412 |  |  |
| 14 | Blood Tap | Ready | 707900 |  |  |
| 15 | Sanguinary Offering | Ready | 707339 |  |  |
| 16 | Bloodthorns | Ready | 501667 |  |  |
| 17 | Sanguine Rupture | Ready | 572907 |  |  |
| 18 | Vampyr Bite | Ready | 803585 |  |  |
| 19 | Lunge | Ready | 500126 |  |  |
| 20 | Bloodbolt | Ready | 578305 | yes |  |
| 21 | Ravenous Strike | Ready | 501679 | yes |  |
| 22 | Animated Blood | Ready | 573357 |  |  |

### Ranger: Archery (28)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Serrated Shot | AuraStacks Advantage 5 | 575836 | yes | yes |
| 2 | Uncover Weakness | AuraStacks Advantage 5 | 572178 |  |  |
| 3 | Incendiary Shot | AuraStacks Advantage 5 | 524870 |  |  |
| 4 | Precision Shot | AuraStacks Advantage 5 | 572113 | yes |  |
| 5 | Instinct | Ready | 801434 |  |  |
| 6 | Skullpiercer | AuraStacks Advantage 5 | 501721 | yes |  |
| 7 | Deadshot | Ready | 573246 | yes |  |
| 8 | Quick Shot | Ready | 572732 | yes |  |
| 9 | Brutal Shot | Ready | 570014 | yes |  |
| 10 | Survival Potion | SelfHealth 45 (never) | 802839 |  |  |
| 11 | Guise | Ready | 520753 |  |  |
| 12 | Feral Pressure | Ready | 534605 |  |  |
| 13 | Footpad's Adaptation | Ready | 523493 |  |  |
| 14 | Woodsman's Adaptation | Ready | 803666 |  |  |
| 15 | Auto Shot | Ready | 75 |  |  |
| 16 | Wild Strike | Ready | 501732 | yes |  |

### Ranger: Brigand (30)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Flank | AuraStacks Elude 1 | 582530 | yes |  |
| 2 | Woodland Adept | Ready | 570015 |  |  |
| 3 | Assault | AuraStacks Advantage 4 | 503103 | yes |  |
| 4 | Instinct | Ready | 801434 |  |  |
| 5 | Skullpiercer | AuraStacks Advantage 4 | 501721 | yes |  |
| 6 | Wild Strike | Ready | 501732 | yes |  |
| 7 | Uncover Weakness | AuraStacks Advantage 5 | 572178 |  |  |
| 8 | Ravage | MissingDebuff Ravage | 803864 | yes | yes |
| 9 | Survival Potion | SelfHealth 45 (never) | 802839 |  |  |
| 10 | Cutthroat | Ready | 800359 | yes |  |
| 11 | Viper's Bite | Ready | 803104 | yes |  |
| 12 | Feral Pressure | Ready | 534605 |  |  |
| 13 | Rusty Shiv | Ready | 561315 | yes |  |
| 14 | Footpad's Adaptation | Ready | 523493 |  |  |
| 15 | Sticky Fingers | Ready | 804669 |  |  |
| 16 | Woodsman's Adaptation | Ready | 803666 |  |  |

### Ranger: Farstrider (29)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Instinct | Ready | 801434 |  |  |
| 2 | Thalassian Brand | MissingDebuff Thalassian Brand | 560805 | yes | yes |
| 3 | Toxic Dart | MissingDebuff Toxic Dart | 807330 | yes | yes |
| 4 | Skullpiercer | AuraStacks Advantage 4 | 501721 | yes |  |
| 5 | Horn of War | Ready | 800086 |  |  |
| 6 | Woodland Arrow | AuraStacks Advantage 4 | 806448 | yes |  |
| 7 | Quick Shot | Ready | 572732 | yes |  |
| 8 | Skullpiercer | Ready | 501721 | yes |  |
| 9 | Frenzy | Ready | 520492 |  |  |
| 10 | Survival Potion | SelfHealth 45 (never) | 802839 |  |  |
| 11 | Guise | Ready | 520753 |  |  |
| 12 | Command Aura | Ready | 524600 |  |  |
| 13 | Cutthroat | Ready | 800359 | yes |  |
| 14 | Snapseed | Ready | 503453 | yes |  |
| 15 | Emerald Arrow | Ready | 806924 | yes |  |
| 16 | Falcon's Call | Ready | 804715 |  |  |
| 17 | Feral Pressure | Ready | 534605 |  |  |
| 18 | Rusty Shiv | Ready | 561315 | yes |  |
| 19 | Horn of Perseverance | Ready | 800088 |  |  |
| 20 | Uncover Weakness | Ready | 572178 |  |  |
| 21 | Footpad's Adaptation | Ready | 523493 |  |  |
| 22 | Serrated Shot | MissingDebuff Serrated Shot | 575836 | yes | yes |
| 23 | Sticky Fingers | Ready | 804669 |  |  |
| 24 | Woodsman's Adaptation | Ready | 803666 |  |  |
| 25 | Flank | Ready | 582530 | yes |  |
| 26 | Auto Shot | Ready | 75 |  |  |
| 27 | Throw | Ready | 2764 | yes |  |

### Chronomancer: Infinite (32)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Reverse Wound | SelfHealth 65 (self only) (never) | 572628 |  |  |
| 2 | Melt Reality | MissingDebuff Melt Reality | 572835 | yes | yes |
| 3 | Decomposition | MissingDebuff Decomposition | 802597 | yes | yes |
| 4 | Timerend | Ready | 572578 | yes | yes |
| 5 | Discordance | HasAura Chronological | 582760 | yes |  |
| 6 | Unmake | MissingDebuff Unmake | 574345 | yes | yes |
| 7 | Past Mistakes | TargetAura Melt Reality | 520043 |  |  |
| 8 | Chromatic Shard | Ready | 567544 | yes |  |
| 9 | Unmake | Ready | 574345 | yes | yes |
| 10 | Desynchronization | Ready | 561310 |  |  |
| 11 | Destabilize Time | Ready | 680971 |  |  |
| 12 | Gravity Bomb | Ready | 801281 |  |  |
| 13 | Timeguard | Ready | 804441 |  |  |
| 14 | Fortify Timeline | Ready | 807458 |  |  |
| 15 | Resynchronize | Ready | 807949 |  |  |
| 16 | Moment's Reprieve | Ready | 572631 |  |  |
| 17 | Hourglass of Time | Ready | 1200006 |  |  |
| 18 | Hasten | Ready | 801304 |  |  |
| 19 | Backtrack | Ready | 706973 |  |  |
| 20 | Accelerate | Ready | 572635 |  |  |
| 21 | Infinite Clone | Ready | 804492 |  |  |
| 22 | Temporal Return | Ready | 583403 |  |  |
| 23 | Chromie's Wisdom | Ready | 802829 |  |  |
| 24 | Do Over | Ready | 803578 |  |  |
| 25 | Wand | Ready | 5019 |  |  |

### Chronomancer: Time (31)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Fabric of Time | TargetHealth 25 | 572361 |  |  |
| 2 | Epoch | TargetHealth 25 | 504575 |  |  |
| 3 | Fabric of Time | TargetHealth 65 | 572361 |  |  |
| 4 | Epoch | TargetHealth 65 | 504575 |  |  |
| 5 | Infinite Shield | Ready | 520457 |  |  |
| 6 | Accelerated Recovery | TargetHealth 65 | 501777 |  | yes |
| 7 | Time Out! | Mana 15 | 803897 |  |  |
| 8 | Timeguard | Ready | 804441 |  |  |
| 9 | Resynchronize | Ready | 807949 |  |  |
| 10 | Moment's Reprieve | Ready | 572631 |  |  |
| 11 | Hasten | Ready | 801304 |  |  |
| 12 | Backtrack | Ready | 706973 |  |  |
| 13 | Accelerate | Ready | 572635 |  |  |
| 14 | Infinite Clone | Ready | 804492 |  |  |
| 15 | Chromie's Wisdom | Ready | 802829 |  |  |
| 16 | Wand of Time | Ready | 520707 | yes |  |
| 17 | Decomposition | MissingDebuff Decomposition | 802597 | yes | yes |
| 18 | Unmake | MissingDebuff Unmake | 574345 | yes | yes |
| 19 | Wand | Ready | 5019 |  |  |

### Chronomancer: Artificer (33)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Reverse Wound | SelfHealth 65 (self only) (never) | 572628 |  |  |
| 2 | Shatter Echo | AuraStacks Echo Fragment 3 | 572417 | yes |  |
| 3 | Wand of Time | Ready | 520707 | yes |  |
| 4 | Discordance | Ready | 582760 | yes |  |
| 5 | Decomposition | MissingDebuff Decomposition | 802597 | yes | yes |
| 6 | Artificer's Wand | Ready | 561357 | yes |  |
| 7 | Desynchronization | Ready | 561310 |  |  |
| 8 | Gravity Bomb | Ready | 801281 |  |  |
| 9 | Timeguard | Ready | 804441 |  |  |
| 10 | Fortify Timeline | Ready | 807458 |  |  |
| 11 | Resynchronize | Ready | 807949 |  |  |
| 12 | Moment's Reprieve | Ready | 572631 |  |  |
| 13 | Past Mistakes | Ready | 520043 |  |  |
| 14 | Hourglass of Time | Ready | 1200006 |  |  |
| 15 | Hasten | Ready | 801304 |  |  |
| 16 | Backtrack | Ready | 706973 |  |  |
| 17 | Accelerate | Ready | 572635 |  |  |
| 18 | Infinite Clone | Ready | 804492 |  |  |
| 19 | Temporal Return | Ready | 583403 |  |  |
| 20 | Chromie's Wisdom | Ready | 802829 |  |  |
| 21 | Do Over | Ready | 803578 |  |  |
| 22 | Unmake | MissingDebuff Unmake | 561357 | yes |  |
| 23 | Wand | Ready | 5019 |  |  |

### Necromancer: Death (34)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Unholy Frenzy | Ready | 805029 |  |  |
| 2 | Flesh to Worms | MissingDebuff Flesh to Worms | 501861 | yes | yes |
| 3 | Plague of Undeath | MissingDebuff Plague of Undeath | 503640 | yes | yes |
| 4 | Lichplague | MissingDebuff Lichplague | 802132 | yes | yes |
| 5 | Death's Due | TargetHealth 25 | 807796 | yes |  |
| 6 | Command: Undead | Resource runic power 30 | 504868 |  |  |
| 7 | Virulency | TargetAura Lichplague | 801938 |  |  |
| 8 | Crypt Swarm | Ready | 501886 | yes |  |
| 9 | Lichfrost | Ready | 501978 | yes |  |
| 10 | Raise: Skeletal Rogue | Ready | 500969 |  |  |
| 11 | Raise: Abomination | Ready | 500335 |  |  |
| 12 | Phylactery | Ready | 500933 |  |  |
| 13 | Create Frozen Reliquary | Ready | 803777 |  |  |
| 14 | Graveyard | Ready | 805197 |  |  |
| 15 | Glacial Tap | Ready | 805369 |  |  |
| 16 | Greater Razorice | Ready | 572214 |  |  |
| 17 | Spellbound Champion | Ready | 807811 |  |  |
| 18 | Animate: Skeletal Smith | Ready | 804681 |  |  |
| 19 | Gravebound Champion | Ready | 805049 |  |  |
| 20 | Grim Mandate | Ready | 572789 |  |  |
| 21 | Chill of the Tomb | Ready | 572176 |  |  |
| 22 | Corpse Explosion | Ready | 533239 |  |  |
| 23 | Runic Harvest | Ready | 562213 |  |  |
| 24 | Call of The Scourge | Ready | 803605 |  |  |
| 25 | Create Bone Reliquary | Ready | 803771 |  |  |
| 26 | Blight | Ready | 500459 | yes |  |
| 27 | Foul Mandate | Ready | 573298 |  |  |
| 28 | Wand | Ready | 5019 |  |  |

### Necromancer: Rime (36)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Ice Barrage | Ready | 501997 | yes |  |
| 2 | Glacial Impact | Ready | 707402 | yes |  |
| 3 | Lichfrost | Ready | 501978 | yes |  |
| 4 | Phylactery | Ready | 500933 |  |  |
| 5 | Create Frozen Reliquary | Ready | 803777 |  |  |
| 6 | Graveyard | Ready | 805197 |  |  |
| 7 | Glacial Tap | Ready | 805369 |  |  |
| 8 | Animate: Frost Wyrm | Ready | 805428 |  |  |
| 9 | Death's Due | Ready | 807796 | yes |  |
| 10 | Greater Razorice | Ready | 572214 |  |  |
| 11 | Spellbound Champion | Ready | 807811 |  |  |
| 12 | Animate: Skeletal Smith | Ready | 804681 |  |  |
| 13 | Gravebound Champion | Ready | 805049 |  |  |
| 14 | Grim Mandate | Ready | 572789 |  |  |
| 15 | Raise: Skeletal Rogue | Ready | 500969 |  |  |
| 16 | Chill of the Tomb | Ready | 572176 |  |  |
| 17 | Corpse Explosion | Ready | 533239 |  |  |
| 18 | Runic Harvest | Ready | 562213 |  |  |
| 19 | Unholy Frenzy | Ready | 805029 |  |  |
| 20 | Call of The Scourge | Ready | 803605 |  |  |
| 21 | Create Bone Reliquary | Ready | 803771 |  |  |
| 22 | Blight | Ready | 500459 | yes |  |
| 23 | Undead: Assault | Ready | 500982 |  |  |
| 24 | Foul Mandate | Ready | 573298 |  |  |
| 25 | Razorice | Ready | 501965 |  |  |
| 26 | Raise: Crypt Fiend | Ready | 504859 |  |  |
| 27 | Bone Ward | Ready | 681529 |  |  |
| 28 | Wand | Ready | 5019 |  |  |

### Necromancer: Animation (35)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Sacrifice Undead | SelfHealth 25 (self only) (never) | 807941 |  |  |
| 2 | Harvest Plague | MissingDebuff Harvest Plague | 583256 | yes | yes |
| 3 | Animate: Skeletal Archer | Ready | 805040 |  |  |
| 4 | Animate: Tomb King | Ready | 805044 |  |  |
| 5 | Animate: Plaguefather | Ready | 805048 |  |  |
| 6 | Graveyard | Ready | 805197 |  |  |
| 7 | Animate: Frost Wyrm | Ready | 805428 |  |  |
| 8 | Unholy Frenzy | Ready | 805029 |  |  |
| 9 | Command: Undead | Resource runic power 30 | 504868 |  |  |
| 10 | Death's Due | MissingDebuff Death's Due | 807796 | yes |  |
| 11 | Blight | MissingDebuff Blight | 500459 | yes |  |
| 12 | Lichfrost | TargetAura Blight | 501978 | yes |  |
| 13 | Lichfrost | HasAura Bone King | 501978 | yes |  |
| 14 | Raise: Greater Skeletal Warrior | Ready | 504901 |  |  |
| 15 | Glacial Tap | Ready | 805369 |  |  |
| 16 | Crypt Swarm | Ready | 501886 | yes |  |
| 17 | Phylactery | Ready | 500933 |  |  |
| 18 | Command: Hook | Ready | 504316 |  |  |
| 19 | Create Frozen Reliquary | Ready | 803777 |  |  |
| 20 | Greater Razorice | Ready | 572214 |  |  |
| 21 | Spellbound Champion | Ready | 807811 |  |  |
| 22 | Gravebound Champion | Ready | 805049 |  |  |
| 23 | Grim Mandate | Ready | 572789 |  |  |
| 24 | Chill of the Tomb | Ready | 572176 |  |  |
| 25 | Corpse Explosion | Ready | 533239 |  |  |
| 26 | Runic Harvest | Ready | 562213 |  |  |
| 27 | Call of The Scourge | Ready | 803605 |  |  |
| 28 | Create Bone Reliquary | Ready | 803771 |  |  |
| 29 | Foul Mandate | Ready | 573298 |  |  |
| 30 | Wand | Ready | 5019 |  |  |

### Pyromancer: Incineration (38)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Essence of Malygos | Mana 15 | 802120 |  |  |
| 2 | Pyroclasm | TargetAura Scorched | 520019 |  |  |
| 3 | Ignite | MissingDebuff Ignite | 502029 | yes | yes |
| 4 | Blaze | MissingDebuff Blaze | 572160 | yes | yes |
| 5 | Explode | AuraStacks Ember 3 | 570750 | yes |  |
| 6 | Meteor | Ready | 502056 |  |  |
| 7 | Lava Shard | Ready | 503237 | yes |  |
| 8 | Flare Bolt | Ready | 502018 | yes |  |
| 9 | Cataclysm | Ready | 520218 |  |  |
| 10 | Circle of Fire | Ready | 800807 |  |  |
| 11 | Essence of Malygos | Ready | 802120 |  |  |
| 12 | Supernova | Ready | 803546 |  |  |
| 13 | Pillar of Flame | Ready | 807410 | yes |  |
| 14 | Dragon Leap | Ready | 807619 |  |  |
| 15 | Reborn from Ash | Ready | 807679 |  |  |
| 16 | Ascension of Ragnaros | Ready | not found |  |  |
| 17 | Ascension of Thaurissan | Ready | not found |  |  |
| 18 | Cauterize | Ready | 560749 |  |  |
| 19 | Ascension of Executus | Ready | not found |  |  |
| 20 | Seal of Al'ar | Ready | 808012 |  |  |
| 21 | Melt Lock | Ready | 804662 |  |  |
| 22 | Phoenix Rebirth | Ready | 707645 |  |  |
| 23 | Conjure Campfire | Ready | 570121 |  |  |
| 24 | Cindergrip | MissingDebuff Cindergrip | 535508 | yes | yes |
| 25 | Wand | Ready | 5019 |  |  |

### Pyromancer: Flameweaving (37)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Ember Touch | TargetHealth 25 | 572894 |  |  |
| 2 | Cinderheart | TargetHealth 25 | 502052 |  |  |
| 3 | Cinderheart | TargetHealth 65 | 502052 |  |  |
| 4 | Kindle | TargetHealth 65 | 803825 |  |  |
| 5 | Ember Touch | TargetHealth 65 | 572894 |  |  |
| 6 | Kindle | Mana 15 | 803825 |  |  |
| 7 | Inferno Barrier | Ready | 582764 |  |  |
| 8 | Burn Impurities | Ready | 520149 |  |  |
| 9 | Cataclysm | Ready | 520218 |  |  |
| 10 | Essence of Malygos | Ready | 802120 |  |  |
| 11 | Supernova | Ready | 803546 |  |  |
| 12 | Reborn from Ash | Ready | 807679 |  |  |
| 13 | Ascension of Ragnaros | Ready | not found |  |  |
| 14 | Ascension of Thaurissan | Ready | not found |  |  |
| 15 | Draconic Invocation | Ready | 802119 |  |  |
| 16 | Cauterize | Ready | 560749 |  |  |
| 17 | Ascension of Executus | Ready | not found |  |  |
| 18 | Seal of Al'ar | Ready | 808012 |  |  |
| 19 | Melt Lock | Ready | 804662 |  |  |
| 20 | Flames of Neltharion | Ready | 572622 | yes |  |
| 21 | Phoenix Rebirth | Ready | 707645 |  |  |
| 22 | Blaze | MissingDebuff Blaze | 572160 | yes | yes |
| 23 | Conjure Campfire | Ready | 570121 |  |  |
| 24 | Cindergrip | MissingDebuff Cindergrip | 535508 | yes | yes |
| 25 | Wand | Ready | 5019 |  |  |

### Pyromancer: Draconic (39)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Essence of Malygos | Mana 15 | 802120 |  |  |
| 2 | Destroyer's Maw | HasAura Legacy of Deathwing | 502112 | yes |  |
| 3 | Echo of Nozdormu | AuraStacks Ember 5 | not found |  |  |
| 4 | Explode | AuraStacks Ember 5 | 570750 | yes |  |
| 5 | Destroyer's Maw | Ready | 502112 | yes |  |
| 6 | Lava Shard | Ready | 503237 | yes |  |
| 7 | Meteor | Ready | 502056 |  |  |
| 8 | Echo of Nozdormu | AuraStacks Ember 2 | not found |  |  |
| 9 | Explode | AuraStacks Ember 2 | 570750 | yes |  |
| 10 | Blaze | MissingDebuff Blaze | 572160 | yes | yes |
| 11 | Echo of Nozdormu | AuraStacks Ember 1 | not found |  |  |
| 12 | Explode | AuraStacks Ember 1 | 570750 | yes |  |
| 13 | Flare Bolt | Ready | 502018 | yes |  |
| 14 | Cataclysm | Ready | 520218 |  |  |
| 15 | Circle of Fire | Ready | 800807 |  |  |
| 16 | Firefall | Ready | 572890 | yes |  |
| 17 | Essence of Malygos | Ready | 802120 |  |  |
| 18 | Supernova | Ready | 803546 |  |  |
| 19 | Reborn from Ash | Ready | 807679 |  |  |
| 20 | Ascension of Ragnaros | Ready | not found |  |  |
| 21 | Ascension of Thaurissan | Ready | not found |  |  |
| 22 | Cauterize | Ready | 560749 |  |  |
| 23 | Ascension of Executus | Ready | not found |  |  |
| 24 | Seal of Al'ar | Ready | 808012 |  |  |
| 25 | Melt Lock | Ready | 804662 |  |  |
| 26 | Phoenix Rebirth | Ready | 707645 |  |  |
| 27 | Conjure Campfire | Ready | 570121 |  |  |
| 28 | Cindergrip | MissingDebuff Cindergrip | 535508 | yes | yes |
| 29 | Dragon Leap | Ready | 807619 |  |  |
| 30 | Wand | Ready | 5019 |  |  |

### Cultist: Godblade (42)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Hammer of Twilight | AuraStacks Insanity 100 | 806830 | yes |  |
| 2 | Entropic Slam | AuraStacks Insanity 100 | 572846 |  |  |
| 3 | Netherstrike | Ready | 578263 | yes |  |
| 4 | Gaze of C'Thun | Ready | 502141 | yes |  |
| 5 | Blade of the Empire | Ready | 502122 | yes |  |
| 6 | Tentacle of N'Zoth | Ready | 572103 |  |  |
| 7 | Tentacle of C'Thun | Ready | 801153 |  |  |
| 8 | Void Shield | Ready | 578115 |  |  |
| 9 | Hallucination | Ready | 560301 |  |  |
| 10 | Greater Whispers of Y'shaarj | Ready | 561392 |  |  |
| 11 | Eldritch Ritual | Ready | 804777 |  |  |
| 12 | Summoning Obelisk | Ready | 1200011 |  |  |
| 13 | Whispers of C'thun | Ready | 572905 |  |  |
| 14 | Eldritch Shock | Ready | 808038 |  |  |
| 15 | Void Resilience | Ready | 1119892 |  |  |
| 16 | Isolate | Ready | 800368 |  |  |
| 17 | Tentacle of Yogg-Saron | Ready | 802042 |  |  |
| 18 | Whispers of N'Zoth | Ready | 561386 |  |  |
| 19 | Sermon of Dread | Ready | 620614 |  |  |
| 20 | Whispers of Y'shaarj | Ready | 561391 |  |  |
| 21 | Sanity Tap | Mana 15 | 802575 |  |  |
| 22 | Ritual of Awakening | Ready | 803599 |  |  |

### Cultist: Corruption (41)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Darkwither | MissingDebuff Darkwither | 502220 | yes | yes |
| 2 | Obliteration Beam | Ready | 806897 | yes |  |
| 3 | Eldritch Devastation | MissingDebuff Eldritch Devastation | 803398 | yes | yes |
| 4 | Restore Sanity | Ready | 801157 |  |  |
| 5 | Gaze of C'Thun | Ready | 502141 | yes |  |
| 6 | Horrorbolt | Ready | 502182 | yes |  |
| 7 | Wrath of the Black Empire | Ready | 504904 | yes |  |
| 8 | Sanity Tap | Ready | 802575 |  |  |
| 9 | Void Shield | Ready | 578115 |  |  |
| 10 | Corrupt Mind | Ready | 560109 |  |  |
| 11 | Hallucination | Ready | 560301 |  |  |
| 12 | Greater Whispers of Y'shaarj | Ready | 561392 |  |  |
| 13 | Eldritch Ritual | Ready | 804777 |  |  |
| 14 | Summoning Obelisk | Ready | 1200011 |  |  |
| 15 | Whispers of C'thun | Ready | 572905 |  |  |
| 16 | Eldritch Shock | Ready | 808038 |  |  |
| 17 | Void Resilience | Ready | 1119892 |  |  |
| 18 | Isolate | Ready | 800368 |  |  |
| 19 | Tentacle of Yogg-Saron | Ready | 802042 |  |  |
| 20 | Whispers of N'Zoth | Ready | 561386 |  |  |
| 21 | Sermon of Dread | Ready | 620614 |  |  |
| 22 | Whispers of Y'shaarj | Ready | 561391 |  |  |
| 23 | Entropic Slam | Ready | 572846 |  |  |
| 24 | Ritual of Awakening | Ready | 803599 |  |  |
| 25 | Hammer of Twilight | Ready | 806830 | yes |  |
| 26 | Tentacle of C'Thun | Ready | 801153 |  |  |
| 27 | Throw | Ready | 2764 | yes |  |
| 28 | Shoot | Ready | 3018 | yes |  |
| 29 | Blade of the Empire | Ready | 502122 | yes |  |
| 30 | Wand | Ready | 5019 |  |  |

### Cultist: Dreadnought (96)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Twilight Shieldtoss | Ready | 572141 | yes |  |
| 2 | Void Shield | Ready | 578115 |  |  |
| 3 | Corrupt Mind | Ready | 560109 |  |  |
| 4 | Entropic Singularity | Ready | 800430 |  |  |
| 5 | Tentacle of Y'shaarj | Ready | 802044 |  |  |
| 6 | Dreadfall | Ready | 806175 |  |  |
| 7 | Greater Whispers of Y'shaarj | Ready | 561392 |  |  |
| 8 | Restore Sanity | Ready | 801157 |  |  |
| 9 | Eldritch Ritual | Ready | 804777 |  |  |
| 10 | Summoning Obelisk | Ready | 1200011 |  |  |
| 11 | Whispers of C'thun | Ready | 572905 |  |  |
| 12 | Eldritch Shock | Ready | 808038 |  |  |
| 13 | Void Resilience | Ready | 1119892 |  |  |
| 14 | Isolate | Ready | 800368 |  |  |
| 15 | Tentacle of Yogg-Saron | Ready | 802042 |  |  |
| 16 | Whispers of N'Zoth | Ready | 561386 |  |  |
| 17 | Sermon of Dread | Ready | 620614 |  |  |
| 18 | Whispers of Y'shaarj | Ready | 561391 |  |  |
| 19 | Sanity Tap | Ready | 802575 |  |  |
| 20 | Entropic Slam | Ready | 572846 |  |  |
| 21 | Ritual of Awakening | Ready | 803599 |  |  |
| 22 | Gaze of C'Thun | Ready | 502141 | yes |  |
| 23 | Hammer of Twilight | Ready | 806830 | yes |  |

### Cultist: Heretic (40)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Void Shield | TargetHealth 25 | 578115 |  |  |
| 2 | Gaze of C'Thun | TargetHealth 25 | 502141 | yes |  |
| 3 | Sanity Tap | Mana 15 | 802575 |  |  |
| 4 | Void Shield | TargetHealth 65 | 578115 |  |  |
| 5 | Gaze of C'Thun | TargetHealth 65 | 502141 | yes |  |
| 6 | Eldritch Shock | TargetHealth 65 | 808038 |  |  |
| 7 | Eldritch Mending | TargetHealth 65 | 574325 |  |  |
| 8 | Abyssal Covenant | Ready | 500751 |  |  |
| 9 | Void Shield | Ready | 578115 |  |  |
| 10 | Satiate | Mana 15 | 804275 |  |  |
| 11 | Gaze of C'Thun | Ready | 502141 | yes |  |
| 12 | Hand of Yogg-Saron | Ready | 704476 |  |  |
| 13 | Greater Whispers of Y'shaarj | Ready | 561392 |  |  |
| 14 | Restore Sanity | Ready | 801157 |  |  |
| 15 | Whispers of C'thun | Ready | 572905 |  |  |
| 16 | Eldritch Shock | Ready | 808038 |  |  |
| 17 | Void Resilience | Ready | 1119892 |  |  |
| 18 | Whispers of N'Zoth | Ready | 561386 |  |  |
| 19 | Whispers of Y'shaarj | Ready | 561391 |  |  |
| 20 | Sanity Tap | Ready | 802575 |  |  |
| 21 | Entropic Slam | Ready | 572846 |  |  |
| 22 | Hammer of Twilight | Ready | 806830 | yes |  |
| 23 | Shoot | Ready | 3018 | yes |  |
| 24 | Wand | Ready | 5019 |  |  |

### Starcaller: Moon Guard (100)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Celestial Strike | Mana 40 | 502292 | yes |  |
| 2 | Lunar Lance | MissingDebuff Lunar Lance | 502339 |  | yes |
| 3 | Starburst | Ready | 801996 |  |  |
| 4 | Celestial Cleave | Ready | 802437 |  |  |
| 5 | Starsunder | Ready | 802473 | yes |  |
| 6 | Celestial Strike | Ready | 502292 | yes |  |
| 7 | Warden's Blade | Ready | 806816 | yes |  |
| 8 | Tidal Rebirth | Ready | 803635 |  |  |
| 9 | Grace of the Moon | Ready | 570124 |  |  |
| 10 | Arcane Protection | Ready | 573345 |  |  |
| 11 | Elune's Purification | Ready | 520869 |  |  |
| 12 | Eclipse of Fury | Ready | 570221 |  |  |
| 13 | Celestial Awakening | Ready | 803617 |  |  |
| 14 | Celestial Mind | Ready | 301225 |  |  |
| 15 | Moon Arrow | Ready | 803925 | yes |  |

### Starcaller: Sentinel (44)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Hand of Elune | SelfHealth 65 (self only) (never) | 801990 |  |  |
| 2 | Arrow of the Goddess | Ready | 563725 |  |  |
| 3 | Starfire Shot | TargetAura Scattered Stars | 804469 |  |  |
| 4 | Moon Arrow | Mana 40 | 803925 | yes |  |
| 5 | Starfire Shot | Ready | 804469 |  |  |
| 6 | Huntress Shot | Ready | 680589 | yes |  |
| 7 | Lunar Lance | TargetAura Scattered Stars | 502339 |  | yes |
| 8 | Trueshot | Ready | 520739 |  |  |
| 9 | Warden's Blade | Ready | 806816 | yes |  |
| 10 | Celestial Cleave | Ready | 802437 |  |  |
| 11 | Celestial Strike | Ready | 502292 | yes |  |
| 12 | Starsunder | Ready | 802473 | yes |  |
| 13 | Auto Shot | Ready | 75 |  |  |
| 14 | Wand | Ready | 5019 |  |  |

### Starcaller: Moon Priest (43)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Moonwell Splash | TargetHealth 25 | 503027 |  |  |
| 2 | Lunar Eclipse | TargetHealth 25 | 800386 |  |  |
| 3 | Touch of Moonlight | TargetHealth 65 | 574328 |  |  |
| 4 | Hand of Elune | TargetHealth 45 | 801990 |  |  |
| 5 | Celestial Awakening | Mana 15 | 803617 |  |  |
| 6 | Moon Arrow | Mana 15 | 803925 | yes |  |
| 7 | Huntress Shot | Ready | 680589 | yes |  |
| 8 | Lunar Eclipse | Ready | 800386 |  |  |
| 9 | Lunar Lance | Ready | 502339 |  | yes |
| 10 | Stellar Convergence | Ready | 572784 |  |  |
| 11 | Lunar Lance | MissingDebuff Lunar Lance | 502339 |  | yes |
| 12 | Celestial Strike | Ready | 502292 | yes |  |
| 13 | Moonwell | Ready | 804739 |  |  |
| 14 | Tidal Rebirth | Ready | 803635 |  |  |
| 15 | Grace of the Moon | Ready | 570124 |  |  |
| 16 | Arcane Protection | Ready | 573345 |  |  |
| 17 | Elune's Purification | Ready | 520869 |  |  |
| 18 | Eclipse of Fury | Ready | 570221 |  |  |
| 19 | Celestial Cleave | Ready | 802437 |  |  |
| 20 | Celestial Awakening | Ready | 803617 |  |  |
| 21 | Stellar Drift | Ready | 800501 |  |  |
| 22 | Celestial Mind | Ready | 301225 |  |  |
| 23 | Moon Arrow | Ready | 803925 | yes |  |
| 24 | Auto Shot | Ready | 75 |  |  |
| 25 | Starsunder | Ready | 802473 | yes |  |
| 26 | Wand | Ready | 5019 |  |  |

### Starcaller: Warden (45)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Avatar of Vengeance | Ready | 680822 |  |  |
| 2 | Astral Blade | Ready | 805563 | yes |  |
| 3 | Warden's Blade | Ready | 806816 | yes |  |
| 4 | Lunar Lance | TargetAura Scattered Stars | 502339 |  | yes |
| 5 | Fan of Knives | Ready | 681545 |  |  |
| 6 | Starsunder | Ready | 802473 | yes |  |
| 7 | Umbral Blade | TargetAura Scattered Stars | 681565 |  |  |
| 8 | Celestial Strike | Ready | 502292 | yes |  |
| 9 | Sentinel Glaive | Ready | 800506 | yes |  |

### Sun Cleric: Piety (46)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Solar Prayer | SelfHealth 65 (self only) (never) | 806479 |  |  |
| 2 | Sun Down | Ready | 572752 | yes |  |
| 3 | Horusath Blast | Ready | 572801 | yes |  |
| 4 | Dawnsear | HasAura Herald of Dawn | 554406 | yes |  |
| 5 | Rapture | Ready | 807372 | yes |  |
| 6 | Solar Concord | Ready | 301266 |  |  |
| 7 | Dawnsear | HasAura Spears of Glory | 554406 | yes |  |
| 8 | Dawnfall | Ready | 806118 |  |  |
| 9 | Dawnsear | HasAura Dawn | 554406 | yes |  |
| 10 | Sunflare | Ready | 502396 | yes |  |
| 11 | Dawnsear | Ready | 554406 | yes |  |
| 12 | New Day | Ready | 800600 |  |  |
| 13 | Glare | Ready | 807870 |  |  |
| 14 | Devotion of Emperors | Ready | 572552 |  |  |
| 15 | Devotion of Radiance | Ready | 575043 |  |  |
| 16 | Gavel of Wrath | Ready | 802561 | yes |  |
| 17 | Chains of Light | Ready | 801524 |  |  |
| 18 | Devotion of Dawn | Ready | 572389 |  |  |
| 19 | Gavel of Grace | Ready | 807987 | yes |  |
| 20 | Revivify | Ready | 803592 |  |  |
| 21 | Gavel of Light | Ready | 502476 | yes |  |
| 22 | Devotion of Grace | Ready | 300865 |  |  |
| 23 | Dawn | Ready | 804584 |  |  |
| 24 | Shoot | Ready | 3018 | yes |  |
| 25 | Wand | Ready | 5019 |  |  |

### Sun Cleric: Valkyrie (47)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Solar Prayer | SelfHealth 65 (self only) (never) | 806479 |  |  |
| 2 | Dawn | AuraStacks Solar Power 20 | 804584 |  |  |
| 3 | Sunslam | HasAura Dawn | 807973 | yes |  |
| 4 | Dawnfall | Ready | 806118 |  |  |
| 5 | Radiance | Ready | 800054 |  |  |
| 6 | Divine Retribution | Ready | 680624 | yes |  |
| 7 | Glorious Execution | Ready | 803913 | yes |  |
| 8 | Horusath Blast | Ready | 572801 | yes |  |
| 9 | Gavel of Grace | Ready | 807987 | yes |  |
| 10 | Justice | Ready | 572848 |  |  |
| 11 | Gavel of Light | Ready | 502476 | yes |  |
| 12 | Dawn | Ready | 804584 |  |  |
| 13 | Auto Attack | Ready | 6603 |  |  |
| 14 | Valkyr's Calling | Ready | 520024 |  |  |
| 15 | New Day | Ready | 800600 |  |  |
| 16 | Glare | Ready | 807870 |  |  |
| 17 | Devotion of Emperors | Ready | 572552 |  |  |
| 18 | Devotion of Radiance | Ready | 575043 |  |  |
| 19 | Gavel of Wrath | Ready | 802561 | yes |  |
| 20 | Devotion of Dawn | Ready | 572389 |  |  |
| 21 | Revivify | Ready | 803592 |  |  |
| 22 | Devotion of Grace | Ready | 300865 |  |  |
| 23 | Sunflare | Ready | 502396 | yes |  |

### Sun Cleric: Blessings (98)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Daybreak | TargetHealth 25 | 572035 |  |  |
| 2 | Shine | TargetHealth 25 | 502455 |  |  |
| 3 | Dawn | TargetHealth 25 | 804584 |  |  |
| 4 | Daybreak | TargetHealth 45 | 572035 |  |  |
| 5 | Bless | Ready | 804247 |  |  |
| 6 | Bless | TargetHealth 45 | 804247 |  |  |
| 7 | Solar Invocation: Resplendence | TargetHealth 45 | 806159 |  |  |
| 8 | Illumination | TargetHealth 45 | 502429 |  |  |
| 9 | Dawn | TargetHealth 45 | 804584 |  |  |
| 10 | Illumination | TargetHealth 65 | 502429 |  |  |
| 11 | Shine | TargetHealth 65 | 502455 |  |  |
| 12 | Solar Prayer | SelfHealth 45 (self only) (never) | 806479 |  |  |
| 13 | Gavel of Grace | Mana 15 | 807987 | yes |  |
| 14 | Gavel of Light | Ready | 502476 | yes |  |
| 15 | Solar Invocation: Conquest | Ready | 800764 |  |  |
| 16 | Circle of Valor | Ready | 520647 |  |  |
| 17 | Solar Invigoration | Ready | 806123 |  |  |
| 18 | Devotion of Emperors | Ready | 572552 |  |  |
| 19 | Devotion of Radiance | Ready | 575043 |  |  |
| 20 | Devotion of Dawn | Ready | 572389 |  |  |
| 21 | Revivify | Ready | 803592 |  |  |

### Sun Cleric: Seraphim (48)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Illumination | SelfHealth 65 (self only) (never) | 502429 |  |  |
| 2 | Dawnbreak | Ready | 504580 |  |  |
| 3 | Dawn | Ready | 804584 |  |  |
| 4 | Circle of Valor | Ready | 520647 |  |  |
| 5 | Solar Nova | Ready | 681433 |  |  |
| 6 | Solar Invocation: Conquest | Ready | 800764 |  |  |
| 7 | Glare | Ready | 807870 |  |  |
| 8 | Justicar's Wrath | Ready | 806980 | yes |  |
| 9 | Devotion of Emperors | Ready | 572552 |  |  |
| 10 | Dawnfall | Ready | 806118 |  |  |
| 11 | Solar Invocation: Ascension | Ready | 572157 |  |  |
| 12 | Devotion of Radiance | Ready | 575043 |  |  |
| 13 | Gavel of Wrath | Ready | 802561 | yes |  |
| 14 | Chains of Light | Ready | 801524 |  |  |
| 15 | Devotion of Dawn | Ready | 572389 |  |  |
| 16 | Gavel of Grace | Ready | 807987 | yes |  |
| 17 | Revivify | Ready | 803592 |  |  |
| 18 | Gavel of Light | Ready | 502476 | yes |  |
| 19 | Devotion of Grace | Ready | 300865 |  |  |

### Tinker: Demolition (49)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Air Strike | Ready | 801744 |  |  |
| 2 | Build: Sentry Turret | Ready | 500239 |  |  |
| 3 | Bomb Toss | Ready | 547209 | yes |  |
| 4 | Sticky Bomb | Ready | 502564 | yes |  |
| 5 | Repair Shot | SelfHealth 65 (self only) (never) | 574152 |  |  |
| 6 | Rocket Launcher | Ready | 573268 | yes |  |
| 7 | Scrap Shot | Ready | 500561 | yes |  |
| 8 | Build: Spider Bomb | Ready | 500535 |  |  |
| 9 | Build: Firepot Drone | Ready | 500600 |  |  |
| 10 | Macro-Gravity Zone | Ready | 707104 |  |  |
| 11 | Build: Oil-Spill Pylon | Ready | 707257 |  |  |
| 12 | Build: Destructo-Bot | Ready | 804673 |  |  |
| 13 | Greater Mana Module | Ready | 803665 |  |  |
| 14 | Strength Bionics | Ready | 510176 |  |  |
| 15 | Warning Shot | Ready | 534480 |  |  |
| 16 | Arcane Bionics | Ready | 541493 |  |  |
| 17 | Build: Battle Turret X-13 | Ready | 504680 |  |  |
| 18 | Build: Rusthound | Ready | 803437 |  |  |
| 19 | Freeze Ray | Ready | 806157 |  |  |
| 20 | Build: Replenishment Beacon | Ready | 560750 |  |  |
| 21 | Control Mechanical | MissingDebuff Control Mechanical | 807846 |  | yes |
| 22 | Nanobot Recharger | Ready | 803552 |  |  |
| 23 | Mana Module | Ready | 803663 |  |  |
| 24 | Build: Mechano-Bear | Ready | 803405 |  |  |
| 25 | Build: Portable Sawmill | Ready | 804707 |  |  |
| 26 | Auto Shot | Ready | 75 |  |  |
| 27 | Defibrillate | Ready | 803631 |  |  |
| 28 | Build: Clockwork Assistant | Ready | 803436 |  |  |

### Tinker: Invention (51)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Zap! | TargetHealth 25 | 681298 |  |  |
| 2 | Emergency Heal | TargetHealth 25 | 802691 |  |  |
| 3 | Nanobot Reconstruction | Ready | 502561 |  | yes |
| 4 | Zap! | TargetHealth 65 | 681298 |  |  |
| 5 | Mana Module | Mana 15 | 803663 |  |  |
| 6 | Build: Replenishment Beacon | Mana 40 | 560750 |  |  |
| 7 | Repair Shot | TargetHealth 65 | 574152 |  |  |
| 8 | Auto Resuscitation Device | Ready | 520445 |  |  |
| 9 | Stim Augmentation | Ready | 653239 |  |  |
| 10 | Build: Destructo-Bot | Ready | 804673 |  |  |
| 11 | Greater Mana Module | Ready | 803665 |  |  |
| 12 | Build: Battle Turret X-13 | Ready | 504680 |  |  |
| 13 | Build: Rusthound | Ready | 803437 |  |  |
| 14 | Build: Replenishment Beacon | Ready | 560750 |  |  |
| 15 | Mana Module | Ready | 803663 |  |  |
| 16 | Build: Mechano-Bear | Ready | 803405 |  |  |
| 17 | 'Pick Lock' | Ready | 804154 |  |  |
| 18 | Build: Portable Sawmill | Ready | 804707 |  |  |
| 19 | Defibrillate | Ready | 803631 |  |  |
| 20 | Build: Clockwork Assistant | Ready | 803436 |  |  |
| 21 | Auto Shot | Ready | 75 |  |  |
| 22 | Power Module | Ready | 707688 |  |  |

### Tinker: Mechanics (50)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Air Strike | Ready | 801744 |  |  |
| 2 | Mechsuit: Laser Beam | Ready | 807291 | yes |  |
| 3 | Build: Mechsuit | Ready | 801384 |  |  |
| 4 | Sticky Bomb | Ready | 502564 | yes |  |
| 5 | Build: Sentry Turret | Ready | 500239 |  |  |
| 6 | Makeshift Dynamite | Ready | 572888 | yes |  |
| 7 | Upgrade! | Ready | 800349 |  |  |
| 8 | Overclocked Machine | Ready | 806757 |  |  |
| 9 | Scrap Shot | Ready | 500561 | yes |  |
| 10 | Mechsuit: Combustion | Ready | 803444 | yes |  |
| 11 | Build: Scrapmaw | Ready | 500242 |  |  |
| 12 | Macro-Gravity Zone | Ready | 707104 |  |  |
| 13 | Mechsuit: Activate Jets | Ready | 801389 |  |  |
| 14 | Build: Destructo-Bot | Ready | 804673 |  |  |
| 15 | Greater Mana Module | Ready | 803665 |  |  |
| 16 | Strength Bionics | Ready | 510176 |  |  |
| 17 | Warning Shot | Ready | 534480 |  |  |
| 18 | Arcane Bionics | Ready | 541493 |  |  |
| 19 | Build: Battle Turret X-13 | Ready | 504680 |  |  |
| 20 | Build: Rusthound | Ready | 803437 |  |  |
| 21 | Freeze Ray | Ready | 806157 |  |  |
| 22 | Build: Replenishment Beacon | Ready | 560750 |  |  |
| 23 | Control Mechanical | MissingDebuff Control Mechanical | 807846 |  | yes |
| 24 | Nanobot Recharger | Ready | 803552 |  |  |
| 25 | Mana Module | Ready | 803663 |  |  |
| 26 | Build: Mechano-Bear | Ready | 803405 |  |  |
| 27 | 'Pick Lock' | Ready | 804154 |  |  |
| 28 | Build: Portable Sawmill | Ready | 804707 |  |  |
| 29 | Auto Shot | Ready | 75 |  |  |
| 30 | Defibrillate | Ready | 803631 |  |  |
| 31 | Build: Clockwork Assistant | Ready | 803436 |  |  |

### Venomancer: Rot (54)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Wilt | MissingDebuff Wilt | 620072 | yes | yes |
| 2 | Spore | MissingDebuff Spore | 572869 | yes | yes |
| 3 | Serpent's Fang | Ready | 552783 | yes |  |
| 4 | Venom Bolt | Ready | 573334 | yes |  |
| 5 | Serpent Lord's Ring | Ready | 503923 |  |  |
| 6 | Fungal Assailant | Ready | 504344 |  |  |
| 7 | Sepsis Bloom | Ready | 504867 | yes |  |
| 8 | Spindlebind | Ready | 502895 |  |  |
| 9 | Decay | Ready | 800910 |  |  |
| 10 | Shadra's Lair | Ready | 804978 |  |  |
| 11 | Mycosis | Ready | 572156 | yes |  |
| 12 | Myotoxin | Ready | 572304 |  |  |
| 13 | Spawn | Ready | 807675 |  |  |
| 14 | Brood Trap | Ready | 803525 |  |  |
| 15 | Toxic Pheromones | Ready | 707692 |  |  |
| 16 | Mantid Descent | Ready | 570123 |  |  |
| 17 | Skitter | Ready | 800848 |  |  |
| 18 | Parasite | Ready | 800921 |  |  |
| 19 | Beetle Pheromones | Ready | 803655 |  |  |
| 20 | Antivenom | Ready | 800905 |  |  |
| 21 | Prayer Beads | Ready | 520848 |  |  |
| 22 | Spider Pheromones | Ready | 803650 |  |  |
| 23 | Shoot | Ready | 3018 | yes |  |
| 24 | Wand | Ready | 5019 |  |  |

### Venomancer: Stalking (53)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Facemelter | AuraStacks Brood Mark 5 | 572901 | yes | yes |
| 2 | Rotfang | AuraStacks Brood Mark 5 | 807605 | yes | yes |
| 3 | Widowmaker | AuraStacks Brood Mark 5 | 573342 | yes |  |
| 4 | Withering Venom | MissingDebuff Withering Venom | 707090 | yes | yes |
| 5 | Nerubian Sting | MissingDebuff Nerubian Sting | 502911 | yes | yes |
| 6 | Widow's Kiss | Ready | not found |  |  |
| 7 | Venom Fang | Ready | 502903 | yes |  |
| 8 | Nerubian Sting | Ready | 502911 | yes | yes |
| 9 | Spindlebind | Ready | 502895 |  |  |
| 10 | Hive Instinct | Ready | 804968 |  |  |
| 11 | Shadra's Lair | Ready | 804978 |  |  |
| 12 | Myotoxin | Ready | 572304 |  |  |
| 13 | Spawn | Ready | 807675 |  |  |
| 14 | Brood Trap | Ready | 803525 |  |  |
| 15 | Toxic Pheromones | Ready | 707692 |  |  |
| 16 | Mantid Descent | Ready | 570123 |  |  |
| 17 | Skitter | Ready | 800848 |  |  |
| 18 | Parasite | Ready | 800921 |  |  |
| 19 | Beetle Pheromones | Ready | 803655 |  |  |
| 20 | Antivenom | Ready | 800905 |  |  |
| 21 | Prayer Beads | Ready | 520848 |  |  |
| 22 | Spider Pheromones | Ready | 803650 |  |  |

### Venomancer: Fortitude (52)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Lifeblood | SelfHealth 45 (never) | 804963 |  |  |
| 2 | Expulsion | MissingDebuff Expulsion | 807598 |  | yes |
| 3 | Rejuvenating Venom | SelfHealth 65 (self only) (never) | 630868 |  |  |
| 4 | Carapace Crash | Ready | 573063 |  |  |
| 5 | Hivebreak | Ready | 572038 | yes |  |
| 6 | Claw Strike | Ready | 503172 | yes |  |
| 7 | Venomtip Poison | Ready | 503160 | yes |  |
| 8 | Barbed Stinger | Ready | 803196 |  |  |
| 9 | Chitin Rush | Ready | 803644 |  |  |
| 10 | Pinch | Ready | 704235 | yes |  |
| 11 | Hive Instinct | Ready | 804968 |  |  |
| 12 | Shadra's Lair | Ready | 804978 |  |  |
| 13 | Myotoxin | Ready | 572304 |  |  |
| 14 | Spawn | Ready | 807675 |  |  |
| 15 | Toxic Pheromones | Ready | 707692 |  |  |
| 16 | Mantid Descent | Ready | 570123 |  |  |
| 17 | Beetle Pheromones | Ready | 803655 |  |  |
| 18 | Antivenom | Ready | 800905 |  |  |
| 19 | Prayer Beads | Ready | 520848 |  |  |
| 20 | Spider Pheromones | Ready | 803650 |  |  |
| 21 | Arachnophobia | Ready | 804970 |  |  |
| 22 | Serpent's Fang | Ready | 552783 | yes |  |
| 23 | Throw | Ready | 2764 | yes |  |

### Venomancer: Vizier (101)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Shadra's Prayer | TargetHealth 25 | 502947 |  | yes |
| 2 | Alkahest | TargetHealth 25 | 578310 |  |  |
| 3 | Alkahest | TargetHealth 65 | 578310 |  |  |
| 4 | Green Salve | TargetHealth 65 | 502981 |  | yes |
| 5 | Shadra's Prayer | TargetHealth 65 | 502947 |  | yes |
| 6 | Mending Mist | TargetHealth 65 | 502957 |  | yes |
| 7 | Spindlebind | Ready | 502895 |  |  |
| 8 | Myotoxin | Ready | 572304 |  |  |
| 9 | Spawn | Ready | 807675 |  |  |
| 10 | Brood Trap | Ready | 803525 |  |  |
| 11 | Toxic Pheromones | Ready | 707692 |  |  |
| 12 | Mantid Descent | Ready | 570123 |  |  |
| 13 | Skitter | Ready | 800848 |  |  |
| 14 | Parasite | Ready | 800921 |  |  |
| 15 | Beetle Pheromones | Ready | 803655 |  |  |
| 16 | Antivenom | Ready | 800905 |  |  |
| 17 | Prayer Beads | Ready | 520848 |  |  |
| 18 | Spider Pheromones | Ready | 803650 |  |  |
| 19 | Arachnophobia | Ready | 804970 |  |  |
| 20 | Venom Fang | Ready | 502903 | yes |  |
| 21 | Serpent's Fang | Ready | 552783 | yes |  |
| 22 | Throw | Ready | 2764 | yes |  |
| 23 | Shoot | Ready | 3018 | yes |  |
| 24 | Venom Bolt | Ready | 573334 | yes |  |
| 25 | Wand | Ready | 5019 |  |  |

### Reaper: Harvest (56)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Slaughter | HasAura Extinction | 500434 |  |  |
| 2 | Slaughter | Ready | 500434 |  |  |
| 3 | Withering Touch | MissingDebuff Withering Touch | 573071 |  |  |
| 4 | Doomrend | Ready | 567532 | yes |  |
| 5 | Shudder Scythe | Ready | 572382 |  |  |
| 6 | Murder | Ready | 572382 |  |  |
| 7 | Soul Tap | Ready | 807397 |  |  |
| 8 | Wraithblade | Ready | 806823 | yes |  |
| 9 | Crow's Harvest | Ready | 504537 |  |  |
| 10 | Soul Strike | Ready | 500646 | yes |  |
| 11 | Reap | Ready | 573303 | yes |  |
| 12 | Auto Attack | Ready | 6603 |  |  |
| 13 | Scythe Rush | Ready | 500359 |  |  |
| 14 | Tormented Souls | Ready | 500483 |  |  |
| 15 | Harvesting Grounds | Ready | 705413 |  |  |
| 16 | Siphon Essence | Ready | 807740 | yes |  |
| 17 | Haunt | Ready | 573425 |  |  |
| 18 | Deathstalker | Ready | 804054 |  |  |
| 19 | Soulslam | Ready | 504014 |  |  |
| 20 | Ghost Claw | Ready | 807234 |  |  |
| 21 | Writhe | Ready | 801337 |  |  |
| 22 | Whisper of the Lost | Ready | 520047 |  |  |
| 23 | Spectral Hand | Ready | 520046 |  |  |
| 24 | Spectre Stride | Ready | 802426 |  |  |
| 25 | Throw | Ready | 2764 | yes |  |
| 26 | Soulrend | Ready | 572342 | yes |  |

### Reaper: Soul (55)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Deathchaser | MissingDebuff Deathchaser | 573053 | yes | yes |
| 2 | Soulslam | Ready | 504014 |  |  |
| 3 | Wraithblade | Ready | 806823 | yes |  |
| 4 | Dirge | Ready | 803839 |  |  |
| 5 | Murder | Ready | 504622 | yes |  |
| 6 | Soul Strike | Ready | 500646 | yes |  |
| 7 | Reap | Ready | 573303 | yes |  |
| 8 | Soulrend | Ready | 572342 | yes |  |
| 9 | Scythe Rush | Ready | 500359 |  |  |
| 10 | Tormented Souls | Ready | 500483 |  |  |
| 11 | Withering Touch | Ready | 573071 |  |  |
| 12 | Sinister Litany | Ready | 805185 |  |  |
| 13 | Ghastly Screech | Ready | 807721 |  |  |
| 14 | Soul Tap | Ready | 807397 |  |  |
| 15 | Haunt | Ready | 573425 |  |  |
| 16 | Deathstalker | Ready | 804054 |  |  |
| 17 | Ghost Claw | Ready | 803985 |  |  |
| 18 | Writhe | Ready | 801337 |  |  |
| 19 | Whisper of the Lost | Ready | 520047 |  |  |
| 20 | Spectral Hand | Ready | 520046 |  |  |
| 21 | Spectre Stride | Ready | 802426 |  |  |
| 22 | Throw | Ready | 2764 | yes |  |

### Reaper: Domination (57)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Deathwind | SelfHealth 65 (self only) (never) | 502994 |  | yes |
| 2 | Soul Strike | Ready | 500646 | yes |  |
| 3 | Dreadwake | Ready | 503531 |  |  |
| 4 | Requiem | Ready | 806844 |  |  |
| 5 | Reap | Ready | 573303 | yes |  |
| 6 | Scythe Rush | Ready | 500359 |  |  |
| 7 | Tormented Souls | Ready | 500483 |  |  |
| 8 | Spectral Scythe | Ready | 500484 |  |  |
| 9 | Withering Touch | Ready | 573071 |  |  |
| 10 | Bolstered Form | Ready | 680337 |  |  |
| 11 | Wraithblade | Ready | 806823 | yes |  |
| 12 | Soul Tap | Ready | 807397 |  |  |
| 13 | Haunt | Ready | 573425 |  |  |
| 14 | Deathstalker | Ready | 804054 |  |  |
| 15 | Soulslam | Ready | 504014 |  |  |
| 16 | Ghost Claw | Ready | 803985 |  |  |
| 17 | Writhe | Ready | 801337 |  |  |
| 18 | Whisper of the Lost | Ready | 520047 |  |  |
| 19 | Spectral Hand | Ready | 520046 |  |  |
| 20 | Spectre Stride | Ready | 802426 |  |  |
| 21 | Throw | Ready | 2764 | yes |  |
| 22 | Murder | Ready | 504622 | yes |  |
| 23 | Soulrend | Ready | 572342 | yes |  |

### Primalist: Wildwalker (59)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Therazane's Rage | Ready | 503736 |  |  |
| 2 | Savage Frenzy | Ready | 806549 |  |  |
| 3 | Totemic Smash | Ready | 802557 | yes |  |
| 4 | Seismic Crash | Ready | 503264 | yes | yes |
| 5 | Rylak's Bite | Ready | 706494 | yes |  |
| 6 | Wildclaw | Ready | 520566 | yes |  |
| 7 | Seismic Spike | Ready | 582532 | yes |  |
| 8 | Primal Shred | Ready | 502732 |  |  |
| 9 | Protective Roar | Ready | 802782 |  |  |
| 10 | Essence of Nature | Ready | 581315 |  |  |
| 11 | Earthen Endurance | Ready | 570755 |  |  |
| 12 | Ursoc's Bellow | Ready | 707735 |  |  |
| 13 | Earthquake | MissingDebuff Earthquake | 520745 |  | yes |
| 14 | Return to Life | Ready | 803610 |  |  |
| 15 | Primal Instinct | Ready | 573349 |  |  |
| 16 | Stoneshard | Ready | 681536 | yes |  |
| 17 | Grove Instinct | Ready | 572815 |  |  |
| 18 | Throw | Ready | 2764 | yes |  |
| 19 | Geode Barrage | Ready | 502776 | yes |  |

### Primalist: Mountain King (60)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Geode Barrage | HasAura Aftershock | 502776 | yes |  |
| 2 | Primal Rush | Ready | 502724 |  |  |
| 3 | Quake | Ready | 505157 |  |  |
| 4 | Ursoc's Bellow | MissingDebuff Ursoc's Bellow | 707735 |  |  |
| 5 | Mountain Hammer | Ready | 681424 | yes |  |
| 6 | Protective Roar | Ready | 802782 |  |  |
| 7 | Essence of Nature | Ready | 581315 |  |  |
| 8 | Earthen Endurance | Ready | 570755 |  |  |
| 9 | Soothing Touch | Ready | 520841 |  |  |
| 10 | Earthquake | MissingDebuff Earthquake | 520745 |  | yes |
| 11 | Nature's Call | Ready | 800146 |  |  |
| 12 | Return to Life | Ready | 803610 |  |  |
| 13 | Seismic Spike | Ready | 582532 | yes |  |
| 14 | Therazane's Rage | Ready | 503736 |  |  |
| 15 | Primal Instinct | Ready | 573349 |  |  |
| 16 | Stoneshard | Ready | 681536 | yes |  |
| 17 | Grove Instinct | Ready | 572815 |  |  |
| 18 | Seismic Crash | MissingDebuff Seismic Crash | 503264 | yes | yes |
| 19 | Throw | Ready | 2764 | yes |  |
| 20 | Wildclaw | Ready | 520566 | yes |  |

### Primalist: Geomancy (95)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Seismic Tremor | MissingDebuff Seismic Tremor | 681114 | yes | yes |
| 2 | Seismic Spike | Ready | 582532 | yes |  |
| 3 | Geode Barrage | Ready | 502776 | yes |  |
| 4 | Stoneshard | Ready | 681536 | yes |  |
| 5 | Primal Rush | Ready | 502724 |  |  |
| 6 | Terrasurge | Ready | 574162 | yes |  |
| 7 | Protective Roar | Ready | 802782 |  |  |
| 8 | Magma Fissure | Ready | 803829 |  |  |
| 9 | Essence of Nature | Ready | 581315 |  |  |
| 10 | Earthen Endurance | Ready | 570755 |  |  |
| 11 | Soothing Touch | Ready | 520841 |  |  |
| 12 | Ursoc's Bellow | Ready | 707735 |  |  |
| 13 | Earthquake | MissingDebuff Earthquake | 520745 |  | yes |
| 14 | Nature's Call | Ready | 800146 |  |  |
| 15 | Return to Life | Ready | 803610 |  |  |
| 16 | Therazane's Rage | Ready | 503736 |  |  |
| 17 | Primal Instinct | Ready | 573349 |  |  |
| 18 | Grove Instinct | Ready | 572815 |  |  |
| 19 | Seismic Crash | MissingDebuff Seismic Crash | 503264 | yes | yes |
| 20 | Throw | Ready | 2764 | yes |  |
| 21 | Shoot | Ready | 3018 | yes |  |
| 22 | Wildclaw | Ready | 520566 | yes |  |
| 23 | Wand | Ready | 5019 |  |  |

### Primalist: Grovekeeper (58)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Therazane's Rage | Ready | 503736 |  |  |
| 2 | Grove Guardian | Ready | 503721 |  |  |
| 3 | Neptulon's Wrath | Ready | 807467 |  |  |
| 4 | Geode Barrage | HasAura Aftershock | 502776 | yes |  |
| 5 | Seismic Wave | Ready | 572878 |  |  |
| 6 | Seismic Crash | MissingDebuff Seismic Crash | 503264 | yes | yes |
| 7 | Hand of the Earthmother | SelfHealth 65 (self only) (never) | 502808 |  |  |
| 8 | Wildclaw | Ready | 520566 | yes |  |
| 9 | Earthquake | MissingDebuff Earthquake | 520745 |  | yes |
| 10 | Ancient of War | Ready | 504222 |  |  |
| 11 | Sacred Grove | Ready | 800180 |  |  |
| 12 | Primal Awakening | Ready | 807560 |  |  |
| 13 | Primal Instinct | Ready | 573349 |  |  |
| 14 | Seismic Spike | Ready | 582532 | yes |  |
| 15 | Geode Barrage | Ready | 502776 | yes |  |
| 16 | Primal Rush | Ready | 502724 |  |  |
| 17 | Protective Roar | Ready | 802782 |  |  |
| 18 | Ancient of Lore | Ready | 805105 |  |  |
| 19 | Essence of Nature | Ready | 581315 |  |  |
| 20 | Earthen Endurance | Ready | 570755 |  |  |
| 21 | Soothing Touch | Ready | 520841 |  |  |
| 22 | Ursoc's Bellow | Ready | 707735 |  |  |
| 23 | Nature's Call | Ready | 800146 |  |  |
| 24 | Spirit Charge | Ready | 504570 |  |  |
| 25 | Return to Life | Ready | 803610 |  |  |
| 26 | Grove Instinct | Ready | 572815 |  |  |
| 27 | Throw | Ready | 2764 | yes |  |
| 28 | Shoot | Ready | 3018 | yes |  |
| 29 | Wand | Ready | 5019 |  |  |

### Runemaster: Glyphic (62)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Thaumaturgy | HasAura Arcane Glyph | 520074 | yes |  |
| 2 | Glyphic Ruin | HasAura Arcane Glyph | 572120 | yes |  |
| 3 | Primordial Blast | Ready | 805794 | yes |  |
| 4 | Primordial Pulse | Ready | 563206 |  |  |
| 5 | Runic Obliteration | Ready | 805794 | yes |  |
| 6 | Zenith | Ready | 712325 |  |  |
| 7 | Warpdagger | Ready | 500287 |  |  |
| 8 | Leyline Adjustment | Ready | 561265 |  |  |
| 9 | Manuscription | Ready | 524952 | yes |  |
| 10 | Power Engraving | Ready | 500296 |  |  |
| 11 | Thaumaturgy | Ready | 520074 | yes |  |
| 12 | Frigid Blast | Ready | 502858 | yes |  |
| 13 | Glyphic Ruin | HasAura Flame Glyph | 572120 | yes |  |
| 14 | Frigid Blast | HasAura Cold Elements | 502858 | yes |  |
| 15 | Elemental Burst | Ready | 502834 | yes |  |
| 16 | Eye of the Beholder | Ready | 500121 |  |  |
| 17 | Glacial Rune | Ready | 807842 |  |  |
| 18 | Etching of the Magi | Ready | 560295 |  |  |
| 19 | Leyfeed | Ready | 520269 |  |  |
| 20 | Wand | Ready | 5019 |  |  |

### Runemaster: Engravement (61)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Weapon Engraving: Fire | MissingAura Fire Engraving | 653022 |  |  |
| 2 | Fist of the Ancients | Ready | 712334 | yes |  |
| 3 | Runeblade | TargetAura Marked: Runic Brand | 803736 | yes |  |
| 4 | Primordial Blast | Ready | 805794 | yes |  |
| 5 | Runic Brand | Ready | 712307 | yes |  |
| 6 | Power Engraving | Ready | 500296 |  |  |
| 7 | Runeblade | Ready | 803736 | yes |  |
| 8 | Guarding Rune | Ready | 500464 |  |  |
| 9 | Etching of the Magi | Ready | 560295 |  |  |
| 10 | Elemental Burst | Ready | 502834 | yes |  |

### Runemaster: Riftblade (63)

| # | Spell | Condition | ID | Assist | Ticks |
|---:|---|---|---:|---|---|
| 1 | Hoarfrost | MissingDebuff Hoarfrost | 572737 |  | yes |
| 2 | Hurricane | Ready | 645435 |  |  |
| 3 | Smolder | Ready | 502628 | yes |  |
| 4 | Primordial Blast | Ready | 805794 | yes |  |
| 5 | Runeblade | Ready | 803736 | yes |  |
| 6 | Genesis | Ready | 500501 | yes |  |
| 7 | Leyline Adjustment | Ready | 561265 |  |  |
| 8 | Glacial Rune | Ready | 807842 |  |  |
| 9 | Etching of the Magi | Ready | 560295 |  |  |
| 10 | Weapon Engraving: Air | MissingAura Air Engraving | 653222 |  |  |
| 11 | Leyfeed | Ready | 520269 |  |  |
| 12 | Elemental Burst | Ready | 502834 | yes |  |
