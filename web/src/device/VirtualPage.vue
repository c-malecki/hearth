<script setup lang="ts">
// The virtual house: mock hardware that obeys the hub exactly like real ESP32 nodes will (cut 4).
// Browsers only play sound after a click on the page, hence the "Start sound" button. The nodes
// themselves arrive in M4.
import { NButton } from 'naive-ui'
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { forceDark } from '@/app/theme'

const soundOn = ref(false)
onMounted(() => (forceDark.value = true))
onBeforeUnmount(() => (forceDark.value = false))

function startSound() {
  const Ctx = window.AudioContext
  if (Ctx) new Ctx().resume()
  soundOn.value = true
}
</script>

<template>
  <div class="virtual">
    <header class="row">
      <h1 class="grow">Virtual house</h1>
      <n-button v-if="!soundOn" type="primary" @click="startSound">Start sound</n-button>
      <span v-else class="faint small">Sound on</span>
    </header>
    <div class="empty card">
      <p><b>No virtual nodes yet.</b></p>
      <p class="muted small">
        Virtual LED jewels, buzzers and speakers come in milestone 4. You'll add them in the console's device lab, map
        them to compartments, and they'll light up here when someone asks where something is.
      </p>
    </div>
  </div>
</template>

<style scoped>
.virtual {
  min-height: 100vh;
  padding: 20px 16px;
  max-width: 1180px;
  margin: 0 auto;
}
header {
  margin-bottom: 16px;
}
.empty {
  padding: 20px;
}
.empty p {
  margin: 0 0 6px;
}
</style>
