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
  PlanChange,
  PlanResult,
  PlaceChange,
  PlaceKind,
  Template,
} from '@/api/types'

export const kindLabels: Record<PlaceKind, string> = {
  building: 'Building',
  level: 'Level',
  room: 'Room',
  container: 'Container',
  compartment: 'Compartment',
  spot: 'Spot',
}

/** What may go directly in a place of each kind. Compartments come from layouts; below a container
 * there are only items (see holdsItems). */
export const childKinds: Record<PlaceKind | 'top', PlaceKind[]> = {
  top: ['building', 'level'],
  building: ['level'],
  level: ['room', 'container', 'spot'],
  room: ['container', 'spot'],
  container: [],
  compartment: [],
  spot: [],
}

/** Whether items may be kept in a place of this kind. */
export const holdsItems = (k: PlaceKind) => k === 'compartment' || k === 'container' || k === 'room' || k === 'spot'

export const usePlaces = defineStore('places', () => {
  const all = ref<Place[]>([])
  const loaded = ref(false)
  const templates = ref<Template[]>([])
  /** Templates by gallery group, in the server's order (Kitchen first). */
  const templateGroups = computed(() => {
    const groups = new Map<string, Template[]>()
    for (const t of templates.value) groups.set(t.group, [...(groups.get(t.group) ?? []), t])
    return [...groups].map(([group, list]) => ({ group, templates: list }))
  })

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

  /** "Kitchen › Hutch › Left door": the path without the building and level, for answers and labels. */
  function pathText(id: number | null | undefined, from: 'level' | 'room' = 'room'): string {
    const ps = path(id)
    return (from === 'room' ? ps.filter((p) => p.kind !== 'level' && p.kind !== 'building') : ps)
      .map((p) => p.name)
      .join(' › ')
  }

  /** The level a place is on (the place itself when it's a level). */
  function levelOf(id: number | null | undefined): Place | undefined {
    return path(id).find((p) => p.kind === 'level')
  }

  /** The floor tabs: each building with its levels, and each area (a level on its own). */
  function floors(): { building: Place | null; levels: Place[] }[] {
    return children(null).map((top) =>
      top.kind === 'building'
        ? { building: top, levels: children(top.id).filter((c) => c.kind === 'level') }
        : { building: null, levels: top.kind === 'level' ? [top] : [] },
    )
  }

  /** "Floor" for a building's levels, "Area" for levels on their own (the garage, the yard). */
  function kindLabel(p: Place): string {
    if (p.kind === 'level') return get(p.parentId)?.kind === 'building' ? 'Floor' : 'Area'
    return kindLabels[p.kind]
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

  /** Save a level's whole floor plan (see the plan editor). */
  async function savePlan(levelId: number, ch: PlanChange): Promise<PlanResult> {
    const res = await api.put<PlanResult>(`/places/${levelId}/plan`, ch)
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
    templateGroups,
    load,
    loadTemplates,
    get,
    children,
    path,
    pathText,
    levelOf,
    kindLabel,
    floors,
    countInside,
    add,
    save,
    changeOf,
    saveLayout,
    applyTemplate,
    savePlan,
    remove,
    reorder,
  }
})
