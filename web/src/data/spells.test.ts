import { describe, expect, it } from 'vitest'
import type { CoacTalentTree } from '../sim/types.ts'
import { describeAction, nameLogLine, tipSpell, withReplaced, type SpellBook } from './spells.ts'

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

describe('withReplaced', () => {
  const WRATH = 572336
  const ARROW = 570241
  const hunter: SpellBook = new Map([
    [WRATH, { name: 'Malefic Wrath', icon: 'wrath' }],
    [ARROW, { name: 'Malefic Arrow', icon: 'arrow' }],
  ])
  const trees = (rank?: number): CoacTalentTree[] => [
    { name: 'Shadowhunting', kind: 'spec', talents: [{ id: 1, name: 'Malefic Arrow', spell: 707854, ...(rank && { rank }) }] },
  ]

  it('calls the button by what the talent makes of it', () => {
    const book = withReplaced(hunter, trees(1))
    expect(describeAction({ spellId: WRATH }, book)).toMatchObject({ name: 'Malefic Arrow', icon: 'arrow' })
    expect(tipSpell({ spellId: WRATH }, book)).toBe(ARROW)
    expect(nameLogLine('Casting {SpellID: 572336}', book)).toBe('Casting Malefic Arrow')
  })

  it("leaves it alone without the talent, and doesn't change the shared book", () => {
    expect(describeAction({ spellId: WRATH }, withReplaced(hunter, trees())).name).toBe('Malefic Wrath')
    expect(tipSpell({ spellId: WRATH }, hunter)).toBe(WRATH)
    expect(hunter.get(WRATH)?.name).toBe('Malefic Wrath')
  })
})
