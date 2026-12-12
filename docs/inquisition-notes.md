# Inquisition: notes

Inquisition is Witch Hunter (class 15) spec 12: a blade in each hand and Flames of Sin. It runs on the generic player (`sim/coac/generic`); its own code is in `sim/witchhunter`, which the other Witch Hunter specs share ([Boltslinger](boltslinger-notes.md), [Houndmaster](houndmaster-notes.md), [Black Knight](black-knight-notes.md)). Every talent's status is in `sim/witchhunter/coverage.go`. It is **Alpha**: built from the spell export and the server's scripts (`AscensionWitchHunter*.cpp`), not yet checked by players.

The spells' damage and the proc chances match what the server's own conformance runs measured (`apps/coa-gameplay-test/conformance/classes/witch_hunter.json` in the server's source). `values_test.go` holds the numbers.

## What every Witch Hunter spec shares

| Spell or talent | How the sim plays it |
|---|---|
| Rage | A bar beside the mana: swings give it, Auto Shot doesn't |
| Traps | Go off a second after they're put down, under the target. A spec that fights from afar needs Trap Launcher up, or they'd lie at its own feet |
| Scourge Trap, Holy Water Tonic | For demons and undead alone |
| Caltrops 503679 | All twelve go off at once: a raid boss is big enough to stand on them all |
| Brimming Hatred 705496 | From any crit, every 3 sec at most |
| Slayer's Mark 804068 | 3% crit chance, and 3% more each second, with 150 attack power for the character alone |
| Tonics | One at a time |
| Vault 500085 | Cast only for what its talents give, when a rotation has it: 5% of maximum mana with Strategist, and with Renegade six caltrops, which lie under a boss in melee reach |
| Daring Escape 500086 | Only with Escape Artist: ten Rage, and Vault ready again |
| Bringer of Darkness 500101 | Repulse has Vault ready again, and the next one within 6 sec costs nothing |
| Hunt 802006 | Takes Vault's place for Inquisition. Never used: it needs five yards of room |
| Dark Aura, the Edicts | The ones switched on in the planner stay on, and are never cast |

## Inquisition's own

| Talent or spell | How the sim plays it |
|---|---|
| Flames of Sin 803422 | 40% of each swing again as Fire damage that can't crit. Dawn Blade, Purifier's Edge, Fiery Judgement and Stake have it last 3 sec longer, without limit |
| Interrogator 806188 | Dawn Blade's damage again over 10 sec. A new one adds what the last had left |
| Dusk Blade 802258, Purifier's Edge 802434 | A strike with each hand. Dusk Blade's off hand deals its whole damage, as the server has it for a Shadow strike |
| Stake 681350 | Past all armor. Heartstopper leaves it usable for 8 sec, however often it's cast |
| Torchlight 503662 | Its mark counts ten attacks with Sin Eater, 2 sec of Flames of Sin each. It deals one blow for Purity and Wickedness and takes both off |
| Dawn, Dusk | From any Fire or Physical damage, swings and ticks too. With Cycle of Despair, twenty of both turn into six seconds of 20% more |
| Torch the Wicked! 560226 | More stacks don't have it last longer |
| Flourish 805365 | Six waves, the first at once |

## The rotation

The default rotation is the server's rules for spec 12 (`CoARotationData.h`). On the test character, in level 60 leather from dungeons and crafting, with a one-handed sword in each hand and every talent, against a demon:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 3,990 | 3,980 |
| Slayer's Mark, Pyro Tonic, Surging Tonic, Caltrops, Dark Regeneration, the traps and Flourish on cooldown, then Stake, Purifier's Edge, Dawn Blade, Dusk Blade, Fiery Judgement, Torchlight | 4,150 | 4,160 |

Against a humanoid the second one does 3,620: some talents, a trap and a Tonic are for demons and undead.

## For players to check

- A training dummy log against the sim for the same build.
- Whether Stake can be cast again and again after one Purifier's Edge: it's most of the damage.
