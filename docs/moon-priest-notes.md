# Moon Priest: notes

Moon Priest is Starcaller (class 26) spec 43, a healer. The sim measures only its damage, between the heals it can't play yet. It runs on the generic player with the code in `sim/starcaller`. [Sentinel's notes](sentinel-notes.md) have what every Starcaller spec shares: Scattered Stars, the costs, the Aspects, Lunar Phase and where an archer stands. Every talent's status is in `sim/starcaller/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## What its damage is made of

Huntress Shot and Lunar Lance, and the stars in between.

| Talent | How the sim plays it |
|---|---|
| Moon Priest 92134 | Huntress Shot under Lunar Eclipse puts up two more stars |
| Moonflow 575030 | Under Lunar Eclipse it has no cooldown and consumes every enemy's stars |
| Cycle of the Moon 500206 | 10 sec of Full Moon (10% crit), then 10 sec of New Moon (a quarter of all damage puts up a star), starting with Full Moon |
| Rampaging Waters 560956 | 1% crit for each star's hit, up to 10 |
| Moon Gazing 504786 | A Lunar Phase from a crit, one a second at most |
| Rapid Cycle 300249 | 4% faster shots for each Lunar Phase |
| Celestial Form 801231 | 10% crit, and each crit puts a star on up to five enemies. The stars' own crits do too, so they keep themselves going |
| Blessed By The Stars 704741 | A star from 15% of ranged hits |

It starts in Aspect of the Moonwell, which doubles what stars deal and give. A healer may well fight in Aspect of the Goddess, whose spells never miss; a rotation can cast it.

## The rotation

The default rotation is the server's rules for spec 43, a healer's: the heals wait for someone to be hurt, which nobody is, and Huntress Shot comes first until the mana is gone. It deals about 650 DPS on the test character, since Huntress Shot casts at the bow's speed. Celestial Form and Lunar Eclipse on cooldown, Lunar Lance whenever there's a star, then Huntress Shot, with Moon Arrow below 30% mana, dealt about 1,220 before that change (#35), and need measuring again.

## Not played yet

- Its healing.

## For players to check

- A training dummy log against the sim for the same build.
- Whether stars keep themselves going in Celestial Form.
