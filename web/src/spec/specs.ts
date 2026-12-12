import blankTalents from '../data/blankTalents.json'
import { CLASSES, classBySpecId, specById } from '../data/classes.ts'
import { MASTERWORK_URL } from '../data/links.ts'
import type { APLRotation } from '../sim/types.ts'
import type { SpecOption } from './options.ts'
import { slugOf } from './slug.ts'

/** A rotation to start from. */
export interface RotationPreset {
  id: string
  name: string
  description: string
  rotation: APLRotation
}

/** A spec's page on the site. */
export interface SimSpec {
  /** Its address: #/<slug>. */
  slug: string
  /** Masterwork's spec ID (a share link's s=). */
  specId: number
  /** The sim's Class enum name. */
  protoClass: string
  /** The field of the sim's Player message that holds the spec, and so says which it is. */
  specField: string
  /**
   * How far along it is. "Rotations": the sim loads the character (stats, talents, spells) but
   * doesn't fight with it yet, so the page builds and shares rotations only. A spec that sims stays
   * Alpha until players have checked it against what they see in game.
   */
  status: 'Alpha' | 'Beta' | 'Launched' | 'Rotations'
  options: SpecOption[]
  /** Rotations to start from. A Rotations spec has none here: it starts from the server's, which the character brings. */
  presets: RotationPreset[]
}

/**
 * The specs Hourglass sims, one file per class in ./classes: each exports its class's specs as its
 * default. They're listed in the order of CLASSES, by class and then by spec.
 */
const order = new Map(CLASSES.flatMap((c) => c.specs).map((s, i) => [s.id, i]))
const byClass = import.meta.glob<SimSpec[]>(['./classes/*.ts', '!./classes/*.test.ts'], { eager: true, import: 'default' })
export const SIM_SPECS: SimSpec[] = Object.values(byClass)
  .flat()
  .sort((a, b) => (order.get(a.specId) ?? Infinity) - (order.get(b.specId) ?? Infinity))

/** Whether the sim fights with the spec, or only loads it to build rotations. */
export const simulates = (spec: SimSpec) => spec.status !== 'Rotations'

/** The badge's text. */
export const statusLabel = (spec: SimSpec) => (spec.status === 'Rotations' ? 'Rotations only' : spec.status)

const simmed = new Set(SIM_SPECS.map((s) => s.specId))

/**
 * Every other spec: the sim's generic CoAC agent loads its character (stats, talents and spells) so
 * players can build and share its rotation before Hourglass sims it.
 */
export const ROTATION_SPECS: SimSpec[] = CLASSES.flatMap((c) => c.specs)
  .filter((s) => !simmed.has(s.id))
  .map((s) => ({
    slug: slugOf(s.name),
    specId: s.id,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Rotations',
    options: [],
    presets: [],
  }))

/** Every spec with a page. */
export const ALL_SPECS = [...SIM_SPECS, ...ROTATION_SPECS]

export const simSpecBySlug = new Map(ALL_SPECS.map((s) => [s.slug, s]))
export const simSpecById = new Map(ALL_SPECS.map((s) => [s.specId, s]))

/**
 * A blank character of the spec, to try the page without one of your own: level 60, Human, no gear
 * and every talent of its trees at top rank (the first of each choice), so the whole rotation can be
 * tried, as a Masterwork link. It has more talents than a character can buy. `name` is
 * "Default <Spec>"; `planner` opens the spec in Masterwork, unnamed and without talents, to build from.
 */
export function blankCharacter(spec: SimSpec): { name: string; link: string; planner: string } {
  const name = `Default ${specById.get(spec.specId)?.name ?? 'character'}`
  const query = `c=${classBySpecId.get(spec.specId)?.id ?? ''}&r=1&s=${spec.specId}`
  const talents = (blankTalents as Record<string, string>)[spec.specId] ?? ''
  return {
    name,
    link: `${MASTERWORK_URL}#/?n=${encodeURIComponent(name)}&${query}${talents && `&t=${talents}`}`,
    planner: `${MASTERWORK_URL}#/?${query}`,
  }
}
/** Whether a link is the spec's blank character. */
export const isBlank = (spec: SimSpec, link: string) => link === blankCharacter(spec).link
