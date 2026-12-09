import { useEffect, useState } from 'react'

/** What Hourglass keeps in this browser, under these keys. */
const PREFIX = 'hourglass.'

function read<T>(key: string, fallback: T): T {
  try {
    const text = localStorage.getItem(PREFIX + key)
    return text ? (JSON.parse(text) as T) : fallback
  } catch {
    return fallback
  }
}

function write(key: string, value: unknown) {
  try {
    localStorage.setItem(PREFIX + key, JSON.stringify(value))
  } catch {
    // Storage is full or turned off: the page still works, it just won't remember.
  }
}

/** A value kept in this browser across visits; `fallback` until one is kept. */
export function useStored<T>(key: string, fallback: () => T): [T, (value: T | ((old: T) => T)) => void] {
  const [value, setValue] = useState<T>(() => read(key, fallback()))
  useEffect(() => write(key, value), [key, value])
  return [value, setValue]
}

/** A character loaded before, to load again in one click. */
export interface SavedCharacter {
  link: string
  name: string
  specId: number
  race: string
  /** The player's note, from the link or written here. */
  note?: string
  fromAddon: boolean
  /** When it was last loaded (ms since 1970). */
  usedAt: number
}

const CHARACTERS = 'characters'
/** How many characters to keep, most recently used first. */
const KEEP = 12

export function savedCharacters(): SavedCharacter[] {
  const list = read<SavedCharacter[]>(CHARACTERS, [])
  return Array.isArray(list) ? list.filter((c) => typeof c?.link === 'string') : []
}

/** Keeps a character, first in the list; loading the same link again moves it up, keeping a note written here. */
export function saveCharacter(c: SavedCharacter): SavedCharacter[] {
  const old = savedCharacters()
  const note = c.note || old.find((o) => o.link === c.link)?.note
  const list = [{ ...c, ...(note && { note }) }, ...old.filter((o) => o.link !== c.link)].slice(0, KEEP)
  write(CHARACTERS, list)
  return list
}

/** Sets a character's note; an empty one removes it. */
export function setCharacterNote(link: string, note: string): SavedCharacter[] {
  const list = savedCharacters().map((c) => {
    if (c.link !== link) return c
    const { note: _old, ...rest } = c
    return note.trim() ? { ...rest, note: note.trim().slice(0, 80) } : rest
  })
  write(CHARACTERS, list)
  return list
}

export function forgetCharacter(link: string): SavedCharacter[] {
  const list = savedCharacters().filter((old) => old.link !== link)
  write(CHARACTERS, list)
  return list
}
