# Sentinel: notes

Sentinel is Starcaller (class 26) spec 44, an archer whose arrows put up Scattered Stars and consume them for Arcane damage. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/starcaller`, which the other Starcaller specs share ([Warden](warden-notes.md), [Moon Guard](moon-guard-notes.md), [Moon Priest](moon-priest-notes.md)). Every talent's status is in `sim/starcaller/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionStarcaller*.cpp`), not yet checked by players.

The base damage of the spells, their shares of stats and mana, and the proc chances match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/starcaller.json` in the server's source). `values_test.go` holds the numbers.

## What every Starcaller spec shares

### Scattered Stars

Most attacks put a star on the target: 4 at most, 6 with Galaxy, 8 with Celestial Glaives too, for 30 sec. Starfire Shot, Lunar Lance, Trueshot, Umbral Blade and Starsweep can only be cast on a target with one, and start consuming them: one every half second, until none are left. A spell that puts up a star in the meantime has it consumed too. So a second spender cast at once often still finds stars, as on the server.

Each consumed star (`Consume` in `AscensionStarcaller.cpp`):

- hits for 73 and 18.2% of spell power;
- gives 8% of maximum mana;
- takes 1.5 to 3 sec off the cooldowns of Starcall, Fan of Knives, Starburst and Starsweep.

Celestial Shot, Celestial Glaives and Dancing in the Moonlight raise all three. Aspect of the Moonwell doubles the hit and the mana.

### Costs and stats

Huntress Shot, Trueshot, Starsunder and Astral Blade cost 20 to 25% of **maximum** mana as they're cast (`StarcallerCosts`), so more Intellect makes them dearer. Moon Arrow, Celestial Strike and Celestial Cleave cost energy and give mana back.

Damage takes shares of spell power, attack power, ranged attack power, Intellect and maximum mana, which the server's scripts add (`StarcallerCoefficients`) and the spell export doesn't have. `coefficients.go` holds them.

### Aspects

One at a time, all fight long. Sentinel starts in Aspect of the Huntress, Warden in Aspect of the Warden, Moon Guard in Aspect of the Stars and Moon Priest in Aspect of the Moonwell. A rotation can cast another.

| Aspect | On | What |
|---|---|---|
| Stars 803888 | An auto attack, 25% | A star and a flare |
| Warden 801128 | An auto attack, 10% | A star and the attack's damage three times more, 120% of it with Aspect Mastery, 114% with Moonblessed Aspects and 135% with both |
| Huntress 805356 | An auto attack, 35% | A star. Its strike drains the target's mana and deals no damage |
| Cosmos 801123 | Any melee or ranged hit, 40% | A star |

### Lunar Phase

One every 4 sec, up to 4, or 8 with Bright Moon. The fight starts with all of them. Lunar Eclipse takes 4 when the next Lunar spell is cast, which gets its Lunar effect.

### What procs what

What a hit or a proc casts on the spot procs nothing more (`State.event`). What lands later does: the stars, Unleashed Wisps, the Huntress Shot of Sentinel's Focus, Warden's Precision's blades and the Warden's Blade of Shadowsong's Mandate. So does Arrows In The Night's explosion, which the server procs as the Huntress Shot that brought it would.

The damage that's a share of another hit (the Warden's strikes, Maiev's Guard) takes no modifier or crit of its own, except that Astral Blade's debuff raises the Warden's strikes, but PvE Power scales it a second time, as the server's code does.

## Sentinel's spells

| Spell | How the sim plays it |
|---|---|
| Starfire Shot 804469 | Twice the bow's damage, 128 and 9% of maximum mana. Every third cast makes the next one Starfire Barrage, which the same button casts: it needs no star, and its six ticks put up one each. The Barrage counts as Starfire Shot, so Lo'sho Amplification, Tyrande's Training, On The Hunt and Sentinel's Focus come with it |
| Huntress Shot 680589 | A star, two with Drawstring of Elune. Arrows In The Night has it strike three more enemies |
| Trueshot 520739 | Two charges, one back every 18 sec (from its text: the server reads them from the client's files). It needs a star only to start: the stars can be gone by the time the cast ends |
| Lunar Lance 502339 | Moonlit Lancer gives it a burn, six ticks in 20 sec, which counts as burning for Lunar Splinters and Tyrande's Training |
| Moon Arrow 803925 | 10% of maximum mana and 81, 14% with Ishnu-alah |

## The procs

| Talent | On | What |
|---|---|---|
| Sentinel's Focus 704740 | Starfire Shot, 50% | A free Huntress Shot |
| Starfire Power 707639 | Casting Starfire Shot, 20% | Drawstring of Elune for 5 sec, if it isn't up |
| Hunter's Sight 561022 | Arcane damage, 5% | The next Huntress Shot is free and deals 25% more |
| Unleashed Wisps 706230 | A star's damage, 30% | A wisp on the enemies near |
| Star-Guided Arrows 524642 | A star's damage, 25% | A charge of Trueshot |
| Second Moon 300252, Cascade 704765 | Every 10th and 8th star | A comet, whose second damage also hits four enemies near the target; 50% more from the next Starcall |
| On The Hunt 504006 | Starfire Shot | 10% more from Huntress Shot, twice |
| Lo'sho Amplification 500205 | Starfire Shot under Lunar Eclipse | 720 over 6 sec |

## Where the archer stands

With Huntress of Elune, past 30 yards for the whole fight, so every hit gets its 10%. Without it, anywhere a bow can be fired. Either way Celestial Strike, Celestial Cleave and Starsunder are out of reach, and Warden's Blade needs Glaive Tossing and a place within 30 yards.

Its bow shoots 33% faster than its tooltip says, as the server has it for anyone who knows Auto Shot (`AscensionAutoShotHaste.cpp`).

## The rotation

The default rotation is the server's rules for spec 44 (`CoARotationData.h`). They cast neither Lunar Eclipse, Starcall, Drawstring of Elune nor Arrows In The Night, and Huntress Shot before Lunar Lance and Trueshot, which then never come up. On the test character, in level 60 cloth from dungeons and crafting with a bow and every talent:

| Rotation | Moonlit Lancer | Lunar Anomaly |
|---|---|---|
| The default | 2,960 | 2,960 |
| Lunar Eclipse, Arrow of the Goddess and the two cooldowns, then Starfire Shot, Huntress Shot without a star, and Moon Arrow for mana | 2,720 | 2,720 |
| The same, with Lunar Lance whenever its burn is gone | 2,940 | |

The burn is worth that much for the crit Tyrande's Training gives Starfire Shot on a burning target. Leave Starcall out against one target: after Starfire Shot, it takes the second row down to 2,610.

The two rows below the default were measured before Starfire Barrage counted as Starfire Shot, which took the default from 2,650 to 2,960; they need measuring again.

**Moonwell 804739** doubles the mana that Spirit brings back for 15 sec, for its own 35% of base mana. Raid bosses are immune to **Starshatter**, whose star hangs on the stun.

## Not played yet

- The flight of the arrows: they land as they're cast.

## For players to check

- A training dummy log against the sim for the same build.
- Whether a Starfire Shot can be started on the last star while it's being consumed. The sim lets it, as the server's code does.
- Trueshot's two charges and their 18 sec.
