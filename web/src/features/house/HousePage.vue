<script setup lang="ts">
// The House view: one screen built from where you are (the chain from the house down to the place in
// the URL). The floor's map stays on screen and its camera glides to the room in focus; containers,
// compartments and bins open as inventory windows in the dock on the right, with the open one glowing
// on the map. Esc closes the newest window (goes up one step); Back does too.
import { Map2 } from '@vicons/tabler'
import { NButton, NDrawer, NDrawerContent, NIcon, NSpin } from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { errorText } from '@/api/client'
import type { Place } from '@/api/types'
import { placeHref } from '@/features/places/links'
import PlaceTree from '@/features/places/PlaceTree.vue'
import { useItems } from '@/stores/items'
import { useDevices } from '@/stores/devices'
import { usePlaces } from '@/stores/places'
import ContextCard from './ContextCard.vue'
import FloorTabs from './FloorTabs.vue'
import HouseDialogs from './HouseDialogs.vue'
import HouseStart from './HouseStart.vue'
import MapStage from './MapStage.vue'
import PlaceSearch from './PlaceSearch.vue'
import PlaceWindow from './PlaceWindow.vue'
import WhereBar from './WhereBar.vue'
import { adding, arranging, editing, editingItem, editingLayout, placing, usePlaceActions } from './usePlaceActions'

const places = usePlaces()
const devices = useDevices()
const items = useItems()
const route = useRoute()
const router = useRouter()
const act = usePlaceActions()
const error = ref<string | null>(null)
const treeOpen = ref(false)
const searching = ref(false)
const hovered = ref<number | null>(null)

onMounted(async () => {
  try {
    await Promise.all([places.load(), places.loadTemplates(), items.load()])
    // Devices are extra: the House view works without them.
    devices.load().catch(() => {})
    devices.loadLit().catch(() => {})
  } catch (e) {
    error.value = errorText(e)
  }
})

const id = computed(() => (route.params.id ? Number(route.params.id) : null))
const chain = computed(() => places.path(id.value))
const here = computed(() => chain.value[chain.value.length - 1])
/** An item to point out (quick search found it): ?item=ID. */
const found = computed(() => (route.query.item ? Number(route.query.item) : null))
const level = computed(() => chain.value.find((p) => p.kind === 'level'))
const room = computed(() => chain.value.find((p) => p.kind === 'room'))
/** The context card: the room in focus, or the floor. */
const context = computed(() => room.value ?? level.value)
/** The inventory windows: everything in the chain below the room (or the floor). */
const windows = computed(() => {
  const i = chain.value.indexOf(context.value!)
  return i < 0 ? [] : chain.value.slice(i + 1)
})
const glow = computed(() => {
  const ids = windows.value.length ? [windows.value[0]!.id] : []
  if (hovered.value) ids.push(hovered.value)
  return ids
})

// Somewhere to start: no place picked, or a building, goes to a floor (the first drawn one).
function firstFloor(of: Place | null): Place | undefined {
  const groups = places.floors().filter((g) => !of || g.building?.id === of.id)
  const levels = groups.flatMap((g) => g.levels)
  return levels.find((l) => /^main|ground/i.test(l.name)) ?? levels.find((l) => l.geometry) ?? levels[0]
}
watch(
  () => [places.loaded, id.value],
  () => {
    if (!places.loaded) return
    const p = places.get(id.value)
    if (!id.value || p?.kind === 'building') {
      const f = firstFloor(p ?? null)
      if (f) router.replace(placeHref(f.id))
    }
  },
  { immediate: true },
)
watch(id, () => {
  treeOpen.value = false
  hovered.value = null
})

// The narrow layout: the dock becomes a sheet under the map showing the newest window.
const narrow = ref(window.matchMedia('(max-width: 900px)').matches)
const mq = window.matchMedia('(max-width: 900px)')
const onMq = (e: MediaQueryListEvent) => (narrow.value = e.matches)
mq.addEventListener('change', onMq)

/** Windows shown in full: the newest two (one when narrow); the others squeeze into tabs. */
const fullFrom = computed(() => Math.max(0, windows.value.length - (narrow.value ? 1 : 2)))

function keys(e: KeyboardEvent) {
  const modalOpen = searching.value || adding.value || editing.value || editingLayout.value || editingItem.value
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    searching.value = true
    return
  }
  if (modalOpen || (e.target as HTMLElement)?.closest('input, textarea, [contenteditable], .n-modal, .n-drawer')) return
  if (e.ctrlKey || e.metaKey || e.altKey) return
  if (e.key === 'Escape' && (placing.value || arranging.value)) return // the map's own Esc
  if (e.key === 'Escape' && here.value && here.value.kind !== 'level' && here.value.kind !== 'building') {
    e.preventDefault()
    act.up(here.value)
  } else if (e.key === 't' || e.key === 'T') {
    treeOpen.value = !treeOpen.value
  } else if (e.key === '/') {
    e.preventDefault()
    searching.value = true
  }
}
onMounted(() => window.addEventListener('keydown', keys))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', keys)
  mq.removeEventListener('change', onMq)
})
</script>

<template>
  <div class="house" :class="{ narrow }">
    <p v-if="error" class="error">{{ error }}</p>
    <n-spin v-if="!places.loaded && !error" class="center" />
    <house-start v-else-if="places.loaded && !places.children(null).length" />
    <template v-else-if="places.loaded">
      <where-bar :chain="chain" @hover="(h) => (hovered = h)" @tree="treeOpen = true" @search="searching = true" />
      <div class="row tabs-row">
        <floor-tabs :current="level?.id ?? null" class="grow" />
        <n-button v-if="level" size="small" @click="act.editPlan(level)">
          <template #icon><n-icon :component="Map2" /></template>
          {{ level.geometry ? 'Edit floor plan' : 'Draw floor plan' }}
        </n-button>
      </div>

      <div v-if="id && !here" class="muted gone">That place doesn't exist any more.</div>
      <div v-else-if="level" class="body">
        <div class="map">
          <map-stage v-if="level.geometry" :level="level" :room="room?.id ?? null" :glow="glow" @open="act.open" />
          <button v-else type="button" class="card empty-plan" @click="act.editPlan(level)">
            <n-icon :component="Map2" :size="30" />
            <b>Draw {{ level.name }}</b>
            <span class="faint small">
              Rooms as rectangles and circles, then the containers standing in them, seen from above.
            </span>
          </button>
        </div>
        <div class="dock" aria-label="Open places">
          <transition-group name="win">
            <context-card
              v-if="context"
              :key="`c${context.id}`"
              :place="context"
              :squeezed="windows.length > 0"
              :open="windows[0]?.id ?? null"
              :highlight="windows.length ? null : found"
            />
            <place-window
              v-for="(w, i) in windows"
              :key="w.id"
              :place="w"
              :next="windows[i + 1] ?? null"
              :squeezed="i < fullFrom"
              :highlight="i === windows.length - 1 ? found : null"
            />
          </transition-group>
        </div>
      </div>
      <p v-else class="muted gone">Add a floor to {{ here?.name }} with the + beside its tabs.</p>
    </template>

    <n-drawer v-model:show="treeOpen" placement="left" :width="320">
      <n-drawer-content title="All places" closable :native-scrollbar="false">
        <place-tree :parent-id="null" :selected-id="id" />
      </n-drawer-content>
    </n-drawer>
    <place-search v-if="searching" @close="searching = false" />
    <house-dialogs />
  </div>
</template>

<style scoped>
.house {
  display: flex;
  flex-direction: column;
  gap: 10px;
  height: calc(100vh - 32px);
  min-height: 480px;
  padding: 0 8px;
}
.center {
  margin: 40px auto;
}
.tabs-row {
  align-items: flex-start;
  flex-wrap: wrap;
}
.body {
  flex: 1;
  min-height: 0;
  display: flex;
  gap: 10px;
}
.map {
  flex: 1;
  min-width: 280px;
  min-height: 0;
  display: flex;
}
.empty-plan {
  flex: 1;
  display: grid;
  justify-items: center;
  align-content: center;
  gap: 8px;
  border-style: dashed;
  color: var(--text);
  font: inherit;
  cursor: pointer;
}
.empty-plan:hover {
  border-color: var(--accent);
}
.dock {
  flex: none;
  display: flex;
  gap: 8px;
  min-height: 0;
  min-width: 0;
  overflow-x: auto;
}
.dock :deep(.window:not(.squeezed)) {
  flex: 0 1 340px;
  min-width: 270px;
}
.gone {
  padding: 40px 0;
  text-align: center;
}
/* Windows slide in from the right and out again. */
.win-enter-active,
.win-leave-active {
  transition:
    opacity 0.2s,
    transform 0.2s;
}
.win-enter-from,
.win-leave-to {
  opacity: 0;
  transform: translateX(24px);
}
.win-leave-active {
  position: absolute;
}
.win-move {
  transition: transform 0.2s;
}
/* Narrow: the map on top, the newest window under it as a sheet. */
.narrow {
  height: auto;
}
.narrow .body {
  flex-direction: column;
}
.narrow .map {
  height: 48vh;
  min-width: 0;
}
.narrow .dock {
  max-width: none;
}
.narrow .dock :deep(.window:not(.squeezed)) {
  width: auto;
  flex: 1;
  min-width: 0;
}
</style>
