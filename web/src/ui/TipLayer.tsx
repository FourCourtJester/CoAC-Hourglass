import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { spellTipData, SpellTooltip, type SpellTipData } from './SpellTooltip.tsx'

/** How long the pointer rests on something before its tip shows, in milliseconds. */
const DELAY = 250
/** Space kept between a tip and the screen's edge, and between a tip and its element. */
const MARGIN = 8
const GAP = 10

/**
 * The site's own tooltips, in place of the browser's (as Masterwork has them): any element with a
 * `data-tip` shows it while the pointer is over it or it has keyboard focus, above it (below when
 * there's no room). A tip with several lines (`\n`) shows its first line as a heading. An element
 * with a `data-spell` (a spell ID) shows that spell's in-game tooltip instead.
 */
export function TipLayer() {
  const [tip, setTip] = useState<{ text?: string; spell?: SpellTipData; rect: DOMRect }>()
  const box = useRef<HTMLDivElement>(null)
  const [position, setPosition] = useState<{ left: number; top: number }>()

  useEffect(() => {
    let timer: number | undefined
    let current: Element | null = null
    let showing = false
    const show = (el: Element | null, delay: number) => {
      if (el === current) return
      current = el
      window.clearTimeout(timer)
      const text = el?.getAttribute('data-tip')
      const spell = Number(el?.getAttribute('data-spell'))
      if (!el || (!text && !spell)) {
        showing = false
        return setTip(undefined)
      }
      timer = window.setTimeout(() => {
        if (!spell) {
          showing = true
          return setTip({ text: text!, rect: el.getBoundingClientRect() })
        }
        // Spell tooltips load with the first one; it shows once loaded, if the pointer is still there.
        void spellTipData(spell).then((data) => {
          if (current !== el) return
          showing = true
          setTip({ spell: data, rect: el.getBoundingClientRect() })
        })
      }, delay)
    }
    const find = (target: EventTarget | null) => (target instanceof Element ? target.closest('[data-tip],[data-spell]') : null)
    const over = (e: PointerEvent) => {
      if (e.pointerType === 'mouse') show(find(e.target), showing ? 0 : DELAY)
    }
    const focus = (e: FocusEvent) => {
      // Only keyboard focus: a click's focus would bring the tip back on what was just clicked.
      if (e.target instanceof Element && e.target.matches(':focus-visible')) show(find(e.target), 0)
    }
    const away = () => show(null, 0)
    const out = (e: MouseEvent) => {
      if (!e.relatedTarget) away() // left the window
    }
    document.addEventListener('pointerover', over)
    document.addEventListener('mouseout', out)
    document.addEventListener('focusin', focus)
    document.addEventListener('focusout', away)
    document.addEventListener('pointerdown', away)
    document.addEventListener('keydown', away)
    window.addEventListener('scroll', away, true)
    return () => {
      window.clearTimeout(timer)
      document.removeEventListener('pointerover', over)
      document.removeEventListener('mouseout', out)
      document.removeEventListener('focusin', focus)
      document.removeEventListener('focusout', away)
      document.removeEventListener('pointerdown', away)
      document.removeEventListener('keydown', away)
      window.removeEventListener('scroll', away, true)
    }
  }, [])

  // Measure the tip, then place it above its element (below when there's no room), on screen.
  useLayoutEffect(() => {
    if (!tip || !box.current) return setPosition(undefined)
    const size = box.current.getBoundingClientRect()
    const clamp = (v: number, max: number) => Math.max(MARGIN, Math.min(v, max - MARGIN))
    let top = tip.rect.top - GAP - size.height
    if (top < MARGIN) top = tip.rect.bottom + GAP
    setPosition({
      left: clamp(tip.rect.left, window.innerWidth - size.width),
      top: clamp(top, window.innerHeight - size.height),
    })
  }, [tip])

  if (!tip) return null
  const style = position ? { left: position.left, top: position.top } : { left: 0, top: 0, visibility: 'hidden' as const }
  if (tip.spell)
    return createPortal(
      <div ref={box} className="tip game-tip" role="tooltip" style={style}>
        <SpellTooltip data={tip.spell} />
      </div>,
      document.body,
    )
  const [head, ...rest] = (tip.text ?? '').split('\n')
  return createPortal(
    <div ref={box} className="tip" role="tooltip" style={style}>
      {rest.length ? (
        <>
          <div className="tip-head">{head}</div>
          {rest.map((line, i) => (line ? <div key={i}>{line}</div> : <div key={i} className="tip-gap" />))}
        </>
      ) : (
        head
      )}
    </div>,
    document.body,
  )
}
