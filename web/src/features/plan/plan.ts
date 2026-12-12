// The floor plan's geometry, for the plan view and editor: shapes are boxes in inches on a level's
// plan (top-left origin, never tilted), with an optional front side for containers. The Go side
// (internal/geom) makes the same decisions about which room something stands in.
import type { Geometry, Place, PlanShape, Size, View } from '@/api/types'

/** The editor's snapping grid, in inches. */
export const GRID = 6

export type Kind = 'room' | 'container' | 'spot' | 'shape'
export type Side = NonNullable<Geometry['front']>
export type Box = { x: number; y: number; w: number; h: number }
export type Handle = 'n' | 's' | 'e' | 'w' | 'ne' | 'nw' | 'se' | 'sw'
export type Opening = 'door' | 'window'

/** One thing drawn on a plan: a room, container or spot (a place), or a shape that isn't one. */
export interface PlanItem {
  key: string // "p12" for place 12, "n3" for a new place, a shape's own key
  id?: number // the place's id; none for shapes and new places
  kind: Kind
  name: string // a shape's label
  icon: string
  color: string
  template?: string // a new container's template
  solid?: boolean // a shape drawn opaque (a couch), not see-through
  opening?: Opening // a shape that's a doorway or window in a wall, not an object on the floor
  geometry: Geometry | null // null: not on the plan
}

export const snap = (v: number, step = GRID) => Math.round(v / step) * step
const round = (v: number) => Math.round(v * 10) / 10

export const center = (g: Box) => ({ x: g.x + g.w / 2, y: g.y + g.h / 2 })

export function contains(g: Geometry, x: number, y: number): boolean {
  if (g.w <= 0 || g.h <= 0) return false
  if (g.shape === 'ellipse') {
    const c = center(g)
    const dx = (x - c.x) / (g.w / 2)
    const dy = (y - c.y) / (g.h / 2)
    return dx * dx + dy * dy <= 1 + 1e-9
  }
  return x >= g.x && x <= g.x + g.w && y >= g.y && y <= g.y + g.h
}

export const area = (g: Geometry) => g.w * g.h * (g.shape === 'ellipse' ? Math.PI / 4 : 1)

/** The drawn room holding a point (the smallest, where rooms overlap), or undefined. */
export function roomAt<T extends { kind: Kind; geometry: Geometry | null }>(items: T[], x: number, y: number) {
  let best: T | undefined
  for (const it of items) {
    if (it.kind !== 'room' || !it.geometry || !contains(it.geometry, x, y)) continue
    if (!best || area(it.geometry) < area(best.geometry!)) best = it
  }
  return best
}

/** The room a shape stands in: the one holding its middle. */
export function roomUnder<T extends { kind: Kind; geometry: Geometry | null }>(items: T[], g: Geometry) {
  const c = center(g)
  return roomAt(items, c.x, c.y)
}

const nextSide: Record<Side, Side> = { bottom: 'left', left: 'top', top: 'right', right: 'bottom' }

/** A quarter turn clockwise about the middle: width and height swap, the front moves on. */
export function turn(g: Geometry): Geometry {
  const c = center(g)
  const w = g.h
  const h = g.w
  const out: Geometry = { ...g, w, h, x: round(c.x - w / 2), y: round(c.y - h / 2) }
  if (g.front) out.front = nextSide[g.front]
  return out
}

/** The size a container is first drawn at (see geom.Footprint): width across, depth down. */
export function footprint(size: Size | null | undefined, view: View): [number, number] {
  if (!size) return [36, 24]
  const w = size.w > 0 ? size.w : 36
  if (size.d > 0) return [w, size.d]
  if (view === 'top' && size.h > 0) return [w, size.h]
  return [w, size.h > 0 ? 4 : 24]
}

/** The first size of a new room, spot or shape, in inches. */
export const defaultSize: Record<Exclude<Kind, 'container'>, [number, number]> = {
  room: [144, 120],
  spot: [18, 18],
  shape: [36, 36],
}

/** Moves a box so its top-left corner lands on the grid (or anywhere, without snapping). */
export function moveTo(g: Geometry, x: number, y: number, snapping = true): Geometry {
  return { ...g, x: round(snapping ? snap(x) : x), y: round(snapping ? snap(y) : y) }
}

/** The box between two corners, whichever way it was dragged. */
export function boxBetween(a: { x: number; y: number }, b: { x: number; y: number }): Box {
  return { x: Math.min(a.x, b.x), y: Math.min(a.y, b.y), w: Math.abs(a.x - b.x), h: Math.abs(a.y - b.y) }
}

/** Whether two boxes touch or overlap: a selection box picks up anything it touches. */
export function overlaps(a: Box, b: Box): boolean {
  return a.x <= b.x + b.w && b.x <= a.x + a.w && a.y <= b.y + b.h && b.y <= a.y + a.h
}

/** The same box with its middle on x, y (its corner snapped to the grid). */
export function centerAt(g: Geometry, x: number, y: number, snapping = true): Geometry {
  return moveTo(g, x - g.w / 2, y - g.h / 2, snapping)
}

/** What a container or spot looks like while it's being put down: its first footprint (a
 * container facing down), turned a quarter turn clockwise `turns` times, its middle on x, y. */
export function ghostAt(
  kind: 'container' | 'spot',
  size: Size | null | undefined,
  view: View,
  x: number,
  y: number,
  turns = 0,
): Geometry {
  const [w, h] = kind === 'container' ? footprint(size, view) : defaultSize.spot
  let g: Geometry = { shape: kind === 'spot' ? 'ellipse' : 'rect', x: 0, y: 0, w, h }
  if (kind === 'container') g.front = 'bottom'
  for (let i = 0; i < ((turns % 4) + 4) % 4; i++) g = turn(g)
  return centerAt(g, x, y)
}

// ---- Doorways and windows ----

/** A new doorway's or window's length, and how thick every opening is drawn (a wall), in inches. */
export const OPENING = { length: 36, thick: 6 }

/** A straight wall: a side of a rectangular room, or the floor's edge. */
export type Wall = { horizontal: boolean; at: number; from: number; to: number }

/** The walls openings can go in: every side of every rectangular room, and the floor's edges. */
export function wallsOf(items: PlanItem[], bounds: { w: number; h: number }): Wall[] {
  const out: Wall[] = []
  const add = (b: Box) =>
    out.push(
      { horizontal: true, at: b.y, from: b.x, to: b.x + b.w },
      { horizontal: true, at: b.y + b.h, from: b.x, to: b.x + b.w },
      { horizontal: false, at: b.x, from: b.y, to: b.y + b.h },
      { horizontal: false, at: b.x + b.w, from: b.y, to: b.y + b.h },
    )
  add({ x: 0, y: 0, ...bounds })
  for (const it of items) if (it.kind === 'room' && it.geometry?.shape === 'rect') add(it.geometry)
  return out
}

/** An opening `len` long laid along the wall nearest x, y, centered on the point as far as the wall
 * allows (and no longer than the wall). Undefined when no wall is within reach. */
export function onWall(len: number, x: number, y: number, walls: Wall[], reach: number, snapping = true) {
  let best: { w: Wall; d: number } | undefined
  for (const w of walls) {
    const along = w.horizontal ? x : y
    if (along < w.from || along > w.to) continue
    const d = Math.abs((w.horizontal ? y : x) - w.at)
    if (d <= reach && (!best || d < best.d)) best = { w, d }
  }
  if (!best) return undefined
  const w = best.w
  const l = Math.min(len, w.to - w.from)
  let start = (w.horizontal ? x : y) - l / 2
  if (snapping) start = snap(start)
  start = round(Math.min(Math.max(start, w.from), w.to - l))
  const t = OPENING.thick
  const g: Geometry = w.horizontal
    ? { shape: 'rect', x: start, y: round(w.at - t / 2), w: l, h: t }
    : { shape: 'rect', x: round(w.at - t / 2), y: start, w: t, h: l }
  return g
}

/** Whether a point lies on a rectangular room's outline (within an opening's thickness). */
function onOutline(r: Geometry, x: number, y: number) {
  if (r.shape !== 'rect') return false
  const t = OPENING.thick / 2 + 0.5
  const inX = x >= r.x - t && x <= r.x + r.w + t
  const inY = y >= r.y - t && y <= r.y + r.h + t
  const nearX = Math.abs(x - r.x) <= t || Math.abs(x - r.x - r.w) <= t
  const nearY = Math.abs(y - r.y) <= t || Math.abs(y - r.y - r.h) <= t
  return (nearX && inY) || (nearY && inX)
}

/** What moves along with rooms that are being moved: the containers and spots in them (roomKey
 * says which room each is in), the objects standing in them, and the doorways and windows on their
 * walls. Returns their keys; the rooms themselves aren't included. */
export function carried(items: PlanItem[], rooms: string[], roomKey: (it: PlanItem) => string | undefined): string[] {
  const moving = new Set(rooms)
  const roomItems = items.filter((i) => moving.has(i.key) && i.kind === 'room' && i.geometry)
  const out: string[] = []
  for (const it of items) {
    if (!it.geometry || moving.has(it.key) || it.kind === 'room') continue
    if (it.kind === 'container' || it.kind === 'spot') {
      const k = roomKey(it)
      if (k && moving.has(k)) out.push(it.key)
    } else if (it.opening) {
      const c = center(it.geometry)
      if (roomItems.some((r) => onOutline(r.geometry!, c.x, c.y))) out.push(it.key)
    } else {
      const r = roomUnder(items, it.geometry)
      if (r && moving.has(r.key)) out.push(it.key)
    }
  }
  return out
}

/** Whether box b lies wholly inside box a. */
export function inside(a: Box, b: Box): boolean {
  return b.x >= a.x && b.y >= a.y && b.x + b.w <= a.x + a.w && b.y + b.h <= a.y + a.h
}

/** Drag-and-drop types: a place's id (a tile), or a template's key (a preset). */
export const DRAG_PLACE = 'application/x-hearth-place'
export const DRAG_TEMPLATE = 'application/x-hearth-template'

/** Drags a handle of a box to the point x, y, keeping the opposite sides where they were. */
export function resize(g: Geometry, handle: Handle, x: number, y: number, snapping = true, min = GRID): Geometry {
  const s = (v: number) => round(snapping ? snap(v) : v)
  let left = g.x
  let top = g.y
  let right = g.x + g.w
  let bottom = g.y + g.h
  if (handle.includes('w')) left = Math.min(s(x), right - min)
  if (handle.includes('e')) right = Math.max(s(x), left + min)
  if (handle.includes('n')) top = Math.min(s(y), bottom - min)
  if (handle.includes('s')) bottom = Math.max(s(y), top + min)
  return { ...g, x: round(left), y: round(top), w: round(right - left), h: round(bottom - top) }
}

/** A box from two corners (a drag), snapped. */
export function boxFrom(ax: number, ay: number, bx: number, by: number, snapping = true): Box {
  const s = (v: number) => (snapping ? snap(v) : round(v))
  const x1 = s(Math.min(ax, bx))
  const y1 = s(Math.min(ay, by))
  const x2 = s(Math.max(ax, bx))
  const y2 = s(Math.max(ay, by))
  return { x: x1, y: y1, w: x2 - x1, h: y2 - y1 }
}

/** The box around boxes (undefined for none). */
export function boundsOf(boxes: Box[]): Box | undefined {
  if (!boxes.length) return undefined
  const x1 = Math.min(...boxes.map((b) => b.x))
  const y1 = Math.min(...boxes.map((b) => b.y))
  const x2 = Math.max(...boxes.map((b) => b.x + b.w))
  const y2 = Math.max(...boxes.map((b) => b.y + b.h))
  return { x: x1, y: y1, w: x2 - x1, h: y2 - y1 }
}

/** A view box showing `box` with a margin, shaped to the screen area's width ÷ height. */
export function fit(box: Box, aspect: number, margin = 24): Box {
  let w = box.w + 2 * margin
  let h = box.h + 2 * margin
  if (w / h < aspect) w = h * aspect
  else h = w / aspect
  const c = center(box)
  return { x: c.x - w / 2, y: c.y - h / 2, w, h }
}

/** Inches as feet and inches: 150 → 12′ 6″, 144 → 12′, 8 → 8″. */
export function feet(inches: number): string {
  const total = Math.round(inches)
  const ft = Math.floor(total / 12)
  const inch = total % 12
  if (!ft) return `${inch}″`
  return inch ? `${ft}′ ${inch}″` : `${ft}′`
}

/** The rooms, containers and spots on a level (not bins on shelves), and its drawn shapes. */
export function planItems(level: Place, children: (id: number) => Place[]): PlanItem[] {
  const out: PlanItem[] = []
  const add = (p: Place) =>
    out.push({
      key: `p${p.id}`,
      id: p.id,
      kind: p.kind as Kind,
      name: p.name,
      icon: p.icon,
      color: p.color,
      geometry: p.geometry ? { ...p.geometry } : null,
    })
  for (const c of children(level.id)) {
    if (c.kind === 'room') {
      add(c)
      for (const k of children(c.id)) if (k.kind === 'container' || k.kind === 'spot') add(k)
    } else if (c.kind === 'container' || c.kind === 'spot') {
      add(c)
    }
  }
  for (const s of level.shapes ?? []) out.push(shapeItem(s))
  return out
}

export function shapeItem(s: PlanShape): PlanItem {
  const { key, kind, label, color, solid, ...g } = s
  const it: PlanItem = { key, kind: 'shape', name: label, icon: '', color, solid: !!solid, geometry: g as Geometry }
  if (kind) it.opening = kind
  return it
}

/** Below this many screen pixels on its longest side, an object shows only its icon. */
const TINY_PX = 24
/** A floating label wraps at the object's width, but never narrower or wider than this many
 * characters, and shows at most two lines. */
const LINE_MIN = 10
const LINE_MAX = 18
const MAX_LINES = 2

/** Breaks a name into lines of at most perLine characters at spaces (a word longer than a line is
 * broken inside). Past maxLines, the last line ends in "…". Characters are counted whole, so an
 * emoji is never cut in half. */
export function wrapLabel(text: string, perLine: number, maxLines = MAX_LINES): string[] {
  const len = (t: string) => Array.from(t).length
  const pieces: { t: string; glue: boolean }[] = []
  for (const w of text.trim().split(/\s+/).filter(Boolean)) {
    const chars = Array.from(w)
    for (let k = 0; k < chars.length; k += perLine)
      pieces.push({ t: chars.slice(k, k + perLine).join(''), glue: k > 0 })
  }
  const lines: string[] = []
  let cur = ''
  for (const p of pieces) {
    const next = cur + (cur && !p.glue ? ' ' : '') + p.t
    if (!cur || len(next) <= perLine) cur = next
    else {
      lines.push(cur)
      cur = p.t
    }
  }
  if (cur) lines.push(cur)
  if (lines.length <= maxLines) return lines
  const kept = lines.slice(0, maxLines)
  const last = Array.from(kept[maxLines - 1]!)
  kept[maxLines - 1] = (last.length >= perLine ? last.slice(0, perLine - 1) : last).join('').trimEnd() + '…'
  return kept
}

/** A label floating over a plan object: its name centered on it, whatever its shape or which way it
 * was turned, so a cabinet turned sideways still reads across. Words wrap at about the object's
 * width, onto two lines at most. A spot keeps its icon inside and floats its name just above. ipp
 * is inches per screen pixel; y is the middle of the first line, and each next line is lh lower.
 * Rooms label themselves. */
export function floatLabel(
  it: PlanItem,
  g: Geometry,
  ipp: number,
): { lines: string[]; x: number; y: number; size: number; lh: number } {
  const size = 12 * ipp
  const lh = size * 1.2
  const c = center(g)
  const perLine = Math.min(LINE_MAX, Math.max(LINE_MIN, Math.floor(g.w / ipp / (12 * 0.6))))
  const tiny = Math.max(g.w, g.h) / ipp < TINY_PX
  if (it.kind === 'spot') {
    const lines = tiny ? [] : wrapLabel(it.name, perLine)
    return { lines, x: c.x, y: g.y - 9 * ipp - (lines.length - 1) * lh, size, lh }
  }
  const lines = tiny ? [it.icon] : wrapLabel(it.kind === 'container' ? `${it.icon} ${it.name}` : it.name, perLine)
  return { lines, x: c.x, y: c.y - ((lines.length - 1) * lh) / 2, size, lh }
}

/** Soft fills for rooms without a color of their own, picked by position. */
export const roomFills = ['#f59e0b', '#3b82f6', '#10b981', '#ec4899', '#8b5cf6', '#14b8a6', '#f97316', '#64748b']

/** The order things are drawn in: rooms (biggest first, so a closet inside a bedroom stays on top),
 * then objects, the doorways and windows over the room's walls, then containers and spots. */
export function drawOrder(items: PlanItem[]): PlanItem[] {
  const ranks: Record<Kind, number> = { room: 0, shape: 1, container: 3, spot: 4 }
  const rank = (i: PlanItem) => (i.opening ? 2 : ranks[i.kind])
  return items
    .filter((i) => i.geometry)
    .sort((a, b) => rank(a) - rank(b) || (a.kind === 'room' ? area(b.geometry!) - area(a.geometry!) : 0))
}
