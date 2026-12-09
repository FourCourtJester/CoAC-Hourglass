/** A spell's in-game tooltip: tools/coac_webdata.py writes public/data/tooltips.json from Masterwork's data. */
export interface SpellTip {
  rank: string
  cost: string
  range: string
  cast: string
  cooldown: string
  /** The spell's text, its numbers filled in; it can carry |c colour codes. */
  text: string
}

let loading: Promise<Map<number, SpellTip>> | undefined

/** Every spell's tooltip, loaded the first time one is wanted. */
export function loadTooltips(): Promise<Map<number, SpellTip>> {
  return (loading ??= fetch(`${import.meta.env.BASE_URL}data/tooltips.json?v=${__BUILD_ID__}`)
    .then((r) => (r.ok ? r.json() : { spells: {} }))
    .then((data: { spells: Record<string, [string, string, string, string, string, string]> }) => {
      const tips = new Map<number, SpellTip>()
      for (const [id, [rank, cost, range, cast, cooldown, text]] of Object.entries(data.spells))
        tips.set(Number(id), { rank, cost, range, cast, cooldown, text })
      return tips
    })
    .catch(() => {
      loading = undefined
      return new Map()
    }))
}
