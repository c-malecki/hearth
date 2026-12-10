<script setup lang="ts">
// The house as a tree: buildings, levels, rooms, containers, and (when a container is open) its
// compartments.
import { ChevronRight } from '@vicons/tabler'
import { NIcon } from 'naive-ui'
import { computed } from 'vue'
import type { Place } from '@/api/types'
import { usePlaces } from '@/stores/places'
import { placeHref } from './links'

const props = withDefaults(defineProps<{ parentId: number | null; selectedId: number | null; depth?: number }>(), {
  depth: 0,
})

const places = usePlaces()
const items = computed(() => places.children(props.parentId))
const openPath = computed(() => new Set(places.path(props.selectedId).map((p) => p.id)))

const icon: Record<string, string> = {
  building: '🏠',
  level: '🪜',
  room: '🚪',
  container: '📦',
  compartment: '▫️',
  spot: '📍',
}
const hasKids = (p: Place) => places.children(p.id).length > 0
// Buildings, levels and rooms are always open; a container shows its compartments when it's on the
// selected path.
const alwaysOpen = (p: Place) => p.kind === 'building' || p.kind === 'level' || p.kind === 'room'
const isOpen = (p: Place) => alwaysOpen(p) || openPath.value.has(p.id)
</script>

<template>
  <ul class="tree" :class="{ top: depth === 0 }">
    <li v-for="p in items" :key="p.id">
      <router-link
        :to="placeHref(p.id)"
        class="node"
        :class="[`k-${p.kind}`, { on: p.id === selectedId }]"
        :style="{ paddingLeft: 8 + depth * 14 + 'px' }"
        :data-kind="p.kind"
      >
        <n-icon
          v-if="hasKids(p) && !alwaysOpen(p)"
          :component="ChevronRight"
          :size="14"
          class="chev"
          :class="{ open: isOpen(p) }"
        />
        <span class="ic">{{ p.icon || icon[p.kind] }}</span>
        <span class="nm">{{ p.name }}</span>
        <span v-if="p.role === 'overstock'" class="faint small">spares</span>
      </router-link>
      <place-tree v-if="hasKids(p) && isOpen(p)" :parent-id="p.id" :selected-id="selectedId" :depth="depth + 1" />
    </li>
  </ul>
</template>

<style scoped>
.tree {
  list-style: none;
  margin: 0;
  padding: 0;
}
.node {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 5px 8px;
  border-radius: 7px;
  color: var(--text);
  text-decoration: none;
  font-size: 0.92rem;
}
.node:hover {
  background: color-mix(in srgb, var(--accent) 8%, transparent);
}
.node.on {
  background: var(--accent-soft);
  font-weight: 600;
}
.k-building,
.top > li > .k-level {
  margin-top: 10px;
  font-weight: 700;
  text-transform: uppercase;
  font-size: 0.75rem;
  letter-spacing: 0.04em;
  color: var(--muted);
}
.top > li:first-child > .node {
  margin-top: 0;
}
.k-level {
  margin-top: 4px;
  font-weight: 650;
}
.k-compartment {
  color: var(--muted);
  font-size: 0.86rem;
}
.ic {
  width: 1.2em;
  text-align: center;
}
.nm {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.chev {
  margin-left: -16px;
  transition: transform 0.15s;
  color: var(--faint);
}
.chev.open {
  transform: rotate(90deg);
}
</style>
