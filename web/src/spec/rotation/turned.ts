import type { Clause, Row } from './model.ts'
import type { Pickable } from './SpellPicker.tsx'

/**
 * A button that is another spell while a buff is up, such as Hex of Malice, which is Umbral Glaive for a while
 * after a ranged attack. The sim has one button for both, so a rotation casts the other spell by casting the
 * button while the buff is up. The editor offers the other spell by its own name, and writes it that way.
 */
interface Turned {
  button: number
  into: number
  /** The buff that turns the button, and the stacks it takes if it isn't there at once. */
  buff: number
  stacks?: number
}

const TURNED: Turned[] = [
  { button: 504608, into: 501134, buff: 504588 }, // Hex of Malice: Umbral Glaive
  { button: 572336, into: 807480, buff: 503626 }, // Malefic Wrath: Hexfire Wrath
  { button: 572383, into: 504582, buff: 505158 }, // Reclamation: Spirit Volley
  { button: 572383, into: 504582, buff: 707650 }, // and with Bwonsamdi's Gift
  { button: 503125, into: 802629, buff: 707138 }, // Heavy Blow: Paragon Smash
  { button: 573447, into: 803736, buff: 572358, stacks: 3 }, // Runeblade: Surging Slash
  { button: 502827, into: 712668, buff: 713003 }, // Primordial Blast: Ignis
  { button: 502827, into: 712858, buff: 717070 }, // Lithos
  { button: 502827, into: 713002, buff: 718040 }, // Hydros
  { button: 502827, into: 712404, buff: 721085 }, // Stratus
  { button: 502827, into: 805794, buff: 805742 }, // Runic Obliteration
  { button: 578119, into: 504581, buff: 712294 }, // Meatsaw: Annihilation
  { button: 807268, into: 807035, buff: 301172 }, // Argent Blade: Scarlet Hammer
  { button: 573324, into: 500689, buff: 563269 }, // Vindication: Divine Fury
  { button: 502396, into: 504764, buff: 803238 }, // Sunflare: Sun Ray
  { button: 502903, into: 504705, buff: 807244, stacks: 2 }, // Venom Fang: Widow's Kiss
  { button: 573303, into: 505170, buff: 525058 }, // Reap: Thresh
  { button: 573303, into: 505326, buff: 525299 }, // Reap: Bloodshatter
  { button: 500646, into: 500523, buff: 573289, stacks: 6 }, // Soul Strike: Decimate
  { button: 572551, into: 803388, buff: 524865 }, // Bloodfang Bite: Crimson Maw
]

const clauseOf = (t: Turned): Clause =>
  t.stacks ? { kind: 'auraStacks', id: t.buff, op: 'OpGe', value: t.stacks } : { kind: 'auraActive', id: t.buff, negate: false }

const same = (a: Clause, b: Clause) =>
  a.kind === 'auraActive' && b.kind === 'auraActive'
    ? a.id === b.id && a.negate === b.negate
    : a.kind === 'auraStacks' && b.kind === 'auraStacks' && a.id === b.id && a.op === b.op && a.value === b.value

const cast = (spellId: number): Row['action'] => ({ kind: 'cast', id: { spellId } })

/** The spells the character's buttons can turn into: those whose button it can cast and whose buff it can have. */
export function turnedSpells(spells: Pickable[], auras: Pickable[], byId: (id: number) => Pickable): Pickable[] {
  const out = new Map<number, Pickable>()
  for (const t of TURNED) {
    const button = spells.find((s) => s.id === t.button)
    if (!button || out.has(t.into) || !auras.some((a) => a.id === t.buff)) continue
    const into = byId(t.into)
    // Some go by "Umbral Glaive (Damage)" in the data.
    out.set(t.into, { ...into, name: into.name.replace(/ \(Damage\)$/, ''), note: `on ${button.name}` })
  }
  return [...out.values()]
}

/** What turns the row's button into another spell: its entry here, if the row casts one while its buff is up. */
function turnedRow(row: Row): Turned | undefined {
  if (row.action.kind !== 'cast') return undefined
  const button = row.action.id.spellId
  return TURNED.find((t) => t.button === button && row.clauses.some((c) => same(c, clauseOf(t))))
}

/** The spell a row casts, by the name it goes by: what its button has turned into, if the row waits for that. */
export function spellOfRow(row: Row, spells: Pickable[]): number {
  const into = turnedRow(row)?.into
  if (into && spells.some((s) => s.id === into)) return into
  return row.action.kind === 'cast' ? (row.action.id.spellId ?? 0) : 0
}

/** The row with another spell to cast. One that a button turns into is that button, while its buff is up. */
export function withSpell(row: Row, spellId: number, auras: Pickable[]): Row {
  const was = turnedRow(row)
  const clauses = was ? row.clauses.filter((c) => !same(c, clauseOf(was))) : row.clauses
  const ways = TURNED.filter((t) => t.into === spellId)
  const turned = ways.find((t) => auras.some((a) => a.id === t.buff)) ?? ways[0]
  if (!turned) return { ...row, action: cast(spellId), clauses }
  return { ...row, action: cast(turned.button), clauses: [clauseOf(turned), ...clauses] }
}
