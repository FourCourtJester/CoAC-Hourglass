# Black Knight: notes

Black Knight is Witch Hunter (class 15) spec 97: a two-handed weapon and Shadow damage, for a tank. It shares its code, its Rage, traps and Tonics with [Inquisition](inquisition-notes.md); start there. The sim measures its damage only. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Dawn Blade 574343 | Surely crits against demons and undead with Foresight, and deals 60% of its damage again over 3 sec with Destroyer of Evil |
| Noctis Blade 680615 | Adds the character's parry rating. With Night King it uses up Shadow Brand |
| Shadow Brand 680517 | From each spell that hits. A new one doesn't start its ticks again |
| Pommel Smash 680515 | Two stacks of its mark with Guardbreaker, for Bulwark of Darkness, and Shadowstorm a fifth of the time |
| Secret of Raven Hill 680513 | After a Tonic, half a minute of another spell on Dawn Blade's button. It's weaker than Dawn Blade against demons and undead, so the better rotation drinks only Holy Water Tonic, which leaves the button alone |
| Desecrate, Unbroken, Undying, Dark Riposte | Nothing: they need attacks on the character, which the sim doesn't have |

## The rotation

The default rotation is the server's rules for spec 97 (`CoARotationData.h`), which cast Pommel Smash whenever Noctis Blade isn't ready, and so never have the Rage for Dawn Blade. On the test character, in level 60 leather from dungeons and crafting, with a two-handed sword and every talent, against a demon:

| Rotation | DPS |
|---|---|
| The default | 1,360 |
| Slayer's Mark, Holy Water Tonic, Caltrops, Dark Regeneration and the traps on cooldown, Pommel Smash to keep its mark up, then Dawn Blade, Noctis Blade, March of the Black King, Witchblight, Pommel Smash | 4,600 |

Against a humanoid the second one does 2,630: Foresight has every Dawn Blade crit against demons and undead alone.

## For players to check

- A training dummy log against the sim for the same build, on an undead or demon dummy and on another.
