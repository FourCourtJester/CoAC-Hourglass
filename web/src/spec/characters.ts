/** The characters kept in this browser: each load is an attempt, and Masterwork's character ID gathers the attempts. */

/** How an attempt's last sim went, and what it was run with. */
export interface SavedSim {
  dps: number
  /** When it ran (ms since 1970). */
  at: number
  /** The fight's length in seconds. */
  duration: number
  iterations: number
  targetLevel: number
  /** The rotation's name. */
  rotation: string
  /** The dataVersion of the game data it ran on. */
  data: string
}

/** A character loaded before, to load again in one click. */
export interface SavedCharacter {
  /** The share link, as it came: it goes back to Masterwork unchanged, i= (the character's ID there) and all. */
  link: string
  /** Masterwork's ID for the character (i=), when the link has one. */
  id?: string
  name: string
  specId: number
  race: string
  /** The player's note: Masterwork's description, from the link. */
  note?: string
  fromAddon: boolean
  /** When it was first loaded (ms since 1970); missing on those kept before Hourglass recorded it. */
  addedAt?: number
  /** When it was last loaded. */
  usedAt: number
  sim?: SavedSim
}

/** How many attempts to keep, most recently used first. Masterwork shares this browser's storage, so there is a limit. */
export const KEEP = 200

const addedAt = (c: SavedCharacter) => c.addedAt ?? c.usedAt

function params(link: string): URLSearchParams {
  return new URLSearchParams(link.slice(link.lastIndexOf('?') + 1))
}

/** What the sim reads from a link. Links that differ only in the rest (note, weights, data version) are the same build. */
function buildKey(c: SavedCharacter): string {
  const p = params(c.link)
  return JSON.stringify([c.id || c.name, ...['c', 'r', 's', 'g', 't', 'k', 'x'].map((key) => p.get(key) ?? '')])
}

/** Puts a loaded character first. The same build loaded again stays one attempt, with its first date and its last sim. */
export function keepCharacter(list: SavedCharacter[], c: SavedCharacter): SavedCharacter[] {
  const key = buildKey(c)
  const same = list.filter((old) => old.link === c.link || buildKey(old) === key)
  const sim = same.map((old) => old.sim).reduce((a, b) => (a && b ? (a.at >= b.at ? a : b) : (a ?? b)), c.sim)
  const kept: SavedCharacter = { ...c, addedAt: Math.min(c.usedAt, ...same.map(addedAt)), ...(sim && { sim }) }
  return [kept, ...list.filter((old) => !same.includes(old))].slice(0, KEEP)
}

export function keepSim(list: SavedCharacter[], link: string, sim: SavedSim): SavedCharacter[] {
  return list.map((c) => (c.link === link ? { ...c, sim } : c))
}

export type SortBy = 'used' | 'dps' | 'name'

export interface Attempt {
  character: SavedCharacter
  /** 1 for the character's first, by when each was first loaded. */
  number: number
  /** What it changed from the attempt before it, such as "Head, 2 talents"; undefined for the first. */
  changes?: string
}

/** A character and every attempt at it. */
export interface CharacterGroup {
  key: string
  /** The one used last: the group goes by its name and spec. */
  latest: SavedCharacter
  attempts: Attempt[]
  /** The attempt with the highest DPS, once one has been simmed. */
  best?: SavedCharacter
}

const identity = (c: SavedCharacter) => JSON.stringify([c.name.toLowerCase(), c.specId, c.race])

/**
 * Gathers attempts by Masterwork's character ID. An attempt without one (from the add-on, or kept
 * before links carried IDs) goes with the character of the same name, spec and race if there is
 * exactly one, and otherwise with the others of that name, spec and race.
 */
export function groupCharacters(list: SavedCharacter[], sort: SortBy): CharacterGroup[] {
  const idsByIdentity = new Map<string, Set<string>>()
  for (const c of list) {
    if (!c.id) continue
    const ids = idsByIdentity.get(identity(c)) ?? new Set()
    idsByIdentity.set(identity(c), ids.add(c.id))
  }
  const byKey = new Map<string, SavedCharacter[]>()
  for (const c of list) {
    const ids = [...(idsByIdentity.get(identity(c)) ?? [])]
    const id = c.id || (ids.length === 1 ? ids[0] : undefined)
    const key = id ? `id:${id}` : `name:${identity(c)}`
    byKey.set(key, [...(byKey.get(key) ?? []), c])
  }
  const groups = [...byKey].map(([key, members]): CharacterGroup => {
    const oldestFirst = [...members].sort((a, b) => addedAt(a) - addedAt(b))
    const attempts = oldestFirst.map((character, i): Attempt => {
      const before = oldestFirst[i - 1]
      return { character, number: i + 1, ...(before && { changes: changesBetween(before.link, character.link) }) }
    })
    const simmed = members.filter((c) => c.sim).sort((a, b) => dps(b) - dps(a))
    return {
      key,
      latest: members.reduce((a, b) => (b.usedAt > a.usedAt ? b : a)),
      attempts: attempts.sort((a, b) => compare(a.character, b.character, sort)),
      ...(simmed[0] && { best: simmed[0] }),
    }
  })
  return groups.sort((a, b) =>
    sort === 'dps' ? dps(b.best) - dps(a.best) || b.latest.usedAt - a.latest.usedAt : compare(a.latest, b.latest, sort),
  )
}

const dps = (c?: SavedCharacter) => c?.sim?.dps ?? -1

/** By name, attempts at one character go by their notes, those without one last. */
function compare(a: SavedCharacter, b: SavedCharacter, sort: SortBy): number {
  const recent = b.usedAt - a.usedAt
  if (sort === 'dps') return dps(b) - dps(a) || recent
  if (sort === 'name')
    return a.name.localeCompare(b.name) || Number(!a.note) - Number(!b.note) || (a.note ?? '').localeCompare(b.note ?? '') || recent
  return recent
}

/** A link's gear slots (g=), in its order. */
const SLOTS = [
  'Head',
  'Neck',
  'Shoulders',
  'Back',
  'Chest',
  'Wrists',
  'Hands',
  'Waist',
  'Legs',
  'Feet',
  'Ring 1',
  'Ring 2',
  'Trinket 1',
  'Trinket 2',
  'Main hand',
  'Off hand',
  'Ranged',
]

/** What differs between two links' builds, in a few words. */
export function changesBetween(before: string, after: string): string {
  const [a, b] = [params(before), params(after)]
  const out: string[] = []
  if (a.get('s') !== b.get('s')) out.push('Spec')
  if (a.get('r') !== b.get('r')) out.push('Race')

  const gear = (p: URLSearchParams) => (p.get('g') ?? '').replaceAll(' ', '+').split('.')
  const [gearA, gearB] = [gear(a), gear(b)]
  const slots = SLOTS.filter((_, i) => (gearA[i] ?? '') !== (gearB[i] ?? ''))
  out.push(...(slots.length > 4 ? [`${slots.length} gear slots`] : slots))

  // Keys ending in s are class buffs; b and d (conditionals, debuffs) don't reach the sim.
  const entries = (p: URLSearchParams) => new Map((p.get('t') ?? '').split('_').filter(Boolean).map((e) => e.split('-') as [string, string]))
  const [talentsA, talentsB] = [entries(a), entries(b)]
  const changed = [...new Set([...talentsA.keys(), ...talentsB.keys()])].filter((key) => talentsA.get(key) !== talentsB.get(key))
  const talents = changed.filter((key) => /^\d+$/.test(key)).length
  if (talents) out.push(talents === 1 ? '1 talent' : `${talents} talents`)
  if (changed.some((key) => key.endsWith('s'))) out.push('Class buffs')
  if ((a.get('k') ?? '') !== (b.get('k') ?? '')) out.push('Consumables')
  return out.join(', ') || 'Nothing the sim uses'
}
