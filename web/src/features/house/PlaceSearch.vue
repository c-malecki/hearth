<script setup lang="ts">
// Quick search (Ctrl+K): type part of a name, or another name ("pet pantry"), and jump there.
import { NInput, NModal } from 'naive-ui'
import { computed, ref, watch } from 'vue'
import { usePlaces } from '@/stores/places'
import { searchPlaces } from './camera'
import { usePlaceActions } from './usePlaceActions'

const emit = defineEmits<{ close: [] }>()
const places = usePlaces()
const act = usePlaceActions()
const q = ref('')
const at = ref(0)
const results = computed(() => searchPlaces(places.all, q.value))
watch(q, () => (at.value = 0))

function go(i = at.value) {
  const p = results.value[i]
  if (!p) return
  emit('close')
  act.open(p.id)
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
      placeholder="A room, container, drawer… or what you call it"
      autofocus
      clearable
      :input-props="{ 'aria-label': 'Find a place' }"
      @keydown="keys"
    />
    <ul v-if="results.length" class="results" role="listbox">
      <li
        v-for="(p, i) in results"
        :key="p.id"
        role="option"
        :aria-selected="i === at"
        :class="{ on: i === at }"
        @mouseenter="at = i"
        @click="go(i)"
      >
        <span class="ic">{{ p.icon || '▫️' }}</span>
        <span class="grow">
          <b>{{ p.name }}</b>
          <span v-if="p.aliases.length" class="faint small"> · {{ p.aliases.join(', ') }}</span>
          <span class="faint small where">{{ where(p.id) }}</span>
        </span>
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
