<script setup lang="ts">
// The ready-made containers, each drawn from its own layout so it's clear what you'll get.
import { computed, onMounted } from 'vue'
import { usePlaces } from '@/stores/places'
import { DRAG_TEMPLATE } from '@/features/plan/plan'
import { fromTemplate } from './layout'
import LayoutView from './LayoutView.vue'

withDefaults(defineProps<{ modelValue: string; compact?: boolean }>(), { compact: false })
const emit = defineEmits<{ 'update:modelValue': [key: string] }>()

const places = usePlaces()
onMounted(() => places.loadTemplates())
function dragStart(e: DragEvent, key: string) {
  e.dataTransfer?.setData(DRAG_TEMPLATE, key)
  if (e.dataTransfer) e.dataTransfer.effectAllowed = 'copy'
}
const groups = computed(() =>
  places.templateGroups.map(({ group, templates }) => ({
    group,
    items: templates.map((t) => ({ t, root: fromTemplate(t.root), aspect: t.size.w / t.size.h })),
  })),
)
</script>

<template>
  <div class="groups" :class="{ compact }" role="radiogroup" aria-label="Start from">
    <section v-for="g in groups" :key="g.group" class="group">
      <h4>{{ g.group }}</h4>
      <div class="gallery">
        <button
          v-for="{ t, root, aspect } in g.items"
          :key="t.key"
          type="button"
          role="radio"
          class="tpl"
          :class="{ on: modelValue === t.key }"
          :aria-checked="modelValue === t.key"
          :title="t.description"
          draggable="true"
          @dragstart="(e) => dragStart(e, t.key)"
          @click="emit('update:modelValue', t.key)"
        >
          <div class="preview">
            <layout-view
              :root="root"
              :aspect="aspect"
              :view="t.view"
              :max-height="compact ? 52 : 70"
              :show-names="false"
            />
          </div>
          <span class="tname">{{ t.icon }} {{ t.name }}</span>
        </button>
      </div>
    </section>
  </div>
</template>

<style scoped>
.groups {
  display: grid;
  gap: 14px;
}
.group h4 {
  margin: 0 0 6px;
  font-size: 0.78rem;
  font-weight: 650;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: var(--muted);
}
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
.compact .gallery {
  grid-template-columns: repeat(auto-fill, minmax(92px, 1fr));
  gap: 6px;
}
.compact .tpl {
  padding: 6px;
  gap: 4px;
}
.compact .preview {
  height: 56px;
}
.compact .tname {
  font-size: 0.76rem;
}
</style>
