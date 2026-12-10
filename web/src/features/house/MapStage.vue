<script setup lang="ts">
// The House view's map: one level's floor plan filling its space. The camera glides to the room in
// focus (the others dim), the open container or spot glows in your color, and clicking a room,
// container or spot opens it; clicking the bare floor goes back to the whole level.
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { Place } from '@/api/types'
import { center, contains, fit, planItems, type Box, type PlanItem } from '@/features/plan/plan'
import PlanSvg from '@/features/plan/PlanSvg.vue'
import { usePeople } from '@/stores/people'
import { usePlaces } from '@/stores/places'
import { glide } from './camera'

const props = withDefaults(
  defineProps<{
    level: Place
    /** The room to zoom to. */
    room?: number | null
    /** Places to make glow: the open container, a hovered crumb. */
    glow?: number[]
  }>(),
  { room: null, glow: () => [] },
)
const emit = defineEmits<{ open: [id: number] }>()

const places = usePlaces()
const people = usePeople()

const box = ref<HTMLElement | null>(null)
const size = ref({ w: 800, h: 500 })
const view = ref<Box>({ x: 0, y: 0, w: 480, h: 360 })
let stop: (() => void) | null = null
let ro: ResizeObserver | null = null

const items = computed(() => planItems(props.level, (id) => places.children(id)))
const bounds = computed(() => ({ w: props.level.geometry?.w ?? 480, h: props.level.geometry?.h ?? 360 }))
const roomItem = computed(() => items.value.find((i) => i.id === props.room && i.geometry))

/** What the camera should show: the room in focus with some floor around it, or the whole level. */
function target(): Box {
  const aspect = size.value.w / Math.max(size.value.h, 1)
  const g = roomItem.value?.geometry
  return g ? fit(g, aspect, 30) : fit({ x: 0, y: 0, ...bounds.value }, aspect, 16)
}
function moveCamera(animate: boolean) {
  stop?.()
  const to = target()
  if (!animate || matchMedia('(prefers-reduced-motion: reduce)').matches) view.value = to
  else stop = glide(view.value, to, 280, (b) => (view.value = b))
}
watch(
  () => [props.room, props.level.id, props.level.geometry?.w, props.level.geometry?.h],
  () => moveCamera(true),
)
onMounted(() => {
  ro = new ResizeObserver(([e]) => {
    const { width, height } = e!.contentRect
    if (!width || !height) return
    const first = size.value.w === 800 && size.value.h === 500
    size.value = { w: width, h: height }
    moveCamera(false)
    if (first) view.value = target()
  })
  if (box.value) ro.observe(box.value)
})
onBeforeUnmount(() => {
  ro?.disconnect()
  stop?.()
})

/** Bright while a room is in focus: the room, what stands in it, and shapes drawn inside it. */
const bright = computed(() => {
  const r = roomItem.value
  if (!r) return null
  const inRoom = new Set(places.children(r.id!).map((c) => `p${c.id}`))
  return items.value
    .filter((i) => {
      if (i.key === r.key || inRoom.has(i.key)) return true
      if (i.kind !== 'shape' || !i.geometry) return false
      const c = center(i.geometry)
      return contains(r.geometry!, c.x, c.y)
    })
    .map((i) => i.key)
})
const highlight = computed(() =>
  props.glow.length ? { keys: props.glow.map((id) => `p${id}`), color: people.me?.color ?? '#f59e0b' } : null,
)

function click(it: PlanItem) {
  if (it.id) emit('open', it.id)
  else emit('open', props.level.id) // a drawn shape: back to the floor
}
</script>

<template>
  <div ref="box" class="stage">
    <plan-svg
      :items="items"
      :bounds="bounds"
      :view-box="view"
      :highlight="highlight"
      :bright="bright"
      clickable
      @item-click="click"
      @bg-down="emit('open', level.id)"
    />
  </div>
</template>

<style scoped>
.stage {
  width: 100%;
  height: 100%;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--bg);
  overflow: hidden;
}
</style>
