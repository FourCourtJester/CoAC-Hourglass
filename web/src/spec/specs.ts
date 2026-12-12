import { CLASSES, classBySpecId, specById } from '../data/classes.ts'
import { MASTERWORK_URL } from '../data/links.ts'
import type { APLRotation } from '../sim/types.ts'
import grovekeeperDefault from './grovekeeper/default.apl.json'
import { slugOf } from './slug.ts'

/** A number the player sets for their spec, sent in the spec's options. */
export interface SpecOption {
  key: string
  label: string
  /** What it does: the (?) beside it. */
  help: string
  min: number
  max: number
  step: number
  default: number
  unit?: string
}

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

const asRotation = (json: unknown) => json as APLRotation

export const SIM_SPECS: SimSpec[] = [
  {
    slug: 'grovekeeper',
    specId: 58,
    protoClass: 'ClassPrimalist',
    specField: 'grovekeeper',
    status: 'Alpha',
    options: [
      {
        key: 'startingRage',
        label: 'Starting rage',
        help: 'Starting rage\nThe rage you have when the fight starts, from 0 to 100.',
        min: 0,
        max: 100,
        step: 1,
        default: 0,
      },
      {
        key: 'effectiveHealing',
        label: 'Effective healing',
        help: "Effective healing\nThe share of your heals (Hammer of Life's, Seismic Wave's) that land on someone missing health. It turns on Battleweaver, Infusion of Neptulon, Vitality Surge and Infused With Power. Leave it at 0 on a dummy, where nobody needs healing.",
        min: 0,
        max: 100,
        step: 5,
        default: 0,
        unit: '%',
      },
    ],
    presets: [
      {
        id: 'server',
        name: 'Default',
        description: "The server's own priority list for Grovekeeper, with every spell you'd press yourself, cooldowns included.",
        rotation: asRotation(grovekeeperDefault),
      },
    ],
  },
  {
    slug: 'wildwalker',
    specId: 59,
    protoClass: 'ClassPrimalist',
    specField: 'wildwalker',
    status: 'Alpha',
    options: [
      {
        key: 'startingRage',
        label: 'Starting rage',
        help: 'Starting rage\nThe rage you have when the fight starts, from 0 to 100.',
        min: 0,
        max: 100,
        step: 1,
        default: 0,
      },
    ],
    presets: [],
  },
  {
    // Stormbringer's Maelstrom, on the sim's generic CoAC player with its own code for Stormflow,
    // Conductive and the cooldowns (sim/stormbringer).
    slug: 'maelstrom',
    specId: 14,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    // The Starcaller's specs, on the generic player with the Starcaller's own code for Scattered Stars,
    // the Aspects, the weapon strikes and the procs (sim/starcaller).
    slug: 'sentinel',
    specId: 44,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'warden',
    specId: 45,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'moon-guard',
    specId: 100,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'moon-priest',
    specId: 43,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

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
 * and no talents, as a Masterwork link. `name` is "Default <Spec>"; `planner` opens the same
 * character in Masterwork, unnamed, to build from.
 */
export function blankCharacter(spec: SimSpec): { name: string; link: string; planner: string } {
  const name = `Default ${specById.get(spec.specId)?.name ?? 'character'}`
  const query = `c=${classBySpecId.get(spec.specId)?.id ?? ''}&r=1&s=${spec.specId}`
  return { name, link: `${MASTERWORK_URL}#/?n=${encodeURIComponent(name)}&${query}`, planner: `${MASTERWORK_URL}#/?${query}` }
}

/** Whether a link is the spec's blank character. */
export const isBlank = (spec: SimSpec, link: string) => link === blankCharacter(spec).link
