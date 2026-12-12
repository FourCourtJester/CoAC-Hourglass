import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Felsworn', () => {
  it('sims the Felsworn specs on the generic player', () => {
    for (const [slug, specId] of [['slayer', 8], ['infernal', 7], ['tyrant', 9]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
