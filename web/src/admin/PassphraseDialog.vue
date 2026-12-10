<script setup lang="ts">
// Set an admin's dashboard passphrase (your own, or another admin's). Their other browsers are
// signed out; yours stays signed in.
import { NButton, NInput, NModal, useMessage } from 'naive-ui'
import { computed, ref } from 'vue'
import { errorText } from '@/api/client'
import type { Person } from '@/api/types'
import { useSession } from '@/stores/session'

const props = defineProps<{ person: Person }>()
const emit = defineEmits<{ close: [] }>()

const session = useSession()
const message = useMessage()
const pass = ref('')
const again = ref('')
const busy = ref(false)
const error = ref<string | null>(null)
const mine = computed(() => props.person.id === session.admin?.id)
const problem = computed(() =>
  pass.value.length < 8 ? 'At least 8 characters.' : pass.value !== again.value ? "The two don't match yet." : null,
)

async function submit() {
  if (problem.value) return
  busy.value = true
  error.value = null
  try {
    await session.setPassphrase(props.person.id!, pass.value)
    message.success(mine.value ? 'Your passphrase is changed' : `${props.person.name}'s passphrase is set`)
    emit('close')
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <n-modal
    :show="true"
    preset="card"
    :title="mine ? 'Change your passphrase' : `Passphrase for ${person.name}`"
    style="width: min(460px, calc(100vw - 32px))"
    @update:show="(v: boolean) => !v && emit('close')"
  >
    <form class="pass-form" @submit.prevent="submit">
      <p class="muted small">
        {{
          mine
            ? 'Your other browsers will be signed out; this one stays signed in.'
            : `${person.name} signs in to the dashboard with it. Their other browsers will be signed out.`
        }}
        A few words you'll remember works well.
      </p>
      <label class="field">
        <span>New passphrase</span>
        <n-input
          v-model:value="pass"
          type="password"
          show-password-on="click"
          placeholder="A few words you'll remember"
          :input-props="{ autocomplete: 'new-password' }"
          autofocus
        />
      </label>
      <label class="field">
        <span>Again</span>
        <n-input
          v-model:value="again"
          type="password"
          placeholder="The same again"
          :input-props="{ autocomplete: 'new-password' }"
        />
      </label>
      <p v-if="error" class="error small">{{ error }}</p>
      <p v-else-if="pass && problem" class="faint small">{{ problem }}</p>
      <div class="row actions">
        <n-button quaternary @click="emit('close')">Cancel</n-button>
        <n-button type="primary" attr-type="submit" :loading="busy" :disabled="!!problem">Save</n-button>
      </div>
    </form>
  </n-modal>
</template>

<style scoped>
.pass-form {
  display: grid;
  gap: 12px;
}
.pass-form p {
  margin: 0;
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
  justify-content: flex-end;
}
</style>
