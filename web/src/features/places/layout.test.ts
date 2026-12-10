import { describe, expect, it } from 'vitest'
import type { Cell } from '@/api/types'
import { leaves, merge, moveDivider, remove, setLeaf, split, splits, storageCount } from './layout'

const drawer = (placeId: number): Cell => ({ key: `k${placeId}`, type: 'drawer', placeId })

describe('leaves and splits', () => {
  const root: Cell = {
    split: 'rows',
    sizes: [1, 3],
    children: [drawer(1), { split: 'cols', sizes: [1, 1], children: [drawer(2), drawer(3)] }],
  }
  it('places leaves in reading order', () => {
    const ls = leaves(root)
    expect(ls.map((l) => l.cell.placeId)).toEqual([1, 2, 3])
    expect(ls[0]!.rect).toEqual({ x: 0, y: 0, w: 1, h: 0.25 })
    expect(ls[2]!.rect).toEqual({ x: 0.5, y: 0.25, w: 0.5, h: 0.75 })
    expect(ls[2]!.path).toEqual([1, 1])
  })
  it('lists splits with their parts', () => {
    const ss = splits(root)
    expect(ss).toHaveLength(2)
    expect(ss[1]!.parts.map((p) => p.x)).toEqual([0, 0.5])
  })
})

describe('editing', () => {
  it('splits a leaf, keeping its compartment in the first part', () => {
    const out = split(drawer(7), [], 'rows', 3)
    const ls = leaves(out)
    expect(ls).toHaveLength(3)
    expect(ls[0]!.cell.placeId).toBe(7)
    expect(ls[1]!.cell.placeId).toBeUndefined()
    expect(ls[1]!.cell.type).toBe('drawer')
    expect(out.sizes).toEqual([1, 1, 1])
  })
  it('splitting a split the same way adds parts', () => {
    const two = split(drawer(1), [], 'cols', 2)
    const four = split(two, [], 'cols', 4)
    expect(four.children).toHaveLength(4)
  })
  it('never changes the tree it was given', () => {
    const root = split(drawer(1), [], 'rows', 2)
    const before = JSON.stringify(root)
    split(root, [1], 'cols', 2)
    remove(root, [0])
    setLeaf(root, [0], { name: 'x' })
    expect(JSON.stringify(root)).toBe(before)
  })
  it('removing a part of a two-way split collapses it', () => {
    const root = split(drawer(1), [], 'rows', 2)
    const { root: out, select } = remove(root, [1])
    expect(out.split).toBeUndefined()
    expect(out.placeId).toBe(1)
    expect(select).toEqual([])
  })
  it('merging keeps the first compartment', () => {
    const root: Cell = { split: 'cols', sizes: [1, 1], children: [drawer(4), drawer(5)] }
    const out = merge(root, [])
    expect(out.placeId).toBe(4)
    expect(storageCount(out)).toBe(1)
  })
  it('moves a divider within the pair, within limits', () => {
    const root: Cell = { split: 'cols', sizes: [1, 1, 2], children: [drawer(1), drawer(2), drawer(3)] }
    expect(moveDivider(root, [], 0, 0.25).sizes).toEqual([0.5, 1.5, 2])
    expect(moveDivider(root, [], 0, 1).sizes).toEqual([1.9, 0.1, 2])
  })
  it('gaps are not storage', () => {
    const root = setLeaf(split(drawer(1), [], 'rows', 3), [1], { type: 'gap' })
    expect(storageCount(root)).toBe(2)
  })
})
