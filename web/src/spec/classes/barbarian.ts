import type { SimSpec } from '../specs.ts'

/**
 * The Barbarian's specs, on the generic player with the Barbarian's own code for the weapon strikes, the
 * enrages, the Spears, the Tankard and the Honored Ancestor (sim/barbarian).
 */
const specs: SimSpec[] = [
  {
    slug: 'brutality',
    specId: 2,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'headhunting',
    specId: 1,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'ancestry',
    specId: 3,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
