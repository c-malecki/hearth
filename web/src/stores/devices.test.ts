import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, describe, expect, it } from 'vitest'
import type { Node } from '@/api/types'
import { useDevices } from './devices'

const node = (over: Partial<Node>): Node => ({
  id: 1,
  hwid: 'c6-1',
  name: 'Hutch jewels',
  virtual: false,
  leds: 3,
  placeId: 10,
  firmware: '0.1.0',
  lastSeen: null,
  online: true,
  segments: [
    { led: 0, placeId: 11 },
    { led: 2, placeId: 13 },
  ],
  ...over,
})

describe('jewels', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it("shows what the hub sent a real node, and a virtual node's own report", () => {
    const d = useDevices()
    d.lit = {
      signals: [],
      leds: [{ nodeId: 1, led: 2, pattern: 'breathe', color: '#2563eb', until: '' }],
    }
    const real = d.jewelsOf(node({}))
    expect(real.map((j) => j.placeId)).toEqual([11, null, 13])
    expect(real[2]!.lit).toEqual({ pattern: 'breathe', color: '#2563eb' })
    // Offline, nothing it was sent can be showing.
    expect(d.jewelsOf(node({ online: false }))[2]!.lit).toBeNull()
    // A virtual node says what it shows itself (here, mapping: jewel 1 white).
    const v = d.jewelsOf(
      node({ virtual: true, jewels: { mode: 'map', leds: [{ led: 1, pattern: 'glow', color: '#ffffff' }] } }),
    )
    expect(v.map((j) => j.lit?.color ?? null)).toEqual([null, '#ffffff', null])
  })

  it("finds a container's jewels by the place each marks", () => {
    const d = useDevices()
    d.nodes = [node({}), node({ id: 2, placeId: 20, segments: [{ led: 0, placeId: 21 }] })]
    expect([...d.jewelsOn(10).keys()]).toEqual([11, 13])
    expect([...d.jewelsOn(20).keys()]).toEqual([21])
    expect(d.jewelsOn(30).size).toBe(0)
  })
})
