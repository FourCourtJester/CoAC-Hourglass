import { plainText } from '../data/gameText.ts'
import type { SpellBook } from '../data/spells.ts'
import type { CoacLoadoutEntry } from '../sim/types.ts'
import { GameIcon } from '../ui/GameIcon.tsx'
import { Help } from '../ui/Help.tsx'
import { STATUS } from './talents/status.ts'

const GROUPS: { title: string; kinds: CoacLoadoutEntry['kind'][]; help: string }[] = [
  { title: 'Stances & buffs', kinds: ['stance', 'buff'], help: "Stances & buffs\nThe class's own stances and buffs ticked in Masterwork. The sim puts them up before the pull." },
  { title: 'Conditionals', kinds: ['conditional'], help: 'Conditionals\nTalents switched on in Masterwork that only count while something is true: the sim plays when they are up.' },
  { title: 'Debuffs', kinds: ['debuff'], help: 'Debuffs\nTalents whose debuff Masterwork keeps up on the target.' },
  { title: 'Consumables', kinds: ['consumable'], help: 'Consumables\nFlask, elixirs, food and weapon oils picked in Masterwork. A flask takes the place of both elixirs.' },
]

const SLOTS: Record<NonNullable<CoacLoadoutEntry['slot']>, string> = {
  flask: 'Flask',
  battle: 'Battle elixir',
  guardian: 'Guardian elixir',
  food: 'Food',
  mainHand: 'Main hand',
  offHand: 'Off hand',
  ranged: 'Ranged',
}

/** An entry's tip: its name, what it does, and what the sim does with it. */
function tipOf(e: CoacLoadoutEntry, marks: boolean): string {
  const status = STATUS[e.status ?? 'CoacTalentUnknown']
  const lines = [e.name]
  if (e.slot) lines.push(SLOTS[e.slot])
  if (e.text) lines.push('', ...plainText(e.text).split(/\r?\n/))
  if (marks) lines.push('', `${status.label}${e.note ? `: ${e.note}` : ''}`)
  return lines.join('\n')
}

/** What the Masterwork link switches on, by group, and how the sim plays each. */
export function Loadout({ entries, book, marks = true }: { entries: CoacLoadoutEntry[]; book: SpellBook; marks?: boolean }) {
  return (
    <section className="card loadout">
      <h2 className="card-title">
        From Masterwork{' '}
        <Help tip={"From Masterwork\nWhat the character's Masterwork link switches on, beyond gear and talents, and how the sim plays each."} />
      </h2>
      {entries.length === 0 ? (
        <p className="loadout-empty muted">The link switches nothing on. Tick stances, conditionals and consumables in Masterwork, then import its link again.</p>
      ) : (
        <div className="loadout-groups">
          {GROUPS.map((g) => {
            const shown = entries.filter((e) => g.kinds.includes(e.kind))
            if (shown.length === 0) return null
            return (
              <div key={g.title} className="loadout-group">
                <h3 className="loadout-group-title">
                  {g.title} <Help tip={g.help} />
                </h3>
                <ul className="loadout-list">
                  {shown.map((e) => {
                    const status = STATUS[e.status ?? 'CoacTalentUnknown']
                    const icon = e.icon || (e.spell ? book.get(e.spell)?.icon : undefined)
                    return (
                      <li key={`${e.kind}-${e.slot ?? ''}-${e.id}`} className="loadout-row" data-tip={tipOf(e, marks)} tabIndex={0}>
                        <GameIcon name={icon} size={28} />
                        <span className="loadout-name">
                          <span>
                            <span style={e.kind === 'consumable' && e.quality !== undefined ? { color: `var(--q${e.quality})` } : undefined}>{e.name}</span>
                            {e.slot && <span className="loadout-slot muted"> · {SLOTS[e.slot]}</span>}
                          </span>
                          {marks && e.note && <span className="loadout-note muted">{e.note}</span>}
                        </span>
                        {marks && (
                          <span className={`talent-status-label loadout-status ${status.className}`}>
                            <span className={`talent-status ${status.className}`} aria-hidden="true">
                              {status.mark}
                            </span>
                            {status.label}
                          </span>
                        )}
                      </li>
                    )
                  })}
                </ul>
              </div>
            )
          })}
        </div>
      )}
      {marks && (
        <p className="loadout-foot muted">
          The sim runs with your own buffs only. Buffs from other players (raid and party buffs) aren&apos;t included: expect lower DPS than in a raid.
        </p>
      )}
    </section>
  )
}
