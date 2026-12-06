"""Writes the CoAC data the web sim embeds (sim/coac/webdata) from a Masterwork checkout.

    python3 tools/coac_webdata.py <masterwork checkout>

The browser can't read Masterwork's files, so the sim carries a cut of them, gzipped:

- items.json.gz: the Primalist class, every race, and every item, enchant, random property and
  item set, as items.json has them.
- spells.json.gz: the Primalist's own spells and their server rows (as in the test fixtures'
  grovekeeper_spells.json), with every spell the items and enchants name and what those trigger.

It also writes what the web UI shows for those spells, as wowhead doesn't know them:

- assets/coac/spells.json: spell ID -> [name, icon], where icon is a file in assets/coac/icons or "".
  Masterwork's spells have no icon names (that needs SpellIcon.dbc), so a spell takes the icon of
  the talent that teaches it, of the item that carries it, of a spell with the same icon ID, or of
  the spell that triggers it.
- assets/coac/icons: those icons, copied from Masterwork's public/icons.

Run it again whenever Masterwork's data changes, so a link from the planner reads the same IDs.
"""
import gzip
import json
import os
import re
import shutil
import sys

sys.path.insert(0, os.path.dirname(__file__))
from coac_fixtures import PRIMALIST, grovekeeper_spells  # noqa: E402

OUT = "sim/coac/webdata"
ITEM_KEYS = ("dataVersion", "items", "enchants", "enchantments", "randomEnchants", "randomSuffixes",
             "itemSets", "consumables")


def write(path, data):
    raw = json.dumps(data, separators=(",", ":"), sort_keys=True).encode()
    with gzip.GzipFile(path, "wb", compresslevel=9, mtime=0) as f:
        f.write(raw)
    print(f"{path}: {len(raw) / 1e6:.1f} MB, {os.path.getsize(path) / 1e6:.1f} MB gzipped")


def main(checkout):
    items = json.load(open(f"{checkout}/public/data/items.json"))
    spells = json.load(open(f"{checkout}/public/data/spells.json"))

    chars = items["characters"]
    cut = {k: items[k] for k in ITEM_KEYS if k in items}
    cut["characters"] = {
        "level": chars["level"],
        "classes": [c for c in chars["classes"] if c["id"] == PRIMALIST],
        "races": chars["races"],
    }
    write(f"{OUT}/items.json.gz", cut)

    # The gear's spells: on items, enchants, random properties and set bonuses.
    seeds = set()
    for item in items["items"]:
        seeds.update(s["id"] for s in item.get("spells", []))
    for e in items["enchants"]:
        seeds.update(e.get("spells", []))
    for e in items["enchantments"].values():
        seeds.update(e.get("spells", []))
    for s in items["itemSets"].values():
        seeds.update(b["spell"] for b in s["bonuses"])
    ids, todo = set(), sorted(seeds)
    while todo:
        i = todo.pop()
        if i in ids or str(i) not in spells["spells"]:
            continue
        ids.add(i)
        todo += [t for t in spells["spells"][str(i)].get("effectTriggerSpell", []) if t]

    out = grovekeeper_spells(items, spells)
    for i in sorted(ids):
        out["spells"].setdefault(str(i), spells["spells"][str(i)])
    server = spells["server"]
    for name, key in (("bonus", "entry"), ("proc", "SpellId"), ("procEvent", "entry")):
        have = {abs(r[key]) for r in out["server"][name]}
        out["server"][name] += [r for r in server[name] if abs(r[key]) in ids and abs(r[key]) not in have]
    write(f"{OUT}/spells.json.gz", out)
    write_ui(checkout, items, spells, out)


def write_ui(checkout, items, spells, cut):
    """The spells' names and icons for the UI, and the icons they use."""
    all_spells, cut_spells, server = spells["spells"], cut["spells"], spells["server"]
    icons = {}

    def give(spell_id, icon):
        if icon and str(spell_id) in cut_spells and spell_id not in icons:
            icons[spell_id] = icon.lower()

    # A spell's ranks, from the server's progression and rank rows.
    chain = {}
    for r in server["progression"]:
        chain.setdefault(r["firstSpellId"], set()).add(r["spellId"])
    for r in server["ranks"]:
        chain.setdefault(r["first_spell_id"], set()).add(r["spell_id"])

    cls = next(c for c in items["characters"]["classes"] if c["id"] == PRIMALIST)
    for talent in cls["talents"]:
        for rank in talent["ranks"]:
            give(rank["spell"], talent.get("icon"))
            for other in chain.get(rank["spell"], ()):
                give(other, talent.get("icon"))
    for item in items["items"]:
        for sp in item.get("spells", []):
            give(sp["id"], item.get("icon"))
    for race in items["characters"]["races"]:
        for trait in race.get("traits", []):
            give(trait["spell"], trait.get("icon"))

    # Spells with the same icon ID as one whose icon is known: the class's base abilities.
    by_icon_id = {}
    for i, icon in icons.items():
        icon_id = all_spells.get(str(i), {}).get("spellIconID")
        if icon_id:
            by_icon_id.setdefault(icon_id, icon)
    for key, sp in cut_spells.items():
        icon = by_icon_id.get(sp.get("spellIconID"))
        if icon:
            give(int(key), icon)

    # What the spells trigger takes their icon, nearest first.
    linked = {}
    for r in server["linked"]:
        linked.setdefault(abs(r["spell_trigger"]), set()).add(abs(r["spell_effect"]))
    todo = sorted(icons)
    while todo:
        nxt = []
        for i in todo:
            sp = all_spells.get(str(i), {})
            for t in [t for t in sp.get("effectTriggerSpell", []) if t] + sorted(linked.get(i, ())):
                if t not in icons and str(t) in cut_spells:
                    icons[t] = icons[i]
                    nxt.append(t)
        todo = nxt

    src, dst = f"{checkout}/public/icons", "assets/coac/icons"
    shutil.rmtree(dst, ignore_errors=True)
    os.makedirs(dst)
    # The file names go through make, which can't take characters such as parentheses.
    def safe(name):
        return re.sub(r"[^a-z0-9_.-]", "_", name)

    have = {}
    for name in sorted(set(icons.values())):
        if os.path.exists(f"{src}/{name}.png"):
            shutil.copy(f"{src}/{name}.png", f"{dst}/{safe(name)}.png")
            have[name] = safe(name)
    table = {}
    for key, sp in cut_spells.items():
        name = sp.get("spellName", "")
        if name:
            icon = icons.get(int(key), "")
            table[key] = [name, have.get(icon, "")]
    with open("assets/coac/spells.json", "w") as f:
        json.dump({"dataVersion": cut["dataVersion"], "spells": table}, f, separators=(",", ":"), sort_keys=True)
    with_icon = sum(1 for v in table.values() if v[1])
    print(f"assets/coac/spells.json: {len(table)} spells, {with_icon} with an icon; {len(have)} icons")


if __name__ == "__main__":
    main(sys.argv[1])
