import type { CoacTalentStatus } from '../../sim/types.ts'

/** How the sim plays a talent, as the tab labels it: an icon and a word, never colour alone. */
export const STATUS: Record<CoacTalentStatus, { label: string; mark: string; className: string; help: string }> = {
  CoacTalentModeled: { label: 'In the sim', mark: '✓', className: 'is-modeled', help: 'Its spells, procs or modifiers run in the sim.' },
  CoacTalentSetting: { label: 'Off by default', mark: '○', className: 'is-setting', help: 'In the sim, but off until one of the settings turns it on.' },
  CoacTalentNoDamage: { label: 'No effect on the sim', mark: '–', className: 'is-nodamage', help: "Healing, defence or utility, or something the sim's fight never has, like the boss attacking you." },
  CoacTalentNotYet: { label: 'Not yet', mark: '!', className: 'is-notyet', help: "It changes damage, but the sim doesn't play it yet." },
  CoacTalentUnknown: { label: 'Unknown', mark: '?', className: 'is-unknown', help: "The spec's sim doesn't say how it plays this talent." },
}
export const ORDER: CoacTalentStatus[] = ['CoacTalentModeled', 'CoacTalentSetting', 'CoacTalentNotYet', 'CoacTalentNoDamage', 'CoacTalentUnknown']
