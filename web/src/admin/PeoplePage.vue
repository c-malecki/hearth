<script setup lang="ts">
// The household: names, interfaces (adult or kid), who's an admin, and colors. Admins sign in to
// this dashboard with a passphrase; everyone else uses the client apps (cut 2).
import { NButton, NPopconfirm, NTag, useMessage } from 'naive-ui'
import { ref } from 'vue'
import { errorText } from '@/api/client'
import type { Person } from '@/api/types'
import PersonDot from '@/components/PersonDot.vue'
import PersonForm from '@/features/people/PersonForm.vue'
import { usePeople } from '@/stores/people'
import { useSession } from '@/stores/session'
import PassphraseDialog from './PassphraseDialog.vue'

const people = usePeople()
const session = useSession()
const message = useMessage()
const editing = ref<number | 'new' | null>(null)
const passFor = ref<Person | null>(null)

async function remove(p: Person) {
  try {
    await people.remove(p.id!)
    message.success(`Removed ${p.name}`)
  } catch (e) {
    message.error(errorText(e))
  }
}

function saved(p: Person) {
  editing.value = null
  // A new admin can't sign in until they have a passphrase.
  if (p.admin && !p.hasPassphrase) passFor.value = p
}
</script>

<template>
  <div class="page narrow">
    <div class="row head">
      <h1 class="grow">People</h1>
      <n-button v-if="editing !== 'new'" type="primary" @click="editing = 'new'">Add someone</n-button>
    </div>
    <div v-if="editing === 'new'" class="card pad">
      <person-form submit-label="Add" @saved="saved" @cancel="editing = null" />
    </div>
    <ul class="list">
      <li v-for="p in people.all" :key="p.id!" class="card pad" :data-person="p.name">
        <person-form v-if="editing === p.id" :person="p" @saved="saved" @cancel="editing = null" />
        <div v-else class="row">
          <person-dot :name="p.name" :color="p.color" :size="36" />
          <div class="grow">
            <b>{{ p.name }}</b>
            <span v-if="p.id === session.admin?.id" class="faint small"> · you</span>
            <n-tag v-if="p.admin" size="small" :bordered="false" type="warning" class="tag">Admin</n-tag>
            <div class="faint small">
              {{ p.role === 'kid' ? 'Kid interface' : 'Adult interface' }}
              <template v-if="p.admin && !p.hasPassphrase"> · can't sign in until a passphrase is set</template>
            </div>
          </div>
          <n-button v-if="p.admin" size="small" quaternary @click="passFor = p">
            {{ p.hasPassphrase ? 'Passphrase…' : 'Set passphrase…' }}
          </n-button>
          <n-button size="small" quaternary @click="editing = p.id">Edit</n-button>
          <n-popconfirm @positive-click="remove(p)">
            <template #trigger>
              <n-button size="small" quaternary :disabled="p.id === session.admin?.id">Remove</n-button>
            </template>
            Remove {{ p.name }}? What they did stays in the history.
          </n-popconfirm>
        </div>
      </li>
    </ul>
    <passphrase-dialog v-if="passFor" :person="passFor" @close="passFor = null" />
  </div>
</template>

<style scoped>
.narrow {
  max-width: 760px;
}
.head {
  margin-bottom: 16px;
}
.pad {
  padding: 14px 16px;
}
.tag {
  margin-left: 8px;
}
.list {
  list-style: none;
  margin: 12px 0 0;
  padding: 0;
  display: grid;
  gap: 8px;
}
</style>
