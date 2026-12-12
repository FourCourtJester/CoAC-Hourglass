import { startInStealth, startingRage } from '../options.ts'
import type { SimSpec } from '../specs.ts'

/**
 * Venomancer's specs, on the generic player with their own code for the Venoms, the forms and their creatures (sim/venomancer).
 */
const specs: SimSpec[] = [
  {
    slug: 'rot',
    specId: 54,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'stalking',
    specId: 53,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startInStealth('Skulk', 'Your first Venom Fang costs nothing and deals four times the damage.')],
    presets: [],
  },
  {
    slug: 'fortitude',
    specId: 52,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [startingRage],
    presets: [],
  },
  {
    slug: 'vizier',
    specId: 101,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
