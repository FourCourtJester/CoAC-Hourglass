# Brewing: notes

Brewing is Witch Doctor (class 13) spec 6, a healer. It shares its code with [Voodoo](voodoo-notes.md); start there. The sim measures its damage only, which says little about the spec: none of its own spells deals any but Spirit in a Bottle, whose damage is a share of its healing and isn't played. It is **Alpha**: built from the spell export and the server's scripts, not yet checked by players.

## The rotation

The default rotation is the server's rules for spec 6 (`CoARotationData.h`), which wait for someone hurt, so the character only uses its wand. On the test character, in level 60 cloth from dungeons and crafting, with every talent:

| Rotation | DPS |
|---|---|
| The default | 70 |
| Spirit Idol, Veil of Darkness and Mimic Ward on cooldown, Hex of Malice kept up, Malefic Wrath | 750 |
