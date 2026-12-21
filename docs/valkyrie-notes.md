# Valkyrie: notes

Valkyrie is Sun Cleric (class 27) spec 47: a two-handed weapon in each hand, and attacks with both for every Vow fulfilled. It shares its code, and the rules of Dawn and the Vows, with [Piety](piety-notes.md); start there. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Vow of the Valkyr 807749 | Auto attacks deal 10% more, 20% with Holy Giant, and give a Solar Power. Under Dawn, at most once a second, a melee ability's hit brings an attack with each hand; Sunslam's cast and waves need no second between. Spells such as Horusath Blast don't fulfil it |
| Glorious Execution 803913 | A strike with each hand. Odyn's Vanguard resets it from auto attacks, Blessed Magic from Horusath Blast |
| Justice 572848 | The main hand's strike is Physical and the off hand's Fire. The off hand loses no half of a strike that isn't Physical, as on the server |
| Sunslam 807973 | 4 sec of channeling with no swing and four waves of blows. The cast and each wave use a charge of Dawn and fulfil the Vow, without the second between, so Vow of the Valkyr attacks five times; a wave brings its Fulfillment and Solar Power once. Vow of Dawn has it strike two more enemies, four under Dawn, and each blow chain to as many more, a tenth less each, instead of bouncing. Radiant Marks has it all in 3 sec |
| Champion of the Sun 800612 | An auto attack's damage again, and that of the attacks the Vow brings. No modifier changes it but PvE Power |
| Sunstorm 760379 | Seven Justices in 6 sec with no other cast. The character swings as it does |
| Divine Retribution 680624 | A quarter of what the character deals the target in 8 sec, all at once |
| Valkyr's Calling 520024 | 2 sec away, then its landing. A rotation gains nothing by it on one target |
| Gavel of Grace, of Light, of Wrath | One cooldown for the three |

## The rotation

The default rotation is the server's rules for spec 47 (`CoARotationData.h`). They have no Champion of the Sun, Pendant of the Sun or Sunstorm. On the test character, in level 60 leather from dungeons and crafting, with two two-handed swords and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,570 | 1,560 |
| Dawn, Conquest, Dawnfall, Paragon with Dawn, Radiance, Champion of the Sun and Divine Retribution on cooldown, Pendant of the Sun below three charges of Dawn, Sunslam, Glorious Execution, Justice, Horusath Blast, Gavel of Grace, Sunstorm | 2,310 | 2,300 |

## For players to check

- A training dummy log against the sim for the same build.
- Whether the off hand's Justice really deals its weapon's whole damage.
- Whether the character swings during Sunstorm.
