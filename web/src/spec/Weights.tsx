import { useState } from 'react'
import type { SimSettings } from '../sim/request.ts'
import type { CoacWeightsResult, ProgressMetrics } from '../sim/types.ts'
import { Help } from '../ui/Help.tsx'
import { Icon } from '../ui/icons.tsx'
import { fmtOne, fmtWhole } from '../ui/format.ts'

/** Masterwork's stat IDs, as its planner names them. */
const LABELS: Record<string, string> = {
  strength: 'Strength',
  agility: 'Agility',
  stamina: 'Stamina',
  intellect: 'Intellect',
  spirit: 'Spirit',
  weaponDps: 'Weapon DPS',
  mainHandDps: 'Main Hand DPS',
  offHandDps: 'Off Hand DPS',
  rangedDps: 'Ranged Weapon DPS',
  attackPower: 'Attack Power',
  rangedAttackPower: 'Ranged Attack Power',
  expertise: 'Expertise Rating',
  armorPenetration: 'Armor Penetration Rating',
  spellPower: 'Spell Power',
  spellPenetration: 'Spell Penetration',
  hit: 'Hit Rating',
  crit: 'Crit Rating',
  haste: 'Haste Rating',
  pvePower: 'PvE Power',
  pvpPower: 'PvP Power',
  resilience: 'Resilience Rating',
  health: 'Health',
  mana: 'Mana',
  armor: 'Armor',
  healthRegen: 'Health per 5 sec.',
  manaRegen: 'Mana per 5 sec.',
  defense: 'Defense Rating',
  dodge: 'Dodge Rating',
  parry: 'Parry Rating',
  block: 'Block Rating',
  blockValue: 'Block Value',
}

const label = (stat: string) => LABELS[stat] ?? stat.replace(/Resistance$/, ' Resistance').replace(/^./, (c) => c.toUpperCase())

/** Weights measured, with what they were measured with. */
export interface WeightsRun {
  result: CoacWeightsResult
  settings: SimSettings
  rotationName: string
}

/** A weight this close to zero, against its error, could be zero. */
const noisy = (weight: number, stderr: number) => Math.abs(weight) < 2 * stderr

const fmtWeight = (v: number) => (Math.abs(v) >= 10 ? v.toFixed(1) : Math.abs(v) >= 1 ? v.toFixed(2) : v.toFixed(3))

/** Masterwork's weights, measured by the sim: what a point of each stat adds to the DPS. */
export function Weights({
  run,
  running,
  progress,
  error,
  settings,
  rotationName,
  disabled,
  onRun,
}: {
  run?: WeightsRun | undefined
  running: boolean
  progress?: ProgressMetrics | undefined
  error?: string | undefined
  settings: SimSettings
  rotationName: string
  disabled: boolean
  onRun: () => void
}) {
  const [copied, setCopied] = useState(false)
  const rows = [...(run?.result.weights ?? [])].sort((a, b) => b.weight - a.weight)
  const top = Math.max(0, ...rows.map((r) => r.weight))
  const sims = progress?.totalSims || 0
  const done = progress?.completedIterations ?? 0
  const total = progress?.totalIterations || 0

  const copy = async () => {
    if (!run?.result.link) return
    await navigator.clipboard.writeText(run.result.link)
    setCopied(true)
    setTimeout(() => setCopied(false), 1500)
  }

  return (
    <section className="card weights" aria-labelledby="weights-title">
      <h2 className="card-title" id="weights-title">
        Stat weights{' '}
        <Help
          info
          tip={
            "Stat weights\nWhat a point of each stat on an item adds to your DPS, measured by the sim: it runs the fight once as you are, then again with each stat raised and lowered by 20 points (armor and mana by 200, each weapon's DPS by 5), and takes the difference.\nOpen Masterwork with them to rank its gear by what it adds, swap in what's better, then import the new link and measure again."
          }
        />
      </h2>
      <div className="card-body weights-body">
        <div className="weights-run">
          <button type="button" className="button-primary" onClick={onRun} disabled={disabled}>
            {running ? <span className="spinner" aria-hidden="true" /> : <Icon name="play" />}
            {running ? 'Measuring…' : run ? 'Measure again' : 'Measure weights'}
          </button>
          <p className="muted weights-what">
            {fmtWhole(Math.max(1, Math.floor(settings.iterations / 2)))} fights of {settings.duration} seconds for each of 33 sims, with the rotation{' '}
            {rotationName}. That's about 16 times a run.
          </p>
        </div>
        {running && (
          <div className="run-progress" role="progressbar" aria-valuemin={0} aria-valuemax={total} aria-valuenow={done} aria-label="Fights simmed">
            <div className="run-progress-track">
              <div className="run-progress-fill" style={{ width: `${total ? (done / total) * 100 : 0}%` }} />
            </div>
            <div className="run-progress-text muted">
              {sims ? `Sim ${fmtWhole(Math.min(sims, (progress?.completedSims ?? 0) + 1))} of ${fmtWhole(sims)} · ${fmtWhole(done)} / ${fmtWhole(total)} fights` : 'Starting…'}
            </div>
          </div>
        )}
        {error && (
          <p className="error-box" role="alert">
            {error}
          </p>
        )}
        {run && (
          <>
            <div className="table-scroll">
              <table className="data-table weights-table">
                <thead>
                  <tr>
                    <th scope="col">Stat</th>
                    <th scope="col" className="num">
                      DPS a point <Help tip={"DPS a point\nWhat one point of the stat on an item adds to your DPS. Masterwork's weights, in its units."} />
                    </th>
                    <th scope="col" className="num">
                      ± <Help tip={"Error\nThe weight's standard error: run more fights to shrink it. A weight within twice its error of zero is greyed: it might be worth nothing."} />
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {rows.map((w) => {
                    const faint = w.weight === 0 || noisy(w.weight, w.stderr)
                    const tip =
                      w.weight === 0
                        ? `${label(w.stat)}\nWorth nothing: ${w.step} more or fewer points changed nothing. It's capped, or nothing the character does uses it.`
                        : `${label(w.stat)}\n${fmtWeight(w.weight)} DPS a point, ± ${fmtWeight(w.stderr)}: measured with ${w.step} points more and fewer.${faint ? '\nWithin the noise: it might be worth nothing.' : ''}`
                    return (
                      <tr key={w.stat} className={faint ? 'is-faint' : undefined}>
                        <th scope="row" className="weights-stat" data-tip={tip} tabIndex={0}>
                          <span className="weights-stat-text">
                            {label(w.stat)}
                            <span className="share-bar" aria-hidden="true">
                              <span style={{ width: `${top > 0 ? (Math.max(0, w.weight) / top) * 100 : 0}%` }} />
                            </span>
                          </span>
                        </th>
                        <td className="num">{fmtWeight(w.weight)}</td>
                        <td className="num muted">{w.weight === 0 ? '–' : fmtWeight(w.stderr)}</td>
                      </tr>
                    )
                  })}
                </tbody>
              </table>
            </div>
            <div className="weights-actions">
              {run.result.link && (
                <>
                  <a className="button-primary" href={run.result.link} target="_blank" rel="noopener noreferrer">
                    Open in Masterwork with these weights <Icon name="external" size={14} />
                  </a>
                  <button type="button" className="button-secondary" onClick={() => void copy()}>
                    {copied ? <Icon name="check" size={14} /> : null}
                    {copied ? 'Copied' : 'Copy link'}
                  </button>
                </>
              )}
            </div>
            <p className="muted weights-foot">
              Measured at {fmtOne(run.result.dps)} DPS with {run.rotationName}, {fmtWhole(Math.max(1, Math.floor(run.settings.iterations / 2)))} fights of{' '}
              {run.settings.duration} seconds a sim. Only stats that can add damage are measured; the rest go back to Masterwork as zero. Then import Masterwork's new link
              here and measure again.
            </p>
          </>
        )}
      </div>
    </section>
  )
}
