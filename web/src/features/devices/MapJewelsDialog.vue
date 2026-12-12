<script setup lang="ts">
// Mapping a node's jewels to drawers and doors, one at a time: the node lights only that jewel
// (white), and you click where it is on the container's front. Closing puts the node back to
// showing what it should.
import { NButton, NModal, useMessage } from 'naive-ui'
import { computed, ref, watch } from 'vue'
import { errorText } from '@/api/client'
import type { Node } from '@/api/types'
import LayoutView from '@/features/places/LayoutView.vue'
import { useDevices } from '@/stores/devices'
import { usePlaces } from '@/stores/places'
import JewelRow from './JewelRow.vue'

const props = defineProps<{ node: Node | null }>()
const emit = defineEmits<{ close: [] }>()
const devices = useDevices()
const places = usePlaces()
const message = useMessage()

const step = ref(0)
const live = computed(() => devices.nodes.find((n) => n.id === props.node?.id) ?? null)
const container = computed(() => places.get(live.value?.placeId))
const mappedTo = computed(() => live.value?.segments.find((s) => s.led === step.value)?.placeId ?? null)
const names = computed(() => new Map(places.children(container.value?.id).map((c) => [c.id, c.name])))
const aspect = computed(() => {
  const s = container.value?.size
  return s?.w && s?.h ? s.w / s.h : 1
})

async function light() {
  const n = live.value
  if (!n) return
  try {
    await devices.mapStep(n.id, step.value)
  } catch (e) {
    message.warning(errorText(e))
  }
}
watch(
  () => props.node?.id,
  (id) => {
    if (!id) return
    step.value = 0
    light()
  },
)

async function go(to: number) {
  const n = live.value
  if (!n) return
  if (to >= n.leds) return done()
  step.value = Math.max(0, to)
  await light()
}
async function mapTo(placeId: number) {
  const n = live.value
  if (!n) return
  try {
    await devices.mapLED(n.id, step.value, placeId)
    await go(step.value + 1)
  } catch (e) {
    message.error(errorText(e))
  }
}
async function done() {
  const n = live.value
  emit('close')
  if (n) devices.mapStep(n.id, null).catch(() => {})
}
</script>

<template>
  <n-modal
    :show="!!node"
    preset="card"
    class="map-jewels"
    :title="`Map the jewels of ${node?.name ?? ''}`"
    :style="{ width: 'min(560px, 94vw)' }"
    @update:show="(v: boolean) => !v && done()"
  >
    <template v-if="live && container">
      <p class="lead">
        <b>Jewel {{ step + 1 }} of {{ live.leds }}</b> is lit white on the node. Which drawer or door is it on?
      </p>
      <jewel-row :jewels="devices.jewelsOf(live)" :current="step" />
      <div v-if="container.layout" class="front">
        <layout-view
          :root="container.layout"
          :aspect="aspect"
          :view="container.view"
          :names="names"
          :glow="mappedTo ? { ids: [mappedTo], color: '#f59e0b' } : null"
          :max-height="260"
          clickable
          @select="(_, c) => c.placeId && mapTo(c.placeId)"
        />
      </div>
      <div class="row actions">
        <n-button size="small" :type="mappedTo === container.id ? 'primary' : 'default'" @click="mapTo(container.id)">
          The whole {{ container.name }}
        </n-button>
        <n-button size="small" quaternary @click="mapTo(0)">Not used</n-button>
        <span class="grow" />
        <n-button size="small" :disabled="step === 0" @click="go(step - 1)">Back</n-button>
        <n-button size="small" @click="go(step + 1)">{{ step + 1 < live.leds ? 'Skip' : 'Done' }}</n-button>
      </div>
      <p class="faint small">Clicking a drawer or door maps the jewel and lights the next one.</p>
    </template>
    <p v-else-if="live" class="muted">Say which container {{ live.name }} is on first.</p>
  </n-modal>
</template>

<style scoped>
.lead {
  margin: 0 0 12px;
}
.front {
  margin: 14px 0;
}
.actions {
  gap: 6px;
  flex-wrap: wrap;
}
p {
  margin: 8px 0 0;
}
</style>
