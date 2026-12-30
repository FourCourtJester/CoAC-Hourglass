import type { PlayerStats } from '../sim/types.ts'
import { Icon } from '../ui/icons.tsx'
import { missingOf } from './missing.ts'

/** Says which of the link's pieces the sim leaves out. Nothing when it has them all. */
export function MissingGear({ stats }: { stats: PlayerStats }) {
  const missing = missingOf(stats)
  if (missing.length === 0) return null
  return (
    <div className="missing-gear" role="note">
      <Icon name="question" size={16} />
      <div>
        <p>
          <strong>{missing.length === 1 ? "One thing in this link isn't counted" : `${missing.length} things in this link aren't counted`}</strong>, because the sim
          doesn't have {missing.length === 1 ? 'it' : 'them'}. The stats and DPS here are without:
        </p>
        <ul>
          {missing.map((m, i) => (
            <li key={i}>
              {m.slot}: <strong>{m.name}</strong> <span className="muted">· {m.note}</span>
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}
