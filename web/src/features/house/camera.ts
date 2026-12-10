// Pure helpers for the House view: the map camera's glide between view boxes, and quick search's
// matching of places by name.
import type { Place } from '@/api/types'
import type { Box } from '@/features/plan/plan'

/** Ease in and out (0..1 → 0..1). */
export const ease = (t: number) => (t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2)

/** The box a fraction t of the way from a to b. */
export function lerpBox(a: Box, b: Box, t: number): Box {
  const l = (x: number, y: number) => x + (y - x) * t
  return { x: l(a.x, b.x), y: l(a.y, b.y), w: l(a.w, b.w), h: l(a.h, b.h) }
}

/** Glides from one view box to another over ms milliseconds, calling set on each frame. Returns a
 * function that stops it. */
export function glide(from: Box, to: Box, ms: number, set: (b: Box) => void): () => void {
  const start = performance.now()
  let frame = 0
  const step = (now: number) => {
    const t = Math.min((now - start) / ms, 1)
    set(lerpBox(from, to, ease(t)))
    if (t < 1) frame = requestAnimationFrame(step)
  }
  frame = requestAnimationFrame(step)
  return () => cancelAnimationFrame(frame)
}

/** Places whose name or other names match the query: whole-word starts first, then anywhere.
 * Compartments with automatic names ("Left door") come after named things. */
export function searchPlaces(all: Place[], query: string, limit = 12): Place[] {
  const q = query.trim().toLowerCase()
  if (!q) return []
  const scored: { p: Place; score: number }[] = []
  for (const p of all) {
    let best = 0
    for (const name of [p.name, ...p.aliases]) {
      const n = name.toLowerCase()
      let s = 0
      if (n === q) s = 4
      else if (n.startsWith(q)) s = 3
      else if (n.split(/\s+/).some((w) => w.startsWith(q))) s = 2
      else if (n.includes(q)) s = 1
      best = Math.max(best, s)
    }
    if (best) scored.push({ p, score: best * 2 - (p.kind === 'compartment' ? 1 : 0) })
  }
  return scored
    .sort((a, b) => b.score - a.score || a.p.name.localeCompare(b.p.name))
    .slice(0, limit)
    .map((s) => s.p)
}
