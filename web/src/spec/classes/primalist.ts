import type { APLRotation } from '../../sim/types.ts'
import type { SimSpec } from '../specs.ts'
import grovekeeperDefault from '../grovekeeper/default.apl.json'

const asRotation = (json: unknown) => json as APLRotation

/** The Primalist's specs, on the sim's Primalist player (sim/primalist). */
const specs: SimSpec[] = [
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
]

export default specs
