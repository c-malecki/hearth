<script setup lang="ts">
// An inventory grid: one tile per thing inside (a bin, a box, a container, a spot), each drawn small
// when it has a layout, plus empty slots and an add tile. A container or spot that isn't on its
// floor's map yet is dashed, with a "Not on the map" badge that starts placing it; container and
// spot tiles can be dragged onto a map.
import { MapPinOff, Plus } from '@vicons/tabler'
import { NIcon } from 'naive-ui'
import { computed } from 'vue'
import type { Place } from '@/api/types'
import LayoutView from '@/features/places/LayoutView.vue'
import { DRAG_PLACE } from '@/features/plan/plan'
import { usePlaces } from '@/stores/places'

const props = withDefaults(
  defineProps<{
    things: Place[]
    addLabel?: string | null
    minSlots?: number
    glow?: number | null
    /** Whether there's a map to put things on: by default, when the thing's floor has a plan. */
    mapped?: boolean | null
  }>(),
  { addLabel: null, minSlots: 4, glow: null, mapped: null },
)
const emit = defineEmits<{ open: [id: number]; add: []; place: [id: number] }>()

const places = usePlaces()
/** Containers and spots stand on a map, when their floor has one. */
const mappable = (p: Place) =>
  (p.kind === 'container' || p.kind === 'spot') && (props.mapped ?? !!places.levelOf(p.id)?.geometry)
const unplaced = (p: Place) => mappable(p) && !p.geometry
function dragStart(e: DragEvent, p: Place) {
  if (!e.dataTransfer) return
  e.dataTransfer.setData(DRAG_PLACE, String(p.id))
  e.dataTransfer.effectAllowed = 'move'
}

const empty = computed(() => Math.max(0, props.minSlots - props.things.length - (props.addLabel ? 1 : 0)))
const aspect = (p: Place) => (p.size?.w && p.size?.h ? p.size.w / p.size.h : 1)
</script>

<template>
  <div class="slots">
    <div v-for="t in things" :key="t.id" class="tile">
      <button
        type="button"
        class="slot"
        :class="{ on: t.id === glow, unplaced: unplaced(t) }"
        :data-slot="t.name"
        :title="unplaced(t) ? `${t.name} (not on the map yet: drag it onto the map)` : t.name"
        :draggable="mappable(t)"
        @dragstart="(e) => dragStart(e, t)"
        @click="emit('open', t.id)"
      >
        <span v-if="t.layout" class="mini">
          <layout-view :root="t.layout" :aspect="aspect(t)" :view="t.view" :max-height="54" :show-names="false" />
        </span>
        <span v-else class="ic">{{ t.icon || '📦' }}</span>
        <span class="nm">{{ t.name }}</span>
      </button>
      <button
        v-if="unplaced(t)"
        type="button"
        class="badge"
        :aria-label="`Put ${t.name} on the map`"
        title="Not on the map: put it down"
        @click="emit('place', t.id)"
      >
        <n-icon :component="MapPinOff" :size="13" />
      </button>
    </div>
    <button v-if="addLabel" type="button" class="slot add" @click="emit('add')">
      <n-icon :component="Plus" :size="20" />
      <span class="nm">{{ addLabel }}</span>
    </button>
    <span v-for="n in empty" :key="`e${n}`" class="slot empty" aria-hidden="true" />
  </div>
</template>

<style scoped>
.slots {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(86px, 1fr));
  gap: 6px;
}
.slot {
  display: grid;
  justify-items: center;
  align-content: center;
  gap: 4px;
  min-height: 86px;
  padding: 6px 4px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--bg);
  color: var(--text);
  font: inherit;
  cursor: pointer;
}
.slot:hover,
.slot:focus-visible {
  border-color: var(--accent);
}
.slot.on {
  border-color: var(--accent);
  background: var(--accent-soft);
}
.mini {
  width: 100%;
  height: 54px;
  display: grid;
  place-items: center;
  pointer-events: none;
}
.ic {
  font-size: 1.6rem;
  line-height: 54px;
}
.nm {
  max-width: 100%;
  font-size: 0.78rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tile {
  position: relative;
  display: grid;
}
.slot[draggable='true'] {
  cursor: grab;
}
.slot.unplaced {
  border-style: dashed;
  border-color: color-mix(in srgb, var(--accent) 60%, var(--line));
}
.badge {
  position: absolute;
  top: 4px;
  right: 4px;
  display: grid;
  place-items: center;
  width: 22px;
  height: 22px;
  padding: 0;
  border: 1px solid var(--accent);
  border-radius: 999px;
  background: var(--card);
  color: var(--accent);
  cursor: pointer;
}
.badge:hover {
  background: var(--accent-soft);
}
.add {
  color: var(--muted);
  border-style: dashed;
}
.empty {
  cursor: default;
  border-style: dashed;
  opacity: 0.45;
}
</style>
