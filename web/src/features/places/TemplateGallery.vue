<script setup lang="ts">
// The ready-made containers, each drawn from its own layout so it's clear what you'll get.
import { computed, onMounted } from 'vue'
import { usePlaces } from '@/stores/places'
import { fromTemplate } from './layout'
import LayoutView from './LayoutView.vue'

defineProps<{ modelValue: string }>()
const emit = defineEmits<{ 'update:modelValue': [key: string] }>()

const places = usePlaces()
onMounted(() => places.loadTemplates())
const items = computed(() =>
  places.templates.map((t) => ({ t, root: fromTemplate(t.root), aspect: t.size.w / t.size.h })),
)
</script>

<template>
  <div class="gallery" role="radiogroup" aria-label="Start from">
    <button
      v-for="{ t, root, aspect } in items"
      :key="t.key"
      type="button"
      role="radio"
      class="tpl"
      :class="{ on: modelValue === t.key }"
      :aria-checked="modelValue === t.key"
      :title="t.description"
      @click="emit('update:modelValue', t.key)"
    >
      <div class="preview">
        <layout-view :root="root" :aspect="aspect" :view="t.view" :max-height="70" :show-names="false" />
      </div>
      <span class="tname">{{ t.icon }} {{ t.name }}</span>
    </button>
  </div>
</template>

<style scoped>
.gallery {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(112px, 1fr));
  gap: 8px;
}
.tpl {
  display: grid;
  gap: 6px;
  padding: 8px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  cursor: pointer;
}
.tpl.on {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 40%, transparent);
}
.preview {
  height: 74px;
  display: grid;
  place-items: center;
  pointer-events: none;
}
.tname {
  font-size: 0.82rem;
  line-height: 1.2;
}
</style>
