/**
 * Where a tree's talents go, as Masterwork lays them out (its planner/talentTree.ts): the grid the
 * game places them in, a choice's pair in one spot, the lines between them, and the spec's track.
 */
import type { CoacTalent, CoacTalentTree } from '../../sim/types.ts'

/** A talent's spot in its tree's grid; a choice's spot holds both of its pair. */
export interface TreeCell {
  talent: CoacTalent
  /** The other talent of a choice, drawn in the same spot. */
  choice?: CoacTalent
  row: number
  column: number
}

const placedAt = (t: CoacTalent) => (t.placed ? { row: t.row ?? 0, column: t.column ?? 0 } : undefined)

/** The talents a tree draws two to a spot, each to the other: the player learns one of a pair. */
export function choicePairs(tree: CoacTalent[]): Map<number, CoacTalent> {
  const spots = new Map<string, CoacTalent[]>()
  for (const t of tree) {
    const at = placedAt(t)
    if (!t.bought || !at) continue
    const key = `${at.row},${at.column}`
    spots.set(key, [...(spots.get(key) ?? []), t])
  }
  const pairs = new Map<number, CoacTalent>()
  for (const spot of spots.values()) {
    if (spot.length !== 2) continue
    const [a, b] = spot as [CoacTalent, CoacTalent]
    pairs.set(a.id, b)
    pairs.set(b.id, a)
  }
  return pairs
}

/**
 * Each talent's spot, from 0 at the top left: where the game places it (a choice's pair in one
 * spot, any other two side by side), or, in data without places, four to a row in order.
 */
export function gridLayout(tree: CoacTalent[]): { cells: TreeCell[]; rows: number; columns: number } {
  const cells: TreeCell[] = []
  if (!tree.every((t) => t.placed)) {
    tree.forEach((talent, i) => cells.push({ talent, row: Math.floor(i / 4), column: i % 4 }))
  } else if (tree.length) {
    const top = Math.min(...tree.map((t) => t.row ?? 0))
    const left = Math.min(...tree.map((t) => t.column ?? 0))
    const taken = new Set<string>()
    const pairs = choicePairs(tree)
    for (const talent of tree) {
      const first = cells.find((c) => c.talent.id === pairs.get(talent.id)?.id)
      if (first) {
        first.choice = talent
        continue
      }
      const row = (talent.row ?? 0) - top
      let column = (talent.column ?? 0) - left
      while (taken.has(`${row},${column}`)) column++
      taken.add(`${row},${column}`)
      cells.push({ talent, row, column })
    }
  }
  return {
    cells,
    rows: cells.reduce((n, c) => Math.max(n, c.row + 1), 0),
    columns: cells.reduce((n, c) => Math.max(n, c.column + 1), 0),
  }
}

export const talentsOf = (c: TreeCell): CoacTalent[] => (c.choice ? [c.talent, c.choice] : [c.talent])

/**
 * The lines down a tree, each from a talent to one that needs it: the game's own (`connects`), then
 * a `requires` within the tree that no line already draws. Each pair of spots has one line.
 */
export function treeLinks(cells: TreeCell[]): [from: TreeCell, to: TreeCell][] {
  const cellOf = new Map(cells.flatMap((c) => talentsOf(c).map((t) => [t.id, c] as const)))
  const drawn = new Set<string>()
  const links: [TreeCell, TreeCell][] = []
  for (const to of cells) {
    for (const id of talentsOf(to).flatMap((t) => [...(t.connects ?? []), ...(t.requires ?? [])])) {
      const from = cellOf.get(id)
      if (!from || from === to) continue
      const key = [from.talent.id, to.talent.id].sort((a, b) => a - b).join('-')
      if (drawn.has(key)) continue
      drawn.add(key)
      links.push([from, to])
    }
  }
  return links
}

/**
 * A spec tree's last column, when nothing in it is bought: the passives the spec grants as it
 * levels, drawn in the track's strip rather than in the grid. `grid` is the rest of the tree.
 */
export function specTrack(tree: CoacTalent[]): { grid: CoacTalent[]; track: CoacTalent[] } {
  if (!tree.length || !tree.every((t) => t.placed)) return { grid: tree, track: [] }
  const last = Math.max(...tree.map((t) => t.column ?? 0))
  const track = tree.filter((t) => (t.column ?? 0) === last)
  if (track.length === tree.length || track.some((t) => t.bought)) return { grid: tree, track: [] }
  return { grid: tree.filter((t) => (t.column ?? 0) !== last), track }
}

/** A tier of the track: a granted passive, or the options of one free pick. */
export interface TrackSpot {
  options: CoacTalent[]
  level?: number
}

/**
 * The track's spots in order: the spec's granted passives (top to bottom), then each tier of free
 * picks, by level.
 */
export function trackSpots(granted: CoacTalent[], track: CoacTalentTree | undefined): TrackSpot[] {
  const spots: TrackSpot[] = [...granted].sort((a, b) => (a.row ?? 0) - (b.row ?? 0)).map((t) => ({ options: [t], level: t.level || undefined }))
  const tiers = new Map<number, CoacTalent[]>()
  for (const t of track?.talents ?? []) tiers.set(t.choiceGroup ?? 0, [...(tiers.get(t.choiceGroup ?? 0) ?? []), t])
  for (const options of tiers.values()) spots.push({ options, level: options[0]?.level || undefined })
  return spots
}

/** How many talents the character has of each status. */
export function statusCounts(trees: CoacTalentTree[]): Record<string, number> {
  const counts: Record<string, number> = {}
  for (const t of trees.flatMap((tree) => tree.talents ?? [])) {
    if (!t.rank) continue
    const status = t.status ?? 'CoacTalentUnknown'
    counts[status] = (counts[status] ?? 0) + 1
  }
  return counts
}
