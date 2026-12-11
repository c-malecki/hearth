<script setup lang="ts">
// A place's items as inventory slots: the name, and a ×12 badge when counted. "+ Add items" opens a
// quick add: type one thing per line (or paste a list), Enter adds them. Clicking an item edits it.
import { Plus } from '@vicons/tabler'
import { NButton, NIcon, NInput, useMessage } from 'naive-ui'
import { computed, nextTick, ref, watch } from 'vue'
import { errorText } from '@/api/client'
import { countText, useItems } from '@/stores/items'
import { editingItem } from './usePlaceActions'

const props = withDefaults(defineProps<{ placeId: number; highlight?: number | null; minSlots?: number }>(), {
  highlight: null,
  minSlots: 4,
})

const items = useItems()
const message = useMessage()
const list = computed(() => items.inPlace(props.placeId))
const empty = computed(() => Math.max(0, props.minSlots - list.value.length - 1))

const adding = ref(false)
const text = ref('')
const busy = ref(false)
const input = ref<InstanceType<typeof NInput> | null>(null)
watch(
  () => props.placeId,
  () => ((adding.value = false), (text.value = '')),
)

async function start() {
  adding.value = true
  await nextTick()
  input.value?.focus()
}
async function add() {
  const lines = text.value
    .split('\n')
    .flatMap((l) => (text.value.includes('\n') ? [l] : l.split(',')))
    .map((l) => l.trim())
    .filter(Boolean)
  if (!lines.length) return
  busy.value = true
  try {
    await items.add(props.placeId, lines)
    text.value = ''
    input.value?.focus()
  } catch (e) {
    message.error(errorText(e))
  } finally {
    busy.value = false
  }
}
function keys(e: KeyboardEvent) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    add()
  } else if (e.key === 'Escape') {
    e.stopPropagation()
    adding.value = false
  }
}
</script>

<template>
  <div class="items">
    <div class="slots">
      <button
        v-for="it in list"
        :key="it.id"
        type="button"
        class="slot item"
        :class="{ on: it.id === highlight }"
        :data-item="it.name"
        :title="it.notes || it.name"
        @click="editingItem = it"
      >
        <span class="nm">{{ it.name }}</span>
        <span v-if="countText(it)" class="badge">{{ countText(it) }}</span>
      </button>
      <button v-if="!adding" type="button" class="slot add" @click="start">
        <n-icon :component="Plus" :size="20" />
        <span class="small">Add items</span>
      </button>
      <span v-for="n in adding ? 0 : empty" :key="`e${n}`" class="slot empty" aria-hidden="true" />
    </div>
    <div v-if="adding" class="quick">
      <n-input
        ref="input"
        v-model:value="text"
        type="textarea"
        :autosize="{ minRows: 2, maxRows: 8 }"
        placeholder="One per line: Box of hair ties, AA batteries x12…"
        :input-props="{ 'aria-label': 'Items to add' }"
        @keydown="keys"
      />
      <div class="row">
        <span class="faint small grow">Enter adds · Shift+Enter for another line</span>
        <n-button size="small" quaternary @click="adding = false">Done</n-button>
        <n-button size="small" type="primary" :loading="busy" :disabled="!text.trim()" @click="add">Add</n-button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.items {
  display: grid;
  gap: 8px;
}
.slots {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(86px, 1fr));
  gap: 6px;
}
.slot {
  position: relative;
  display: grid;
  place-items: center;
  min-height: 64px;
  padding: 8px 6px;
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
.item {
  background: var(--card);
  box-shadow: inset 0 -2px 0 var(--line);
}
.item.on {
  border-color: var(--accent);
  background: var(--accent-soft);
  animation: found 1.2s ease-in-out 2;
}
@keyframes found {
  50% {
    box-shadow: 0 0 0 4px color-mix(in srgb, var(--accent) 35%, transparent);
  }
}
.nm {
  font-size: 0.82rem;
  line-height: 1.2;
  text-align: center;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
  overflow-wrap: anywhere;
}
.badge {
  position: absolute;
  right: 4px;
  bottom: 4px;
  padding: 0 5px;
  border-radius: 8px;
  background: var(--accent-soft);
  color: var(--text);
  font-size: 0.7rem;
  font-weight: 700;
}
.add {
  gap: 2px;
  color: var(--muted);
  border-style: dashed;
}
.empty {
  cursor: default;
  border-style: dashed;
  opacity: 0.45;
}
.quick {
  display: grid;
  gap: 6px;
}
.quick .row {
  gap: 6px;
}
</style>
