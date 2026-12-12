import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Bloodmage', () => {
  it('sims the Bloodmage specs on the generic player', () => {
    for (const [slug, specId] of [['sanguine', 26], ['accursed', 27], ['eternal', 99], ['fleshweaver', 25]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
