import { describe, expect, it } from 'vitest'
import { readRotation, rotationSpellName, writeRotation, type Row } from './model.ts'
import type { Pickable } from './SpellPicker.tsx'
import { spellOfRow, turnedSpells, withSpell } from './turned.ts'

const HEX = 504608
const GLAIVE = 501134
const GLAIVE_UP = 504588
const KISS = 504705

const book: Record<number, string> = { [HEX]: 'Hex of Malice', [GLAIVE]: 'Umbral Glaive (Damage)', [GLAIVE_UP]: 'Umbral Glaive', 562719: 'Spirit Glaive' }
const byId = (id: number): Pickable => ({ id, name: book[id] ?? `Spell ${id}` })
const auras = [byId(GLAIVE_UP)]
const plain = [byId(HEX), byId(562719)]
const spells = [...plain, ...turnedSpells(plain, auras, byId)]
const row = (spellId: number, clauses: Row['clauses'] = []): Row => ({ key: 'a', enabled: true, action: { kind: 'cast', id: { spellId } }, clauses })
const notTicking = { kind: 'dotActive', id: HEX, negate: true } as const

describe('spells a button turns into', () => {
  it('are offered to a character with the button and the buff', () => {
    expect(turnedSpells(plain, auras, byId)).toEqual([{ id: GLAIVE, name: 'Umbral Glaive', note: 'on Hex of Malice' }])
    expect(turnedSpells(plain, [], byId)).toEqual([])
    expect(turnedSpells([byId(562719)], auras, byId)).toEqual([])
  })

  it('are written as the button, while the buff is up', () => {
    const picked = withSpell(row(562719, [notTicking]), GLAIVE, auras)
    expect(picked.action).toEqual({ kind: 'cast', id: { spellId: HEX } })
    expect(picked.clauses).toEqual([{ kind: 'auraActive', id: GLAIVE_UP, negate: false }, notTicking])
    const written = writeRotation([picked])
    expect(spellOfRow(readRotation(written)[0]!, spells)).toBe(GLAIVE)
  })


  it('keeps the cast alias separate from its target timer and normal Hex maintenance', () => {
    const picked = withSpell(row(HEX, [{ kind: 'dotTime', id: GLAIVE, op: 'OpLt', value: 1 }]), GLAIVE, auras)
    const maintenance = row(HEX, [notTicking, { kind: 'auraActive', id: GLAIVE_UP, negate: true }])
    const written = writeRotation([picked, maintenance])
    const read = readRotation(written)
    expect(spellOfRow(read[0]!, spells)).toBe(GLAIVE)
    expect(spellOfRow(read[1]!, spells)).toBe(HEX)
    expect(writeRotation(read)).toEqual(written)
    expect(spells.find((s) => s.id === GLAIVE)?.name).toBe('Umbral Glaive')
    expect(rotationSpellName(GLAIVE, byId(GLAIVE).name)).toBe('Umbral Glaive (target DoT)')
    expect(rotationSpellName(GLAIVE_UP, byId(GLAIVE_UP).name)).toBe('Umbral Glaive (ready proc)')
    expect(turnedSpells(plain, [], byId)).toEqual([])
  })

  it('can wait for stacks', () => {
    expect(withSpell(row(1), KISS, []).clauses).toEqual([{ kind: 'auraStacks', id: 807244, op: 'OpGe', value: 2 }])
  })

  it('take their condition with them', () => {
    const picked = withSpell(row(562719, [notTicking]), GLAIVE, auras)
    expect(withSpell(picked, 562719, auras)).toEqual(row(562719, [notTicking]))
    expect(withSpell(picked, HEX, auras)).toEqual(row(HEX, [notTicking]))
    expect(withSpell(picked, GLAIVE, auras)).toEqual(picked)
  })

  it('leave a row that only casts the button as it is', () => {
    expect(spellOfRow(row(HEX, [notTicking]), spells)).toBe(HEX)
    expect(spellOfRow(row(HEX, [{ kind: 'auraActive', id: GLAIVE_UP, negate: true }]), spells)).toBe(HEX)
  })
})
