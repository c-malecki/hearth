<script setup lang="ts">
// Name, adult or kid, admin or not, and a color. The color marks everything meant for this person,
// including the LED jewel a "Show me" lights, so the swatches are colors LEDs show well.
import { NButton, NCheckbox, NInput, NRadioButton, NRadioGroup, useMessage } from 'naive-ui'
import { reactive, ref } from 'vue'
import { errorText } from '@/api/client'
import type { Person } from '@/api/types'
import { personColors, usePeople } from '@/stores/people'

const props = defineProps<{ person?: Person | null; submitLabel?: string }>()
const emit = defineEmits<{ saved: [p: Person]; cancel: [] }>()

const people = usePeople()
const message = useMessage()
const used = new Set(people.all.filter((p) => p.id !== props.person?.id).map((p) => p.color))
const form = reactive({
  name: props.person?.name ?? '',
  role: (props.person?.role ?? 'adult') as Person['role'],
  color: props.person?.color ?? personColors.find((c) => !used.has(c)) ?? personColors[0]!,
  admin: props.person?.admin ?? false,
})
const busy = ref(false)
const fieldError = ref<string | null>(null)

async function submit() {
  busy.value = true
  fieldError.value = null
  try {
    const saved = await people.save({
      id: props.person?.id ?? undefined,
      ...form,
      admin: form.role === 'adult' && form.admin,
    })
    emit('saved', saved)
  } catch (e) {
    message.error(errorText(e))
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <form class="person-form" @submit.prevent="submit">
    <label class="field">
      <span>Name</span>
      <n-input v-model:value="form.name" placeholder="e.g. Sam" :maxlength="40" autofocus />
    </label>
    <div class="field">
      <span>Interface</span>
      <n-radio-group v-model:value="form.role">
        <n-radio-button value="adult">Adult</n-radio-button>
        <n-radio-button value="kid">Kid</n-radio-button>
      </n-radio-group>
    </div>
    <div v-if="form.role === 'adult'" class="field">
      <n-checkbox v-model:checked="form.admin">
        Admin: signs in to this dashboard and changes the house, people and devices
      </n-checkbox>
    </div>
    <div class="field">
      <span>Color</span>
      <div class="swatches" role="radiogroup" aria-label="Color">
        <button
          v-for="c in personColors"
          :key="c"
          type="button"
          role="radio"
          :aria-checked="form.color === c"
          :aria-label="c"
          :class="{ on: form.color === c, taken: used.has(c) }"
          :style="{ background: c }"
          @click="form.color = c"
        />
        <input v-model="form.color" type="color" aria-label="Another color" />
      </div>
    </div>
    <div class="row actions">
      <n-button v-if="person" quaternary @click="emit('cancel')">Cancel</n-button>
      <n-button type="primary" attr-type="submit" :loading="busy" :disabled="!form.name.trim()">
        {{ submitLabel ?? 'Save' }}
      </n-button>
    </div>
  </form>
</template>

<style scoped>
.person-form {
  display: grid;
  gap: 14px;
}
.field {
  display: grid;
  gap: 6px;
}
.field > span {
  font-size: 0.85rem;
  color: var(--muted);
}
.swatches {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}
.swatches button {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  border: 3px solid transparent;
  cursor: pointer;
  outline-offset: 2px;
}
.swatches button.taken {
  opacity: 0.45;
}
.swatches button.on {
  border-color: var(--text);
  opacity: 1;
}
.swatches input[type='color'] {
  width: 34px;
  height: 30px;
  border: none;
  background: none;
  padding: 0;
}
.actions {
  justify-content: flex-end;
}
</style>
