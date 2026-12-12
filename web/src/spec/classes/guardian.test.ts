import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Guardian', () => {
  it('sims the Guardian specs on the generic player', () => {
    for (const [slug, specId] of [['gladiator', 19], ['inspiration', 20], ['vanguard', 21]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
