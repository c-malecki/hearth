<script setup lang="ts">
// The landing page. In cut 1 Hearth is the admin dashboard and the virtual house; the client apps
// (one for the kids, an accessible one for phones) arrive with quests in cut 2 and will live here.
import { Bulb, DeviceDesktop, DeviceMobile } from '@vicons/tabler'
import { NIcon } from 'naive-ui'
</script>

<template>
  <div class="page">
    <div class="brand">
      <img src="/icon.svg" alt="" width="34" height="34" />
      <h1>Hearth</h1>
    </div>
    <p class="muted">Hearth knows where things are, and uses the house itself to show you.</p>
    <div class="surfaces">
      <router-link class="card surface link" to="/admin">
        <n-icon :component="DeviceDesktop" :size="26" />
        <h2>The dashboard</h2>
        <p class="muted small">
          For the admin, on the PC or a laptop: build the house and its containers, manage people, watch everything that
          happens.
        </p>
      </router-link>
      <a class="card surface link" href="/virtual" target="hearth-virtual">
        <n-icon :component="Bulb" :size="26" />
        <h2>The virtual house</h2>
        <p class="muted small">
          Mock hardware: LED jewels, buzzers and speakers that obey the hub exactly like the real ESP32 nodes will.
        </p>
      </a>
      <div class="card surface soon">
        <n-icon :component="DeviceMobile" :size="26" />
        <h2>Client apps</h2>
        <p class="muted small">
          For everyone else, on their own devices: quests, finding things, keeping items up to date. They arrive with
          quests.
        </p>
      </div>
    </div>
  </div>
</template>

<style scoped>
.brand {
  display: flex;
  align-items: center;
  gap: 12px;
}
.brand h1 {
  margin: 0;
}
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
.soon {
  opacity: 0.7;
}
</style>
