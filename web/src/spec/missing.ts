import type { CoacLoadoutEntry, CoacMissingGear, PlayerStats } from '../sim/types.ts'

const SLOTS: Record<string, string> = {
  head: 'Head',
  neck: 'Neck',
  shoulder: 'Shoulders',
  back: 'Back',
  chest: 'Chest',
  wrist: 'Wrists',
  hands: 'Hands',
  waist: 'Waist',
  legs: 'Legs',
  feet: 'Feet',
  finger1: 'Ring 1',
  finger2: 'Ring 2',
  trinket1: 'Trinket 1',
  trinket2: 'Trinket 2',
  mainHand: 'Main hand',
  offHand: 'Off hand',
  ranged: 'Ranged',
  flask: 'Flask',
  battle: 'Battle elixir',
  guardian: 'Guardian elixir',
  food: 'Food',
}

const isMissing = (e: CoacLoadoutEntry | CoacMissingGear): e is CoacMissingGear => e.kind === 'missing'

/** What the link switches on that the sim has in its data. */
export function loadoutOf(stats: PlayerStats): CoacLoadoutEntry[] {
  return (stats.coacLoadout ?? []).filter((e): e is CoacLoadoutEntry => !isMissing(e))
}

/** What the link names that the sim doesn't have, so it doesn't count: each piece's slot, name and why. */
export function missingOf(stats: PlayerStats): { slot: string; name: string; note: string }[] {
  return (stats.coacLoadout ?? []).filter(isMissing).map((e) => ({ slot: SLOTS[e.slot] ?? e.slot, name: e.name, note: e.note }))
}
