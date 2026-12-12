import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Knight of Xoroth', () => {
  it('sims the Knight of Xoroth specs on the generic player', () => {
    for (const [slug, specId] of [['war', 18], ['hellfire', 16], ['defiance', 17]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
