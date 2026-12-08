"""Writes the CoAC data the web sim embeds (sim/coac/webdata) from a Masterwork checkout.

    python3 tools/coac_webdata.py <masterwork checkout> [--server <CoAC server checkout>]

The browser can't read Masterwork's files, so the sim carries a cut of them, gzipped. The cut is
every class's, so a share link of any class reads the same data; the sim then builds only what the
link's character uses.

- items.json.gz: every class and race, and every item, enchant, random property and item set, as
  items.json has them.
- spells.json.gz: every class's spells, talents and server rows (coac_fixtures.class_spells), the
  server's rotation rules, and every spell the items and enchants name, with what they all trigger.

--server fills in server.rotationRules when Masterwork's spells.json doesn't have them yet, by
running Masterwork's own reader (scripts/extract/classTables.ts) on the server's source. It needs
Node and Masterwork's npm packages.

It also writes what the web UI shows for those spells, as wowhead doesn't know them:

- assets/coac/spells.json: spell ID -> [name, icon], where icon is a file in assets/coac/icons or "".
  A spell's icon is Masterwork's (from SpellIcon.dbc); a spell without one takes the icon of the
  talent that teaches it, of the item that carries it, of a spell with the same icon ID, or of the
  spell that triggers it.
- assets/coac/icons: the icons of the classes the sim plays (SIM_CLASSES) and of the gear, copied
  from Masterwork's public/icons. Every icon would be over 30 MB.

And the same for the new web app (web/), whose icons come from Masterwork's site:

- web/public/data/spells.json: spell ID -> [name, icon], where icon is a file name in Masterwork's
  public/icons, without .png, or "".
- web/src/data/classes.json: every class and its specs, with their names, colours and icons, for
  the site's class index.

Run it again whenever Masterwork's data changes, so a link from the planner reads the same IDs.
"""
import argparse
import gzip
import json
import os
import re
import shutil
import sys

sys.path.insert(0, os.path.dirname(__file__))
from coac_fixtures import PRIMALIST, class_spells, load_spells  # noqa: E402

OUT = "sim/coac/webdata"
ITEM_KEYS = ("dataVersion", "items", "enchants", "enchantments", "randomEnchants", "randomSuffixes",
             "itemSets", "consumables")
# The classes the sim has a page for: the UI carries their spells' icons.
SIM_CLASSES = {PRIMALIST}


def write(path, data):
    raw = json.dumps(data, separators=(",", ":"), sort_keys=True).encode()
    with gzip.GzipFile(path, "wb", compresslevel=9, mtime=0) as f:
        f.write(raw)
    print(f"{path}: {len(raw) / 1e6:.1f} MB, {os.path.getsize(path) / 1e6:.1f} MB gzipped")


def gear_seeds(items):
    """The gear's spells: on items, enchants, random properties and set bonuses."""
    seeds = set()
    for item in items["items"]:
        seeds.update(s["id"] for s in item.get("spells", []))
    for e in items["enchants"]:
        seeds.update(e.get("spells", []))
    for e in items["enchantments"].values():
        seeds.update(e.get("spells", []))
    for s in items["itemSets"].values():
        seeds.update(b["spell"] for b in s["bonuses"])
    return seeds


def main():
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("checkout", help="a Masterwork checkout")
    ap.add_argument("--server", help="a CoAC server checkout, for server tables an older spells.json lacks")
    args = ap.parse_args()
    checkout = args.checkout

    items = json.load(open(f"{checkout}/public/data/items.json"))
    spells = load_spells(checkout, args.server)

    cut = {k: items[k] for k in ITEM_KEYS if k in items}
    cut["characters"] = items["characters"]
    write(f"{OUT}/items.json.gz", cut)

    out = class_spells(items, spells, extra=gear_seeds(items))
    write(f"{OUT}/spells.json.gz", out)
    write_ui(checkout, items, spells, out)


def write_ui(checkout, items, spells, cut):
    """The spells' names and icons for the UI, and the icons the sim's classes and the gear use."""
    all_spells, cut_spells, server = spells["spells"], cut["spells"], spells["server"]
    icons = {}

    def give(spell_id, icon):
        if icon and str(spell_id) in cut_spells and spell_id not in icons:
            icons[spell_id] = icon.lower()

    for key, sp in cut_spells.items():
        give(int(key), sp.get("icon"))

    # A spell's ranks, from the server's progression and rank rows.
    chain = {}
    for r in server["progression"]:
        chain.setdefault(r["firstSpellId"], set()).add(r["spellId"])
    for r in server["ranks"]:
        chain.setdefault(r["first_spell_id"], set()).add(r["spell_id"])

    for cls in items["characters"]["classes"]:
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

    # Spells with the same icon ID as one whose icon is known.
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

    # The icons the UI carries: the sim's classes' and the gear's.
    shown = set(class_spells(items, spells, classes=SIM_CLASSES, extra=gear_seeds(items))["spells"])

    src, dst = f"{checkout}/public/icons", "assets/coac/icons"
    shutil.rmtree(dst, ignore_errors=True)
    os.makedirs(dst)
    # The file names go through make, which can't take characters such as parentheses.
    def safe(name):
        return re.sub(r"[^a-z0-9_.-]", "_", name)

    have = {}
    for name in sorted({icons[int(k)] for k in shown if int(k) in icons}):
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
    write_web(checkout, items, cut, icons)
    with_icon = sum(1 for v in table.values() if v[1])
    size = sum(os.path.getsize(f"{dst}/{f}") for f in os.listdir(dst)) / 1e6
    print(f"assets/coac/spells.json: {len(table)} spells, {with_icon} with an icon; {len(have)} icons, {size:.1f} MB")



def write_web(checkout, items, cut, icons):
    """The new web app's spell names and class index. Its icons are Masterwork's, on Masterwork's site."""
    src = f"{checkout}/public/icons"
    table = {}
    for key, sp in cut["spells"].items():
        name = sp.get("spellName", "")
        if name:
            icon = icons.get(int(key), "")
            table[key] = [name, icon if icon and os.path.exists(f"{src}/{icon}.png") else ""]
    with open("web/public/data/spells.json", "w") as f:
        json.dump({"dataVersion": cut["dataVersion"], "spells": table}, f, separators=(",", ":"), sort_keys=True)

    def icon(name):
        return name.lower() if name and os.path.exists(f"{src}/{name.lower()}.png") else ""

    classes = [
        {
            "id": c["id"],
            "name": c["name"],
            "color": c["color"],
            "icon": icon(c.get("icon")),
            "specs": [
                {"id": s["id"], "name": s["name"], "icon": icon(s.get("icon")), "description": s.get("description", "")}
                for s in c["specs"]
            ],
        }
        for c in items["characters"]["classes"]
    ]
    with open("web/src/data/classes.json", "w") as f:
        json.dump({"dataVersion": cut["dataVersion"], "classes": classes}, f, indent=1)
        f.write("\n")
    print(f"web/: {len(table)} spell names, {len(classes)} classes")


if __name__ == "__main__":
    main()
