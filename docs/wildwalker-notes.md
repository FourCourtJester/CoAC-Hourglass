# Wildwalker (spec 59): research notes, not built yet

Wildwalker builds and sims with the class abilities only (Seismic Crash, Seismic Spike, Wildclaw
and the rest; `TestOtherSpecsBuild/Wildwalker` in `sim/primalist/specs_test.go`). Its own
abilities and talents are not in the sim yet. These notes are the rules for them, read from the
server source (`AscensionPrimalist*.cpp`, `SpellEffects.cpp`) and Masterwork's spell export.
`sim/coac` already has the data fixes they need (see the end).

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
  - Effect 0 is NORMALIZED 148, but the server zeroes its per-level growth, so play
    `ModValue(0, Effect(0).Value())`. Effect 1 is WEAPON_PERCENT 120.
  - 2 charges, 10 s recharge. The export has this only in the description
    ("2 Charges, 10 sec recharge"), and the sim has no charges, so play a counter by hand.
  - Its script casts a charge spell (707293), which doesn't need to be played.
- **Totemic Smash** 800178 (rank 802557). 38 Rage, 6 s cooldown, category 78, 1.25 s GCD.
  - Effect 0 is WEAPON_PERCENT 140, effect 1 SCHOOL_DAMAGE 84 (+0.35 AP), effect 2 NORMALIZED 423.
  - Primary target, as one weapon hit: MH normalized × 1.4 + 423 + (effect 1 roll + 0.35 AP) × EB.
  - Other enemies (up to 5 counting the primary, 500945's max targets): the area part only,
    (effect 1 roll + 0.35 AP) × EB, with melee special hit and crit.
  - EB is Elemental Berserker 706338's effect 0 (+30%), applied by hand when learned.
- **Frenzied Roar** 800133. Off the GCD, 60 s cooldown (category 52), 15 s: +20% melee haste
  (a138) and +20 Rage (Energize 200).
- **Savage Frenzy** 806549. Off the GCD, 180 s cooldown, 18 s: +30% damage (a79, mask 127) and
  +45% attack speed (a192). Its a31 is movement speed and isn't played.

## Talents

- **Pulverize** 301087 (casts 500945). On a Totemic Smash crit on the primary, 500945 hits up to 5
  enemies.
  - Its base is the Smash effect 1 roll (with Smash's modifiers) plus 500945's 0.35 AP.
  - Proc mask MeleeMHSpecial|SuppressedProc, melee special hit and crit.
  - EB's effect 0 ([0 0 512]) reaches it through its own modifiers.
  - If there's no spell_proc row, the chance is 100%.
- **Torn to Shreds** 500294 (casts 560313). Its spell_proc row: flags 0x10, on hit or crit, mask
  [0 0 80] (Totemic Smash 16 + Rylak's Bite 64).
  - A bleed (mechanic 15): up to 2 stacks, 12 s, ticking every 3 s, ignoring armor.
  - Each tick per stack: Value(0)/4 + 0.011 AP.
  - On a proc: ApplyOrReset, then SetStacks(min(2, old + 1)).
  - Tick damage: snapshot × stacks, × 1.30 if Lacerations is on the target.
  - "Bleeding", for the talents below, means this dot is up.
- **Lacerations** 560286 (casts 560288). Row flags 0x14 (melee auto attack plus special), on crit
  only. A 15 s debuff on the target, a255 misc 15 (bleed): +30%.
- **Tremors** 574323. Row flags 0x40000 (periodic), 10%, on damage above 0.
  - Resets the cooldown and shared cooldown of 803981 (Seismic Crash), 804433 (Seismic Spike),
    680442 and 807432 where the sim has them. Resetting the shared Seismic timer resets Seismic
    Wave too.
  - Then 562312 gives a108 −100% cost (m14) for 10 s. Its server mask is [0x50 0x400000 0x40000],
    family 37. Play it as CostMultiplier −= 1 on the spells it covers, at runtime only.
- **Rips and Tears** 800141. +2 Rage (521233, 20 tenths) on each periodic damage above 0 the
  player deals.
- **Sharpened Claws** 504226 (casts 504225). Row flags 0x11154, on crit. a280 +5% armor
  penetration per stack (5 × 3.8182 rating), 3 stacks, 10 s.
- **Totemic Echoes** 500937 (casts 547213). Row flags 0x10, on hit, mask [0 0 16].
  - A Totemic Smash hit marks the target for 2 s. When the mark expires, an echo Smash is cast.
  - The echo has no cost or cooldown, uses the same ActionID with Tag 1, and has proc mask
    MeleeMHSpecial|SuppressedProc. It can Pulverize but triggers no talent with a proc row.
- **Wild Carnage** 503717 (casts 800041). Row mask [16 0 0] (Seismic Spike), on hit or crit,
  100%. A 6 s buff, not used up.
  - Wildclaw's chain base is 1, and JUMP_TARGETS adds 4 once the server's base-point rewrite is
    applied (`serverBasePoints`), so it hits up to 5 targets.
  - Effect 1 is SpellModDamageMultiplier −15% per jump (0.85^j). The off hand hits the primary
    only.
  - Read it with `BuffMods([]int{800041})` plus Wildclaw's modifiers.
- **Primal Weapons** 537218 (a talent). Which one applies depends on the main hand:
  - **Two-hander: Primal Might** 704098.
    - Effect 0 a166: +10% AP (base 9 → 10), via MultiplyStat in ApplyTalents.
    - Effect 2 a24: 30 tenths, so 3 Rage every 5 s (a periodic action in a passive aura).
    - Wildclaw +25%: append `BuffMods([563262])` (a108 m0, mask [1 0 0]) to p.Mods in Initialize,
      before registerSpells.
  - **One-hander: Bestial Might** 801242.
    - Effect 1 a303 misc 18: +5% damage vs bleeding targets. Play it as the attack table's
      DamageDealtMultiplier × 1.05, set in Torn to Shreds' aura OnGain and OnExpire.
    - Effect 2: a Physical crit triggers Talonfury 806070, 8 s of +10% melee haste (a138). The
      tooltip says "next 2 attacks", but the data has no charges, so play 8 s.
- **Rush of the Hunt** 300691. +15% vs bleeding targets, on Wildclaw's main hand and Rylak's
  Bite.
- **Earthshaker** 300698. Lets the dots crit at snapshot:
  - Seismic Crash with SpellCritChance, Torn to Shreds with PhysicalCritChance, both then with
    OutcomeSnapshotCrit.
  - Its effects 1 and 2 are generic damage modifiers.

## Coverage plan

- **Already played by generic code or Masterwork's effects:**
  - Raptor Talons, Wild Rampage, Killer's Path, Rexxar's Might (its pet part isn't played) and
    Spirit Beast Master's health.
  - Generic modifiers: Wild At Heart, Primal Resurgence, Wild Rage, EB effect 2, Pulverize 707811
    and Earthshaker effects 1 and 2.
- **No damage:**
  - Son of Ursoc (with a note).
  - Primal Rage 300690.
  - Throat Clamp, Bloody Claws, Spinebreaker and Spirit Beast Communion.
- **Not yet (pet):** Fury of the Wild, Primal Shred, Bring Me Their Bones, Spiritual Frenzy,
  Bestial Wrath, Rylak's Blessing, Legacy of Rexxar, Totem Warrior and Empowered Boons.

Wildwalker's rank spells for the coverage test:

```
706342 92148 801234 800178 500940 537218 706153 707811 524677 704096 707812 500294 301087 300688
800141 300690 301280 806552 560286 574323 706338 300698 806549 504197 504881 707367 500764 504874
504226 537212 503717 300691 573365 706633 803347 802595 704099 500937 800133 806559 706340 706176
800184
```

## Plan for the code

- A new `sim/primalist/specabilities.go`, with a `specAbilities` struct embedded in `spells` and
  `p.registerSpecAbilities()` called before registerTalents. Gate each part on `p.Coac.Learned`.
- Add the new spells to procCandidates.
- Seismic Crash's dot: Earthshaker's crit snapshot. Wildclaw: Wild Carnage's jumps and Rush of
  the Hunt.
- Coverage entries for Wildwalker, and a per-spec loop in coverage_test.go.
- The site: a SIM_SPECS entry in `web/src/spec/specs.ts` (specField wildwalker, status Alpha, a
  startingRage option, no presets), and the counts in specs.test.ts.

## Already in sim/coac

- `BuffMods` reads the modifiers of non-passive spells (talent buffs) as SpellMods does.
- serverClassMasks has the server's mask rewrites for 562312 (Tremors' free cast) and Earthshaker
  300698 effects 0–2.
- serverBasePoints has Wild Carnage's rewrite, 800041 effect 0 from 4 to 3.
- Seismic Wave is built only when learned.
