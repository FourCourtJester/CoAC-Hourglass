/** Reading a Masterwork share link, as the sim does (sim/coac/link.go): enough to name and check it. */

export interface LinkInfo {
  /** Masterwork's ID for the saved character in that browser, or "": it picks the exact character when the link goes back. */
  id: string
  /** The character's name, or "". */
  name: string
  /** Masterwork's spec ID, or 0 when the link has none. */
  specId: number
  /** The race, by name, or "". */
  race: string
  /** The player's note to tell versions of a character apart (Masterwork's description), or "". */
  note: string
  /** Whether the game's add-on made it (the character as played) rather than the planner. */
  fromAddon: boolean
  /** How many gear slots hold an item. */
  items: number
  /** How many talents it takes. */
  talents: number
}

/** The game's race IDs, for links that give the race by number. */
const RACES: Record<number, string> = {
  1: 'Human',
  2: 'Orc',
  3: 'Dwarf',
  4: 'Night Elf',
  5: 'Undead',
  6: 'Tauren',
  7: 'Gnome',
  8: 'Troll',
  9: 'Goblin',
  10: 'Blood Elf',
  11: 'Draenei',
}

/** The query of a link: what follows the ? of Masterwork's `#/?`, or the whole text when it's a bare query. */
function query(link: string): string {
  let text = link.trim()
  const hash = text.indexOf('#')
  if (hash >= 0) text = text.slice(hash + 1)
  const q = text.indexOf('?')
  return q >= 0 ? text.slice(q + 1) : text
}

/** A share link's character, or undefined when the text isn't one. */
export function readLink(link: string): LinkInfo | undefined {
  const params = new URLSearchParams(query(link))
  const specId = Number(params.get('s'))
  const gear = params.get('g') ?? ''
  const talents = params.get('t') ?? ''
  if (!params.has('s') && !gear && !talents) return undefined
  const r = (params.get('r') ?? '').trim()
  const id = (params.get('i') ?? '').trim()
  return {
    id: /^[A-Za-z0-9_-]{1,40}$/.test(id) ? id : '',
    name: (params.get('n') ?? '').trim().slice(0, 32),
    specId: Number.isInteger(specId) && specId > 0 ? specId : 0,
    race: /^\d+$/.test(r) ? (RACES[Number(r)] ?? '') : r,
    note: (params.get('d') ?? '').trim().slice(0, 80),
    fromAddon: params.get('src') === 'addon',
    items: gear.split('.').filter((slot) => /^\d+/.test(slot) && !slot.startsWith('0')).length,
    talents: talents.split('_').filter(Boolean).length,
  }
}
