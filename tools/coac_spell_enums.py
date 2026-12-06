"""Writes sim/coac/spell_enums.go from the CoAC server source.

Spell data (Masterwork's spells.json) holds effect types, aura types, spell modifier ops and proc
flags as numbers; this gives them the server's names. It also writes the server's tables of what each
implicit target and each effect type aims at (SpellImplicitTargetInfo::_data and
SpellEffectInfo::_data in SpellInfo.cpp), which say how a spell is targeted: at an enemy, an ally, a
place on the ground, an area. Run it again when the server adds any.

    python3 tools/coac_spell_enums.py <server checkout> > sim/coac/spell_enums.go && gofmt -w sim/coac/spell_enums.go

The server is Conquest-of-AzerothCore/azerothcore-wotlk-coa.
"""
import re
import subprocess
import sys

ENUMS = [
    # (Go prefix, C prefix, file, doc)
    ("Effect", "SPELL_EFFECT_", "src/server/shared/SharedDefines.h", "Spell effect types (Spell.dbc Effect)."),
    ("Aura", "SPELL_AURA_", "src/server/game/Spells/Auras/SpellAuraDefines.h",
     "Aura types (Spell.dbc EffectApplyAuraName)."),
    ("SpellMod", "SPELLMOD_", "src/server/game/Spells/SpellDefines.h",
     "What a spell modifier changes (EffectMiscValue of ADD_FLAT_MODIFIER and ADD_PCT_MODIFIER)."),
    ("ProcFlag", "PROC_FLAG_", "src/server/game/Spells/SpellMgr.h", "Proc flags (procFlags, spell_proc ProcFlags)."),
]


def camel(name):
    return "".join(part.capitalize() for part in name.lower().split("_"))


def read(server, prefix, path):
    text = open(f"{server}/{path}", errors="ignore").read()
    out = []
    seen = set()
    for m in re.finditer(r"\b" + prefix + r"(\w+)\s*=\s*(0x[0-9A-Fa-f]+|\d+)", text):
        name = m.group(1)
        if name in seen:
            continue
        seen.add(name)
        out.append((name, int(m.group(2), 0)))
    return out


# Enums read whole, by name: (Go prefix, C enum, C prefix, file, doc).
NAMED_ENUMS = [
    ("Target", "Targets", "TARGET_", "src/server/shared/SharedDefines.h",
     "Implicit target types (Spell.dbc EffectImplicitTargetA and B)."),
    ("TargetFlag", "SpellCastTargetFlags", "TARGET_FLAG_", "src/server/game/Spells/SpellInfo.h",
     "What a spell's cast can be aimed at (Spell.dbc Targets, SpellInfo's explicit target mask)."),
    ("TargetCategory", "SpellTargetSelectionCategories", "TARGET_SELECT_CATEGORY_",
     "src/server/game/Spells/SpellInfo.h", "How an implicit target picks its targets."),
    ("TargetReference", "SpellTargetReferenceTypes", "TARGET_REFERENCE_TYPE_",
     "src/server/game/Spells/SpellInfo.h", "What an implicit target is relative to."),
    ("TargetObject", "SpellTargetObjectTypes", "TARGET_OBJECT_TYPE_", "src/server/game/Spells/SpellInfo.h",
     "What kind of thing an implicit target selects."),
    ("TargetCheck", "SpellTargetCheckTypes", "TARGET_CHECK_", "src/server/game/Spells/SpellInfo.h",
     "Which units an implicit target accepts."),
    ("TargetDir", "SpellTargetDirectionTypes", "TARGET_DIR_", "src/server/game/Spells/SpellInfo.h",
     "Which way from its reference an implicit target lies."),
    ("EffectImplicitTarget", "SpellEffectImplicitTargetTypes", "EFFECT_IMPLICIT_TARGET_",
     "src/server/game/Spells/SpellInfo.h", "Whether an effect type needs a target from the cast."),
]


def enum_block(server, name, prefix, path):
    """The values of the C enum `name`, in order, counting on from the last for those without one and
    resolving masks made of earlier names."""
    text = open(f"{server}/{path}", errors="ignore").read()
    m = re.search(r"\benum\s+" + name + r"\b[^{;]*\{(.*?)\};", text, re.S)
    body = re.sub(r"//[^\n]*|/\*.*?\*/", "", m.group(1), flags=re.S)
    values, out, nxt = {}, [], 0
    for entry in body.split(","):
        entry = entry.strip()
        if not entry:
            continue
        key, _, expr = (p.strip() for p in entry.partition("="))
        if expr:
            expr = re.sub(r"\b[A-Z_][A-Z0-9_]*\b", lambda t: str(values[t.group(0)]), expr)
            nxt = eval(" ".join(expr.split()), {"__builtins__": {}})
        values[key] = nxt
        if key.startswith(prefix) and not key.startswith("TOTAL_"):
            out.append((key[len(prefix):], nxt))
        nxt += 1
    return values, out


def table(server, header, values):
    """The rows of a static `_data` table in SpellInfo.cpp, as lists of numbers."""
    text = open(f"{server}/src/server/game/Spells/SpellInfo.cpp", errors="ignore").read()
    start = text.index(header)
    body = text[start:text.index("} };", start)]
    body = re.sub(r"//[^\n]*", "", body[body.index("{ {") + 3:])
    return [[values[v.strip()] for v in row.split(",")] for row in re.findall(r"\{([^{}]*)\}", body)]


def targets(server):
    """The named enums, and the implicit target and effect type tables."""
    values = {}
    for go, enum, prefix, path, doc in NAMED_ENUMS:
        vals, rows = enum_block(server, enum, prefix, path)
        values.update(vals)
        print(f"// {doc} {enum}, from {path}.")
        print("const (")
        for name, value in rows:
            print(f"\t{go}{camel(name)} = {value}")
        print(")\n")

    rows = table(server, "SpellImplicitTargetInfo::StaticData, TOTAL_SPELL_TARGETS> SpellImplicitTargetInfo::_data",
                 values)
    print("// TargetInfo is what an implicit target selects (SpellImplicitTargetInfo::StaticData).")
    print("type TargetInfo struct {")
    print("\tObject    int // TargetObject*.")
    print("\tReference int // TargetReference*.")
    print("\tCategory  int // TargetCategory*.")
    print("\tCheck     int // TargetCheck*.")
    print("\tDirection int // TargetDir*.")
    print("}\n")
    print("// TargetInfos is each implicit target's TargetInfo, by its number (SpellImplicitTargetInfo::_data).")
    print("var TargetInfos = [...]TargetInfo{")
    for i, r in enumerate(rows):
        print(f"\t{i}: {{{', '.join(map(str, r))}}},")
    print("}\n")

    rows = table(server, "SpellEffectInfo::StaticData, TOTAL_SPELL_EFFECTS> SpellEffectInfo::_data", values)
    print("// EffectTargetInfo is what an effect type aims at (SpellEffectInfo::StaticData).")
    print("type EffectTargetInfo struct {")
    print("\tImplicit int // EffectImplicitTarget*: whether it needs a target from the cast.")
    print("\tObject   int // TargetObject*: what it acts on.")
    print("}\n")
    print("// EffectTargetInfos is each effect type's EffectTargetInfo, by its number (SpellEffectInfo::_data).")
    print("var EffectTargetInfos = [...]EffectTargetInfo{")
    for i, r in enumerate(rows):
        print(f"\t{i}: {{{', '.join(map(str, r))}}},")
    print("}\n")


def main(server):
    commit = subprocess.run(["git", "-C", server, "rev-parse", "--short", "HEAD"], capture_output=True,
                            text=True).stdout.strip()
    print("// Code generated by tools/coac_spell_enums.py from the CoAC server source at "
          f"{commit}. DO NOT EDIT.\n")
    print("package coac\n")
    for go, prefix, path, doc in ENUMS:
        rows = read(server, prefix, path)
        print(f"// {doc} From {path}.")
        print("const (")
        for name, value in rows:
            print(f"\t{go}{camel(name)} = {value}")
        print(")\n")
        print(f"// {go}Names are the server's names of each value (the first, where several share one).")
        print(f"var {go}Names = map[int]string{{")
        named = set()
        for name, value in rows:
            if value in named:
                continue
            named.add(value)
            print(f'\t{value}: "{name}",')
        print("}\n")
    targets(server)


if __name__ == "__main__":
    main(sys.argv[1])
