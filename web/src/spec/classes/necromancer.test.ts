import { describe, expect, it } from 'vitest'
import { simSpecBySlug } from '../specs.ts'

describe('Necromancer', () => {
  it("sims Rime on the generic player, starting from the server's rotation", () => {
    const rime = simSpecBySlug.get('rime')
    expect(rime).toMatchObject({ specId: 36, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    expect(rime?.presets).toEqual([])
  })

  it("sims Animation on the generic player, starting from the server's rotation", () => {
    const animation = simSpecBySlug.get('animation')
    expect(animation).toMatchObject({ specId: 35, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    expect(animation?.presets).toEqual([])
  })

  it("sims Death on the generic player, starting from the server's rotation", () => {
    const death = simSpecBySlug.get('death')
    expect(death).toMatchObject({ specId: 34, protoClass: 'ClassCoac', specField: 'coacGeneric', status: 'Alpha' })
    expect(death?.presets).toEqual([])
  })
})
