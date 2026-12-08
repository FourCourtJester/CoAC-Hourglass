import { useEffect, useState } from 'react'
import type { ActionID } from '../sim/types.ts'

/** Spell names and icons, by spell ID: tools/coac_webdata.py writes public/data/spells.json from Masterwork's data. */
export type SpellBook = Map<number, { name: string; icon: string }>

let loading: Promise<SpellBook> | undefined

export function loadSpells(): Promise<SpellBook> {
  return (loading ??= fetch(`${import.meta.env.BASE_URL}data/spells.json?v=${__BUILD_ID__}`)
    .then((r) => (r.ok ? r.json() : { spells: {} }))
    .then((data: { spells: Record<string, [string, string]> }) => {
      const book: SpellBook = new Map()
      for (const [id, [name, icon]] of Object.entries(data.spells)) book.set(Number(id), { name, icon })
      return book
    })
    .catch(() => new Map()))
}

/** The spell book, once it has loaded (empty until then). */
export function useSpells(): SpellBook {
  const [book, setBook] = useState<SpellBook>(() => new Map())
  useEffect(() => {
    let live = true
    void loadSpells().then((b) => live && setBook(b))
    return () => {
      live = false
    }
  }, [])
  return book
}

/** The sim's own actions, which aren't spells. */
const OTHER_NAMES: Record<string, string> = {
  OtherActionAttack: 'Melee',
  OtherActionShoot: 'Shoot',
  OtherActionManaGain: 'Mana gain',
  OtherActionRageGain: 'Rage from attacks',
  OtherActionManaRegen: 'Mana regeneration',
  OtherActionEnergyRegen: 'Energy regeneration',
  OtherActionRefund: 'Refund',
  OtherActionDamageTaken: 'Damage taken',
  OtherActionPotion: 'Potion',
  OtherActionWait: 'Wait',
}

/** What to call an action, and its icon. */
export function describeAction(id: ActionID, book: SpellBook): { name: string; icon?: string; key: string } {
  const tag = id.tag ? ` (${id.tag})` : ''
  if (id.spellId) {
    const spell = book.get(id.spellId)
    return { name: spell?.name || `Spell ${id.spellId}`, icon: spell?.icon || undefined, key: `s${id.spellId}:${id.tag ?? 0}` }
  }
  if (id.itemId) return { name: `Item ${id.itemId}${tag}`, key: `i${id.itemId}:${id.tag ?? 0}` }
  const other = id.otherId ?? 'OtherActionNone'
  if (other === 'OtherActionAttack') {
    const hand = id.tag === 2 ? 'Off-hand' : id.tag === 1 ? 'Main-hand' : 'Melee'
    return { name: `${hand} attack`, icon: 'inv_sword_01', key: `o${other}:${id.tag ?? 0}` }
  }
  return { name: (OTHER_NAMES[other] ?? other.replace(/^OtherAction/, '')) + tag, key: `o${other}:${id.tag ?? 0}` }
}

/** The sim's log with "{SpellID: 123}" and the like swapped for names. */
export function nameLogLine(line: string, book: SpellBook): string {
  return line.replace(/\{(SpellID|ItemID|OtherID): (\w+)(?:, Tag: (-?\d+))?\}/g, (_m, kind: string, value: string, tag?: string) => {
    const id: ActionID =
      kind === 'SpellID'
        ? { spellId: Number(value) }
        : kind === 'ItemID'
          ? { itemId: Number(value) }
          : { otherId: /^\d+$/.test(value) ? OTHER_BY_NUMBER[Number(value)] : value }
    if (tag) id.tag = Number(tag)
    return describeAction(id, book).name
  })
}

/** The OtherAction enum's numbers (proto/common.proto), as the log prints them. */
const OTHER_BY_NUMBER: Record<number, string> = {
  0: 'OtherActionNone',
  1: 'OtherActionWait',
  2: 'OtherActionManaRegen',
  3: 'OtherActionAttack',
  4: 'OtherActionShoot',
  5: 'OtherActionEnergyRegen',
  6: 'OtherActionFocusRegen',
  7: 'OtherActionPet',
  8: 'OtherActionRefund',
  9: 'OtherActionDamageTaken',
  10: 'OtherActionManaGain',
  11: 'OtherActionRageGain',
  17: 'OtherActionPotion',
}
