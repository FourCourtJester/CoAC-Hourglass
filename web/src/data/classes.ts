import data from './classes.json'

/** A spec as Masterwork has it, for the class index. */
export interface SpecInfo {
  id: number
  name: string
  /** A file name on Masterwork's icon host, or "". */
  icon: string
  description: string
}

/** A class as Masterwork has it, with its specs. */
export interface ClassInfo {
  id: number
  name: string
  /** The class colour, "#rrggbb". */
  color: string
  icon: string
  specs: SpecInfo[]
}

/** Every class, by name. tools/coac_webdata.py writes classes.json from Masterwork's data. */
export const CLASSES: ClassInfo[] = [...(data.classes as ClassInfo[])].sort((a, b) => a.name.localeCompare(b.name))

/** The version of the game data the site carries. */
export const DATA_VERSION: string = data.dataVersion

export const classById = new Map(CLASSES.map((c) => [c.id, c]))

/** The class a spec belongs to, by spec ID. */
export const classBySpecId = new Map(CLASSES.flatMap((c) => c.specs.map((s) => [s.id, c] as const)))

export const specById = new Map(CLASSES.flatMap((c) => c.specs.map((s) => [s.id, s] as const)))
