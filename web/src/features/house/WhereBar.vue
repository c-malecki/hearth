<script setup lang="ts">
// "You are here": the chain from the house down to what's open. Each step links back to it, and
// hovering one makes it glow on the map.
import { ChevronRight, Sitemap, Search } from '@vicons/tabler'
import { NButton, NIcon } from 'naive-ui'
import type { Place } from '@/api/types'
import { placeHref } from '@/features/places/links'

defineProps<{ chain: Place[] }>()
const emit = defineEmits<{ hover: [id: number | null]; tree: []; search: [] }>()
</script>

<template>
  <div class="where">
    <nav class="chain" aria-label="You are here">
      <template v-for="(p, i) in chain" :key="p.id">
        <n-icon v-if="i" :component="ChevronRight" :size="14" class="sep" />
        <router-link
          :to="placeHref(p.id)"
          class="step"
          :class="{ here: i === chain.length - 1 }"
          :aria-current="i === chain.length - 1 ? 'location' : undefined"
          @mouseenter="emit('hover', p.id)"
          @mouseleave="emit('hover', null)"
        >
          <span v-if="p.icon" class="ic">{{ p.icon }}</span>{{ p.name }}
        </router-link>
      </template>
    </nav>
    <n-button size="small" quaternary title="All places (T)" @click="emit('tree')">
      <template #icon><n-icon :component="Sitemap" /></template>
      Places
    </n-button>
    <n-button size="small" quaternary title="Find a place (Ctrl+K)" @click="emit('search')">
      <template #icon><n-icon :component="Search" /></template>
      Find
      <kbd>Ctrl K</kbd>
    </n-button>
  </div>
</template>

<style scoped>
.where {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  min-height: 36px;
}
.chain {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px;
  min-width: 0;
  flex: 1 1 320px;
}
.step {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 8px;
  border-radius: 7px;
  color: var(--muted);
  text-decoration: none;
  white-space: nowrap;
}
.step:hover {
  background: var(--accent-soft);
  color: var(--text);
}
.step.here {
  color: var(--text);
  font-weight: 650;
  background: var(--accent-soft);
}
.sep {
  color: var(--faint);
}
kbd {
  margin-left: 6px;
  padding: 0 4px;
  border: 1px solid var(--line);
  border-radius: 4px;
  font-size: 0.72rem;
  color: var(--faint);
}
</style>
<style>
@media (max-width: 900px) {
  .where kbd {
    display: none;
  }
}
</style>
