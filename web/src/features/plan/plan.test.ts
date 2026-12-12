import { describe, expect, it } from 'vitest'
import type { Geometry } from '@/api/types'
import {
  boxFrom,
  contains,
  drawOrder,
  feet,
  fit,
  boxBetween,
  carried,
  inside,
  onWall,
  wallsOf,
  floatLabel,
  overlaps,
  wrapLabel,
  footprint,
  ghostAt,
  moveTo,
  resize,
  roomAt,
  turn,
  type PlanItem,
} from './plan'

const rect = (x: number, y: number, w: number, h: number): Geometry => ({ shape: 'rect', x, y, w, h })
const item = (key: string, kind: PlanItem['kind'], g: Geometry | null): PlanItem => ({
  key,
  kind,
  name: key,
  icon: '',
  color: '',
  geometry: g,
})

describe('the floor plan geometry', () => {
  it('knows what is inside a rectangle and a circle', () => {
    expect(contains(rect(10, 10, 100, 50), 110, 60)).toBe(true)
    expect(contains(rect(10, 10, 100, 50), 111, 60)).toBe(false)
    const circle: Geometry = { shape: 'ellipse', x: 0, y: 0, w: 100, h: 100 }
    expect(contains(circle, 50, 0)).toBe(true)
    expect(contains(circle, 5, 5)).toBe(false)
  })

  it('finds the smallest drawn room under a point', () => {
    const items = [
      item('bedroom', 'room', rect(0, 0, 200, 150)),
      item('closet', 'room', rect(150, 0, 50, 40)),
      item('table', 'shape', rect(0, 0, 300, 300)),
      item('attic', 'room', null),
    ]
    expect(roomAt(items, 50, 50)?.key).toBe('bedroom')
    expect(roomAt(items, 170, 20)?.key).toBe('closet')
    expect(roomAt(items, 250, 250)).toBeUndefined()
  })

  it('turns a container a quarter turn about its middle', () => {
    const g = turn({ ...rect(0, 0, 40, 20), front: 'bottom' })
    expect(g).toEqual({ shape: 'rect', x: 10, y: -10, w: 20, h: 40, front: 'left' })
    expect(turn(turn(turn(g)))).toEqual({ shape: 'rect', x: 0, y: 0, w: 40, h: 20, front: 'bottom' })
  })

  it('sizes a new container from its real size', () => {
    expect(footprint({ w: 40, h: 36, d: 18 }, 'front')).toEqual([40, 18])
    expect(footprint({ w: 70, h: 180, d: 0 }, 'top')).toEqual([70, 180])
    expect(footprint({ w: 48, h: 24, d: 0 }, 'front')).toEqual([48, 4])
    expect(footprint(null, 'front')).toEqual([36, 24])
  })

  it('snaps moves, drags and resizes to the 6-inch grid', () => {
    expect(moveTo(rect(0, 0, 10, 10), 14, 16)).toMatchObject({ x: 12, y: 18 })
    expect(moveTo(rect(0, 0, 10, 10), 14, 16, false)).toMatchObject({ x: 14, y: 16 })
    expect(boxFrom(100, 50, 10, 4)).toEqual({ x: 12, y: 6, w: 90, h: 42 })
    const g = rect(0, 0, 60, 60)
    expect(resize(g, 'se', 100, 31)).toMatchObject({ x: 0, y: 0, w: 102, h: 30 })
    expect(resize(g, 'nw', 20, 20)).toMatchObject({ x: 18, y: 18, w: 42, h: 42 })
    // Never smaller than the grid, and the far side stays put.
    expect(resize(g, 'w', 200, 0)).toMatchObject({ x: 54, w: 6 })
  })

  it('fits a box to the screen with a margin', () => {
    expect(fit({ x: 0, y: 0, w: 100, h: 100 }, 2, 0)).toEqual({ x: -50, y: 0, w: 200, h: 100 })
    expect(fit({ x: 0, y: 0, w: 100, h: 100 }, 0.5, 10)).toEqual({ x: -10, y: -70, w: 120, h: 240 })
  })

  it('writes lengths in feet and inches', () => {
    expect(feet(150)).toBe('12′ 6″')
    expect(feet(144)).toBe('12′')
    expect(feet(8)).toBe('8″')
  })

  it('draws rooms first, biggest first, and leaves out what is not on the plan', () => {
    const order = drawOrder([
      item('cat bowl', 'spot', rect(0, 0, 18, 18)),
      item('hutch', 'container', rect(0, 0, 40, 18)),
      item('closet', 'room', rect(0, 0, 40, 40)),
      item('bedroom', 'room', rect(0, 0, 200, 150)),
      item('stairs', 'shape', rect(0, 0, 40, 100)),
      item('attic', 'room', null),
    ]).map((i) => i.key)
    expect(order).toEqual(['bedroom', 'closet', 'stairs', 'hutch', 'cat bowl'])
  })
})

describe('floating labels', () => {
  const hutch: PlanItem = {
    key: 'p1',
    kind: 'container',
    name: 'Hutch',
    icon: '🗄️',
    color: '',
    geometry: rect(0, 0, 18, 40),
  }
  it('gives a turned, narrow container its full name, centered', () => {
    // 18 inches wide at half an inch per pixel is 36 px: too narrow for the name, which floats over.
    const l = floatLabel(hutch, hutch.geometry!, 0.5)
    expect(l).toMatchObject({ lines: ['🗄️ Hutch'], x: 9, y: 20 })
  })
  it('shows only the icon when the object is tiny on screen', () => {
    expect(floatLabel(hutch, hutch.geometry!, 4).lines).toEqual(['🗄️'])
  })
  it("floats a spot's name above it, and wraps long names onto two lines", () => {
    const spot: PlanItem = {
      key: 'p2',
      kind: 'spot',
      name: 'Cat bowl',
      icon: '📍',
      color: '',
      geometry: rect(100, 100, 18, 18),
    }
    const l = floatLabel(spot, spot.geometry!, 0.5)
    expect(l.lines).toEqual(['Cat bowl'])
    expect(l.y).toBeLessThan(100)
    const long = { ...hutch, name: 'The very long name of a cabinet in the hall' }
    const w = floatLabel(long, long.geometry!, 0.5)
    expect(w.lines).toHaveLength(2)
    expect(w.lines[1]).toMatch(/…$/)
    // Two lines sit evenly about the middle.
    expect(w.y).toBeCloseTo(20 - w.lh / 2)
  })
  it('wraps at spaces, breaks words too long for a line, and ends past two lines with …', () => {
    expect(wrapLabel('Kitchen cabinet', 10)).toEqual(['Kitchen', 'cabinet'])
    expect(wrapLabel('Hall closet', 18)).toEqual(['Hall closet'])
    expect(wrapLabel('Supercalifragilistic', 10)).toEqual(['Supercalif', 'ragilistic'])
    expect(wrapLabel('Big blue tote of winter hats and gloves', 12)).toEqual(['Big blue', 'tote of…'])
    expect(wrapLabel('Coats and boots by door', 10)).toEqual(['Coats and', 'boots by…'])
  })
})

describe('putting something down', () => {
  it('centers a container on the pointer, snapped, facing down', () => {
    const g = ghostAt('container', { w: 40, h: 36, d: 18 }, 'front', 100, 100)
    expect(g).toEqual({ shape: 'rect', x: 78, y: 90, w: 40, h: 18, front: 'bottom' })
  })
  it('turns it: width and depth swap and the front moves on', () => {
    const g = ghostAt('container', { w: 40, h: 36, d: 18 }, 'front', 100, 100, 1)
    expect(g).toMatchObject({ w: 18, h: 40, front: 'left' })
  })
  it('makes a spot a small circle', () => {
    expect(ghostAt('spot', null, 'front', 30, 30)).toMatchObject({ shape: 'ellipse', w: 18, h: 18 })
  })
})

describe('selecting with a box', () => {
  it('spans two corners either way, and picks up whatever it touches', () => {
    expect(boxBetween({ x: 10, y: 40 }, { x: 0, y: 20 })).toEqual({ x: 0, y: 20, w: 10, h: 20 })
    const b = { x: 0, y: 0, w: 10, h: 10 }
    expect(overlaps(b, { x: 8, y: 8, w: 20, h: 20 })).toBe(true)
    expect(overlaps(b, { x: 11, y: 0, w: 5, h: 5 })).toBe(false)
  })
})

describe('doorways and windows', () => {
  const kitchen: PlanItem = {
    key: 'p1',
    id: 1,
    kind: 'room',
    name: 'Kitchen',
    icon: '',
    color: '',
    geometry: rect(0, 0, 120, 96),
  }
  const walls = wallsOf([kitchen], { w: 240, h: 192 })
  it('lie along the nearest wall, centered where clicked, never past its ends', () => {
    // Clicked just inside the kitchen's bottom wall (y 96): a 36-inch doorway along it.
    expect(onWall(36, 60, 92, walls, 24)).toEqual({ shape: 'rect', x: 42, y: 93, w: 36, h: 6 })
    // Near the right wall (x 120), close to its top end: it stops at the corner.
    expect(onWall(36, 116, 10, walls, 24)).toEqual({ shape: 'rect', x: 117, y: 0, w: 6, h: 36 })
    // Out in the middle of the room: no wall within reach.
    expect(onWall(36, 60, 48, walls, 24)).toBeUndefined()
  })
  it("move with their room, as do the room's furniture and objects, but not the neighbor's", () => {
    const items: PlanItem[] = [
      kitchen,
      { key: 'p2', id: 2, kind: 'room', name: 'Den', icon: '', color: '', geometry: rect(120, 0, 120, 96) },
      { key: 'p3', id: 3, kind: 'container', name: 'Hutch', icon: '', color: '', geometry: rect(0, 40, 18, 40) },
      { key: 'p4', id: 4, kind: 'container', name: 'Desk', icon: '', color: '', geometry: rect(150, 10, 40, 20) },
      { key: 's1', kind: 'shape', name: 'Island', icon: '', color: '', geometry: rect(40, 30, 40, 24) },
      { key: 's2', kind: 'shape', opening: 'door', name: '', icon: '', color: '', geometry: rect(42, 93, 36, 6) },
      { key: 's3', kind: 'shape', opening: 'window', name: '', icon: '', color: '', geometry: rect(237, 20, 6, 36) },
    ]
    const roomOf: Record<string, string> = { p3: 'p1', p4: 'p2' }
    expect(carried(items, ['p1'], (i) => roomOf[i.key]).sort()).toEqual(['p3', 's1', 's2'])
    expect(carried(items, ['p2'], (i) => roomOf[i.key]).sort()).toEqual(['p4', 's3'])
  })
  it('a selection box picks only what lies wholly inside it', () => {
    expect(inside({ x: 0, y: 0, w: 100, h: 100 }, { x: 10, y: 10, w: 20, h: 20 })).toBe(true)
    expect(inside({ x: 0, y: 0, w: 100, h: 100 }, { x: 90, y: 10, w: 20, h: 20 })).toBe(false)
  })
})
