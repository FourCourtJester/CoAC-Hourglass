import { describe, expect, it } from 'vitest'
import { describeAction, nameLogLine, type SpellBook } from './spells.ts'

const book: SpellBook = new Map([
  [680589, { name: 'Huntress Shot', icon: 'shot' }],
  [13897, { name: 'Fiery Weapon', icon: 'fire' }],
])

describe('spell names', () => {
  it("tells a Huntress Shot that a proc fires from the character's own", () => {
    expect(describeAction({ spellId: 680589 }, book).name).toBe('Huntress Shot')
    expect(describeAction({ spellId: 680589, tag: 1 }, book).name).toBe('Huntress Shot (proc)')
  })

  it('tells them apart in the combat log', () => {
    expect(nameLogLine('Casting {SpellID: 680589} (Cost = 1242.148)', book)).toBe('Casting Huntress Shot (Cost = 1242.148)')
    expect(nameLogLine('Casting {SpellID: 680589, Tag: 1} (Cost = 0.000)', book)).toBe('Casting Huntress Shot (proc) (Cost = 0.000)')
  })

  it("names the off hand's procs, and leaves other tags out", () => {
    expect(describeAction({ spellId: 13897, tag: 14 }, book).name).toBe('Fiery Weapon')
    expect(describeAction({ spellId: 13897, tag: 15 }, book).name).toBe('Fiery Weapon (off hand)')
  })
})
