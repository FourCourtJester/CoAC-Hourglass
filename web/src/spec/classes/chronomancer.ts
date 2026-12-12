import type { SimSpec } from '../specs.ts'

/**
 * The Chronomancer's specs, on the generic player with the Chronomancer's own code for its damage over
 * time, the wand attacks and the procs (sim/chronomancer).
 */
const specs: SimSpec[] = [
  {
    slug: 'infinite',
    specId: 32,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'artificer',
    specId: 33,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
  {
    slug: 'time',
    specId: 31,
    protoClass: 'ClassCoac',
    specField: 'coacGeneric',
    status: 'Alpha',
    options: [],
    presets: [],
  },
]

export default specs
