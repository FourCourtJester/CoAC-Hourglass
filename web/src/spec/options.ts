/** What every setting of a spec has. */
interface OptionBase {
  /** The field of the spec's options message in the sim's proto. */
  key: string
  label: string
  /** What it does: the (?) beside it. */
  help: string
}

/** A number the player sets for their spec, sent in the spec's options. */
export interface NumberOption extends OptionBase {
  kind?: 'number'
  min: number
  max: number
  step: number
  default: number
  unit?: string
}

/** Something the player switches on or off for their spec, sent in the spec's options. */
export interface ToggleOption extends OptionBase {
  kind: 'toggle'
  default: boolean
}

export type SpecOption = NumberOption | ToggleOption

/** The Rage the fight starts with: for a spec that uses Rage, and no other. */
export const startingRage: NumberOption = {
  key: 'startingRage',
  label: 'Starting rage',
  help: 'Starting rage\nThe rage you have when the fight starts, from 0 to 100.',
  min: 0,
  max: 100,
  step: 1,
  default: 0,
}

/** Whether the character shoots its wand between casts: for any character with a wand, whatever its spec. */
export const useWand: ToggleOption = {
  kind: 'toggle',
  key: 'useWand',
  label: 'Use wand',
  help: 'Use wand\nWhether you shoot your wand when your rotation has nothing to cast. Any spell you cast stops it, as in the game. Off, your wand still gives its stats.',
  default: false,
}

/**
 * Whether the fight begins in the class's stealth: for a spec that has one whose opener changes its damage, and no other.
 * `stealth` is the spell's name, `gives` what beginning in it does, and `byItself` whether the sim does so unasked.
 */
export function startInStealth(stealth: string, gives: string, byItself = false): ToggleOption {
  return {
    kind: 'toggle',
    key: 'startInStealth',
    label: 'Start in stealth',
    help: `Start in stealth\nWhether you begin the fight in ${stealth}. ${gives} Your rotation has to open with what needs it.`,
    default: byItself,
  }
}
