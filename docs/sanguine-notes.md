# Sanguine: notes

Sanguine is Bloodmage (class 20) spec 26: blood magic that builds up Thirst. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/bloodmage`, which the other Bloodmage specs share ([Accursed](accursed-notes.md), [Eternal](eternal-notes.md), [Fleshweaver](fleshweaver-notes.md)). Every talent's status is in `sim/bloodmage/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionBloodmage*.cpp`), not yet checked by players.

The proc chances and the numbers in `values_test.go` match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/bloodmage.json` in the server's source).

## What every Bloodmage spec shares

| Spell or talent | How the sim plays it |
|---|---|
| Health costs | **Not counted.** The sim has no healers, so the character can always pay, and is always above half its health for Nightmare 300226 |
| Mortal Form and Cursed Form | A spell that needs one can't be cast in the other. Transgression and Sanguine Essence count as both, and Eternal Curse is on all along |
| Night Stalker 807774 | On: the raid is in a dungeon |
| Animated Blood 573299 | A Blood Strike after 2 sec and then every 3, and a swing every 2. New amalgams take the place of the old ones |
| What copies a hit | Cardiac Arrest, Vampiric Feast, Reave's Shadow damage, Sanguine Essence and Vampyr's Kiss. PvE Power doesn't scale them again (the server's ADR 0043) |
| Blood Trails 804858 | Not played: the character would have to walk through the pools |

## Sanguine's own

| Talent or spell | How the sim plays it |
|---|---|
| Thirst 92112 | From each spell that costs health, with 5 Rage. Each takes 7% off the cast of Valanar's Vengeance and Keleseth's Calamity and adds 10% to their damage |
| Insatiable | At ten Thirst: 30% less damage every 3 sec, three times at most, until Vampiric Fang drinks it |
| Thirst for Blood 570023 | Haste up to five Thirst, and harder crits from six |
| Fearmonger 501132 | The server has Taldaram's Torment tick 30% more often, not in 30% less time |
| Night Feast 563736 | For the Rage the character had before it paid for the Bloodbolt |
| Atherann's Anguish 680680 | A share of everything the character itself deals to the target, with its copies, and not what its amalgams deal |

## The rotation

The default rotation is the server's rules for spec 26 (`CoARotationData.h`), which never cast Transgression, Sacrificial Rite or Blood Craving. On the test character, in level 60 cloth from dungeons and crafting with a staff, with every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 3,970 | 3,970 |
| Every cooldown, Vampiric Fang at ten Thirst, Taldaram's Torment kept up, Malediction, Animated Blood, Valanar's Vengeance from three Thirst, Blood Tap, Bloodbolt, Sanguine Rupture | 4,690 | 3,960 |

## For players to check

- A training dummy log against the sim for the same build.
- Whether a raid can heal what this rotation costs the character.
- How fast Valanar's Vengeance casts at eight or nine Thirst.
