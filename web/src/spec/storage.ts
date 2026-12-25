import { useEffect, useState } from 'react'
import { keepCharacter, keepSim, type SavedCharacter, type SavedSim } from './characters.ts'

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

const CHARACTERS = 'characters'

export function savedCharacters(): SavedCharacter[] {
  const list = read<SavedCharacter[]>(CHARACTERS, [])
  return Array.isArray(list) ? list.filter((c) => typeof c?.link === 'string') : []
}

function update(change: (list: SavedCharacter[]) => SavedCharacter[]): SavedCharacter[] {
  const list = change(savedCharacters())
  write(CHARACTERS, list)
  return list
}

/** Keeps a character just loaded. */
export const saveCharacter = (c: SavedCharacter) => update((list) => keepCharacter(list, c))

/** Keeps how a character's sim went, if the character is kept. */
export const saveSim = (link: string, sim: SavedSim) => update((list) => keepSim(list, link, sim))

export const forgetCharacters = (links: string[]) => update((list) => list.filter((c) => !links.includes(c.link)))
