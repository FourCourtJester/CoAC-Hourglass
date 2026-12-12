import { startInStealth } from '../options.ts'
import type { SimSpec } from '../specs.ts'

const stealth = startInStealth('Elude', 'It lets you open with what needs Elude, with every stack of Masterful Archery.', true)

/**
 * The Ranger's specs, on the generic player with the Ranger's own code for Advantage, Elude, the
 * quivers, the damage over time and the War Falcons (sim/ranger).
 */
const specs: SimSpec[] = [
  {
    slug: 'archery',
    specId: 28,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [stealth],
    presets: [],
  },
  {
    slug: 'brigand',
    specId: 30,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [stealth],
    presets: [],
  },
  {
    slug: 'farstrider',
    specId: 29,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [stealth],
    presets: [],
  },
]

export default specs
