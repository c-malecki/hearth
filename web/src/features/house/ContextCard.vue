<script setup lang="ts">
// The dock's first card: the floor (its rooms and what stands on it) or the room in focus (its
// containers and spots), as slots, with what you can add and change. Squeezed to a tab while a
// window is open.
import { Dots, Edit, Map2, Trash, X } from '@vicons/tabler'
import { NButton, NDropdown, NIcon } from 'naive-ui'
import { computed, h } from 'vue'
import type { Place } from '@/api/types'
import { childKinds, usePlaces } from '@/stores/places'
import ItemGrid from './ItemGrid.vue'
import SlotGrid from './SlotGrid.vue'
import { addLabel, usePlaceActions } from './usePlaceActions'

const props = defineProps<{ place: Place; squeezed?: boolean; open?: number | null; highlight?: number | null }>()

const places = usePlaces()
const act = usePlaceActions()

const things = computed(() => places.children(props.place.id).filter((k) => k.kind !== 'compartment'))
const rooms = computed(() => things.value.filter((t) => t.kind === 'room'))
const standing = computed(() => things.value.filter((t) => t.kind !== 'room'))
const addable = computed(() => childKinds[props.place.kind])
/** How many containers and spots here aren't on the floor's map yet. */
const unplaced = computed(() =>
  places.levelOf(props.place.id)?.geometry
    ? things.value.filter((t) => (t.kind === 'container' || t.kind === 'spot') && !t.geometry).length
    : 0,
)
const placeIt = (id: number) => {
  const p = places.get(id)
  if (p) act.place(p)
}

const icon = (c: unknown) => () => h(NIcon, null, { default: () => h(c as never) })
const menu = computed(() => [
  ...(props.place.kind === 'level' ? [{ key: 'plan', label: 'Edit floor plan', icon: icon(Map2) }] : []),
  { key: 'edit', label: 'Edit details', icon: icon(Edit) },
  { type: 'divider', key: 'd' },
  { key: 'remove', label: 'Remove', icon: icon(Trash) },
])
function pick(key: string) {
  if (key === 'plan') act.editPlan(props.place)
  else if (key === 'edit') act.edit(props.place)
  else if (key === 'remove') act.confirmRemove(props.place)
}
</script>

<template>
  <button
    v-if="squeezed"
    type="button"
    class="window squeezed"
    :data-place="place.name"
    :title="place.name"
    @click="act.open(place.id)"
  >
    <span class="ic">{{ place.icon || '🚪' }}</span>
    <span class="vname">{{ place.name }}</span>
  </button>
  <section v-else class="window card context" :data-place="place.name" :aria-label="place.name">
    <header class="whead">
      <span class="ic">{{ place.icon || (place.kind === 'room' ? '🚪' : '🪜') }}</span>
      <div class="grow">
        <h2>{{ place.name }}</h2>
        <div class="faint small">{{ places.kindLabel(place) }} · {{ things.length }} inside</div>
      </div>
      <n-dropdown trigger="click" :options="menu" placement="bottom-end" @select="pick">
        <n-button quaternary circle size="small" :aria-label="`${place.name}: more`">
          <template #icon><n-icon :component="Dots" /></template>
        </n-button>
      </n-dropdown>
      <n-button
        v-if="place.kind === 'room'"
        quaternary
        circle
        size="small"
        :aria-label="`Close ${place.name}`"
        title="Back to the floor (Esc)"
        @click="act.up(place)"
      >
        <template #icon><n-icon :component="X" /></template>
      </n-button>
    </header>
    <div class="wbody">
      <p v-if="place.aliases.length" class="faint small">also “{{ place.aliases.join('”, “') }}”</p>
      <p v-if="place.notes" class="notes small muted">{{ place.notes }}</p>
      <template v-if="place.kind === 'level'">
        <h3 class="faint small">Rooms</h3>
        <slot-grid
          :things="rooms"
          :add-label="addLabel(place, 'room')"
          :min-slots="0"
          @open="act.open"
          @add="act.add(place, 'room')"
        />
        <template v-if="standing.length">
          <h3 class="faint small">On the floor, in no room</h3>
          <slot-grid :things="standing" :min-slots="0" @open="act.open" @place="placeIt" />
        </template>
        <div class="row adds">
          <n-button size="small" @click="act.add(place, 'container')">+ Container</n-button>
          <n-button size="small" @click="act.add(place, 'spot')">+ Spot</n-button>
        </div>
      </template>
      <template v-else>
        <h3 class="faint small">
          Containers and spots<span v-if="unplaced" class="unplaced"> · {{ unplaced }} not on the map</span>
        </h3>
        <slot-grid
          :things="things"
          :add-label="addable.includes('container') ? addLabel(place, 'container') : null"
          :glow="open"
          @place="placeIt"
          @open="act.open"
          @add="act.add(place, 'container')"
        />
        <n-button v-if="addable.includes('spot')" size="small" class="spot" @click="act.add(place, 'spot')">
          + Spot
        </n-button>
        <h3 class="faint small">In the room, in no furniture</h3>
        <item-grid :place-id="place.id" :highlight="highlight" :min-slots="0" />
      </template>
    </div>
  </section>
</template>

<style scoped>
.unplaced {
  color: var(--accent);
  font-weight: 600;
}
.window {
  width: 320px;
  flex: none;
  display: flex;
  flex-direction: column;
  min-height: 0;
  max-height: 100%;
}
.whead {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 10px 8px 12px;
  border-bottom: 1px solid var(--line);
}
.whead h2 {
  margin: 0;
  font-size: 1.05rem;
}
.ic {
  font-size: 1.4rem;
}
.wbody {
  padding: 10px 12px 14px;
  display: grid;
  gap: 10px;
  overflow: auto;
  min-height: 0;
}
.wbody p,
.wbody h3 {
  margin: 0;
}
.notes {
  white-space: pre-wrap;
}
.adds {
  gap: 6px;
}
.spot {
  justify-self: start;
}
.squeezed {
  width: 40px;
  flex: none;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 10px 0;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--card);
  color: var(--muted);
  font: inherit;
  cursor: pointer;
}
.squeezed:hover {
  border-color: var(--accent);
  color: var(--text);
}
.squeezed .ic {
  font-size: 1.1rem;
}
.vname {
  writing-mode: vertical-rl;
  font-size: 0.85rem;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-height: 220px;
}
</style>
