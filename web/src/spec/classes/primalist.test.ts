import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Primalist', () => {
  it("sims Wildwalker as a Primalist, starting from the server's rotation", () => {
    const ww = simSpecBySlug.get('wildwalker')
    expect(ww).toMatchObject({ specId: 59, protoClass: 'ClassPrimalist', specField: 'wildwalker', status: 'Alpha' })
    expect(ww?.presets).toEqual([])
  })

  it("sims Mountain King and Geomancy as a Primalist, each with its own settings", () => {
    for (const [slug, specId, specField] of [['mountain-king', 60, 'mountainKing'], ['geomancy', 95, 'geomancy']] as const) {
      const spec = simSpecBySlug.get(slug)
      expect(spec).toMatchObject({ specId, protoClass: 'ClassPrimalist', specField, status: 'Alpha' })
      expect(spec?.options.map((o) => o.key)).toEqual(['startingRage'])
    }
  })
})
