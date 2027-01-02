# Voodoo: notes

Voodoo is Witch Doctor (class 13) spec 5: Shadow Puppets, the threads they leave, and Spirits. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/witchdoctor`, which the other Witch Doctor specs share ([Shadowhunting](shadowhunting-notes.md), [Brewing](brewing-notes.md)). Every talent's status is in `sim/witchdoctor/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionWitchDoctor*.cpp`), not yet checked by players.

The spells' damage and the proc chances match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/witch_doctor.json` in the server's source). `values_test.go` holds the numbers.

## What every Witch Doctor spec shares

| Spell or talent | How the sim plays it |
|---|---|
| Spirits | Five at most, for 12 sec from the last. Each gives 7 mana every 4 sec, and what the talents make of it |
| Hex of Malice 504608 | Its ticks crit, with the chance it was cast with |
| Serpent Wards | An attack as each comes, then every 2 sec while it lasts, with the character's spell power, none of its damage talents, and a creature's chance to crit. One by hand at a time; those that spells bring come on top. The one by hand has an aura while it stands, which the game doesn't, so a rotation can wait for it |
| Mimic Ward 707162 | Casts the character's Malefic Wrath after it, Bad Juju with Voodoo Unleashed, and a Shadowhunter's shots. The copies use the owner for normal damage, hit and crit calculations (`AscensionWitchDoctorSummons.cpp` passes the owner as original caster); they do not trigger another player cast. Gift applies to the Mimic Ward's Spirit Volley, but player-only scripted damage bonuses do not |
| Veil of Darkness 802100 | 15% more damage from the character, and ten blows |
| Wujus | The one switched on in the planner stays on, and is never cast |
| Mirage 501136 | Five Spirits, for a global cooldown |
| Jinxes, idols, effigies | Nothing, but Spirit Idol for its mana |

## Voodoo's own

| Talent or spell | How the sim plays it |
|---|---|
| Shadow Puppets 501087 | The first blow at once, then every 0.75 sec for 3 sec, sooner with haste. Voodoo Mind counts the Spirits there as it's cast |
| Puppeteer's Threads 92084 | 15% of all the damage the target takes from the character for 10 sec, at once as they end. No modifier changes it but PvE Power. Cast again, the spell that put them up doesn't have them last longer |
| Hexfire 573026 | No global cooldown. With Voodoo Spirits it ends the threads there and then |
| Hexfire Wrath 807480 | In Malefic Wrath's place after Hexfire: three enemies, a curse whose ticks crit, and a Serpent Ward for 10 sec |
| Overflowing Juju 705844 | Bad Juju at once, and 10 sec less cooldown for the one after |
| Soul Marionette 704497 | 1% haste a stack, five stacks every 2 sec. At 20, after 8 sec, 15 sec of sure crits for Malefic Wrath and Bad Juju, and five explosions |
| De Other Side 802092 | Ten stacks at most, which don't last longer for more of them |
| Ritual Hexing 705841 | 20% more on a target with Hex of Malice. The data also adds 20 to Hexfire's damage, which the server doesn't |

## The rotation

The default rotation is the server's rules for spec 5 (`CoARotationData.h`). They have no Soul Marionette, Voice of Bwonsamdi or War Golem. On the test character, in level 60 cloth from dungeons and crafting, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 2,090 | 2,050 |
| Spirit Idol, War Golem, Voice of Bwonsamdi, Veil of Darkness, Soul Marionette and Mimic Ward on cooldown, Hex of Malice kept up, Shadow Puppets, Hexfire, Bad Juju, Malefic Wrath | 2,620 | 2,580 |

## For players to check

- A training dummy log against the sim for the same build.
- Whether Hexfire has no global cooldown.
