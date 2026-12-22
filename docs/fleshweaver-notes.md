# Fleshweaver: notes

Fleshweaver is Bloodmage (class 20) spec 25, a healer. The sim plays its damage and no healing. What it shares with the other Bloodmage specs, and where the numbers come from, is in [Sanguine's notes](sanguine-notes.md). It is **Alpha**: not yet checked by players.

| Talent or spell | How the sim plays it |
|---|---|
| Pooled Vitality 681078 | Bloodbolt, Crimson Tide, Heartbreak and Animated Blood take it all at ten |
| Heartbreak 520314 | Its damage. When it takes all ten Pooled Vitality, 165 attack and spell power at 60 for the character itself for 20 sec, which its own hit has too. **Not yet** Visceral Power 807687, the extra the server gives the caster: it isn't in Spellbook's data |
| Infuse 681403 | A tenth of what the character itself deals. On the server the raid's damage counts too, so **the sim has much less than a raid would** |
| Vampyr's Kiss 504275 | Its bleed, and a quarter of the character's own single-target Shadow ticks again: Sanguine Essence's and Taldaram's Torment's, not Crimson Tide's or its own |
| Sanguine Essence 505188 | Each tick of the bleed deals its share of the Bloodmoon Blast, and a new blast starts it again |
| Red Thirst 520493, Blood-Cursed Weapons 684331 | The raid's haste, for the character itself: 30% for 20 sec when a rotation casts it, and 5% for 15 sec from each Crimson Tide |

The default rotation is the server's rules for spec 25 (`CoARotationData.h`). On the test character, in level 60 cloth from dungeons and crafting with a staff and every talent, that deals 520, and Vampyr's Kiss, Infuse, Taldaram's Torment and Crimson Tide kept up with Bloodbolt and Bloodmoon Blast 810, or 850 with the other talent of each choice.
