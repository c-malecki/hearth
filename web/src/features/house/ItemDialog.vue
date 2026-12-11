<script setup lang="ts">
// Editing one item: its name, count and notes, moving it somewhere else, or removing it.
import { NButton, NInput, NInputNumber, NModal, NPopconfirm, NSelect, useMessage } from 'naive-ui'
import { computed, reactive, ref } from 'vue'
import { errorText } from '@/api/client'
import type { Item } from '@/api/types'
import { useItems } from '@/stores/items'
import { holdsItems, usePlaces } from '@/stores/places'

const props = defineProps<{ item: Item }>()
const emit = defineEmits<{ close: [] }>()

const items = useItems()
const places = usePlaces()
const message = useMessage()
const form = reactive({
  name: props.item.name,
  count: props.item.count ?? null,
  notes: props.item.notes,
  placeId: props.item.placeId,
})
const busy = ref(false)

/** Where it can go: every place that holds items, by its path, in house order. Type to search. */
const options = computed(() => {
  const out: { label: string; value: number }[] = []
  const walk = (parent: number | null) => {
    for (const p of places.children(parent)) {
      if (holdsItems(p.kind)) out.push({ label: places.pathText(p.id), value: p.id })
      walk(p.id)
    }
  }
  walk(null)
  return out
})

async function save() {
  busy.value = true
  try {
    await items.save(props.item.id, {
      placeId: form.placeId,
      name: form.name,
      count: form.count ?? null,
      notes: form.notes,
    })
    if (form.placeId !== props.item.placeId) message.success(`Moved to ${places.pathText(form.placeId)}`)
    emit('close')
  } catch (e) {
    message.error(errorText(e))
  } finally {
    busy.value = false
  }
}
async function remove() {
  try {
    await items.remove(props.item.id)
    message.success(`Removed ${props.item.name}`)
    emit('close')
  } catch (e) {
    message.error(errorText(e))
  }
}
</script>

<template>
  <n-modal
    :show="true"
    preset="card"
    :title="item.name"
    style="width: min(480px, calc(100vw - 24px))"
    @update:show="emit('close')"
  >
    <form class="item-form" @submit.prevent="save">
      <label class="field">
        <span>Name</span>
        <n-input v-model:value="form.name" :maxlength="80" autofocus />
      </label>
      <label class="field">
        <span>How many (leave empty to not count)</span>
        <n-input-number v-model:value="form.count" :min="0" :max="100000" clearable placeholder="Not counted" />
      </label>
      <label class="field">
        <span>Where it is</span>
        <n-select v-model:value="form.placeId" :options="options" filterable aria-label="Where it is" />
      </label>
      <label class="field">
        <span>Notes</span>
        <n-input v-model:value="form.notes" type="textarea" :autosize="{ minRows: 2, maxRows: 5 }" />
      </label>
      <div class="row actions">
        <n-popconfirm @positive-click="remove">
          <template #trigger>
            <n-button quaternary type="error">Remove</n-button>
          </template>
          Remove {{ item.name }}?
        </n-popconfirm>
        <span class="grow" />
        <n-button quaternary @click="emit('close')">Cancel</n-button>
        <n-button type="primary" attr-type="submit" :loading="busy" :disabled="!form.name.trim()">Save</n-button>
      </div>
    </form>
  </n-modal>
</template>

<style scoped>
.item-form {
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
.actions {
  gap: 6px;
}
</style>
