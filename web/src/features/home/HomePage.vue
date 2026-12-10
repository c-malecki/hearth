<script setup lang="ts">
// Home: for now, the three surfaces of cut 1 and how to use them together. Places, the floor plan,
// items and the Ask bar arrive in the next milestones.
import { Bulb, DeviceDesktop, Home } from '@vicons/tabler'
import { NIcon } from 'naive-ui'
import { usePeople } from '@/stores/people'

const people = usePeople()
</script>

<template>
  <div class="page">
    <h1>Hi{{ people.me ? `, ${people.me.name}` : '' }}</h1>
    <p class="muted">Hearth knows where things are, and uses the house itself to show you.</p>
    <div class="surfaces">
      <router-link class="card surface link" to="/places">
        <n-icon :component="Home" :size="26" />
        <h2>Places</h2>
        <p class="muted small">
          Levels, rooms and furniture, each container drawn from its real front. Items and the Ask bar come next.
        </p>
      </router-link>
      <a class="card surface link" href="/console" target="hearth-console">
        <n-icon :component="DeviceDesktop" :size="26" />
        <h2>The console</h2>
        <p class="muted small">Your control room: the live house, flash and beep, the device lab, the event stream.</p>
      </a>
      <a class="card surface link" href="/virtual" target="hearth-virtual">
        <n-icon :component="Bulb" :size="26" />
        <h2>The virtual house</h2>
        <p class="muted small">
          Mock hardware: LED jewels, buzzers and speakers that obey the hub exactly like the real ESP32 nodes will.
        </p>
      </a>
    </div>
  </div>
</template>

<style scoped>
.surfaces {
  margin-top: 20px;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(240px, 1fr));
  gap: 12px;
}
.surface {
  padding: 18px;
  display: grid;
  gap: 6px;
  color: var(--text);
  text-decoration: none;
}
.surface p {
  margin: 0;
}
.link:hover {
  border-color: var(--accent);
}
</style>
