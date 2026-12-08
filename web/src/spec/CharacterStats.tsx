import type { PlayerStats } from '../sim/types.ts'
import { fmtTwo, fmtWhole } from '../ui/format.ts'
import { Help } from '../ui/Help.tsx'

/** A stat by its index in the sim's Stat enum (proto/common.proto), and how many rating make 1%. */
interface StatLine {
  index: number
  label: string
  /** Rating per 1%, from sim/core/ratings.go. */
  perPercent?: number
}

const GROUPS: { title: string; stats: StatLine[] }[] = [
  {
    title: 'Attributes',
    stats: [
      { index: 0, label: 'Strength' },
      { index: 1, label: 'Agility' },
      { index: 2, label: 'Stamina' },
      { index: 3, label: 'Intellect' },
      { index: 4, label: 'Spirit' },
      { index: 28, label: 'Health' },
      { index: 17, label: 'Mana' },
    ],
  },
  {
    title: 'Melee',
    stats: [
      { index: 11, label: 'Attack power' },
      { index: 12, label: 'Hit rating', perPercent: 10 },
      { index: 13, label: 'Crit rating', perPercent: 14 },
      { index: 14, label: 'Haste rating', perPercent: 10 / 1.3 },
      { index: 16, label: 'Expertise rating' },
      { index: 15, label: 'Armor penetration', perPercent: 3.8182 },
    ],
  },
  {
    title: 'Spell',
    stats: [
      { index: 5, label: 'Spell power' },
      { index: 7, label: 'Hit rating', perPercent: 8 },
      { index: 8, label: 'Crit rating', perPercent: 14 },
      { index: 9, label: 'Haste rating', perPercent: 10 },
      { index: 10, label: 'Spell penetration' },
      { index: 6, label: 'Mana per 5s' },
    ],
  },
  {
    title: 'Defense',
    stats: [
      { index: 20, label: 'Armor' },
      { index: 22, label: 'Defense rating', perPercent: 1.5 },
      { index: 25, label: 'Dodge rating', perPercent: 13.8 },
      { index: 26, label: 'Parry rating', perPercent: 13.8 },
      { index: 23, label: 'Block rating', perPercent: 5 },
      { index: 24, label: 'Block value' },
    ],
  },
  {
    title: 'CoA',
    stats: [{ index: 40, label: 'PvE Power' }],
  },
]

const PVE_POWER_HELP = 'PvE Power\n0.05% more damage to creatures per point, up to 495 points (about 25%).'

/** Where a stat comes from, for its tip. */
function breakdown(stats: PlayerStats, line: StatLine): string {
  const at = (s?: { stats: number[] }) => s?.stats?.[line.index] ?? 0
  const parts = [
    ['Base', at(stats.baseStats)],
    ['Gear', at(stats.gearStats)],
    ['Talents', at(stats.talentsStats)],
    ['Buffs', at(stats.buffsStats)],
  ].filter(([, v]) => v !== 0)
  const lines = parts.map(([k, v]) => `${k}: ${fmtTwo(v as number)}`)
  if (line.perPercent) lines.push(`${fmtTwo(line.perPercent)} rating = 1%`)
  if (line.index === 40) lines.push(PVE_POWER_HELP.split('\n')[1]!)
  return `${line.label}\n${lines.join('\n') || 'None'}`
}

/** The character's stats as the sim has them, buffs and talents included. */
export function CharacterStats({ stats }: { stats: PlayerStats }) {
  const final = stats.finalStats?.stats ?? []
  return (
    <div className="stat-groups">
      {GROUPS.map((g) => {
        const shown = g.stats.filter((s) => (final[s.index] ?? 0) !== 0 || g.title === 'Attributes')
        if (shown.length === 0) return null
        return (
          <section key={g.title} className="card stat-group">
            <h2 className="card-title">{g.title}</h2>
            <dl className="card-body stat-list">
              {shown.map((s) => {
                const v = final[s.index] ?? 0
                return (
                  <div key={s.index} className="stat-row" data-tip={breakdown(stats, s)} tabIndex={0}>
                    <dt>{s.label}</dt>
                    <dd>
                      {fmtWhole(v)}
                      {s.perPercent && v > 0 ? <span className="stat-pct"> · {fmtTwo(v / s.perPercent)}%</span> : null}
                    </dd>
                  </div>
                )
              })}
            </dl>
          </section>
        )
      })}
      {stats.sets?.length > 0 && (
        <section className="card stat-group">
          <h2 className="card-title">
            Set bonuses <Help tip={'Set bonuses\nThe set bonuses the sim found active on this gear.'} />
          </h2>
          <ul className="card-body stat-sets">
            {stats.sets.map((s) => (
              <li key={s}>{s}</li>
            ))}
          </ul>
        </section>
      )}
    </div>
  )
}
