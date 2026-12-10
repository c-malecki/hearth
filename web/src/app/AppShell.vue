<script setup lang="ts">
// The frame around the app's pages: the header (brand, main links, the person menu) and, on phones,
// a tab bar at the bottom. The console and the virtual house open in their own tabs.
import { Building, Bulb, DeviceDesktop, Home, Moon, Sun, SwitchHorizontal, Users } from '@vicons/tabler'
import { NDropdown, NIcon } from 'naive-ui'
import { computed, h } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PersonDot from '@/components/PersonDot.vue'
import { usePeople } from '@/stores/people'
import { isDark, themeChoice } from './theme'

const people = usePeople()
const route = useRoute()
const router = useRouter()

const nav = [
  { to: '/', label: 'Home', icon: Home, match: (p: string) => p === '/' },
  { to: '/places', label: 'Places', icon: Building, match: (p: string) => p.startsWith('/places') },
]
const active = (m: (p: string) => boolean) => m(route.path)

const icon = (c: unknown) => () => h(NIcon, null, { default: () => h(c as never) })
const menu = computed(() => [
  { key: 'switch', label: 'Switch person', icon: icon(SwitchHorizontal) },
  { key: 'people', label: 'People', icon: icon(Users) },
  { type: 'divider', key: 'd1' },
  { key: 'console', label: 'Open the console', icon: icon(DeviceDesktop) },
  { key: 'virtual', label: 'Open the virtual house', icon: icon(Bulb) },
  { type: 'divider', key: 'd2' },
  { key: 'theme', label: isDark.value ? 'Light mode' : 'Dark mode', icon: icon(isDark.value ? Sun : Moon) },
])
function pick(key: string) {
  if (key === 'switch') people.pick(null)
  if (key === 'people') router.push('/people')
  if (key === 'console') window.open('/console', 'hearth-console')
  if (key === 'virtual') window.open('/virtual', 'hearth-virtual')
  if (key === 'theme') themeChoice.value = isDark.value ? 'light' : 'dark'
}
</script>

<template>
  <div class="shell">
    <header class="top">
      <div class="inner">
        <router-link to="/" class="brand" aria-label="Hearth home">
          <img src="/icon.svg" alt="" width="26" height="26" />
          <span>Hearth</span>
        </router-link>
        <nav class="links" aria-label="Main">
          <router-link v-for="n in nav" :key="n.to" :to="n.to" :class="{ on: active(n.match) }">
            <n-icon :component="n.icon" :size="18" />{{ n.label }}
          </router-link>
        </nav>
        <div class="grow" />
        <n-dropdown v-if="people.me" trigger="click" :options="menu" placement="bottom-end" @select="pick">
          <button class="me" :aria-label="`${people.me.name}: menu`">
            <person-dot :name="people.me.name" :color="people.me.color" :size="30" />
            <span class="me-name">{{ people.me.name }}</span>
          </button>
        </n-dropdown>
      </div>
    </header>
    <main>
      <router-view />
    </main>
  </div>
</template>

<style scoped>
.top {
  position: sticky;
  top: 0;
  z-index: 10;
  background: var(--card);
  border-bottom: 1px solid var(--line);
}
.inner {
  max-width: 1180px;
  margin: 0 auto;
  padding: 8px 16px;
  display: flex;
  align-items: center;
  gap: 18px;
}
.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 700;
  font-size: 1.1rem;
  color: var(--text);
  text-decoration: none;
}
.links {
  display: flex;
  gap: 4px;
}
.links a {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 10px;
  border-radius: 8px;
  color: var(--muted);
  text-decoration: none;
}
.links a.on {
  color: var(--text);
  background: var(--accent-soft);
}
.me {
  display: flex;
  align-items: center;
  gap: 8px;
  background: none;
  border: none;
  color: var(--text);
  font: inherit;
  cursor: pointer;
  padding: 2px;
}
@media (max-width: 640px) {
  .me-name,
  .brand span {
    display: none;
  }
}
</style>
