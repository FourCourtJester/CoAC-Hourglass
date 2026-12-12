import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Tinker', () => {
  it('sims the Tinker specs on the generic player', () => {
    for (const [slug, specId] of [['demolition', 49], ['mechanics', 50], ['invention', 51]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
