// The household and who is using this device. The pick is remembered in this browser only; it's
// sent with every request (X-Hearth-Person) and decides the color "Show me" uses.
import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { api, setPerson } from '@/api/client'
import type { Person } from '@/api/types'

const KEY = 'hearth.person'

function remembered(): number | null {
  try {
    const n = Number(localStorage.getItem(KEY))
    return Number.isInteger(n) && n > 0 ? n : null
  } catch {
    return null
  }
}

export const usePeople = defineStore('people', () => {
  const all = ref<Person[]>([])
  const loaded = ref(false)
  const meId = ref<number | null>(remembered())
  setPerson(meId.value)

  const me = computed(() => all.value.find((p) => p.id === meId.value) ?? null)

  async function load() {
    all.value = await api.get<Person[]>('/people')
    loaded.value = true
    // Forget a pick that no longer exists (that person was removed).
    if (meId.value && !all.value.some((p) => p.id === meId.value)) pick(null)
  }

  function pick(id: number | null) {
    meId.value = id
    setPerson(id)
    try {
      if (id) localStorage.setItem(KEY, String(id))
      else localStorage.removeItem(KEY)
    } catch {
      /* private browsing: the pick lasts for this visit only */
    }
  }

  async function save(p: Partial<Person> & Pick<Person, 'name' | 'role' | 'color'>): Promise<Person> {
    const saved = p.id ? await api.put<Person>(`/people/${p.id}`, p) : await api.post<Person>('/people', p)
    await load()
    return saved
  }

  async function remove(id: number) {
    await api.del(`/people/${id}`)
    await load()
  }

  function byId(id: number | null | undefined): Person | undefined {
    return id ? all.value.find((p) => p.id === id) : undefined
  }

  return { all, loaded, meId, me, load, pick, save, remove, byId }
})

/** Colors offered for new people: distinct, and readable as LED colors. */
export const personColors = ['#2563eb', '#db2777', '#16a34a', '#9333ea', '#ea580c', '#0891b2', '#ca8a04', '#dc2626']
