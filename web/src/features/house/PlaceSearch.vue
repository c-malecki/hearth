<script setup lang="ts">
// Quick search (Ctrl+K): type part of a name, another name ("pet pantry"), or an item ("hair ties"),
// and jump there. An item opens its place with the item pointed out.
import { NInput, NModal } from 'naive-ui'
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import type { Item, Place } from '@/api/types'
import { placeHref } from '@/features/places/links'
import { countText, useItems } from '@/stores/items'
import { usePlaces } from '@/stores/places'
import { searchPlaces } from './camera'

const emit = defineEmits<{ close: [] }>()
const places = usePlaces()
const items = useItems()
const router = useRouter()
const q = ref('')
const at = ref(0)
type Result = { place: Place; item?: Item }
/** Places first, then items (searched like places, by name). */
const results = computed<Result[]>(() => {
  const ps = searchPlaces(places.all, q.value, 8).map((place) => ({ place }))
  const asPlaces = items.all.map((i) => ({ ...i, kind: 'container', aliases: [] }) as unknown as Place)
  const its = searchPlaces(asPlaces, q.value, 8)
    .map((p) => items.get(p.id)!)
    .map((item) => ({ place: places.get(item.placeId)!, item }))
    .filter((r) => r.place)
  return [...ps, ...its]
})
watch(q, () => (at.value = 0))

function go(i = at.value) {
  const r = results.value[i]
  if (!r) return
  emit('close')
  router.push({ path: placeHref(r.place.id), query: r.item ? { item: String(r.item.id) } : {} })
}
function keys(e: KeyboardEvent) {
  const n = results.value.length
  if (e.key === 'ArrowDown' && n) {
    e.preventDefault()
    at.value = (at.value + 1) % n
  } else if (e.key === 'ArrowUp' && n) {
    e.preventDefault()
    at.value = (at.value - 1 + n) % n
  } else if (e.key === 'Enter') {
    e.preventDefault()
    go()
  }
}
const where = (id: number) =>
  places
    .path(id)
    .slice(0, -1)
    .map((p) => p.name)
    .join(' › ')
</script>

<template>
  <n-modal
    :show="true"
    preset="card"
    title="Find a place"
    class="search-modal"
    style="width: min(560px, calc(100vw - 24px)); margin-top: 12vh"
    @update:show="emit('close')"
  >
    <n-input
      v-model:value="q"
      placeholder="A room, a drawer, an item… or what you call it"
      autofocus
      clearable
      :input-props="{ 'aria-label': 'Find a place' }"
      @keydown="keys"
    />
    <ul v-if="results.length" class="results" role="listbox">
      <li
        v-for="(r, i) in results"
        :key="r.item ? `i${r.item.id}` : r.place.id"
        role="option"
        :aria-selected="i === at"
        :class="{ on: i === at }"
        @mouseenter="at = i"
        @click="go(i)"
      >
        <template v-if="r.item">
          <span class="ic">•</span>
          <span class="grow">
            <b>{{ r.item.name }}</b>
            <span v-if="countText(r.item)" class="faint small"> {{ countText(r.item) }}</span>
            <span class="faint small where">{{ where(r.place.id) }} › {{ r.place.name }}</span>
          </span>
        </template>
        <template v-else>
          <span class="ic">{{ r.place.icon || '▫️' }}</span>
          <span class="grow">
            <b>{{ r.place.name }}</b>
            <span v-if="r.place.aliases.length" class="faint small"> · {{ r.place.aliases.join(', ') }}</span>
            <span class="faint small where">{{ where(r.place.id) }}</span>
          </span>
        </template>
      </li>
    </ul>
    <p v-else-if="q.trim()" class="faint small none">Nothing called that yet.</p>
    <p v-else class="faint small none">↑ ↓ to choose, Enter to go there.</p>
  </n-modal>
</template>

<style scoped>
.results {
  list-style: none;
  margin: 10px 0 0;
  padding: 0;
  max-height: 50vh;
  overflow: auto;
}
.results li {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 7px 10px;
  border-radius: 8px;
  cursor: pointer;
}
.results li.on {
  background: var(--accent-soft);
}
.ic {
  width: 1.4em;
  text-align: center;
}
.where {
  display: block;
}
.none {
  margin: 12px 0 0;
}
</style>
