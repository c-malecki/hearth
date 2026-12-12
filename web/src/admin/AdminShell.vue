<script setup lang="ts">
// The admin dashboard's frame: a side bar of dashboard pages, the live-stream status and the
// signed-in admin's menu. Items, Ask, the floor plan, the live house and devices join the side bar
// in M3–M5.
import { Building, Bulb, ChevronUp, Cpu, Key, ListDetails, Logout, Moon, Sun, Users } from '@vicons/tabler'
import { NDropdown, NIcon, useMessage } from 'naive-ui'
import { computed, h, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { errorText } from '@/api/client'
import { liveConnected } from '@/api/live'
import { isDark, themeChoice } from '@/app/theme'
import PersonDot from '@/components/PersonDot.vue'
import { usePeople } from '@/stores/people'
import { useSession } from '@/stores/session'
import PassphraseDialog from './PassphraseDialog.vue'

const session = useSession()
const people = usePeople()
const router = useRouter()
const message = useMessage()
const changing = ref(false)
onMounted(() => people.load().catch(() => {}))

const pages = [
  { to: '/admin/house', label: 'House', icon: Building },
  { to: '/admin/people', label: 'People', icon: Users },
  { to: '/admin/devices', label: 'Devices', icon: Cpu },
  { to: '/admin/activity', label: 'Activity', icon: ListDetails },
]

const me = computed(() => people.me ?? session.admin)
const icon = (c: unknown) => () => h(NIcon, null, { default: () => h(c as never) })
const menu = computed(() => [
  { key: 'passphrase', label: 'Change passphrase', icon: icon(Key) },
  { key: 'virtual', label: 'Open the virtual house', icon: icon(Bulb) },
  { key: 'theme', label: isDark.value ? 'Light mode' : 'Dark mode', icon: icon(isDark.value ? Sun : Moon) },
  { type: 'divider', key: 'd1' },
  { key: 'signout', label: 'Sign out', icon: icon(Logout) },
])
async function pick(key: string) {
  if (key === 'passphrase') changing.value = true
  if (key === 'virtual') window.open('/virtual', 'hearth-virtual')
  if (key === 'theme') themeChoice.value = isDark.value ? 'light' : 'dark'
  if (key === 'signout') {
    try {
      await session.signOut()
      router.replace('/admin/sign-in')
    } catch (e) {
      message.error(errorText(e))
    }
  }
}
</script>

<template>
  <div class="dash">
    <aside class="side">
      <router-link to="/admin" class="brand">
        <img src="/icon.svg" alt="" width="26" height="26" />
        <span>Hearth</span>
      </router-link>
      <nav aria-label="Dashboard">
        <router-link v-for="p in pages" :key="p.to" :to="p.to" active-class="on">
          <n-icon :component="p.icon" :size="18" />{{ p.label }}
        </router-link>
      </nav>
      <div class="grow" />
      <div class="status small">
        <span class="live" :class="{ on: liveConnected }" />
        {{ liveConnected ? 'Live' : 'Connecting…' }}
      </div>
      <n-dropdown v-if="me" trigger="click" :options="menu" placement="top-start" @select="pick">
        <button class="me" :aria-label="`${me.name}: menu`">
          <person-dot :name="me.name" :color="me.color" :size="28" />
          <span class="grow me-name">{{ me.name }}</span>
          <n-icon :component="ChevronUp" :size="16" class="faint" />
        </button>
      </n-dropdown>
    </aside>
    <main class="main">
      <router-view />
    </main>
    <passphrase-dialog v-if="changing && me" :person="me" @close="changing = false" />
  </div>
</template>

<style scoped>
.dash {
  min-height: 100vh;
  display: grid;
  grid-template-columns: 210px minmax(0, 1fr);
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
  padding: 0 6px;
  font-weight: 700;
  font-size: 1.1rem;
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
  gap: 10px;
  padding: 8px 10px;
  border-radius: 8px;
  color: var(--muted);
  text-decoration: none;
}
nav a:hover {
  color: var(--text);
}
nav a.on {
  background: var(--accent-soft);
  color: var(--text);
}
.status {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 6px;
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
.me {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 6px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: none;
  color: var(--text);
  font: inherit;
  text-align: left;
  cursor: pointer;
}
.me:hover {
  border-color: var(--accent);
}
.main {
  min-width: 0;
  padding: 16px 8px;
}
/* A narrow window (the dashboard is for PCs and laptops, but stays usable). */
@media (max-width: 760px) {
  .dash {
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
  .side .grow,
  .me-name {
    display: none;
  }
  nav {
    display: flex;
    flex-wrap: wrap;
    min-width: 0;
  }
  .me {
    width: auto;
  }
}
</style>
