# Shadowhunting: notes

Shadowhunting is Witch Doctor (class 13) spec 4: a ranged weapon, Spirits and Serpent Wards. It shares its code, and the rules of Spirits and wards, with [Voodoo](voodoo-notes.md); start there. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Shadowhunter 92086 | Teaches Auto Shot, so the character shoots and doesn't swing. The server takes away the 25% of mana its tooltip promises |
| Malefic Arrow 707854 | On Malefic Wrath's button, at its last rank: a shot that takes no time, every 8 sec, or 4 with its talent |
| Reclamation 572383 | A Spirit for each. Loa Spirits' chance counts those there before the shot |
| Spirit Volley 504582 | In Reclamation's place: 30% of the time after a Reclamation or a Malefic Arrow, and always while a Mimic Ward is there with Bwonsamdi's Gift. On its target and three others |
| Bwonsamdi's Gift 707650 | 2% more Spirit Volley damage for each Spirit, the Mimic Wards' Spirit Volleys too |
| Spirit Eclipse 811117 | A blow for each Spirit, a quarter of a second apart. It doesn't take them, on the server either. Each blow's blast strikes the target and four others |
| Call of Sseratus 681222 | Five Serpent Wards for 15 sec, seven with Serpent Handler |
| Hexfire Mass 807450 | A Serpent Ward for 10 sec from 30% of Hex of Malice's hits and ticks, every 3 sec at most |
| Spirit Glaive 562719, Godslayer | On every enemy in its way, and a burst on each 5 sec later |
| Umbral Glaive 681242 | 10% of ranged attacks and the gear's crit rating. In Hex of Malice's place, with no global cooldown: one six-second leech per target (three enemies at most), ticking once per second and restarting the timer when reapplied; refreshes Hex of Malice for its whole time again. Conditions distinguish the 504588 ready proc on the player from the 501134 target DoT/debuff |
| Frenzied Spirits 560748 | Takes the Spirits, for 4 sec each, with a Spirit every second |
| Eye of Kimbul 503714 | The sim gives its damage and crit chance to the character while any enemy has it |
| Residual Energy 706543 | The magic damage. What it does for Spirit Glaive isn't played |
| Shadowstalker 807040, Mirage 501136 | Up until the next attack. "Start in stealth" in the settings begins the fight in Shadowstalker, cast 5 sec before the pull, with its mana and cooldown paid |
| Voodoo Hunger 705942 | A stack every half second of either, 10% more damage for the next Malefic Arrow each, ten at most. A fight that begins in Shadowstalker has all ten |

## The rotation

The default rotation is the server's rules for spec 4 (`CoARotationData.h`). They have no Malefic Arrow, Shadow Avatar, Call of Sseratus or Frenzied Spirits. On the test character, in level 60 leather from dungeons and crafting, with a 3 sec bow and every talent:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 1,770 | 1,660 |
| Spirit Idol, Shadow Avatar, Veil of Darkness and Mimic Ward on cooldown, Frenzied Spirits and Spirit Eclipse at five Spirits, Call of Sseratus, Hex of Malice kept up, Umbral Glaive, Spirit Glaive, Malefic Arrow, Reclamation | 3,800 | 3,440 |

## For players to check

- A training dummy log against the sim for the same build.
- Whether Spirit Eclipse really leaves the Spirits.
