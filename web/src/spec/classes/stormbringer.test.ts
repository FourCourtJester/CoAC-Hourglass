import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Stormbringer', () => {
  it("sims Maelstrom on the generic player, starting from the server's rotation", () => {
    const ms = simSpecBySlug.get('maelstrom')
    expect(ms).toMatchObject({ specId: 14, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    expect(ms?.presets).toEqual([])
  })

  it('sims Lightning and Wind on the generic player', () => {
    for (const [slug, specId] of [['lightning', 15], ['wind', 13]] as const) {
      expect(simSpecBySlug.get(slug)).toMatchObject({ specId, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    }
  })
})
