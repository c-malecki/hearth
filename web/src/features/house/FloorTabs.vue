<script setup lang="ts">
// The floors as tabs, grouped by building, then the areas outside (the garage, the yard), like the
// floors of a game map. "+" adds another building or area.
import { Plus } from '@vicons/tabler'
import { NButton, NDropdown, NIcon } from 'naive-ui'
import { placeHref } from '@/features/places/links'
import { usePlaces } from '@/stores/places'
import { usePlaceActions } from './usePlaceActions'

defineProps<{ current: number | null }>()
const places = usePlaces()
const act = usePlaceActions()
const addOptions = [
  { key: 'building', label: 'A building (with floors)' },
  { key: 'level', label: 'An area outside (the yard)' },
]
</script>

<template>
  <div class="floors" role="tablist" aria-label="Floors">
    <div v-for="g in places.floors()" :key="g.building?.id ?? g.levels[0]?.id" class="group">
      <router-link v-if="g.building" :to="placeHref(g.building.id)" class="bname faint small">
        {{ g.building.icon }} {{ g.building.name }}
      </router-link>
      <router-link
        v-for="l in g.levels"
        :key="l.id"
        :to="placeHref(l.id)"
        role="tab"
        class="tab"
        :class="{ on: l.id === current }"
        :aria-selected="l.id === current"
      >
        {{ l.name }}
      </router-link>
      <button
        v-if="g.building"
        type="button"
        class="tab add"
        :aria-label="`Add a floor to ${g.building.name}`"
        title="Add a floor"
        @click="act.add(g.building, 'level')"
      >
        +
      </button>
    </div>
    <n-dropdown :options="addOptions" trigger="click" @select="(k: 'building' | 'level') => act.add(null, k)">
      <n-button size="tiny" quaternary aria-label="Add a building or area" title="Add a building or area">
        <template #icon><n-icon :component="Plus" /></template>
      </n-button>
    </n-dropdown>
  </div>
</template>

<style scoped>
.floors {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 14px;
}
.group {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
}
.bname {
  margin-right: 4px;
  text-decoration: none;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  font-weight: 700;
}
.tab {
  padding: 5px 12px;
  border: 1px solid var(--line);
  border-radius: 16px;
  background: var(--card);
  color: var(--muted);
  font: inherit;
  font-size: 0.9rem;
  text-decoration: none;
  white-space: nowrap;
  cursor: pointer;
}
.tab:hover {
  color: var(--text);
  border-color: var(--accent);
}
.tab.on {
  color: var(--text);
  font-weight: 650;
  border-color: var(--accent);
  background: var(--accent-soft);
}
.tab.add {
  padding: 5px 9px;
  border-style: dashed;
}
</style>
