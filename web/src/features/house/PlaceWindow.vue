<script setup lang="ts">
// An inventory window: a container (its front, with the open compartment lit), a compartment (its
// own inside, if it's divided), a bin, or a spot, with what's inside it as slots. Squeezed, it's a
// slim tab you click to go back to it.
import { Dots, Edit, LayoutGrid, Trash, X } from '@vicons/tabler'
import { NButton, NDropdown, NIcon } from 'naive-ui'
import { computed, h } from 'vue'
import type { Place } from '@/api/types'
import { storageCount, typeLabel } from '@/features/places/layout'
import LayoutView from '@/features/places/LayoutView.vue'
import { usePeople } from '@/stores/people'
import { usePlaces } from '@/stores/places'
import SlotGrid from './SlotGrid.vue'
import { addLabel, usePlaceActions } from './usePlaceActions'

const props = defineProps<{ place: Place; next?: Place | null; squeezed?: boolean }>()

const places = usePlaces()
const people = usePeople()
const act = usePlaceActions()

const kids = computed(() => places.children(props.place.id))
const things = computed(() => kids.value.filter((k) => k.kind !== 'compartment'))
const names = computed(() => new Map(kids.value.map((c) => [c.id, c.name])))
const interiors = computed(() => new Set(kids.value.filter((c) => !!c.layout).map((c) => c.id)))
const aspect = computed(() =>
  props.place.size?.w && props.place.size?.h ? props.place.size.w / props.place.size.h : 1,
)
const glow = computed(() =>
  props.next?.kind === 'compartment' ? { ids: [props.next.id], color: people.me?.color ?? '#f59e0b' } : null,
)
const canHold = computed(() => props.place.kind === 'container' || props.place.kind === 'compartment')
const subtitle = computed(() => {
  const p = props.place
  const parts = [p.kind === 'compartment' ? typeLabel(p.cellType) : places.kindLabel(p)]
  if (p.layout) parts.push(`${storageCount(p.layout)} compartments`)
  if (p.role === 'overstock') parts.push('holds spares')
  return parts.join(' · ')
})

const icon = (c: unknown) => () => h(NIcon, null, { default: () => h(c as never) })
const menu = computed(() => [
  ...(canHold.value
    ? [
        {
          key: 'layout',
          label:
            props.place.kind === 'compartment' ? (props.place.layout ? 'Edit inside' : 'Divide inside') : 'Edit layout',
          icon: icon(LayoutGrid),
        },
      ]
    : []),
  ...(props.place.kind === 'container'
    ? [
        {
          key: 'template',
          label: 'Use a template',
          children: places.templates.map((t) => ({ key: `t:${t.key}`, label: `${t.icon} ${t.name}` })),
        },
      ]
    : []),
  { key: 'edit', label: 'Edit details', icon: icon(Edit) },
  { type: 'divider', key: 'd' },
  { key: 'remove', label: 'Remove', icon: icon(Trash) },
])
function pick(key: string) {
  if (key === 'layout') act.editLayout(props.place)
  else if (key === 'edit') act.edit(props.place)
  else if (key === 'remove') act.confirmRemove(props.place)
  else if (key.startsWith('t:')) act.useTemplate(props.place, key.slice(2))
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
    <span class="ic">{{ place.icon || '📦' }}</span>
    <span class="vname">{{ place.name }}</span>
  </button>
  <section v-else class="window card" :data-place="place.name" :aria-label="place.name">
    <header class="whead">
      <span class="ic">{{ place.icon || (place.kind === 'compartment' ? '▫️' : '📦') }}</span>
      <div class="grow">
        <h2>{{ place.name }}</h2>
        <div class="faint small">{{ subtitle }}</div>
      </div>
      <n-dropdown trigger="click" :options="menu" placement="bottom-end" @select="pick">
        <n-button quaternary circle size="small" :aria-label="`${place.name}: more`">
          <template #icon><n-icon :component="Dots" /></template>
        </n-button>
      </n-dropdown>
      <n-button
        quaternary
        circle
        size="small"
        :aria-label="`Close ${place.name}`"
        title="Close (Esc)"
        @click="act.up(place)"
      >
        <template #icon><n-icon :component="X" /></template>
      </n-button>
    </header>
    <div class="wbody">
      <p v-if="place.aliases.length" class="faint small">also “{{ place.aliases.join('”, “') }}”</p>
      <p v-if="place.notes" class="notes small muted">{{ place.notes }}</p>

      <div v-if="place.layout" class="front">
        <layout-view
          :root="place.layout"
          :aspect="aspect"
          :view="place.view"
          :names="names"
          :interiors="interiors"
          :glow="glow"
          :max-height="place.kind === 'container' ? 300 : 220"
          clickable
          @select="(_, c) => c.placeId && act.open(c.placeId)"
        />
      </div>
      <n-button v-else-if="place.kind === 'compartment'" size="small" dashed @click="act.editLayout(place)">
        <template #icon><n-icon :component="LayoutGrid" /></template>
        Divide inside
      </n-button>

      <template v-if="canHold">
        <h3 class="faint small">{{ place.kind === 'container' && place.layout ? 'Loose inside' : 'Inside' }}</h3>
        <slot-grid
          :things="things"
          :add-label="addLabel(place, 'container')"
          :glow="next?.id"
          @open="act.open"
          @add="act.add(place, 'container')"
        />
      </template>
    </div>
  </section>
</template>

<style scoped>
.window {
  width: 340px;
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
.front {
  display: grid;
  place-items: center;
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
