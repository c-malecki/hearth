<script setup lang="ts">
// A person's round badge: their initial on their color. Used wherever a person is shown.
import { computed } from 'vue'

const props = withDefaults(defineProps<{ name?: string | null; color?: string | null; size?: number }>(), {
  name: '',
  color: '#9a9185',
  size: 28,
})
const initial = computed(() => (props.name ?? '?').trim().slice(0, 1).toUpperCase() || '?')
</script>

<template>
  <span
    class="dot"
    :style="{ background: color ?? '#9a9185', width: size + 'px', height: size + 'px', fontSize: size * 0.46 + 'px' }"
    :title="name ?? undefined"
    aria-hidden="true"
    >{{ initial }}</span
  >
</template>

<style scoped>
.dot {
  display: inline-grid;
  place-items: center;
  flex: none;
  border-radius: 50%;
  color: #fff;
  font-weight: 700;
  line-height: 1;
  text-shadow: 0 1px 1px rgb(0 0 0 / 25%);
}
</style>
