/** A run of game text, coloured when the text says so (|cAARRGGBB text|r). */
export interface TextSegment {
  text: string
  /** CSS colour (#rrggbb). */
  color?: string
}

/** Splits text with |c colour codes (either case: CoAC's text has both) into plain and coloured runs, as Masterwork does. */
export function parseColorCodes(text: string): TextSegment[] {
  const segments: TextSegment[] = []
  const re = /\|c[0-9a-fA-F]{2}([0-9a-fA-F]{6})(.*?)(?:\|r|$)/gis
  let last = 0
  for (const m of text.matchAll(re)) {
    if (m.index > last) segments.push({ text: text.slice(last, m.index) })
    if (m[2]) segments.push({ text: m[2], color: `#${m[1]!.toLowerCase()}` })
    last = m.index + m[0].length
  }
  if (last < text.length) segments.push({ text: text.slice(last) })
  return segments
}

/** Between a spell's text and the text of a spell it links, which the game draws as a second tooltip. */
export const SECTION_BREAK = '\n---\n'

/** Game text without its colour codes, and a linked spell's text as a paragraph after it: for tips. */
export const plainText = (text: string) =>
  parseColorCodes(text)
    .map((s) => s.text)
    .join('')
    .replace(/\n---\n/g, '\n')
