<script setup lang="ts">
// Activity: everything that happens in the house, live (the console's event stream). The live house,
// place controls and the device lab get their own dashboard pages in M4.
import EventStream from './EventStream.vue'
</script>

<template>
  <div class="page">
    <div class="row head">
      <h1 class="grow">Activity</h1>
      <span class="faint small">Everything that happens in the house, live.</span>
    </div>
    <event-stream />
  </div>
</template>

<style scoped>
.head {
  margin-bottom: 12px;
}
</style>
