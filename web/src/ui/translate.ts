/**
 * Lets the browser's page translation (Google Translate in Chrome) work alongside React.
 *
 * Translating swaps each text node for a <font> holding the translation. React keeps the text node
 * it made, so adding or removing something beside it throws ("Failed to execute 'insertBefore' on
 * 'Node'") and takes the whole page down, and a change to its text never shows. This remembers which
 * <font> stands in for which text, uses it in the text's place, and puts the text back when it
 * changes, for the browser to translate again.
 */
export function surviveTranslation() {
  const standIns = new WeakMap<Node, Element>()

  const observer = new MutationObserver((records) => {
    for (const r of records) {
      if (r.type === 'characterData') {
        const font = standIns.get(r.target)
        if (font?.isConnected && !r.target.isConnected) font.replaceWith(r.target)
        continue
      }
      // The <font> goes in just before the text, then the text comes out.
      const font = r.previousSibling
      if (!(font instanceof Element) || font.tagName !== 'FONT') continue
      for (const text of r.removedNodes) {
        if (!(text instanceof Text)) continue
        standIns.set(text, font)
        observer.observe(text, { characterData: true })
      }
    }
  })
  observer.observe(document.documentElement, { childList: true, subtree: true })

  /** The node that is in `parent` for `child`: itself, its translation, or nothing. */
  const inPlace = (parent: Node, child: Node) => {
    if (child.parentNode === parent) return child
    const font = standIns.get(child)
    return font?.parentNode === parent ? font : null
  }

  const { insertBefore, removeChild } = Node.prototype
  Node.prototype.insertBefore = function <T extends Node>(this: Node, node: T, before: Node | null): T {
    return insertBefore.call(this, node, before && inPlace(this, before)) as T
  }
  Node.prototype.removeChild = function <T extends Node>(this: Node, child: T): T {
    const there = inPlace(this, child)
    if (there) removeChild.call(this, there)
    return child
  }
}
