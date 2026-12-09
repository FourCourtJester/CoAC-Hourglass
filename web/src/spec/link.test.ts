import { describe, expect, it } from 'vitest'
import { readLink } from './link.ts'
import { SIM_SPECS } from './specs.ts'

describe('readLink', () => {
  it('reads the sample character', () => {
    const info = readLink(SIM_SPECS[0]!.sample!.link)!
    expect(info).toMatchObject({ name: 'Primal Ekawa', specId: 58, race: 'Human', fromAddon: true })
    expect(info.items).toBeGreaterThan(10)
    expect(info.talents).toBeGreaterThan(40)
  })

  it('reads a bare query and a numbered race', () => {
    expect(readLink('c=31&s=58&r=11&t=6298-2')).toMatchObject({ name: '', specId: 58, race: 'Draenei', fromAddon: false, talents: 1 })
  })

  it("rejects text that isn't a link", () => {
    expect(readLink('hello')).toBeUndefined()
    expect(readLink('https://example.com/')).toBeUndefined()
  })
})
