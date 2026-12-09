const whole = new Intl.NumberFormat('en-US', { maximumFractionDigits: 0 })
const one = new Intl.NumberFormat('en-US', { minimumFractionDigits: 1, maximumFractionDigits: 1 })
const two = new Intl.NumberFormat('en-US', { maximumFractionDigits: 2 })

/** 12,345 */
export const fmtWhole = (n: number) => whole.format(n)
/** 12,345.6 */
export const fmtOne = (n: number) => one.format(n)
/** Up to two decimals: 12.5, 3.25 */
export const fmtTwo = (n: number) => two.format(n)
/** 12.3% from 0.123 */
export const fmtPct = (fraction: number) => `${one.format(fraction * 100)}%`

/** 3:05 from 185 seconds. */
export function fmtClock(seconds: number): string {
  const s = Math.max(0, Math.round(seconds))
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`
}
