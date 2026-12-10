<script setup lang="ts">
// Adding a building, level (a floor or an area), room, container (from a template) or spot.
import { NButton, NInput, NModal, useMessage } from 'naive-ui'
import { computed, ref } from 'vue'
import { errorText } from '@/api/client'
import type { Place, PlaceKind } from '@/api/types'
import { kindLabels, usePlaces } from '@/stores/places'
import TemplateGallery from './TemplateGallery.vue'

const props = defineProps<{ parent: Place | null; kind: PlaceKind }>()
const emit = defineEmits<{ close: []; added: [p: Place] }>()

const places = usePlaces()
const message = useMessage()
const name = ref('')
const icon = ref('')
const template = ref('blank')
const busy = ref(false)

const suggestions: Partial<Record<PlaceKind, string[]>> = {
  building: ['House', 'Garage', 'Shed'],
  level: ['Main floor', 'Upstairs', 'Basement', 'Attic', 'Garage', 'Yard'],
  room: ['Kitchen', 'Living room', 'Bathroom', 'Bedroom', 'Hall closet', 'Laundry', 'Office'],
  spot: ['Cat bowl', 'Front door', 'Laundry hamper', 'Shoe rack'],
}
const title = computed(() => {
  const k =
    props.kind === 'level'
      ? props.parent?.kind === 'building'
        ? 'floor'
        : 'area'
      : kindLabels[props.kind].toLowerCase()
  return props.parent ? `Add a ${k} in ${props.parent.name}` : `Add a ${k}`
})

function pickTemplate(key: string) {
  const old = places.templates.find((t) => t.key === template.value)
  template.value = key
  const t = places.templates.find((t) => t.key === key)
  // Name it after the template until the person types their own name.
  if (t && (!name.value || name.value === old?.name)) name.value = key === 'blank' ? '' : t.name
}

async function add() {
  busy.value = true
  try {
    const p = await places.add({
      parentId: props.parent?.id ?? null,
      kind: props.kind,
      name: name.value,
      icon: icon.value,
      template: props.kind === 'container' ? template.value : undefined,
    })
    emit('added', p)
  } catch (e) {
    message.error(errorText(e))
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <n-modal
    :show="true"
    preset="card"
    :title="title"
    style="width: min(640px, calc(100vw - 24px))"
    @update:show="emit('close')"
  >
    <form class="add" @submit.prevent="add">
      <template v-if="kind === 'container'">
        <span class="muted small">Start from</span>
        <template-gallery :model-value="template" @update:model-value="pickTemplate" />
      </template>
      <label class="field">
        <span>Name</span>
        <n-input v-model:value="name" :placeholder="kind === 'container' ? 'e.g. Hutch' : 'Name'" autofocus />
      </label>
      <div v-if="suggestions[kind]" class="chips">
        <button v-for="s in suggestions[kind]" :key="s" type="button" class="chip" @click="name = s">{{ s }}</button>
      </div>
      <label v-if="kind !== 'container'" class="field icon">
        <span>Icon (optional)</span>
        <n-input v-model:value="icon" placeholder="an emoji" :maxlength="4" />
      </label>
      <div class="row end">
        <n-button quaternary @click="emit('close')">Cancel</n-button>
        <n-button type="primary" attr-type="submit" :loading="busy" :disabled="!name.trim()">Add</n-button>
      </div>
    </form>
  </n-modal>
</template>

<style scoped>
.add {
  display: grid;
  gap: 12px;
}
.field {
  display: grid;
  gap: 6px;
}
.field > span {
  font-size: 0.85rem;
  color: var(--muted);
}
.icon {
  max-width: 180px;
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.chip {
  padding: 4px 10px;
  border-radius: 14px;
  border: 1px solid var(--line);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  font-size: 0.85rem;
  cursor: pointer;
}
.end {
  justify-content: flex-end;
}
</style>
