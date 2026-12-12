<script setup lang="ts">
// A node's jewels in a row: numbered dots, lit in their color and pattern, each with the drawer or
// door it marks underneath.
import type { Jewel } from '@/stores/devices'
import { usePlaces } from '@/stores/places'

defineProps<{ jewels: Jewel[]; current?: number | null }>()
const places = usePlaces()
</script>

<template>
  <ol class="jewels">
    <li
      v-for="j in jewels"
      :key="j.led"
      :class="{ current: current === j.led }"
      :data-led="j.led"
      :data-lit="j.lit?.color ?? ''"
    >
      <span
        class="dot"
        :class="j.lit ? ['on', `p-${j.lit.pattern}`] : []"
        :style="{ '--jewel': j.lit?.color }"
        :aria-label="`Jewel ${j.led + 1}${j.lit ? ', lit' : ''}`"
        >{{ j.led + 1 }}</span
      >
      <span class="where small" :class="{ faint: !j.placeId }">{{
        j.placeId ? places.get(j.placeId)?.name : 'Not mapped'
      }}</span>
    </li>
  </ol>
</template>

<style scoped>
.jewels {
  display: flex;
  flex-wrap: wrap;
  gap: 10px 14px;
  margin: 0;
  padding: 0;
  list-style: none;
}
li {
  display: grid;
  justify-items: center;
  gap: 4px;
  width: 64px;
}
.dot {
  display: grid;
  place-items: center;
  width: 26px;
  height: 26px;
  border-radius: 50%;
  border: 2px solid color-mix(in srgb, var(--text) 30%, transparent);
  background: var(--card);
  color: var(--muted);
  font-size: 0.75rem;
  font-weight: 650;
}
.current .dot {
  outline: 2px dashed var(--accent);
  outline-offset: 3px;
}
.dot.on {
  border-color: var(--jewel);
  background: var(--jewel);
  color: color-mix(in srgb, var(--jewel) 30%, #000);
  box-shadow: 0 0 10px 3px var(--jewel);
}
.dot.p-breathe {
  animation: breathe 2.4s ease-in-out infinite;
}
.dot.p-flash {
  animation: flash 0.5s steps(1) infinite;
}
@keyframes breathe {
  50% {
    box-shadow: 0 0 2px 0 var(--jewel);
    opacity: 0.6;
  }
}
@keyframes flash {
  50% {
    opacity: 0.2;
  }
}
@media (prefers-reduced-motion: reduce) {
  .dot.on {
    animation: none;
  }
}
.where {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-align: center;
}
</style>
