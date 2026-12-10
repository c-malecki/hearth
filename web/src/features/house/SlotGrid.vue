<script setup lang="ts">
// An inventory grid: one tile per thing inside (a bin, a box, a container, a spot), each drawn small
// when it has a layout, plus empty slots and an add tile. Items join the grid in M3.
import { Plus } from '@vicons/tabler'
import { NIcon } from 'naive-ui'
import { computed } from 'vue'
import type { Place } from '@/api/types'
import LayoutView from '@/features/places/LayoutView.vue'

const props = withDefaults(
  defineProps<{ things: Place[]; addLabel?: string | null; minSlots?: number; glow?: number | null }>(),
  { addLabel: null, minSlots: 4, glow: null },
)
const emit = defineEmits<{ open: [id: number]; add: [] }>()

const empty = computed(() => Math.max(0, props.minSlots - props.things.length - (props.addLabel ? 1 : 0)))
const aspect = (p: Place) => (p.size?.w && p.size?.h ? p.size.w / p.size.h : 1)
</script>

<template>
  <div class="slots">
    <button
      v-for="t in things"
      :key="t.id"
      type="button"
      class="slot"
      :class="{ on: t.id === glow }"
      :data-slot="t.name"
      :title="t.name"
      @click="emit('open', t.id)"
    >
      <span v-if="t.layout" class="mini">
        <layout-view :root="t.layout" :aspect="aspect(t)" :view="t.view" :max-height="54" :show-names="false" />
      </span>
      <span v-else class="ic">{{ t.icon || '📦' }}</span>
      <span class="nm">{{ t.name }}</span>
    </button>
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
