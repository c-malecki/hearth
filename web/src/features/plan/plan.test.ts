import { describe, expect, it } from 'vitest'
import type { Geometry } from '@/api/types'
import { boxFrom, contains, drawOrder, feet, fit, footprint, moveTo, resize, roomAt, turn, type PlanItem } from './plan'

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
