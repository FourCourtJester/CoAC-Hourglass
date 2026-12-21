# Wildwalker (spec 59): how the sim plays it

Wildwalker sims with its abilities and talents. The code is in `sim/primalist/specabilities.go` (the
abilities) and `sim/primalist/spectalents.go` (the proc talents), with Seismic Crash's and
Wildclaw's parts in `abilities.go`. The rules were read from the server source
(`AscensionPrimalist*.cpp`, `SpellEffects.cpp`) and Masterwork's spell export. The site has it as
Alpha, starting from the server's rotation rules (no preset of its own).

## How the server totals weapon damage

`SpellEffects.cpp` (around line 4683) runs a spell's effects in order. A NORMALIZED_WEAPON_DMG or
WEAPON_DAMAGE effect adds its fixed bonus, and a WEAPON_PERCENT_DAMAGE effect multiplies the weapon
damage so far. A spell with `AscensionFlatAfterWeaponPercent` (the Rylak's Bite ranks) applies the
percent to the weapon damage only. So:

- Rylak's Bite = MH normalized × 1.2 + 138.
- Totemic Smash = MH normalized × 1.4 + 423 (its effect 0 is the percent, before effect 2, the
  normalized bonus).

## Abilities

- **Rylak's Bite** 706494. Mask [0 0 64].
  - Effect 0 is NORMALIZED 148, but the server zeroes its per-level growth, so the sim plays
    `ModValue(0, Effect(0).Value())`. Effect 1 is WEAPON_PERCENT 120.
  - 2 charges, 10 s recharge. The export has this only in the description, so the sim keeps the
    charges by hand. `restoreRylaksBite` gives one back (Primal Rage), and cancels the recharge
    once the charges are full.
  - Its script casts a charge spell (707293), which isn't played.
- **Totemic Smash** 800178 (rank 802557). 38 Rage, 6 s cooldown, category 78, 1.25 s GCD.
  - Effect 0 is WEAPON_PERCENT 140, effect 1 SCHOOL_DAMAGE 84 (+0.35 AP), effect 2 NORMALIZED 423.
  - Primary target, as one weapon hit: MH normalized × 1.4 + 423 + (effect 1 roll + 0.35 AP) × EB.
  - Other enemies (up to 5 counting the primary, 500945's max targets): the area part only,
    (effect 1 roll + 0.35 AP) × EB, with melee special hit and crit.
  - EB is Elemental Berserker 706338's effect 0 (+30%), applied by hand when learned.
- **Frenzied Roar** 800133. Off the GCD, 60 s cooldown (category 52), 15 s: +20% melee haste
  (a138) and +20 Rage (Energize 200).
- **Savage Frenzy** 806549. Off the GCD, 180 s cooldown, 18 s. Since live-2026-12-20 it's on the
  beast, +20% damage (a79, mask 127) and +30% attack speed (a192), and it casts 807286 on the
  Wildwalker: +30% damage and +30% attack speed. Son of Ursoc's modifiers make the beast's 30% and
  45%, the Wildwalker's 45% and 45%, and take 60 s off the cooldown. Its a31 is movement speed and
  isn't played.

## Talents

- **Pulverize** 301087 (casts 500945). On a Totemic Smash crit on the primary, cast or echoed,
  500945 hits up to 5 enemies.
  - Its base is a new roll of the Smash's effect 1 plus 500945's 0.35 AP.
  - Proc mask MeleeMHSpecial|SuppressedProc, melee special hit and crit.
  - EB's effect 0 ([0 0 512]) reaches it through its own modifiers.
- **Torn to Shreds** 500294 (casts 560313). Its spell_proc row: flags 0x10, on hit or crit, mask
  [0 0 80] (Totemic Smash 16 + Rylak's Bite 64).
  - A bleed (mechanic 15): up to 2 stacks, 12 s, ticking every 3 s, ignoring armor, no crits.
  - Each tick per stack, snapshotted at the proc: Value(0) (153) + 0.045 AP. Before live-2026-12-16 a
    server script cut Value(0) to a quarter, at 0.01125 AP.
  - On a proc: ApplyOrReset, then SetStacks(min(2, old + 1)).
  - Tick damage: snapshot × stacks, × 1.30 if Lacerations is on the target.
  - "Bleeding", for the talents below, means this dot or one of the Spirit Beast's is up.
- **Lacerations** 560286 (casts 560288). Row flags 0x14 (melee auto attack plus special), on crit
  only. A 15 s debuff on the target, a255 misc 15 (bleed): +30%.
- **Tremors** 574323. Row flags 0x40000 (periodic), 10%, on damage above 0.
  - Resets the cooldown and shared cooldown of Seismic Crash and Seismic Spike. Resetting the
    shared Seismic timer resets Seismic Wave too.
  - Then 562312 gives a108 −100% cost (m14) for 10 s, one charge. Its server mask is
    [0x50 0x400000 0x40000], family 37. The sim plays it as CostMultiplier −= 1 on the spells it
    covers while the aura is up, and the first of them cast uses it up.
- **Rips and Tears** 800141. +2 Rage (521233, 20 tenths) on each periodic damage above 0 the
  player deals. The Spirit Beast's ticks count too.
- **Sharpened Claws** 504226 (casts 504225). Row flags 0x11154, on crit. a280 +5% armor
  penetration per stack (5 × 3.8182 rating), 3 stacks, 10 s. 572125 is the Spirit Beast's, which gets
  a stack with each of the player's.
- **Totemic Echoes** 500937 (casts 547213). Row flags 0x10, on hit, mask [0 0 16].
  - A Totemic Smash hit marks the target for 2 s. When the mark expires, an echo Smash is cast.
  - The echo has no cost or cooldown, uses the same ActionID with Tag 1, and has proc mask
    MeleeMHSpecial|SuppressedProc. It can Pulverize but triggers no talent with a proc row, so it
    doesn't echo.
- **Wild Carnage** 503717 (casts 800041). Row mask [16 0 0] (Seismic Spike), on hit or crit,
  100%. A 6 s buff, not used up.
  - Wildclaw's main hand strike jumps to 4 more enemies (`serverBasePoints` makes the buff's +3 a
    +4), each jump doing 15% less (0.85^j). The off hand hits the primary only.
  - The default rotation almost never casts Seismic Spike (it shares its cooldown with Seismic
    Crash), so Wild Carnage rarely procs under it. A rotation that casts Spike will see it.
- **Primal Weapons** 537218. Which one applies depends on the main hand:
  - **Two-hander: Primal Might** 704098.
    - Effect 0 a166: +10% AP, as a dynamic stat dependency.
    - Effect 2 a24: 30 tenths, so 3 Rage every 5 s.
    - Wildclaw +25% (563262).
  - **One-hander: Bestial Might** 801242.
    - Effect 1, +5% damage vs bleeding targets, is a dummy effect the server doesn't apply, so the
      sim doesn't either.
    - Effect 2: a Physical crit, ticks included, gives Talonfury 806070: +10% melee haste for 8 s
      or 2 landed auto attacks (its spell_proc row has 2 charges). The Spirit Beast gets
      its own, 806071.
- **Rush of the Hunt** 300691. +15% vs bleeding targets, on Wildclaw's main hand and Rylak's
  Bite.
- **Primal Rage** 300690. Casting Totemic Smash gives back a charge of Rylak's Bite (520048,
  Restore Spell Charges, SPELL_EFFECT 187). The echo, a triggered spell, doesn't.
- **Earthshaker** 300698. Seismic Crash's ticks crit, and Earthquake's, which its mask has too, at spell crit snapshotted with the dot
  (the spell is magic), with OutcomeSnapshotCrit. Torn to Shreds doesn't crit. Its effects 1 and 2
  are generic damage modifiers.
- **Son of Ursoc** 706176. Savage Frenzy's modifiers (above). The shapeshift isn't played.
- **Spirit Beast Master** 92148. The Spirit Beast (below), and no cast time on Seismic Spike.

## The Spirit Beast

Spirit Beast Master gives every Wildwalker a pet, which the server treats as a hunter's. The code is in `sim/primalist/spiritbeast.go`, and its talents in `sim/primalist/beasttalents.go`.

- **Stats:** 252 attack power of its own at level 60, and 57% of the Wildwalker's melee attack power, as `spell_hun_generic_scaling` has it for a Primalist's pet (since live-2026-12-16; it was 26.4%, and a hunter's pet takes 22% of ranged). It has the Wildwalker's chance to hit, and expertise from it (`spell_pet_hit_expertise_scalling`: each 1% of hit is 3.25 expertise), and 5% crit plus the Wildwalker's melee crit past 5% (both since live-2026-12-20). The 14.7% of the Wildwalker's attack power that it gets as spell power only reaches magic abilities, which it doesn't use.
- **Swings:** 45 to 75 and attack power, every 2 sec, 25% more for being happy, and 5% more to all its damage from its family's passive.
- **Claw 3009:** 43 to 59 and 23.3% of its attack power, for 25 Focus: the data's 7%, and 16.3% that `primalist_pet_abilities` adds to a Primalist's pet's abilities. It has 100 Focus and gets 24 every 4 sec. Bite and Smack do the same. Its data has a share of spell power too, but the server gives a pet none for Physical spells.
- **What reaches it:** PvE Power, as for any pet. The class and spec tuning auras don't, nor does the Wildwalker's haste.
- **Not played:** talents and family skills of the beast's own. The sim doesn't ask which beast it is.

| Talent | What the sim plays |
|---|---|
| Primal Shred 500940 | Up to 5 enemies bleed: 78 and 5% of the Wildwalker's attack power, 8 ticks over 21 sec, the first at once. Its ticks crit at the beast's chance |
| Spiritual Frenzy 707367 | After Primal Shred, the beast's swings strike 3 more enemies for 21 sec |
| Bring Me Their Bones 806552 | For 15 sec a minute, each hit or tick of the beast's abilities is a stack; the fifth strikes for 310 and half of the beast's attack power, ignoring armor. The data has it gain damage per level, which the server's script takes away |
| Rexxar's Might 806559 | A Physical crit has the beast's next hit within 2 sec leave a bleed: 93 and 15% of the Wildwalker's attack power every 2 sec for 6 sec |
| Rylak's Blessing 802595 | Each Rylak's Bite gives the beast 2% damage and crit for 10 sec, twice at most |
| Bestial Wrath 803347 | Crits give the beast 10 Focus; its crits give 2% of maximum mana, and the target takes 4% more Physical damage for 10 sec |
| Legacy of Rexxar 800184 | A Primal Shred crit gives both Misha's Rage: their swings strike again once a second for 12 sec. A Rylak's Bite crit gives both 2% melee haste for 12 sec, three times at most |
| Fury of the Wild 801234 | The beast has half of Boon of the Bear's attack power and haste. The other Boons do nothing for its damage |
| Savage Frenzy, Sharpened Claws, Talonfury, Rips and Tears | The beast's halves of them: Savage Frenzy's 20% damage and 30% speed (above), its own stacks, 80% haste for two swings, and Rage and Focus from its ticks |

Both Lacerations and Rush of the Hunt count the beast's bleeds too.

## The Boons

- **Totem Warrior 704099:** with Boon of the Bear, each hit of Wildclaw's main hand strikes again for 40% of it. Nothing raises that. Since live-2026-12-20 the off hand's hit doesn't bring one, and the copy doesn't count PvE Power a second time.
- **Empowered Boons 706340:** Totemic Smash empowers the Boon that's up. The Bear's has Wildclaw and Rylak's Bite deal 10% more for 8 sec, the Hawk's gives 15% of the missing mana, and the Lion's gives the beast 50 Focus.

Pick the Boon in the planner's class buffs.

## Numbers

A level 60 test character in leather with a two-handed sword and Boon of the Bear, every talent of both trees, five minutes against a raid boss:

| Build | Before the beast and the Boons | Now |
|---|---|---|
| The server's rotation | 1,350 | 1,770 |
| The server's rotation, the other choices | 1,460 | 1,990 |
| A better rotation, the other choices | | 2,250 |

The better one keeps Primal Shred up instead of casting it last, and uses Bring Me Their Bones, Frenzied Roar and Savage Frenzy whenever they're ready. Neither Bring Me Their Bones nor Frenzied Roar is in the server's rotation.

## Coverage

`sim/primalist/coverage.go` lists all 43 rank spells of the tree, and
`TestEverySpecTreeTalentHasAStatus` checks it.

- **Played:** the four abilities and the talents above.
- **Masterwork's effects:** Raptor Talons, Wild Rampage, Killer's Path and Rexxar's Might's +4%
  crit.
- **Spell modifiers:** Wild At Heart, Primal Resurgence, Wild Rage, Pulverize's crit ranks,
  Elemental Berserker, Son of Ursoc and Earthshaker.
- **The Spirit Beast and the Boons:** Spirit Beast Master, Fury of the Wild, Primal Shred, Bring Me Their Bones, Spiritual Frenzy, Bestial Wrath, Rylak's Blessing, Rexxar's Might's bleed, Legacy of Rexxar, Totem Warrior and Empowered Boons.
- **No damage:** Throat Clamp, Bloody Claws, Spinebreaker and Spirit Beast Communion.

## In sim/coac

- `BuffMods` reads the modifiers of non-passive spells (talent buffs) as SpellMods does.
- serverClassMasks has the server's mask rewrites for 562312 (Tremors' free cast) and Earthshaker
  300698 effects 0–2.
- serverBasePoints has Wild Carnage's rewrite, 800041 effect 0 from 4 to 3.
- Seismic Wave is built only when learned.
