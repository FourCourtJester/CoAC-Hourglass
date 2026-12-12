import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Chronomancer', () => {
  it('sims the Chronomancer specs on the generic player', () => {
    for (const [slug, specId] of [['infinite', 32], ['artificer', 33], ['time', 31]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
