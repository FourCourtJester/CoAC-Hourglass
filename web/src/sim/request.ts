import type { SimSpec } from '../spec/specs.ts'
import type { APLRotation, ComputeStatsRequest, Encounter, Player, RaidSimRequest } from './types.ts'

/** What the player sets for a run. */
export interface SimSettings {
  /** Seconds. */
  duration: number
  /** Up to this many seconds longer or shorter, at random, each iteration. */
  durationVariation: number
  iterations: number
  targetLevel: number
  /** The spec's own options (SpecOption.key to value). */
  options: Record<string, number | boolean>
}

export const TARGET_LEVELS = [60, 61, 62, 63] as const

export function defaultSettings(spec: SimSpec): SimSettings {
  return {
    duration: 180,
    durationVariation: 5,
    iterations: 1000,
    targetLevel: 63,
    options: Object.fromEntries(spec.options.map((o) => [o.key, o.default])),
  }
}

/** The target's stats, by the sim's Stat enum: a raid boss's attack power, armor and block value. */
function targetStats(): number[] {
  const stats = new Array<number>(41).fill(0)
  stats[11] = 805 // attack power
  stats[20] = 4641 // armor
  stats[24] = 76 // block value
  return stats
}

function encounter(settings: SimSettings): Encounter {
  return {
    duration: settings.duration,
    durationVariation: settings.durationVariation,
    executeProportion20: 0.2,
    executeProportion25: 0.25,
    executeProportion35: 0.35,
    targets: [
      {
        level: settings.targetLevel,
        mobType: 'MobTypeGiant',
        stats: targetStats(),
        minBaseDamage: 65000,
        swingSpeed: 1.5,
        parryHaste: true,
      },
    ],
  }
}

function player(spec: SimSpec, link: string, settings: SimSettings, rotation: APLRotation): Player {
  return {
    name: 'Player',
    class: spec.protoClass,
    [spec.specField]: { options: { ...settings.options } },
    coac: { link },
    rotation,
  }
}

/** Asks for the character's stats and what its rotation can name; the rotation doesn't matter here. */
export function statsRequest(spec: SimSpec, link: string, settings: SimSettings): ComputeStatsRequest {
  return {
    raid: { parties: [{ players: [player(spec, link, settings, { type: 'TypeAuto' })] }] },
    encounter: encounter(settings),
  }
}

/** A run of the sim. A rotation with no actions has the sim pick the spec's own. */
export function simRequest(spec: SimSpec, link: string, settings: SimSettings, rotation: APLRotation): RaidSimRequest {
  const own = (rotation.priorityList ?? []).some((item) => !item.hide)
  return {
    raid: { parties: [{ players: [player(spec, link, settings, own ? { ...rotation, type: 'TypeAPL' } : { type: 'TypeAuto' })] }] },
    encounter: encounter(settings),
    simOptions: {
      iterations: settings.iterations,
      randomSeed: String(Math.floor(Math.random() * 2 ** 31)),
      debugFirstIteration: true,
    },
  }
}
