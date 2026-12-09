import { useMemo, useState } from 'react'
import type { DistributionMetrics } from '../../sim/types.ts'
import { fmtPct, fmtWhole } from '../../ui/format.ts'
import { useWidth } from '../../ui/useWidth.ts'

const HEIGHT = 200
const PAD = { top: 18, right: 12, bottom: 28, left: 44 }
/** At most this many columns; buckets merge to stay under it. */
const MAX_BINS = 60

interface Bin {
  from: number
  to: number
  count: number
}

/** The sim's 10-DPS buckets, gaps filled, merged into wider ones when there are too many. */
function bins(hist: Record<string, number>): Bin[] {
  const keys = Object.keys(hist).map(Number).sort((a, b) => a - b)
  if (keys.length === 0) return []
  const lo = keys[0]!
  const hi = keys[keys.length - 1]!
  const span = (hi - lo) / 10 + 1
  const widths = [10, 20, 25, 50, 100, 200, 250, 500, 1000]
  const width = widths.find((w) => span / (w / 10) <= MAX_BINS) ?? 1000
  const start = Math.floor((lo - 5) / width) * width
  const out: Bin[] = []
  for (let from = start; from <= hi + 5; from += width) out.push({ from, to: from + width, count: 0 })
  for (const k of keys) {
    const i = Math.min(out.length - 1, Math.floor((k - start) / width))
    out[i]!.count += hist[String(k)] ?? 0
  }
  return out
}

/** Round step for about `n` ticks over `range`. */
function niceStep(range: number, n: number): number {
  const raw = range / n
  const mag = 10 ** Math.floor(Math.log10(raw || 1))
  const f = raw / mag
  return (f <= 1 ? 1 : f <= 2 ? 2 : f <= 2.5 ? 2.5 : f <= 5 ? 5 : 10) * mag
}

/** A column top with 4px rounded corners, square at the baseline. */
function columnPath(x: number, y: number, w: number, h: number): string {
  const r = Math.min(4, w / 2, h)
  return `M${x},${y + h}V${y + r}Q${x},${y} ${x + r},${y}H${x + w - r}Q${x + w},${y} ${x + w},${y + r}V${y + h}Z`
}

/** How the iterations' DPS spread: one column per DPS range. */
export function Histogram({ dps }: { dps: DistributionMetrics }) {
  const [wrap, width] = useWidth<HTMLDivElement>()
  const data = useMemo(() => bins(dps.hist ?? {}), [dps.hist])
  const [active, setActive] = useState<number>()
  const total = data.reduce((s, b) => s + b.count, 0)
  if (data.length === 0) return null

  const plotW = Math.max(100, width - PAD.left - PAD.right)
  const plotH = HEIGHT - PAD.top - PAD.bottom
  const x0 = data[0]!.from
  const x1 = data[data.length - 1]!.to
  const sx = (v: number) => PAD.left + ((v - x0) / (x1 - x0)) * plotW
  const maxCount = Math.max(...data.map((b) => b.count))
  const yStep = niceStep(maxCount, 4)
  const yMax = Math.ceil(maxCount / yStep) * yStep
  const sy = (v: number) => PAD.top + plotH - (v / yMax) * plotH
  const slot = plotW / data.length
  const barW = Math.max(1, Math.min(24, slot - 2))
  const xStep = niceStep(x1 - x0, Math.max(2, Math.floor(plotW / 90)))
  const xTicks: number[] = []
  for (let t = Math.ceil(x0 / xStep) * xStep; t <= x1; t += xStep) xTicks.push(t)
  const yTicks: number[] = []
  for (let t = 0; t <= yMax; t += yStep) yTicks.push(t)

  const tipBin = active !== undefined ? data[active] : undefined
  const avgX = sx(dps.avg)

  return (
    <div className="hist" ref={wrap}>
      <svg
        width={width}
        height={HEIGHT}
        role="group"
        aria-label="DPS spread over the iterations. Use the arrow keys to read each column."
        tabIndex={0}
        className="hist-svg"
        onKeyDown={(e) => {
          if (e.key === 'ArrowRight') setActive((a) => Math.min(data.length - 1, (a ?? -1) + 1))
          else if (e.key === 'ArrowLeft') setActive((a) => Math.max(0, (a ?? data.length) - 1))
          else if (e.key === 'Escape') setActive(undefined)
          else return
          e.preventDefault()
        }}
        onBlur={() => setActive(undefined)}
        onPointerLeave={() => setActive(undefined)}
      >
        {yTicks.map((t) => (
          <g key={t}>
            <line className="chart-grid" x1={PAD.left} x2={PAD.left + plotW} y1={sy(t)} y2={sy(t)} />
            <text className="chart-tick" x={PAD.left - 8} y={sy(t)} dy="0.32em" textAnchor="end">
              {fmtWhole(t)}
            </text>
          </g>
        ))}
        {xTicks.map((t) => (
          <text key={t} className="chart-tick" x={sx(t)} y={HEIGHT - 8} textAnchor="middle">
            {fmtWhole(t)}
          </text>
        ))}
        {data.map((b, i) => {
          const cx = sx(b.from) + slot / 2
          const h = PAD.top + plotH - sy(b.count)
          return (
            <g key={b.from}>
              {b.count > 0 && (
                <path className={`hist-bar${i === active ? ' is-active' : ''}`} d={columnPath(cx - barW / 2, sy(b.count), barW, h)} />
              )}
              <rect
                className="hist-hit"
                x={sx(b.from)}
                y={PAD.top}
                width={slot}
                height={plotH}
                onPointerEnter={() => setActive(i)}
              />
            </g>
          )
        })}
        <line className="chart-axis" x1={PAD.left} x2={PAD.left + plotW} y1={PAD.top + plotH} y2={PAD.top + plotH} />
        <line className="hist-avg" x1={avgX} x2={avgX} y1={PAD.top - 4} y2={PAD.top + plotH} />
        <text className="hist-avg-label" x={avgX} y={PAD.top - 7} textAnchor={avgX > PAD.left + plotW - 60 ? 'end' : 'middle'}>
          avg {fmtWhole(dps.avg)}
        </text>
      </svg>
      {tipBin && (
        <div
          className="tip chart-tip"
          role="status"
          style={{
            left: Math.min(width - 170, Math.max(0, sx(tipBin.from) + slot / 2 - 85)),
            top: Math.max(0, sy(tipBin.count) - 64),
          }}
        >
          <strong>
            {fmtWhole(tipBin.from)}–{fmtWhole(tipBin.to)} DPS
          </strong>
          <span>
            {fmtWhole(tipBin.count)} {tipBin.count === 1 ? 'fight' : 'fights'} · {fmtPct(total ? tipBin.count / total : 0)}
          </span>
        </div>
      )}
      <details className="table-view">
        <summary>Show as a table</summary>
        <table className="data-table">
          <thead>
            <tr>
              <th scope="col">DPS</th>
              <th scope="col" className="num">
                Fights
              </th>
              <th scope="col" className="num">
                Share
              </th>
            </tr>
          </thead>
          <tbody>
            {data
              .filter((b) => b.count > 0)
              .map((b) => (
                <tr key={b.from}>
                  <td>
                    {fmtWhole(b.from)}–{fmtWhole(b.to)}
                  </td>
                  <td className="num">{fmtWhole(b.count)}</td>
                  <td className="num">{fmtPct(total ? b.count / total : 0)}</td>
                </tr>
              ))}
          </tbody>
        </table>
      </details>
    </div>
  )
}
