<script setup lang="ts">
// The master console's frame: always dark, a side bar of console pages, the live-stream status and
// who is at the controls.
import { ListDetails } from '@vicons/tabler'
import { NIcon } from 'naive-ui'
import { onBeforeUnmount, onMounted } from 'vue'
import { liveConnected } from '@/api/live'
import { forceDark } from '@/app/theme'
import PersonDot from '@/components/PersonDot.vue'
import { usePeople } from '@/stores/people'

const people = usePeople()
onMounted(() => (forceDark.value = true))
onBeforeUnmount(() => (forceDark.value = false))

const pages = [{ to: '/console', label: 'Events', icon: ListDetails }]
</script>

<template>
  <div class="console">
    <aside class="side">
      <router-link to="/" class="brand">
        <img src="/icon.svg" alt="" width="24" height="24" />
        <span>Console</span>
      </router-link>
      <nav aria-label="Console">
        <router-link v-for="p in pages" :key="p.to" :to="p.to" exact-active-class="on">
          <n-icon :component="p.icon" :size="18" />{{ p.label }}
        </router-link>
      </nav>
      <div class="grow" />
      <div class="status small">
        <span class="live" :class="{ on: liveConnected }" />
        {{ liveConnected ? 'Live' : 'Connecting…' }}
      </div>
      <div v-if="people.me" class="row who small">
        <person-dot :name="people.me.name" :color="people.me.color" :size="22" />
        <span>{{ people.me.name }}</span>
      </div>
    </aside>
    <main class="main">
      <router-view />
    </main>
  </div>
</template>

<style scoped>
.console {
  min-height: 100vh;
  display: grid;
  grid-template-columns: 200px 1fr;
}
.side {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 16px 12px;
  border-right: 1px solid var(--line);
  background: var(--card);
  position: sticky;
  top: 0;
  height: 100vh;
}
.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 700;
  color: var(--text);
  text-decoration: none;
}
nav {
  display: grid;
  gap: 2px;
}
nav a {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 10px;
  border-radius: 8px;
  color: var(--muted);
  text-decoration: none;
}
nav a.on {
  background: var(--accent-soft);
  color: var(--text);
}
.status {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--muted);
}
.live {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: var(--faint);
}
.live.on {
  background: var(--ok);
  box-shadow: 0 0 8px var(--ok);
}
.main {
  min-width: 0;
  padding: 20px 24px;
}
@media (max-width: 720px) {
  .console {
    grid-template-columns: 1fr;
  }
  .side {
    position: static;
    height: auto;
    flex-direction: row;
    flex-wrap: wrap;
    align-items: center;
    border-right: none;
    border-bottom: 1px solid var(--line);
  }
  .side .grow {
    display: none;
  }
  nav {
    display: flex;
  }
  .main {
    padding: 16px;
  }
}
</style>
