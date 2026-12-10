import { describe, expect, it } from 'vitest'
import type { Place } from '@/api/types'
import { ease, lerpBox, searchPlaces } from './camera'

const place = (id: number, name: string, kind: Place['kind'] = 'container', aliases: string[] = []) =>
  ({ id, name, kind, aliases }) as Place

describe('the camera', () => {
  it('eases from 0 to 1', () => {
    expect(ease(0)).toBe(0)
    expect(ease(1)).toBe(1)
    expect(ease(0.5)).toBeCloseTo(0.5)
    expect(ease(0.25)).toBeLessThan(0.25)
  })
  it('moves part of the way between boxes', () => {
    expect(lerpBox({ x: 0, y: 0, w: 100, h: 50 }, { x: 100, y: 50, w: 50, h: 25 }, 0.5)).toEqual({
      x: 50,
      y: 25,
      w: 75,
      h: 37.5,
    })
  })
})

describe('quick search', () => {
  const all = [
    place(1, 'Hutch', 'container', ['pet pantry']),
    place(2, 'Pantry'),
    place(3, 'Left door', 'compartment'),
    place(4, 'Kid A’s room', 'room'),
    place(5, 'Front door', 'spot'),
  ]
  it('finds names and other names, best matches first', () => {
    expect(searchPlaces(all, 'pantry').map((p) => p.id)).toEqual([2, 1])
    expect(searchPlaces(all, 'pet').map((p) => p.id)).toEqual([1])
    expect(searchPlaces(all, 'room').map((p) => p.id)).toEqual([4])
  })
  it('puts named things before compartments', () => {
    expect(searchPlaces(all, 'door').map((p) => p.id)).toEqual([5, 3])
  })
  it('finds nothing for an empty query', () => {
    expect(searchPlaces(all, '  ')).toEqual([])
  })
})
