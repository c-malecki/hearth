<script setup lang="ts">
// The console's first page (M1): the live event stream. The live house, place controls and the
// device lab join it in M4.
import EventStream from './EventStream.vue'
</script>

<template>
  <div>
    <div class="row head">
      <h1 class="grow">Events</h1>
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
