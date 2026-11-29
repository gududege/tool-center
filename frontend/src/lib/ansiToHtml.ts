import anser from 'anser'

const ansiCache = new Map<string, string>()

export function ansiToHtml(text: string): string {
  // Fast path: return directly when there are no ANSI codes
  if (!text.includes('\x1b[')) return text

  const cached = ansiCache.get(text)
  if (cached !== undefined) return cached

  const html = anser.ansiToHtml(anser.escapeForHtml(text), { use_classes: true })
  // Simple LRU: clear when over 500 entries
  if (ansiCache.size > 500) ansiCache.clear()
  ansiCache.set(text, html)
  return html
}
