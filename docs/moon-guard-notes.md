# Moon Guard: notes

Moon Guard is Starcaller (class 26) spec 100, a tank of Intellect. The sim measures its damage. It runs on the generic player with the code in `sim/starcaller`. [Sentinel's notes](sentinel-notes.md) have what every Starcaller spec shares: Scattered Stars, the costs, the Aspects and what procs what. Every talent's status is in `sim/starcaller/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## The boss doesn't hit back

Nothing in the sim attacks the character, so what its blocks, parries and dodges bring isn't counted: Nebula's stars, Moonflares, Starlight Duelist's 10% damage, the energy and the strike of Dancing in the Moonlight, and Infused Aegis. A tank that's being hit deals more than the sim says.

## The spells

| Spell | How the sim plays it |
|---|---|
| Starburst 801996 | Up to eight enemies, a star on each. Half of the shield's block value and 5% of maximum mana are in its damage |
| Starsweep 806811 | The target and the enemies near it, then their stars |
| Moonblade 801125 | Celestial Strike's button casts it once a consumed star has readied it (15%), for the same energy. 130% of the weapon and all of Intellect, and 15% of the mana that's missing |
| Starsunder 802473 | 30% cheaper with Mooncharged Blades, 20% stronger with Moonveil Screen |

## Passives the character sheet doesn't read

The code adds them: the spell damage from attack power of Crystal Shield, the energy of Starburst Invigoration, the block value of Moonstone Hilt and the attack speed of Vengeful Inspiration.

## The rotation

The default rotation is the server's rules for spec 100. They cast neither Starsweep nor Celestial Strike for Moonblade: it comes after Starsunder and the rest, which leaves no room for it. On the test character, with a one-hander, a shield and every talent, the default deals about 1,040 DPS. Starsweep, Starburst and a ready Moonblade first, then Lunar Lance, Starsunder, Warden's Blade and Celestial Cleave, deal about 1,380.

## For players to check

- A log of a tank on a boss, for how much its blocks and parries add.
- Moonblade's energy: the sim has it cost what Celestial Strike does.
