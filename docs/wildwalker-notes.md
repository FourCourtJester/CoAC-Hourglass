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
- **Savage Frenzy** 806549. Off the GCD, 180 s cooldown, 18 s: +20% damage (a79, mask 127) and
  +30% attack speed (a192). Son of Ursoc's modifiers make these 30% and 45% and take 60 s off the
  cooldown. Its a31 is movement speed and isn't played.

## Talents

- **Pulverize** 301087 (casts 500945). On a Totemic Smash crit on the primary, cast or echoed,
  500945 hits up to 5 enemies.
  - Its base is a new roll of the Smash's effect 1 plus 500945's 0.35 AP.
  - Proc mask MeleeMHSpecial|SuppressedProc, melee special hit and crit.
  - EB's effect 0 ([0 0 512]) reaches it through its own modifiers.
- **Torn to Shreds** 500294 (casts 560313). Its spell_proc row: flags 0x10, on hit or crit, mask
  [0 0 80] (Totemic Smash 16 + Rylak's Bite 64).
  - A bleed (mechanic 15): up to 2 stacks, 12 s, ticking every 3 s, ignoring armor, no crits.
  - Each tick per stack, snapshotted at the proc: Value(0)/4 (153/4) + 0.01125 AP.
  - On a proc: ApplyOrReset, then SetStacks(min(2, old + 1)).
  - Tick damage: snapshot × stacks, × 1.30 if Lacerations is on the target.
  - "Bleeding", for the talents below, means this dot is up. It's the only bleed the sim plays.
- **Lacerations** 560286 (casts 560288). Row flags 0x14 (melee auto attack plus special), on crit
  only. A 15 s debuff on the target, a255 misc 15 (bleed): +30%.
- **Tremors** 574323. Row flags 0x40000 (periodic), 10%, on damage above 0.
  - Resets the cooldown and shared cooldown of Seismic Crash and Seismic Spike. Resetting the
    shared Seismic timer resets Seismic Wave too.
  - Then 562312 gives a108 −100% cost (m14) for 10 s, one charge. Its server mask is
    [0x50 0x400000 0x40000], family 37. The sim plays it as CostMultiplier −= 1 on the spells it
    covers while the aura is up, and the first of them cast uses it up.
- **Rips and Tears** 800141. +2 Rage (521233, 20 tenths) on each periodic damage above 0 the
  player deals. The pet's part isn't played.
- **Sharpened Claws** 504226 (casts 504225). Row flags 0x11154, on crit. a280 +5% armor
  penetration per stack (5 × 3.8182 rating), 3 stacks, 10 s. 572125 is the pet's buff and isn't
  played.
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
      or 2 landed auto attacks (its spell_proc row has 2 charges). The pet's Talonfury isn't
      played.
- **Rush of the Hunt** 300691. +15% vs bleeding targets, on Wildclaw's main hand and Rylak's
  Bite.
- **Primal Rage** 300690. Casting Totemic Smash gives back a charge of Rylak's Bite (520048,
  Restore Spell Charges, SPELL_EFFECT 187). The echo, a triggered spell, doesn't.
- **Earthshaker** 300698. Seismic Crash's ticks crit, and Earthquake's, which its mask has too, at spell crit snapshotted with the dot
  (the spell is magic), with OutcomeSnapshotCrit. Torn to Shreds doesn't crit. Its effects 1 and 2
  are generic damage modifiers.
- **Son of Ursoc** 706176. Savage Frenzy's modifiers (above). The shapeshift isn't played.
- **Spirit Beast Master** 92148. The pet isn't played, but its −100% cast time on Seismic Spike
  and its health are.
- **Totem Warrior** 704099. Wildclaw's extra strike needs Boon of the Bear, which isn't played
  yet.

## Coverage

`sim/primalist/coverage.go` lists all 43 rank spells of the tree, and
`TestEverySpecTreeTalentHasAStatus` checks it.

- **Played:** the four abilities and the talents above.
- **Masterwork's effects:** Raptor Talons, Wild Rampage, Killer's Path and Rexxar's Might's +4%
  crit.
- **Spell modifiers:** Wild At Heart, Primal Resurgence, Wild Rage, Pulverize's crit ranks,
  Elemental Berserker, Son of Ursoc and Earthshaker.
- **Not yet (the pet and the Boons):** Spirit Beast Master's pet, Fury of the Wild, Primal Shred,
  Bring Me Their Bones, Spiritual Frenzy, Bestial Wrath, Rylak's Blessing, Rexxar's Might's bleed,
  Legacy of Rexxar, Totem Warrior and Empowered Boons.
- **No damage:** Throat Clamp, Bloody Claws, Spinebreaker and Spirit Beast Communion.

## In sim/coac

- `BuffMods` reads the modifiers of non-passive spells (talent buffs) as SpellMods does.
- serverClassMasks has the server's mask rewrites for 562312 (Tremors' free cast) and Earthshaker
  300698 effects 0–2.
- serverBasePoints has Wild Carnage's rewrite, 800041 effect 0 from 4 to 3.
- Seismic Wave is built only when learned.
