import { startInStealth } from '../options.ts'
import type { SimSpec } from '../specs.ts'

const stealth = startInStealth('Underwalk', 'It lets you open with Sinister Litany and Spectre Stride, and gives From the Shadows’ crit chance as it ends.')

/**
 * The Reaper's specs, on the generic player (sim/reaper).
 */
const specs: SimSpec[] = [
  {
    slug: 'harvest',
    specId: 56,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [stealth],
    presets: [],
  },
  {
    slug: 'soul',
    specId: 55,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [stealth],
    presets: [],
  },
  {
    slug: 'domination',
    specId: 57,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [stealth],
    presets: [],
  },
]

export default specs
