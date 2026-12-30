/**
 * The sim's messages as protojson has them (proto/*.proto, camelCase), for the fields Hourglass
 * reads and writes. The wasm sim takes and gives these as JSON strings (sim/wasm/main.go), so the
 * site needs no protobuf runtime.
 */

/** A spell, or one of the sim's other actions (a melee swing, a resource gain), with a tag for variants. */
export interface ActionID {
  spellId?: number
  itemId?: number
  otherId?: string
  tag?: number
}

// ---------- Rotation (proto/apl.proto) ----------

export interface APLRotation {
  type?: 'TypeUnknown' | 'TypeAuto' | 'TypeSimple' | 'TypeAPL' | 'TypeLegacy'
  prepullActions?: { action?: APLAction; doAtValue?: APLValue; hide?: boolean }[]
  priorityList?: APLListItem[]
}

export interface APLListItem {
  hide?: boolean
  notes?: string
  action?: APLAction
}

/** One of the action kinds, and when to do it. Kinds the editor doesn't know are kept as they are. */
export interface APLAction {
  condition?: APLValue
  castSpell?: { spellId?: ActionID; target?: unknown }
  autocastOtherCooldowns?: Record<string, never>
  [kind: string]: unknown
}

export type CompareOp = 'OpEq' | 'OpNe' | 'OpLt' | 'OpLe' | 'OpGt' | 'OpGe'

/** A value or condition: exactly one key is set. */
/** A unit an aura is read on (proto UnitReference): unset is the player. JSON names the type, or numbers it. */
export interface UnitReference {
  type?: 'Unknown' | 'Player' | 'Target' | 'Pet' | 'Self' | 'CurrentTarget' | 'AllPlayers' | 'AllTargets' | number
  index?: number
}

export interface APLValue {
  const?: { val: string }
  and?: { vals: APLValue[] }
  or?: { vals: APLValue[] }
  not?: { val: APLValue }
  cmp?: { op: CompareOp; lhs: APLValue; rhs: APLValue }
  auraIsActive?: { auraId: ActionID; sourceUnit?: UnitReference }
  auraNumStacks?: { auraId: ActionID; sourceUnit?: UnitReference }
  auraRemainingTime?: { auraId: ActionID; sourceUnit?: UnitReference }
  dotIsActive?: { spellId: ActionID }
  dotRemainingTime?: { spellId: ActionID }
  spellIsReady?: { spellId: ActionID }
  currentRage?: Record<string, never>
  currentManaPercent?: Record<string, never>
  remainingTime?: Record<string, never>
  currentTime?: Record<string, never>
  isExecutePhase?: { threshold: 'E20' | 'E25' | 'E35' }
  [kind: string]: unknown
}

// ---------- Requests (proto/api.proto) ----------

export interface Target {
  level: number
  mobType: string
  /** Indexed by the Stat enum (proto/common.proto). */
  stats: number[]
  minBaseDamage: number
  swingSpeed: number
  parryHaste: boolean
}

export interface Encounter {
  duration: number
  durationVariation: number
  executeProportion20: number
  executeProportion25: number
  executeProportion35: number
  targets: Target[]
}

export interface Player {
  name: string
  class: string
  /** The CoA character: Go reads its gear, talents and race from the Masterwork share link. */
  coac: { link: string }
  rotation: APLRotation
  /** The spec's own message, under its field name ("grovekeeper": { options: {...} }). */
  [specField: string]: unknown
}

export interface Raid {
  parties: { players: Player[] }[]
}

export interface ComputeStatsRequest {
  raid: Raid
  encounter: Encounter
}

export interface RaidSimRequest {
  raid: Raid
  encounter: Encounter
  simOptions: { iterations: number; randomSeed: string; debugFirstIteration: boolean }
}

// ---------- Results ----------

export interface SpellStats {
  id: ActionID
  isCastable: boolean
  isChanneled: boolean
  isMajorCooldown: boolean
  hasDot: boolean
  hasShield: boolean
  prepullOnly: boolean
  encounterOnly: boolean
  hasCastTime: boolean
}

export interface AuraStats {
  id: ActionID
  maxStacks: number
  hasIcd: boolean
  hasExclusiveEffect: boolean
}

export interface PlayerStats {
  baseStats: { stats: number[] }
  gearStats: { stats: number[] }
  talentsStats: { stats: number[] }
  buffsStats: { stats: number[] }
  finalStats: { stats: number[] }
  sets: string[]
  metadata: { name: string; spells: SpellStats[]; auras: AuraStats[] }
  /** A CoAC character's talent trees, with its ranks and how the sim plays each talent. */
  coacTalents?: CoacTalentTree[]
  /** What a CoAC character's Masterwork link switches on, with how the sim plays each. */
  coacLoadout?: (CoacLoadoutEntry | CoacMissingGear)[]
  /** The server's priority list for a CoAC character's spec, from its rotation rules. */
  coacDefaultRotation?: APLRotation
  /** Whether a CoAC character has a wand it can shoot. */
  coacWand?: boolean
}

/** Something a Masterwork link switches on for the character, and how the sim plays it (proto/coac.proto). */
export interface CoacLoadoutEntry {
  kind: 'stance' | 'buff' | 'conditional' | 'debuff' | 'consumable'
  /** The class buff's first rank's spell, the talent, or the consumable item. */
  id: number
  /** The spell for its icon and tooltip; none for a consumable. */
  spell?: number
  name: string
  icon?: string
  /** What it does, in the game's words. */
  text?: string
  status?: CoacTalentStatus
  /** What the sim does with it, or why not. */
  note?: string
  /** A consumable's slot. */
  slot?: 'flask' | 'battle' | 'guardian' | 'food' | 'mainHand' | 'offHand' | 'ranged'
  quality?: number
}

/** Gear, an enchant or a consumable the link names that the sim's data doesn't have, so it doesn't count. */
export interface CoacMissingGear {
  kind: 'missing'
  id: number
  /** Its name when it's a coming phase's; "Item 999999" when it isn't known. */
  name: string
  /** Its gear or consumable slot in a link ("trinket1", "food"). */
  slot: string
  /** Why it doesn't count. */
  note: string
}

/** How the sim plays a talent the character has (proto/coac.proto). */
export type CoacTalentStatus = 'CoacTalentUnknown' | 'CoacTalentModeled' | 'CoacTalentNoDamage' | 'CoacTalentNotYet' | 'CoacTalentSetting'

/** One of a character's trees as Masterwork draws them: the class's, the spec's, or the track of free picks. */
export interface CoacTalentTree {
  name: string
  kind: 'class' | 'spec' | 'track'
  talents?: CoacTalent[]
}

/** A talent in a tree, with the character's rank (absent for 0) and how the sim plays it. */
export interface CoacTalent {
  id: number
  name: string
  placed?: boolean
  row?: number
  column?: number
  rank?: number
  maxRank?: number
  /** The spell of the rank the character has, else rank 1's: its icon. */
  spell?: number
  ability?: boolean
  /** Bought with points, not granted or a free pick. */
  bought?: boolean
  connects?: number[]
  requires?: number[]
  choiceGroup?: number
  level?: number
  status?: CoacTalentStatus
  /** What the sim does with it, or why not. */
  note?: string
  /** What the rank shown does, in the game's words. */
  text?: string
}

export interface ComputeStatsResult {
  raidStats?: { parties: { players: PlayerStats[] }[] }
  /** The enemies, with the auras the player's spells put on them. */
  encounterStats?: { targets: { metadata?: { auras?: AuraStats[] } }[] }
  errorResult: string
}

export interface DistributionMetrics {
  avg: number
  stdev: number
  max: number
  min: number
  /** DPS bucket (as a string) to how many iterations landed in it. */
  hist: Record<string, number>
}

export interface TargetedActionMetrics {
  unitIndex: number
  casts: number
  hits: number
  crits: number
  misses: number
  dodges: number
  parries: number
  blocks: number
  glances: number
  damage: number
  threat: number
  healing: number
  shielding: number
  castTimeMs: number
}

export interface ActionMetrics {
  id: ActionID
  isMelee: boolean
  targets: TargetedActionMetrics[]
}

export interface AuraMetrics {
  id: ActionID
  uptimeSecondsAvg: number
  procsAvg: number
}

export interface ResourceMetrics {
  id: ActionID
  type: string
  events: number
  gain: number
  actualGain: number
}

export interface UnitMetrics {
  name: string
  dps: DistributionMetrics
  dtps: DistributionMetrics
  actions: ActionMetrics[]
  auras: AuraMetrics[]
  resources: ResourceMetrics[]
  pets: UnitMetrics[]
}

export interface RaidSimResult {
  raidMetrics: {
    dps: DistributionMetrics
    parties: { players: UnitMetrics[] }[]
  }
  encounterMetrics: { targets: UnitMetrics[] }
  logs: string
  firstIterationDuration: number
  avgIterationDuration: number
  errorResult: string
}

export interface ProgressMetrics {
  completedIterations: number
  totalIterations: number
  completedSims: number
  totalSims: number
  presimRunning: boolean
  dps: number
  finalRaidResult?: RaidSimResult
  finalCoacWeights?: CoacWeightsResult
}

/** Masterwork's weights for a CoAC player: the sim request, and the Masterwork stat IDs to weigh. */
export interface CoacWeightsRequest {
  sim: RaidSimRequest
  /** Empty for the ones that add damage. */
  stats?: string[]
}

/** One of Masterwork's weights as the sim measured it: DPS per point of the item stat. */
export interface CoacWeight {
  /** Masterwork's stat ID. */
  stat: string
  /** Its code in a link's w. */
  code: string
  weight: number
  /** The weight's standard error. */
  stderr: number
  /** The points added and taken away to measure it. */
  step: number
}

export interface CoacWeightsResult {
  weights: CoacWeight[]
  /** The baseline's DPS. */
  dps: number
  /** The imported link with w replaced by these weights. */
  link: string
  error: string
}
