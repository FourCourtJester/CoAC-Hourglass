import type { APLRotation } from '../../sim/types.ts'
import { readRotation } from './model.ts'

/**
 * A rotation as players pass it to each other: a JSON file or pasted text. Only the rotation
 * travels; the character, gear and talents come from Masterwork.
 */
export interface SharedRotation {
  hourglass: 'rotation'
  version: number
  /** The spec's slug, as in the site's address (#/grovekeeper). */
  spec: string
  name: string
  rotation: APLRotation
}

/** The format this site writes. A file from a newer site may use things this one can't read. */
export const SHARE_VERSION = 1

export function shareRotation(spec: string, name: string, rotation: APLRotation): string {
  const shared: SharedRotation = { hourglass: 'rotation', version: SHARE_VERSION, spec, name, rotation }
  return JSON.stringify(shared, null, 2)
}

/** A file name for the rotation: grovekeeper-single-target.json. */
export function shareFileName(spec: string, name: string): string {
  const slug = name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '')
  return `${spec}-${slug || 'rotation'}.json`
}

export type ReadShared = { rotation: APLRotation; name: string } | { error: string }

/** Reads a shared rotation for the given spec, or says in a line why it can't. */
export function readShared(text: string, spec: string): ReadShared {
  let data: unknown
  try {
    data = JSON.parse(text)
  } catch {
    return { error: 'That isn’t a rotation: it isn’t JSON. Paste the whole of what was exported.' }
  }
  if (!data || typeof data !== 'object') return { error: 'That isn’t a rotation exported from Hourglass.' }
  const d = data as Partial<SharedRotation>
  if (d.hourglass !== 'rotation' || !d.rotation || typeof d.rotation !== 'object') return { error: 'That isn’t a rotation exported from Hourglass.' }
  if (typeof d.version !== 'number' || d.version > SHARE_VERSION) return { error: 'That rotation is from a newer Hourglass. Reload the page to update, then try again.' }
  if (d.spec !== spec) return { error: `That rotation is for ${typeof d.spec === 'string' ? titleCase(d.spec) : 'another spec'}, not ${titleCase(spec)}.` }
  if (!Array.isArray(d.rotation.priorityList)) return { error: 'That rotation has no list of actions.' }
  try {
    // What the editor does with it next: a list it can't read is turned away here, before it's saved.
    readRotation(d.rotation)
  } catch {
    return { error: 'That rotation has an action Hourglass can’t read. Ask for a fresh export of it.' }
  }
  const name = typeof d.name === 'string' && d.name.trim() ? d.name.trim().slice(0, 40) : 'Imported rotation'
  return { rotation: { ...d.rotation, type: 'TypeAPL' }, name }
}

const titleCase = (slug: string) => slug.replace(/(^|-)(\w)/g, (_, dash: string, c: string) => (dash ? ' ' : '') + c.toUpperCase())
