<script setup lang="ts">
// "Who's using this?": shown until someone is picked on this device. A brand-new household adds
// its first person here.
import { NButton, NModal } from 'naive-ui'
import { ref } from 'vue'
import PersonDot from '@/components/PersonDot.vue'
import { usePeople } from '@/stores/people'
import PersonForm from './PersonForm.vue'

const people = usePeople()
const adding = ref(false)
</script>

<template>
  <n-modal
    :show="true"
    preset="card"
    :title="
      people.all.length && !adding ? 'Who\'s using this?' : people.all.length ? 'Add someone' : 'Welcome to Hearth'
    "
    :closable="false"
    :mask-closable="false"
    :close-on-esc="false"
    class="who-modal"
    style="width: min(560px, calc(100vw - 32px))"
  >
    <div class="who">
      <template v-if="people.all.length && !adding">
        <p class="muted small">Hearth marks things for you in your color. You can switch any time.</p>
        <div class="people">
          <button v-for="p in people.all" :key="p.id!" class="person" @click="people.pick(p.id!)">
            <person-dot :name="p.name" :color="p.color" :size="56" />
            <span>{{ p.name }}</span>
            <span class="faint small">{{ p.role === 'kid' ? 'Kid' : 'Adult' }}</span>
          </button>
        </div>
        <n-button quaternary size="small" @click="adding = true">Someone else…</n-button>
      </template>
      <template v-else>
        <p v-if="!people.all.length" class="muted small">
          Start with yourself. You can add the rest of the household after.
        </p>
        <person-form
          :submit-label="people.all.length ? 'Add' : 'Start'"
          @saved="(p) => people.pick(p.id!)"
          @cancel="adding = false"
        />
        <n-button v-if="people.all.length" quaternary size="small" @click="adding = false">Back</n-button>
      </template>
    </div>
  </n-modal>
</template>

<style scoped>
.who {
  display: grid;
  gap: 14px;
}
.people {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(110px, 1fr));
  gap: 10px;
}
.person {
  display: grid;
  justify-items: center;
  gap: 6px;
  padding: 14px 8px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  cursor: pointer;
}
.person:hover,
.person:focus-visible {
  border-color: var(--accent);
}
</style>
