"""Writes the CoAC import's test fixtures (sim/coac/testdata) from a Masterwork checkout.

    python3 tools/coac_fixtures.py <masterwork checkout> <share link>

The checkout's public/data/items.json and spells.json are cut down to what the tests read:

- primalist.json: the Primalist class (31) and every race, as items.json has them.
- ekawa_items.json: the link's gear, enchants, rolls and item sets, in items.json's shape.
- ekawa_spells.json: the spells those refer to (set bonuses, equip spells), in spells.json's shape.

The Grovekeeper's talent spells (grovekeeper_spells.json) are cut separately; see docs/spell-export.md.
"""
import json
import re
import sys
import urllib.parse

PRIMALIST = 31


def write(path, data):
    with open(path, "w") as f:
        json.dump(data, f, indent=1)
        f.write("\n")


def gear_of(link):
    query = link.split("?", 1)[-1]
    params = urllib.parse.parse_qs(query, keep_blank_values=True)
    out = []
    for part in params.get("g", [""])[0].replace(" ", "+").split("."):
        m = re.match(r"^(\d*)(?:-(\d+))?(?:\+(\d+))?$", part)
        if m and m.group(1):
            out.append((int(m.group(1)), int(m.group(2) or 0), int(m.group(3) or 0)))
    return out


def main(checkout, link):
    items = json.load(open(f"{checkout}/public/data/items.json"))
    spells = json.load(open(f"{checkout}/public/data/spells.json"))
    out_dir = "sim/coac/testdata"

    chars = items["characters"]
    write(f"{out_dir}/primalist.json", {
        "dataVersion": items["dataVersion"],
        "characters": {
            "level": chars["level"],
            "classes": [c for c in chars["classes"] if c["id"] == PRIMALIST],
            "races": chars["races"],
        },
    })

    by_id = {i["id"]: i for i in items["items"]}
    enchants_by_id = {e["id"]: e for e in items["enchants"]}
    gear = gear_of(link)
    picked_items, picked_enchants = [], []
    enchantments, random_enchants, item_sets, spell_ids = {}, {}, {}, set()
    for item_id, roll, enchant in gear:
        item = by_id[item_id]
        if item not in picked_items:
            picked_items.append(item)
        spell_ids.update(s["id"] for s in item.get("spells", []))
        random = item.get("randomEnchant")
        if random:
            group = str(random["group"])
            table = items["randomEnchants" if random["kind"] == "property" else "randomSuffixes"]
            random_enchants[group] = table[group]
            for option in table[group]:
                if option.get("id") == roll:
                    for e in option["enchantments"]:
                        enchantments[str(e)] = items["enchantments"][str(e)]
                        spell_ids.update(enchantments[str(e)].get("spells", []))
        if "itemSet" in item:
            s = items["itemSets"][str(item["itemSet"])]
            item_sets[str(item["itemSet"])] = s
            spell_ids.update(b["spell"] for b in s["bonuses"])
        if enchant and enchant in enchants_by_id and enchants_by_id[enchant] not in picked_enchants:
            picked_enchants.append(enchants_by_id[enchant])
            spell_ids.update(enchants_by_id[enchant].get("spells", []))

    write(f"{out_dir}/ekawa_items.json", {
        "dataVersion": items["dataVersion"],
        "items": picked_items,
        "enchants": picked_enchants,
        "enchantments": enchantments,
        "randomEnchants": random_enchants,
        "itemSets": item_sets,
    })
    write(f"{out_dir}/ekawa_spells.json", {
        "schemaVersion": spells["schemaVersion"],
        "dataVersion": spells["dataVersion"],
        "spells": {str(i): spells["spells"][str(i)] for i in sorted(spell_ids) if str(i) in spells["spells"]},
        "server": {},
    })


if __name__ == "__main__":
    main(sys.argv[1], sys.argv[2])
