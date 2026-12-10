<script setup lang="ts">
// The household: names, interfaces (adult or kid) and colors.
import { NButton, NPopconfirm, useMessage } from 'naive-ui'
import { ref } from 'vue'
import { errorText } from '@/api/client'
import type { Person } from '@/api/types'
import PersonDot from '@/components/PersonDot.vue'
import { usePeople } from '@/stores/people'
import PersonForm from './PersonForm.vue'

const people = usePeople()
const message = useMessage()
const editing = ref<number | 'new' | null>(null)

async function remove(p: Person) {
  try {
    await people.remove(p.id!)
    message.success(`Removed ${p.name}`)
  } catch (e) {
    message.error(errorText(e))
  }
}
</script>

<template>
  <div class="page narrow">
    <div class="row head">
      <h1 class="grow">People</h1>
      <n-button v-if="editing !== 'new'" type="primary" @click="editing = 'new'">Add someone</n-button>
    </div>
    <div v-if="editing === 'new'" class="card pad">
      <person-form submit-label="Add" @saved="editing = null" @cancel="editing = null" />
    </div>
    <ul class="list">
      <li v-for="p in people.all" :key="p.id!" class="card pad">
        <person-form v-if="editing === p.id" :person="p" @saved="editing = null" @cancel="editing = null" />
        <div v-else class="row">
          <person-dot :name="p.name" :color="p.color" :size="36" />
          <div class="grow">
            <b>{{ p.name }}</b>
            <span v-if="p.id === people.meId" class="faint small"> · you, on this device</span>
            <div class="faint small">{{ p.role === 'kid' ? 'Kid interface' : 'Adult interface' }}</div>
          </div>
          <n-button size="small" quaternary @click="editing = p.id">Edit</n-button>
          <n-popconfirm @positive-click="remove(p)">
            <template #trigger>
              <n-button size="small" quaternary :disabled="p.id === people.meId">Remove</n-button>
            </template>
            Remove {{ p.name }}? What they did stays in the history.
          </n-popconfirm>
        </div>
      </li>
    </ul>
  </div>
</template>

<style scoped>
.narrow {
  max-width: 720px;
}
.head {
  margin-bottom: 16px;
}
.pad {
  padding: 14px 16px;
}
.list {
  list-style: none;
  margin: 12px 0 0;
  padding: 0;
  display: grid;
  gap: 8px;
}
</style>
