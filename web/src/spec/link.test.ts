import { describe, expect, it } from 'vitest'
import { readLink } from './link.ts'
import { blankCharacter, isBlank, simSpecBySlug } from './specs.ts'

describe('readLink', () => {
  it("reads a spec's blank character", () => {
    const spec = simSpecBySlug.get('grovekeeper')!
    const blank = blankCharacter(spec)
    expect(readLink(blank.link)).toMatchObject({ name: 'Default Grovekeeper', specId: 58, race: 'Human', fromAddon: false, items: 0 })
    expect(readLink(blank.link)?.talents).toBeGreaterThan(30)
    expect(readLink(blank.planner)).toMatchObject({ name: '', specId: 58, items: 0, talents: 0 })
    expect(blank.link).toContain('c=31&r=1&s=58')
    expect(isBlank(spec, blank.link)).toBe(true)
    expect(isBlank(spec, blank.planner)).toBe(false)
  })

  it('reads a bare query and a numbered race', () => {
    expect(readLink('c=31&s=58&r=11&t=6298-2')).toMatchObject({ name: '', specId: 58, race: 'Draenei', fromAddon: false, talents: 1 })
  })

  it("reads the player's note", () => {
    expect(readLink('c=31&s=58&r=1&d=ZG%20set')).toMatchObject({ note: 'ZG set' })
    expect(readLink('c=31&s=58&r=1')).toMatchObject({ note: '' })
  })

  it("reads Masterwork's character ID", () => {
    expect(readLink('i=c_mx81k2-ab9&n=Ekawa&c=31&s=58')).toMatchObject({ id: 'c_mx81k2-ab9', name: 'Ekawa' })
    expect(readLink('i=not%20an%20id&c=31&s=58')).toMatchObject({ id: '' })
    expect(readLink(`i=${'a'.repeat(41)}&c=31&s=58`)).toMatchObject({ id: '' })
    expect(readLink('c=31&s=58')).toMatchObject({ id: '' })
  })

  it("rejects text that isn't a link", () => {
    expect(readLink('hello')).toBeUndefined()
    expect(readLink('https://example.com/')).toBeUndefined()
  })
})
