// Every item in the house, grouped by place. Like places, the whole list is small enough to keep in
// the browser; changes reload it, and other tabs' changes arrive through the live stream.
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api } from '@/api/client'
import { listen } from '@/api/live'
import type { HearthEvent, Item, ItemChange } from '@/api/types'

/** "×12" for a counted item, nothing otherwise. */
export const countText = (it: Pick<Item, 'count'>) =>
  it.count === null || it.count === undefined ? '' : `×${it.count}`

export const useItems = defineStore('items', () => {
  const all = ref<Item[]>([])
  const loaded = ref(false)

  const byPlace = computed(() => {
    const m = new Map<number, Item[]>()
    for (const it of all.value) {
      if (!m.has(it.placeId)) m.set(it.placeId, [])
      m.get(it.placeId)!.push(it)
    }
    for (const list of m.values()) list.sort((a, b) => a.sort - b.sort || a.id - b.id)
    return m
  })
  const inPlace = (id: number | null | undefined) => (id ? (byPlace.value.get(id) ?? []) : [])
  const get = (id: number | null | undefined) => all.value.find((i) => i.id === id)

  let watching = false
  async function load() {
    all.value = await api.get<Item[]>('/items')
    loaded.value = true
    if (!watching) {
      watching = true
      let pending: ReturnType<typeof setTimeout> | null = null
      const reload = () => {
        if (pending) clearTimeout(pending)
        pending = setTimeout(() => load().catch(() => {}), 150)
      }
      // Items change themselves, and move when layouts change or places are removed.
      listen(
        'events',
        (m) => {
          const t = (m.data as HearthEvent).type
          if (t.startsWith('item.') || t === 'place.layout' || t === 'place.deleted') reload()
        },
        reload,
      )
    }
  }

  async function add(placeId: number, lines: string[]): Promise<Item[]> {
    const out = await api.post<Item[]>(`/places/${placeId}/items`, { lines })
    await load()
    return out
  }
  async function save(id: number, ch: ItemChange): Promise<Item> {
    const out = await api.put<Item>(`/items/${id}`, ch)
    await load()
    return out
  }
  async function remove(id: number) {
    await api.del(`/items/${id}`)
    await load()
  }

  return { all, loaded, byPlace, inPlace, get, load, add, save, remove }
})
