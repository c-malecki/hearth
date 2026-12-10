<script setup lang="ts">
// "Who's using this?": shown in client apps until someone is picked on this device. People are
// added on the admin dashboard, so an empty household points there.
import { NModal } from 'naive-ui'
import PersonDot from '@/components/PersonDot.vue'
import { usePeople } from '@/stores/people'

const people = usePeople()
</script>

<template>
  <n-modal
    :show="true"
    preset="card"
    :title="people.all.length ? 'Who\'s using this?' : 'Welcome to Hearth'"
    :closable="false"
    :mask-closable="false"
    :close-on-esc="false"
    class="who-modal"
    style="width: min(560px, calc(100vw - 32px))"
  >
    <div class="who">
      <template v-if="people.all.length">
        <p class="muted small">Hearth marks things for you in your color. You can switch any time.</p>
        <div class="people">
          <button v-for="p in people.all" :key="p.id!" class="person" @click="people.pick(p.id!)">
            <person-dot :name="p.name" :color="p.color" :size="56" />
            <span>{{ p.name }}</span>
            <span class="faint small">{{ p.role === 'kid' ? 'Kid' : 'Adult' }}</span>
          </button>
        </div>
      </template>
      <p v-else class="muted">
        Nobody's in the household yet. Set Hearth up on the <a href="/admin">admin dashboard</a> first.
      </p>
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
