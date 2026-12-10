// Every place in the house, as a tree. The list is small enough (hundreds, maybe a few thousand) to
// keep whole in the browser; changes reload it. Other tabs' changes arrive through the live stream.
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api } from '@/api/client'
import { listen } from '@/api/live'
import type {
  HearthEvent,
  LayoutChange,
  LayoutResult,
  NewPlace,
  Place,
  PlaceChange,
  PlaceKind,
  Template,
} from '@/api/types'

export const kindLabels: Record<PlaceKind, string> = {
  level: 'Level',
  room: 'Room',
  container: 'Container',
  compartment: 'Compartment',
  spot: 'Spot',
}

/** What may go directly in a place of each kind (compartments come from layouts). */
export const childKinds: Record<PlaceKind | 'top', PlaceKind[]> = {
  top: ['level'],
  level: ['room'],
  room: ['container', 'spot'],
  container: ['container'],
  compartment: ['container'],
  spot: [],
}

export const usePlaces = defineStore('places', () => {
  const all = ref<Place[]>([])
  const loaded = ref(false)
  const templates = ref<Template[]>([])

  const byId = computed(() => new Map(all.value.map((p) => [p.id, p])))
  const kids = computed(() => {
    const m = new Map<number, Place[]>()
    for (const p of all.value) {
      const k = p.parentId ?? 0
      if (!m.has(k)) m.set(k, [])
      m.get(k)!.push(p)
    }
    for (const list of m.values()) list.sort((a, b) => a.sort - b.sort || a.id - b.id)
    return m
  })

  let watching = false
  async function load() {
    all.value = await api.get<Place[]>('/places')
    loaded.value = true
    if (!watching) {
      watching = true
      // Another tab or device changed a place: reload (cheap at household scale).
      let pending: ReturnType<typeof setTimeout> | null = null
      listen(
        'events',
        (m) => {
          const type = (m.data as HearthEvent).type
          if (!type.startsWith('place.')) return
          if (pending) clearTimeout(pending)
          pending = setTimeout(() => load().catch(() => {}), 150)
        },
        () => load().catch(() => {}),
      )
    }
  }

  async function loadTemplates() {
    if (!templates.value.length) templates.value = await api.get<Template[]>('/templates')
    return templates.value
  }

  const get = (id: number | null | undefined) => (id ? byId.value.get(id) : undefined)
  const children = (id: number | null | undefined) => kids.value.get(id ?? 0) ?? []

  /** The place and its ancestors, from the top (a level) down. */
  function path(id: number | null | undefined): Place[] {
    const out: Place[] = []
    let p = get(id)
    while (p) {
      out.unshift(p)
      p = get(p.parentId)
    }
    return out
  }

  /** "Kitchen › Hutch › Left door": the path without the level, for answers and labels. */
  function pathText(id: number | null | undefined, from: 'level' | 'room' = 'room'): string {
    const ps = path(id)
    return (from === 'room' ? ps.filter((p) => p.kind !== 'level') : ps).map((p) => p.name).join(' › ')
  }

  /** Everything inside a place (not compartments) at any depth: how much a delete would remove. */
  function countInside(id: number): number {
    let n = 0
    for (const c of children(id)) n += (c.kind === 'compartment' ? 0 : 1) + countInside(c.id)
    return n
  }

  async function add(np: NewPlace): Promise<Place> {
    const p = await api.post<Place>('/places', np)
    await load()
    return p
  }

  async function save(id: number, ch: PlaceChange): Promise<Place> {
    const p = await api.put<Place>(`/places/${id}`, ch)
    await load()
    return p
  }

  /** The editable fields of a place, to change and send back with save. */
  function changeOf(p: Place): PlaceChange {
    return {
      parentId: p.parentId,
      name: p.name,
      aliases: [...p.aliases],
      icon: p.icon,
      color: p.color,
      view: p.view,
      size: p.size ? { ...p.size } : null,
      photoId: p.photoId,
      photoFit: p.photoFit ? { ...p.photoFit } : null,
      role: p.role,
      notes: p.notes,
    }
  }

  async function saveLayout(id: number, ch: LayoutChange): Promise<LayoutResult> {
    const res = await api.put<LayoutResult>(`/places/${id}/layout`, ch)
    await load()
    return res
  }

  async function applyTemplate(id: number, template: string): Promise<LayoutResult> {
    const res = await api.post<LayoutResult>(`/places/${id}/template`, { template })
    await load()
    return res
  }

  async function remove(id: number, withContents = false) {
    await api.del(`/places/${id}`, { withContents: withContents || undefined })
    await load()
  }

  async function reorder(parentId: number | null, ids: number[]) {
    await api.put(`/places/order`, { parentId, ids })
    await load()
  }

  return {
    all,
    loaded,
    templates,
    load,
    loadTemplates,
    get,
    children,
    path,
    pathText,
    countInside,
    add,
    save,
    changeOf,
    saveLayout,
    applyTemplate,
    remove,
    reorder,
  }
})

/** The URL of a stored photo (or its thumbnail). */
export function photoUrl(id: number | null | undefined, thumb = false): string | undefined {
  if (!id) return undefined
  return `/api/v1/photos/${id}${thumb ? '?size=thumb' : ''}`
}
