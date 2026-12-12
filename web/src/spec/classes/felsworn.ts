import type { SimSpec } from '../specs.ts'

/**
 * The Felsworn's specs, on the generic player with the Felsworn's own code for Felfury and Inner Demon (sim/felsworn).
 */
const specs: SimSpec[] = [
  {
    slug: 'slayer',
    specId: 8,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'infernal',
    specId: 7,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'tyrant',
    specId: 9,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
