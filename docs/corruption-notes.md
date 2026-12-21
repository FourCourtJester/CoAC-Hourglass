# Corruption: notes

Corruption is Cultist (class 25) spec 41, a Shadow caster that builds Insanity and spends it. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/cultist`, which the other Cultist specs share ([Godblade](godblade-notes.md), [Dreadnought](dreadnought-notes.md), [Heretic](heretic-notes.md)). Every talent's status is in `sim/cultist/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionCultist*.cpp`), not yet checked by players.

The base damage of every spell matches what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/cultist.json` in the server's source); `sim/cultist/values_test.go` holds the numbers.

## What every Cultist spec shares

### Damage done

Every Cultist carries two tuning auras (`AscensionClassTuningData.h`), which raise the damage it deals to creatures: 12% for the class (887013), and 75% for Corruption (887063), 40% for Godblade (887062), 11% for Dreadnought (887064) or none for Heretic (887065). They multiply. The shared code applies them (`sim/coac/tuning.go`), as it does every class's.

### Coefficients

The spells' `spell_bonus_data` rows are zero. The script adds the spell power and attack power itself (`cultist_scaling`), from the table in `AscensionCultistData.h`; `sim/cultist/coefficients.go` has the level 60 rows.

### Insanity

Insanity 500706 goes from 0 to 100.

- **Gates:** a spell's `CasterAuraSpell` is a marker aura that's up at 20, 40, 60 or 80 Insanity. Wrath of the Black Empire, Eldritch Shock, Sanity Tap, Eldritch Devastation and Psychic Suppression need 20; Hammer of Twilight 40; Entropic Slam 60.
- **Spending:** Wrath, Shock and Sanity Tap take 20; Hammer and Slam take 40. Devastation and Suppression take none.
- **"Above 60"** means 61 or more; "reaching 60" and Twilight Horror's "at least 60" mean 60.
- **Total Madness 803061:** on reaching 100, 10 sec in which nothing is spent and spell haste is 30% higher, after which all the Insanity goes. Restore Sanity ends it early. Dreadnought and Heretic don't get it.

### The Presences

One at a time. Each procs from the Cultist's own damage, ticks included, but not from Thoughtseize.

| Presence | How the sim plays it |
|---|---|
| C'Thun 803339 | 20%: 20% spell and attack haste for 6 sec. Blade of the Empire takes 0.30 of spell power, not 0.15 |
| Yogg-Saron 803082 | 30%: 803083's Shadow damage |
| Y'Shaarj 803035 | 20%: Despoiled Ground 805180, 12 sec. Patches over each other keep one 3 sec beat |
| N'Zoth 803037 | Can be cast, but its back tentacles aren't played |

### The summons

A summon uses the Cultist's spell power, attack power and spell modifiers. What procs from the Cultist's damage doesn't proc from a summon's. Unrelenting Void raises a summon's spells, but not a melee swing (live-2026-12-20).

- **Old God tentacles** are totems to the server: they have the Cultist's damage bonuses and spell hit, and 5% crit of their own. Only one is out at a time. The server doubles the Tentacle of C'Thun's hits (804999), after its spell power and attack power and before Corruptor's Gaze.
- **Void portals** (533030) are guardians: none of the Cultist's damage bonuses, hit or crit. Each casts Gaze of C'Thun, Horrorbolt or Obliteration Beam once, at random.

### The class tree

Rapid Incantations, Black Prayer, Vision of Doom (which can't crit), Eldritch Command, Embodied Presences and Eternal Grasp are played. The rest are stats, modifiers, or nothing the sim measures.

The Whispers are counted from the buffs switched on in Masterwork. Casting one in the sim is only its mana and GCD, and none is cast while one is up.

### Satiate

Satiate 804275 is a 6 sec channel every 3 min: 5% of maximum mana (6% with Void Hunger) and 5 Insanity every half second. No DPS spec's default rotation casts it.

## The rotation

The default rotation is the server's rules for spec 41 (`CoARotationData.h`). It has three problems that players can fix in the rotation editor:

- **Mana.** Sanity Tap is below Wrath of the Black Empire, which takes the Insanity first, so the mana runs out. Sanity Tap below about half mana, at the top, fixes it.
- **No Presence or tentacle.** No rule casts a Presence, and Tentacle of C'Thun is near the bottom. Both belong before the pull.
- **Restore Sanity** comes before the damage spells, so it ends Total Madness as it starts.

On the test character (Grovekeeper's melee gear, so very little Intellect), with every talent, the default deals about 1,850 DPS.

## The spells

| Spell | How the sim plays it |
|---|---|
| Darkwither 800446 | 5 ticks in 15 sec, with no spell power. Call of C'Thun takes a quarter off the period, Call of N'Zoth adds 9 sec |
| Eldritch Devastation 802727 | A 4 sec channel, 5 enemies, no falloff. Crits with Corrupting Whispers, whose ABILITY_PERIODIC_CRIT covers it |
| Obliteration Beam 805572 | Its value goes to 805573, which hits and procs items and talents as a cast would. 20% more above 60 Insanity; spends Abyssal Destruction's stacks |
| Gaze of C'Thun 500110 | Its value goes to 520332, on 4 enemies. Its hits proc items and talents as a cast would |
| Horrorbolt 800416 | With Yawning Decay 706909, every third cast deals half its damage again over 3 sec. PvE Power doesn't scale it again |
| Wrath of the Black Empire 800413 | No mana. Opens a portal with Apocalyptic Skies 301200, and after the first with Sunderer of Realities 301068, which adds 15% for each one in a row |
| Eldritch Shock 808036 | 808045 hits. With Twilight Horror 560977 it has no cooldown and always crits at 60 Insanity |
| Psychic Suppression 800432 | A channel. Its target takes 15% more damage from everyone for 5 sec |
| Ancient Curse 500712 | A hit, and 354191 4.9 sec later |
| Hour of Twilight 255275 | A 6 sec channel: a portal at once and every 1.5 sec |

Haste doesn't shorten the channels or the ticks: none of the spells has SPELL_HASTE_AFFECTS_PERIODIC.

## The procs

All in `aura_ascension_cultist_event`. It rolls each spell's own chance, not its `spell_proc` row's, and what a proc does procs nothing more.

| Talent | On | What |
|---|---|---|
| Corrupting Whispers 92130 | Any damage, 15% | 20% more magic damage, 30% less mana cost, 8 sec |
| Dark Revelation 300313 | Any damage, 6% | Gaze's cooldown, 5 Insanity |
| Dark Revelation 706245 | Horrorbolt and Wrath, 20% | Gaze's cooldown |
| Mind Rot 300300 | Ticks, 25% | 3% more spell hit on the target, 10 sec |
| Unrelenting Void 704527 | Ticks | 2% more damage from the Cultist and its summons' spells, 10 stacks |
| Abyssal Destruction 300308 | Ticks | 2 Insanity, 1 sec off Obliteration Beam, and 5% more for the next one, 10 stacks |
| Glimpse of Madness 500719 | Obliteration Beam | 3% more from Gaze and Beam, 5 stacks |
| Depths of Madness 706911 | Gaze, 15% | A portal |

Horrific Visions 707753 adds 10% to both Dark Revelations above 40 Insanity.

Eldritch Screams 525049 has Corrupt Mind put Mind Rot on the enemies, so the default rotation casts it. It costs a fifth of base mana: in caster gear Corruption gains about 7%, and a character short on mana loses as much.

## Where the planner's data differs

Corruptor's Gaze 802048 is a "20% damage done" aura in the data. The server's script makes it a marker and gives the 20% to the tentacles alone, so the sim does too (`serverAuras` in `sim/coac/spells.go`).

## Not played yet

- Casting Eldritch Shock or Sanity Tap during a channel. The APL waits channels out.
- Presence of N'Zoth's back tentacles: the server's data the sim has doesn't say what they hit for.
- Doomsayer 704880, which needs Eldritch Shock to heal between its hits.

## For players to check

- A training dummy log against the sim for the same build, above all for the 75% and 12% tuning auras.
- How much a void portal hits for: it should have none of your damage bonuses.
- Whether Total Madness still lets spells generate Insanity, and whether holding it beats Restore Sanity.
- Whether Hour of Twilight opens four portals or five. The sim opens five.
- Whether Sanity Tap below half mana is enough to last a 5 minute fight in real caster gear.
