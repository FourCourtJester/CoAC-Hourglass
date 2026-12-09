import { Fragment } from 'react'
import { parseColorCodes, SECTION_BREAK } from '../data/gameText.ts'
import { loadSpells } from '../data/spells.ts'
import { loadTooltips, type SpellTip } from '../data/tooltips.ts'

/** Game text with its |c colours and line breaks; a linked spell's text comes after a rule. */
export function GameText({ text }: { text: string }) {
  return (
    <>
      {text.split(SECTION_BREAK).map((section, s) => (
        <Fragment key={s}>
          {s > 0 && <hr className="game-tip-rule" />}
          {parseColorCodes(section).map((seg, i) => {
            const lines = seg.text.split(/\r?\n/).map((line, n) => (
              <Fragment key={n}>
                {n > 0 && <br />}
                {line}
              </Fragment>
            ))
            return seg.color ? (
              <span key={i} style={{ color: seg.color }}>
                {lines}
              </span>
            ) : (
              <Fragment key={i}>{lines}</Fragment>
            )
          })}
        </Fragment>
      ))}
    </>
  )
}

/** A line with something on the left and something on the right, as the game sets out cost and range. */
function Split({ left, right }: { left: string; right: string }) {
  if (!left && !right) return null
  return (
    <div className="game-tip-split">
      <span>{left}</span>
      <span>{right}</span>
    </div>
  )
}

/** What a spell's tooltip shows: its name and, when the data has it, the rest. */
export interface SpellTipData {
  id: number
  name: string
  tip?: SpellTip
}

/** The tooltip of spell `id`, once the spell names and tooltips have loaded. */
export async function spellTipData(id: number): Promise<SpellTipData> {
  const [book, tips] = await Promise.all([loadSpells(), loadTooltips()])
  return { id, name: book.get(id)?.name || `Spell ${id}`, tip: tips.get(id) }
}

/**
 * A spell's tooltip as the game shows it: name and rank, cost and range, cast time and cooldown,
 * then what it does. Elements carry the spell as `data-spell`; TipLayer shows this for them.
 */
export function SpellTooltip({ data: { id, name, tip } }: { data: SpellTipData }) {
  return (
    <>
      <div className="game-tip-split">
        <span className="game-tip-name">{name}</span>
        {tip?.rank && <span className="game-tip-rank">{tip.rank}</span>}
      </div>
      {tip && (
        <>
          <Split left={tip.cost} right={tip.range} />
          <Split left={tip.cast} right={tip.cooldown} />
          {tip.text && (
            <div className="game-tip-text">
              <GameText text={tip.text} />
            </div>
          )}
        </>
      )}
      <div className="game-tip-id">Spell {id}</div>
    </>
  )
}
