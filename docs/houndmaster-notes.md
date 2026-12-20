# Houndmaster: notes

Houndmaster is Witch Hunter (class 15) spec 11: a ranged weapon and Shadow Hounds. It shares its code, its Rage, traps and Tonics with [Inquisition](inquisition-notes.md); start there. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| The Shadowhound | There all along. A bite every 2 sec for three times the character's level, 22% of its ranged attack power and 39% of its spell power, and a leap every 20 sec |
| Lesser Shadow Hounds | The same, with a fifth of the bite and three tenths of the leap: two for 20 sec from Unleash the Hounds, one for 15 sec from Houndmaster and at times from Kennel Master |
| What the character gives them | Its ranged crit chance past 5%, its hit chance and its expertise, as the server does |
| Houndmaster's tuning 887093 | 8% more damage from every hound. The character's own −10% doesn't reach them |
| A leap | Two strikes. Houndmaster's Call has every hound there leap at once |
| Shadow Rage 804192 | On the hounds there as Shadowblast is cast, 5 times with Lethal Pursuit. Its flat damage and the haste of Loksey's Journal count for each stack, as the server's auras do. Its blow can't miss or be dodged, and takes the hound's Decimate, Dark Ranger and tuning |
| Rampaging Hounds 570726 | A bite that lands deals what it dealt, half of it if it crit, to one more enemy (562030). That blow can't miss and ignores armor, and Shadow Rage can roll on it too |
| Sixfold Shot 807364 | On Quickdraw's button after five Darkslayers or Shadowblasts, whatever is left of its cooldown |
| Darkflock 562025 | Four blows, twice as fast with Anguish |
| Feast of Talons 500056 | From each hound that Houndmaster's Call has leap, and from Darkflock on five enemies |

## The rotation

The default rotation is the server's rules for spec 11 (`CoARotationData.h`). On the test character, in level 60 leather from dungeons and crafting, with a 3 sec crossbow and every talent, against a demon:

| Rotation | The first of each choice | The others |
|---|---|---|
| The default | 3,890 | 3,840 |
| Slayer's Mark, Holy Water Tonic and Surging Tonic in turn, Caltrops, Dark Regeneration and Decimate on cooldown, then Unleash the Hounds, Houndmaster's Call, Quickdraw, Shadowblast, Darkslayer | 4,000 | 3,980 |

Two thirds of it is the hounds'.

## For players to check

- A training dummy log against the sim for the same build, with the hounds' damage in it.
- How fast the hounds bite with five stacks of Shadow Rage and Loksey's Journal: 50% haste in the sim.
