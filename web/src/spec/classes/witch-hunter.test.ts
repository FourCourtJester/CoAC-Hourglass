import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Witch Hunter', () => {
  it('sims the Witch Hunter specs on the generic player', () => {
    for (const [slug, specId] of [['boltslinger', 10], ['houndmaster', 11], ['inquisition', 12], ['black-knight', 97]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
