// Device nodes and what's lit. Jewel nodes (an ESP32 with LED jewels on one container) are adopted
// and mapped on the Devices page; "Show me" lights the jewels marking a place. Both lists are small
// and kept in the browser; the live stream says when they change.
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api } from '@/api/client'
import { listen } from '@/api/live'
import type { Lit, LitLED, Node, NodeList, Showing, Signal, VirtualJewels, Waiting } from '@/api/types'

/** One jewel and what it shows now (null: off). */
export interface Jewel {
  nodeId: number
  led: number
  placeId: number | null
  lit: { pattern: string; color: string } | null
}

export const useDevices = defineStore('devices', () => {
  const nodes = ref<Node[]>([])
  const waiting = ref<Waiting[]>([])
  const mqtt = ref('')
  const lit = ref<Lit>({ signals: [], leds: [] })
  const loaded = ref(false)

  const watchedVirtual = new Map<number, () => void>()
  let watching = false
  async function load() {
    const l = await api.get<NodeList>('/nodes')
    nodes.value = l.nodes
    waiting.value = l.waiting
    mqtt.value = l.mqtt
    loaded.value = true
    // A virtual node's jewels arrive on its own topic.
    for (const n of l.nodes) {
      if (n.virtual && !watchedVirtual.has(n.id))
        watchedVirtual.set(
          n.id,
          listen(`node:${n.id}`, (m) => {
            const node = nodes.value.find((x) => x.id === n.id)
            if (node) node.jewels = m.data as VirtualJewels
          }),
        )
    }
    for (const [id, stop] of watchedVirtual)
      if (!l.nodes.some((n) => n.id === id && n.virtual)) {
        stop()
        watchedVirtual.delete(id)
      }
    if (!watching) {
      watching = true
      let pending: ReturnType<typeof setTimeout> | null = null
      const reload = () => {
        if (pending) clearTimeout(pending)
        pending = setTimeout(() => load().catch(() => {}), 100)
      }
      listen('nodes', reload, reload)
    }
  }

  let watchingLit = false
  async function loadLit() {
    lit.value = await api.get<Lit>('/signals')
    if (!watchingLit) {
      watchingLit = true
      listen(
        'signals',
        (m) => (lit.value = m.data as Lit),
        () => loadLit().catch(() => {}),
      )
    }
  }

  /** The Show me signal on a place, if it's being shown. */
  const shown = (placeId: number): Signal | undefined => lit.value.signals.find((s) => s.placeId === placeId)
  const ledLit = (nodeId: number, led: number): LitLED | undefined =>
    lit.value.leds.find((l) => l.nodeId === nodeId && l.led === led)

  /** Every jewel of a node and what it shows: a virtual node's own report, else what the hub sent. */
  function jewelsOf(n: Node): Jewel[] {
    return Array.from({ length: n.leds }, (_, led) => {
      const seg = n.segments.find((s) => s.led === led)
      let shows: Jewel['lit'] = null
      if (n.virtual) {
        const j = n.jewels?.leds.find((x) => x.led === led)
        if (j) shows = { pattern: j.pattern, color: j.color }
      } else if (n.online) {
        const l = ledLit(n.id, led)
        if (l) shows = { pattern: l.pattern, color: l.color }
      }
      return { nodeId: n.id, led, placeId: seg?.placeId ?? null, lit: shows }
    })
  }

  /** The jewels on a container, by the place each marks (a compartment, or the container). */
  const jewelsOn = (containerId: number) => {
    const m = new Map<number, Jewel>()
    for (const n of nodes.value)
      if (n.placeId === containerId) for (const j of jewelsOf(n)) if (j.placeId) m.set(j.placeId, j)
    return m
  }
  const anyJewels = computed(() => nodes.value.some((n) => n.segments.length))

  async function show(placeId: number): Promise<Showing> {
    const out = await api.post<Showing>(`/places/${placeId}/show`)
    await loadLit()
    return out
  }
  async function stopShowing(placeId: number) {
    await api.del(`/places/${placeId}/show`)
    await loadLit()
  }

  async function adopt(hwid: string, name: string, placeId: number) {
    const n = await api.post<Node>('/nodes', { hwid, name, placeId })
    await load()
    return n
  }
  async function save(id: number, name: string, placeId: number) {
    await api.put<Node>(`/nodes/${id}`, { name, placeId })
    await load()
  }
  async function mapLED(id: number, led: number, placeId: number) {
    await api.put<Node>(`/nodes/${id}/leds/${led}`, { placeId })
    await load()
  }
  const identify = (id: number) => api.post<void>(`/nodes/${id}/identify`)
  const mapStep = (id: number, led: number | null) => api.post<void>(`/nodes/${id}/map-step`, { led })
  async function remove(id: number) {
    await api.del(`/nodes/${id}`)
    await load()
  }
  async function addVirtual(leds: number) {
    const out = await api.post<{ hwid: string }>('/nodes/virtual', { leds })
    return out.hwid
  }

  return {
    nodes,
    waiting,
    mqtt,
    lit,
    loaded,
    anyJewels,
    load,
    loadLit,
    shown,
    ledLit,
    jewelsOf,
    jewelsOn,
    show,
    stopShowing,
    adopt,
    save,
    mapLED,
    identify,
    mapStep,
    remove,
    addVirtual,
  }
})
