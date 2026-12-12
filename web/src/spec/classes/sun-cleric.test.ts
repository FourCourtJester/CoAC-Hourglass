import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Sun Cleric', () => {
  it('sims the Sun Cleric specs on the generic player', () => {
    for (const [slug, specId] of [['piety', 46], ['valkyrie', 47], ['seraphim', 48], ['blessings', 98]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
