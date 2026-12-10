<script setup lang="ts">
// A new household: the house and its floors in one go, and any areas outside it.
import { NButton, NInput } from 'naive-ui'
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { errorText } from '@/api/client'
import { placeHref } from '@/features/places/links'
import { usePlaces } from '@/stores/places'
import { usePlaceActions } from './usePlaceActions'

const places = usePlaces()
const router = useRouter()
const act = usePlaceActions()
const busy = ref(false)
const error = ref<string | null>(null)

const houseName = ref('House')
const usualFloors = ['Main floor', 'Upstairs', 'Attic', 'Basement']
const usualAreas = ['Garage', 'Yard', 'Shed']
const picked = ref(new Set(['Main floor', 'Upstairs', 'Basement']))
const floorCount = computed(() => usualFloors.filter((n) => picked.value.has(n)).length)

function toggle(n: string) {
  const s = new Set(picked.value)
  if (s.has(n)) s.delete(n)
  else s.add(n)
  picked.value = s
}

async function addHouse() {
  busy.value = true
  error.value = null
  try {
    const house = await places.add({ parentId: null, kind: 'building', name: houseName.value.trim() || 'House' })
    let first: number | null = null
    for (const name of usualFloors.filter((n) => picked.value.has(n))) {
      const l = await places.add({ parentId: house.id, kind: 'level', name })
      first ??= l.id
    }
    for (const name of usualAreas.filter((n) => picked.value.has(n))) {
      await places.add({ parentId: null, kind: 'level', name })
    }
    router.push(placeHref(first ?? house.id))
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="start card">
    <h1>Let's map the house</h1>
    <p class="muted">Start with the house and its floors. Then draw each floor: rooms, then the furniture in them.</p>
    <label class="field">
      <span>The house</span>
      <n-input v-model:value="houseName" placeholder="House" :maxlength="60" style="max-width: 280px" />
    </label>
    <div
      v-for="[label, names] in [
        ['Its floors', usualFloors],
        ['Areas outside it (optional)', usualAreas],
      ] as const"
      :key="label"
      class="field"
    >
      <span>{{ label }}</span>
      <div class="chips">
        <button
          v-for="n in names"
          :key="n"
          type="button"
          class="chip"
          :class="{ on: picked.has(n) }"
          :aria-pressed="picked.has(n)"
          @click="toggle(n)"
        >
          {{ n }}
        </button>
      </div>
    </div>
    <p v-if="error" class="error">{{ error }}</p>
    <div class="row">
      <n-button type="primary" :loading="busy" :disabled="!floorCount" @click="addHouse">
        Add the house with {{ floorCount }} {{ floorCount === 1 ? 'floor' : 'floors' }}
      </n-button>
      <n-button quaternary @click="act.add(null, 'building')">Something else…</n-button>
    </div>
  </div>
</template>

<style scoped>
.start {
  max-width: 620px;
  margin: 24px auto;
  padding: 24px;
  display: grid;
  gap: 14px;
}
.start h1,
.start p {
  margin: 0;
}
.field {
  display: grid;
  gap: 6px;
}
.field > span {
  font-size: 0.85rem;
  color: var(--muted);
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.chip {
  padding: 7px 14px;
  border-radius: 18px;
  border: 1px solid var(--line);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  cursor: pointer;
}
.chip.on {
  border-color: var(--accent);
  background: var(--accent-soft);
  font-weight: 600;
}
</style>
