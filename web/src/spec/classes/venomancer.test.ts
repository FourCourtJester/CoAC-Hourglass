import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Venomancer', () => {
  it('sims the Venomancer specs on the generic player', () => {
    for (const [slug, specId] of [['rot', 54], ['stalking', 53], ['fortitude', 52], ['vizier', 101]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
