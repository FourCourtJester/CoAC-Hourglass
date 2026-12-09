import { CLASSES } from '../data/classes.ts'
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
   * doesn't fight with it yet, so the page builds and shares rotations only.
   */
  status: 'Alpha' | 'Beta' | 'Launched' | 'Rotations'
  options: SpecOption[]
  /** Rotations to start from. A Rotations spec has none here: it starts from the server's, which the character brings. */
  presets: RotationPreset[]
  /** A character to try it with, a Masterwork share link. */
  sample?: { name: string; link: string }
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
    sample: {
      name: 'Primal Ekawa',
      link: 'https://fourcourtjester.github.io/CoAC-Masterwork/#/?n=Primal%20Ekawa&c=WILDWALKER&r=Human&s=58&g=102353-1367.1414556.1559476.249639.311926*928.1567746*927.100195*927.100284.249699.260442*1887.298385.1544935.1388591.127391.1388800*1900.248442*2563.241662&t=4060-1_6234-1_6235-1_6238-1_6240-1_6242-1_6243-1_6246-1_6260-1_6262-1_6289-1_6298-2_6305-1_6445-1_6509-2_6590-2_6654-1_7105-1_7107-1_7108-1_7322-1_7323-1_7326-1_7327-1_7334-1_7335-1_7796-1_7843-2_7844-2_9193-1_9687-1_9733-1_11134-1_11184-1_12208-1_12567-1_29230-1_29233-1_29252-1_29350-1_29383-1_30254-1_30346-2_30628-2_30633-1_30785-1_30966-1_30967-1_31209-1&src=addon',
    },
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
