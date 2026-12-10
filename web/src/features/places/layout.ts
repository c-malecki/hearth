// Working with a container's layout (a split tree of Cells) in the browser: where each cell sits,
// and the editor's operations. Every operation returns a new tree and never changes the one given,
// so the editor can keep an undo history. The server (internal/layout) checks and names the result.
import type { Cell, CellType, TemplateCell } from '@/api/types'

export interface Rect {
  x: number
  y: number
  w: number
  h: number
}

/** A cell's address: child indexes from the root. */
export type Path = number[]

export interface Placed {
  cell: Cell
  path: Path
  rect: Rect
}

export interface SplitPlaced extends Placed {
  /** The rectangles of the split's children, in order. */
  parts: Rect[]
}

export const isLeaf = (c: Cell) => !c.split

/** Every leaf in reading order, with where it sits (fractions of the whole, from the top left). */
export function leaves(root: Cell): Placed[] {
  const out: Placed[] = []
  walk(root, (p) => isLeaf(p.cell) && out.push(p))
  return out
}

/** Every split, with its children's rectangles (for drawing and dragging the dividers). */
export function splits(root: Cell): SplitPlaced[] {
  const out: SplitPlaced[] = []
  walk(root, (p) => {
    if (!isLeaf(p.cell)) out.push({ ...p, parts: partRects(p.cell, p.rect) })
  })
  return out
}

function partRects(c: Cell, r: Rect): Rect[] {
  const sizes = c.sizes ?? []
  const total = sizes.reduce((a, b) => a + b, 0) || 1
  let at = 0
  return sizes.map((s) => {
    const part = s / total
    const cr =
      c.split === 'rows' ? { ...r, y: r.y + at * r.h, h: part * r.h } : { ...r, x: r.x + at * r.w, w: part * r.w }
    at += part
    return cr
  })
}

/** Calls fn for every cell, parents before children. */
export function walk(root: Cell, fn: (p: Placed) => void) {
  const go = (c: Cell, path: Path, r: Rect) => {
    fn({ cell: c, path, rect: r })
    if (isLeaf(c)) return
    const parts = partRects(c, r)
    c.children?.forEach((ch, i) => go(ch, [...path, i], parts[i]!))
  }
  go(root, [], { x: 0, y: 0, w: 1, h: 1 })
}

export function at(root: Cell, path: Path): Cell | undefined {
  let c: Cell | undefined = root
  for (const i of path) c = c?.children?.[i]
  return c
}

export const samePath = (a: Path | null | undefined, b: Path | null | undefined) =>
  !!a && !!b && a.length === b.length && a.every((v, i) => v === b[i])

export function clone<T>(c: T): T {
  return JSON.parse(JSON.stringify(c))
}

export function newKey(): string {
  return Math.random().toString(16).slice(2, 12)
}

/** Returns a copy of root with the cell at path replaced by what fn returns for it. */
function replace(root: Cell, path: Path, fn: (c: Cell) => Cell): Cell {
  if (!path.length) return fn(clone(root))
  const out = clone(root)
  const parent = at(out, path.slice(0, -1))!
  const i = path[path.length - 1]!
  parent.children![i] = fn(parent.children![i]!)
  return out
}

/**
 * Splits the cell at path into n parts (rows: stacked; cols: side by side). A leaf's compartment and
 * name stay with the first part, so whatever is in it stays put; the new parts get its type.
 * Splitting a split the same way just adds parts to it.
 */
export function split(root: Cell, path: Path, dir: 'rows' | 'cols', n: number): Cell {
  return replace(root, path, (c) => {
    if (!isLeaf(c) && c.split === dir) {
      const extra = n - (c.children?.length ?? 0)
      const avg = (c.sizes ?? []).reduce((a, b) => a + b, 0) / (c.sizes?.length || 1)
      for (let i = 0; i < extra; i++) {
        c.children!.push({ key: newKey(), type: lastLeafType(c) })
        c.sizes!.push(avg)
      }
      return c
    }
    const children: Cell[] = [c]
    const type = isLeaf(c) ? (c.type ?? 'open') : lastLeafType(c)
    for (let i = 1; i < n; i++) children.push({ key: newKey(), type })
    return { split: dir, sizes: children.map(() => 1), children }
  })
}

function lastLeafType(c: Cell): CellType {
  const ls = leaves(c)
  return ls[ls.length - 1]?.cell.type ?? 'open'
}

/**
 * Removes the cell at path (not the root). A split left with one part becomes that part. Returns
 * the new tree and the path of the neighbor to select next.
 */
export function remove(root: Cell, path: Path): { root: Cell; select: Path } {
  if (!path.length) return { root, select: [] }
  const parentPath = path.slice(0, -1)
  const i = path[path.length - 1]!
  let select = parentPath
  const out = replace(root, parentPath, (p) => {
    p.children!.splice(i, 1)
    p.sizes!.splice(i, 1)
    if (p.children!.length === 1) return p.children![0]!
    select = [...parentPath, Math.max(0, i - 1)]
    return p
  })
  return { root: out, select }
}

/**
 * Merges a split back into one cell: the first leaf inside it (with its compartment, so its
 * contents stay) takes the whole space. The other compartments are removed by the server, which
 * moves what's in them into the container.
 */
export function merge(root: Cell, path: Path): Cell {
  return replace(root, path, (c) => {
    if (isLeaf(c)) return c
    const first = leaves(c)[0]!.cell
    return { ...first }
  })
}

/** Changes a leaf's type or name. */
export function setLeaf(root: Cell, path: Path, patch: { type?: CellType; name?: string }): Cell {
  return replace(root, path, (c) => {
    if (!isLeaf(c)) return c
    if (patch.type !== undefined) c.type = patch.type
    if (patch.name !== undefined) c.name = patch.name
    return c
  })
}

/** Gives every part of the split at path the same size. */
export function equalize(root: Cell, path: Path): Cell {
  return replace(root, path, (c) => {
    if (!isLeaf(c)) c.sizes = c.sizes!.map(() => 1)
    return c
  })
}

/**
 * Moves the divider between parts i and i+1 of the split at path: `fraction` is where the divider
 * now sits, as a fraction of those two parts together (kept between 5% and 95%).
 */
export function moveDivider(root: Cell, path: Path, i: number, fraction: number): Cell {
  return replace(root, path, (c) => {
    const s = c.sizes!
    const pair = s[i]! + s[i + 1]!
    const f = Math.min(0.95, Math.max(0.05, fraction))
    s[i] = round(pair * f)
    s[i + 1] = round(pair - s[i]!)
    return c
  })
}

const round = (n: number) => Math.round(n * 1000) / 1000

/** Turns a template's tree into a layout (with fresh keys; interiors are the server's job). */
export function fromTemplate(t: TemplateCell): Cell {
  if (!t.split) return { key: newKey(), type: t.type ?? 'open', name: t.name ?? '' }
  return { split: t.split, sizes: [...(t.sizes ?? [])], children: (t.children ?? []).map(fromTemplate) }
}

/** The editor's names for cell types, in the order it offers them. */
export const cellTypes: { type: CellType; label: string }[] = [
  { type: 'drawer', label: 'Drawer' },
  { type: 'door', label: 'Door' },
  { type: 'shelf', label: 'Shelf' },
  { type: 'bin', label: 'Bin' },
  { type: 'cubby', label: 'Cubby' },
  { type: 'hook', label: 'Hook' },
  { type: 'open', label: 'Open space' },
  { type: 'gap', label: 'Not storage' },
]

export function typeLabel(t: CellType | undefined): string {
  return cellTypes.find((c) => c.type === t)?.label ?? 'Open space'
}

/** How many storage compartments (leaves that aren't gaps) a layout has. */
export function storageCount(root: Cell | null | undefined): number {
  return root ? leaves(root).filter((l) => l.cell.type !== 'gap').length : 0
}
