import { describe, expect, it } from 'vitest'
import { readShared, shareFileName, shareRotation } from './share.ts'

const rotation = { type: 'TypeAPL' as const, priorityList: [{ action: { castSpell: { spellId: { spellId: 1 } } } }] }

describe('shared rotations', () => {
  it('reads back what it writes', () => {
    expect(readShared(shareRotation('grovekeeper', 'Single Target', rotation), 'grovekeeper')).toEqual({ rotation, name: 'Single Target' })
  })

  it('names the file after the spec and rotation', () => {
    expect(shareFileName('grovekeeper', 'Single Target #2')).toBe('grovekeeper-single-target-2.json')
    expect(shareFileName('grovekeeper', '!!')).toBe('grovekeeper-rotation.json')
  })

  it('says why it can’t read something', () => {
    expect(readShared('nope', 'grovekeeper')).toHaveProperty('error', expect.stringContaining('isn’t JSON'))
    expect(readShared('{"a":1}', 'grovekeeper')).toHaveProperty('error', expect.stringContaining('isn’t a rotation'))
    expect(readShared(shareRotation('storm-caller', 'X', rotation), 'grovekeeper')).toEqual({ error: 'That rotation is for Storm Caller, not Grovekeeper.' })
    const broken = JSON.stringify({ hourglass: 'rotation', version: 1, spec: 'grovekeeper', name: 'X', rotation: { priorityList: [null] } })
    expect(readShared(broken, 'grovekeeper')).toHaveProperty('error', expect.stringContaining('can’t read'))
    const newer = JSON.stringify({ hourglass: 'rotation', version: 99, spec: 'grovekeeper', name: 'X', rotation })
    expect(readShared(newer, 'grovekeeper')).toHaveProperty('error', expect.stringContaining('newer'))
  })
})
