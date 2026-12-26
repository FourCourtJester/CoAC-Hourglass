import { describe, expect, it } from 'vitest'
import { defaultSettings, simRequest } from '../sim/request.ts'
import { useWand } from './options.ts'
import { ALL_SPECS, simSpecBySlug } from './specs.ts'

/** The specs with a setting of that key, by slug. */
const having = (key: string) => ALL_SPECS.filter((s) => s.options.some((o) => o.key === key)).map((s) => s.slug).sort()

describe('spec settings', () => {
  it('offers starting rage only to the specs that use rage', () => {
    expect(having('startingRage')).toEqual(
      ['boltslinger', 'houndmaster', 'inquisition', 'black-knight', 'accursed', 'defiance', 'eternal', 'fleshweaver', 'fortitude', 'geomancy', 'grovekeeper', 'hellfire', 'mountain-king', 'sanguine', 'war', 'wildwalker'].sort(),
    )
  })

  it('offers stealth only to the specs that can begin a fight in it', () => {
    expect(having('startInStealth')).toEqual(
      ['archery', 'brigand', 'domination', 'engravement', 'farstrider', 'glyphic', 'harvest', 'riftblade', 'shadowhunting', 'soul', 'stalking'].sort(),
    )
  })

  it('sends a switch as a boolean, on by itself only for a Ranger', () => {
    const sent = (slug: string) => {
      const spec = simSpecBySlug.get(slug)!
      return (simRequest(spec, 'link', defaultSettings(spec), {}) as any).raid.parties[0].players[0].coacGeneric.options
    }
    expect(sent('archery')).toEqual({ startInStealth: true })
    expect(sent('soul')).toEqual({ startInStealth: false })
    expect(sent('war')).toEqual({ startingRage: 0 })
  })

  it('leaves the wand off, and to no spec of its own: the character has one or not', () => {
    expect(useWand.default).toBe(false)
    expect(having(useWand.key)).toEqual([])
  })
})
