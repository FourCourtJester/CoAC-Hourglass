/** Links to the sites Hourglass works with. */

/** Masterwork, the gear planner whose share links Hourglass sims. */
export const MASTERWORK_URL = 'https://fourcourtjester.github.io/CoAC-Masterwork/'

/** Vanguard, the raid planner. */
export const VANGUARD_URL = 'https://fourcourtjester.github.io/CoAC-Vanguard/'

/** Spellbook, which serves the game data, icons and site logos the CoAC sites share. */
const SPELLBOOK_URL = 'https://fourcourtjester.github.io/CoAC-Spellbook/'

/**
 * The companion sites in the top bar, in the order all three sites use (Masterwork's
 * docs/site-chrome.md). Their logos are Spellbook's (siteLogoUrl).
 */
export const SIBLING_SITES = [
  {
    name: 'Masterwork Gear Planner',
    url: MASTERWORK_URL,
    logo: 'masterwork',
    tip: 'Plan a character’s gear, talents, buffs and consumables for Conquest of AzerothCore.',
  },
  {
    name: 'Vanguard Raid Planner',
    url: VANGUARD_URL,
    logo: 'vanguard',
    tip: 'Plan a raid’s groups and see which buffs and debuffs it brings, misses or doubles up.',
  },
] as const

/** Hourglass's repository on GitHub. */
export const REPO_URL = 'https://github.com/FourCourtJester/CoAC-Hourglass'

/** Spellbook's icons, which Hourglass shows rather than carrying its own. */
const ICONS_URL = `${SPELLBOOK_URL}icons/`

/** A site's logo from Spellbook, by its name ("masterwork"). */
export function siteLogoUrl(name: string): string {
  return `${SPELLBOOK_URL}sites/${name}.svg`
}

/** An icon from Spellbook's site, by its file name without .png ("classicon_wildwalker"). */
export function iconUrl(name: string): string {
  return `${ICONS_URL}${encodeURIComponent(name.toLowerCase())}.png`
}

/** Conquest of AzerothCore's site. */
export const COAC_SITE = 'https://coa-core.org/'

/** Its domain, for link text. */
export const COAC_DOMAIN = 'coa-core.org'

/** CoAC's crest, from their site. */
export const COAC_CREST = `${COAC_SITE}assets/crest.svg`

/** Where to support the sim, as for Masterwork (the same author). */
export const SUPPORT_LINKS = {
  sponsors: 'https://github.com/sponsors/FourCourtJester',
  kofi: 'https://ko-fi.com/fourcourtjester',
} as const

/** Where to report a problem. */
export const ISSUES_URL = `${REPO_URL}/issues`
