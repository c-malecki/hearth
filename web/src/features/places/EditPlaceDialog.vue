<script setup lang="ts">
// A place's details: its name and other names (what people call it: "the pet pantry"), icon, color,
// whether it holds spares, notes, and where it is (moving it takes everything inside along).
import { NButton, NCascader, NCheckbox, NDynamicTags, NInput, NModal, useMessage } from 'naive-ui'
import { computed, reactive, ref } from 'vue'
import { errorText } from '@/api/client'
import type { Place, PlaceKind } from '@/api/types'
import { childKinds, usePlaces } from '@/stores/places'

const props = defineProps<{ place: Place }>()
const emit = defineEmits<{ close: [] }>()

const places = usePlaces()
const message = useMessage()
const form = reactive(places.changeOf(props.place))
const busy = ref(false)
const isCompartment = props.place.kind === 'compartment'

// Where it can move: places that may hold this kind, not inside itself.
type Opt = { value: number; label: string; disabled?: boolean; children?: Opt[] }
const parentOptions = computed<Opt[]>(() => {
  const mayHold = (k: PlaceKind) => childKinds[k].includes(props.place.kind)
  const build = (parentId: number | null): Opt[] =>
    places
      .children(parentId)
      .filter((p) => p.id !== props.place.id)
      .map((p) => {
        const kids = build(p.id)
        return { value: p.id, label: p.name, disabled: !mayHold(p.kind), children: kids.length ? kids : undefined }
      })
      .filter((o) => !o.disabled || o.children)
  return build(null)
})

async function save() {
  busy.value = true
  try {
    await places.save(props.place.id, { ...form })
    emit('close')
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
    :title="place.name"
    style="width: min(560px, calc(100vw - 24px))"
    @update:show="emit('close')"
  >
    <form class="edit" @submit.prevent="save">
      <label class="field">
        <span>Name</span>
        <n-input
          v-model:value="form.name"
          :placeholder="isCompartment ? 'Leave empty for the automatic name' : 'Name'"
          clearable
        />
      </label>
      <div class="field">
        <span>Other names</span>
        <n-dynamic-tags v-model:value="form.aliases" />
        <span class="faint small">What people call it, so “where is…?” finds it: “pet pantry”, “junk drawer”.</span>
      </div>
      <div class="row">
        <label class="field">
          <span>Icon</span>
          <n-input v-model:value="form.icon" placeholder="emoji" :maxlength="4" style="width: 110px" />
        </label>
        <label v-if="place.kind === 'room' || place.kind === 'level'" class="field">
          <span>Color</span>
          <input v-model="form.color" type="color" class="color" />
        </label>
      </div>
      <n-checkbox
        v-if="place.kind === 'compartment' || place.kind === 'container'"
        :checked="form.role === 'overstock'"
        @update:checked="(v: boolean) => (form.role = v ? 'overstock' : '')"
      >
        Holds spares (answers mention it after the place in use)
      </n-checkbox>
      <label v-if="!isCompartment && place.kind !== 'level' && place.kind !== 'building'" class="field">
        <span>Where it is</span>
        <n-cascader
          v-model:value="form.parentId"
          :options="parentOptions"
          check-strategy="all"
          :show-path="true"
          separator=" › "
          expand-trigger="click"
        />
      </label>
      <label class="field">
        <span>Notes</span>
        <n-input v-model:value="form.notes" type="textarea" :autosize="{ minRows: 2, maxRows: 6 }" />
      </label>
      <div class="row end">
        <n-button quaternary @click="emit('close')">Cancel</n-button>
        <n-button type="primary" attr-type="submit" :loading="busy">Save</n-button>
      </div>
    </form>
  </n-modal>
</template>

<style scoped>
.edit {
  display: grid;
  gap: 14px;
}
.field {
  display: grid;
  gap: 6px;
}
.field > span:first-child {
  font-size: 0.85rem;
  color: var(--muted);
}
.color {
  width: 48px;
  height: 34px;
  border: none;
  background: none;
  padding: 0;
}
.end {
  justify-content: flex-end;
}
</style>
