/** Links to the sites Hourglass works with. */

/** Masterwork, the gear planner whose share links Hourglass sims. */
export const MASTERWORK_URL = 'https://fourcourtjester.github.io/CoAC-Masterwork/'

/** Hourglass's repository on GitHub. */
export const REPO_URL = 'https://github.com/FourCourtJester/CoAC-Hourglass'

/** Masterwork's icons, which Hourglass shows rather than carrying its own. */
const ICONS_URL = `${MASTERWORK_URL}icons/`

/** An icon from Masterwork's site, by its file name without .png ("classicon_wildwalker"). */
export function iconUrl(name: string): string {
  return `${ICONS_URL}${encodeURIComponent(name.toLowerCase())}.png`
}

/** Conquest of AzerothCore's site. */
export const COAC_SITE = 'https://coa-core.org/'

/** CoAC's crest, from their site. */
export const COAC_CREST = `${COAC_SITE}assets/crest.svg`

/** Where to support the sim, as for Masterwork (the same author). */
export const SUPPORT_LINKS = {
  sponsors: 'https://github.com/sponsors/FourCourtJester',
  kofi: 'https://ko-fi.com/fourcourtjester',
} as const

/** Where to report a problem. */
export const ISSUES_URL = `${REPO_URL}/issues`
