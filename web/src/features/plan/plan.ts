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
  const { key, label, color, solid, ...g } = s
  return { key, kind: 'shape', name: label, icon: '', color, solid: !!solid, geometry: g as Geometry }
}

/** The longest label a plan shows before cutting it. */
const LABEL_MAX = 28
/** Below this many screen pixels on its longest side, an object shows only its icon. */
const TINY_PX = 24

/** A label floating over a plan object: its full name centered on it, whatever its shape or which
 * way it was turned, so a cabinet turned sideways still reads across. A spot keeps its icon inside
 * and floats its name just above. ipp is inches per screen pixel. Rooms label themselves. */
export function floatLabel(
  it: PlanItem,
  g: Geometry,
  ipp: number,
): { text: string; x: number; y: number; size: number } {
  const size = 12 * ipp
  const c = center(g)
  const cut = (t: string) => {
    const chars = Array.from(t.trim())
    return chars.length <= LABEL_MAX ? chars.join('') : chars.slice(0, LABEL_MAX - 1).join('') + '…'
  }
  const tiny = Math.max(g.w, g.h) / ipp < TINY_PX
  if (it.kind === 'spot') {
    return { text: tiny ? '' : cut(it.name), x: c.x, y: g.y - 9 * ipp, size }
  }
  const text = tiny ? it.icon : cut(it.kind === 'container' ? `${it.icon} ${it.name}` : it.name)
  return { text, x: c.x, y: c.y, size }
}

/** Soft fills for rooms without a color of their own, picked by position. */
export const roomFills = ['#f59e0b', '#3b82f6', '#10b981', '#ec4899', '#8b5cf6', '#14b8a6', '#f97316', '#64748b']

/** The order things are drawn in: rooms (biggest first, so a closet inside a bedroom stays on top),
 * then shapes, containers and spots. */
export function drawOrder(items: PlanItem[]): PlanItem[] {
  const rank: Record<Kind, number> = { room: 0, shape: 1, container: 2, spot: 3 }
  return items
    .filter((i) => i.geometry)
    .sort((a, b) => rank[a.kind] - rank[b.kind] || (a.kind === 'room' ? area(b.geometry!) - area(a.geometry!) : 0))
}
