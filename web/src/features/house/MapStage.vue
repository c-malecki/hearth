<script setup lang="ts">
// The House view's map: one level's floor plan filling its space. The camera glides to the room in
// focus (the others dim), the open container or spot glows in your color, and clicking a room,
// container or spot opens it; clicking the bare floor goes back to the whole level.
//
// Furniture is arranged here too:
// - placing: a container or spot being put down (just added, its tile's badge, or a tile dragged
//   in) follows the pointer as an outline; a click puts it down, R turns it, Esc leaves it for later;
// - Arrange mode (A): drag containers and spots to move them; drag out a box on the floor (or
//   Shift-click) to select several and move them together; one selected shows handles to resize it;
//   R turns, Delete takes them off the map, Ctrl+A selects everything, Ctrl+Z undoes.
// Each change is saved right away as one plan save; the server puts the thing in the room it
// stands in.
import { HandMove } from '@vicons/tabler'
import { NButton, NIcon, useMessage } from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { errorText } from '@/api/client'
import type { Geometry, Place } from '@/api/types'
import {
  boxBetween,
  center,
  centerAt,
  contains,
  DRAG_PLACE,
  fit,
  ghostAt,
  moveTo,
  overlaps,
  planItems,
  resize,
  roomUnder,
  turn,
  type Box,
  type Handle,
  type PlanItem,
} from '@/features/plan/plan'
import PlanSvg from '@/features/plan/PlanSvg.vue'
import { useDevices } from '@/stores/devices'
import { usePeople } from '@/stores/people'
import { usePlaces } from '@/stores/places'
import { glide } from './camera'
import { arranging, placing } from './usePlaceActions'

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
const devices = useDevices()
const message = useMessage()

const box = ref<HTMLElement | null>(null)
const svg = ref<InstanceType<typeof PlanSvg> | null>(null)
const size = ref({ w: 800, h: 500 })
const view = ref<Box>({ x: 0, y: 0, w: 480, h: 360 })
let stop: (() => void) | null = null
let ro: ResizeObserver | null = null

const base = computed(() => planItems(props.level, (id) => places.children(id)))
const bounds = computed(() => ({ w: props.level.geometry?.w ?? 480, h: props.level.geometry?.h ?? 360 }))
const roomItem = computed(() => base.value.find((i) => i.id === props.room && i.geometry))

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
  (now, before) => {
    // While arranging, the camera stays put, unless you went to another floor.
    if (arranging.value && now[1] === before?.[1]) return
    moveCamera(true)
  },
)

// ---- Placing and arranging ----

/** Where the pointer is on the plan (inches), while it's over the map. */
const pointer = ref<{ x: number; y: number } | null>(null)
const turns = ref(0)
/** What's selected in Arrange mode: plan keys of containers and spots. */
const selected = ref<string[]>([])
const dropTarget = ref<string | null>(null)
type Pt = { x: number; y: number }
/** A drag in Arrange mode: the thing grabbed, everything moving with it (the selection), and how
 * far they've moved. */
const drag = ref<{
  grab: string
  from: Pt
  orig: Map<string, { id: number; g: Geometry }>
  dx: number
  dy: number
} | null>(null)
/** A resize in Arrange mode: one thing, by one of its handles. */
const sizing = ref<{ key: string; id: number; handle: Handle; orig: Geometry; g: Geometry } | null>(null)
/** A box being dragged out to select several. With Shift, it adds to what was already selected. */
const marquee = ref<{ from: Pt; to: Pt; before: string[] } | null>(null)
type Change = { id: number; geometry: Geometry | null }
/** Undo steps: what the places' geometry was before each change. */
const undoStack = ref<Change[][]>([])
const saving = ref(false)

const placingPlace = computed(() => {
  const p = placing.value ? places.get(placing.value) : undefined
  return p && places.levelOf(p.id)?.id === props.level.id ? p : undefined
})
watch(placing, () => (turns.value = 0))
watch(arranging, (on) => {
  if (!on) selected.value = []
})
watch(
  () => props.level.id,
  () => {
    selected.value = []
    undoStack.value = []
  },
)

function ghostOf(p: Place, x: number, y: number): Geometry {
  return ghostAt(p.kind === 'spot' ? 'spot' : 'container', p.size, p.view, x, y, turns.value)
}

/** What's drawn: the plan, with the thing being dragged where it is now and the outline of the
 * thing being put down following the pointer. */
const items = computed<PlanItem[]>(() => {
  const d = drag.value
  const p = placingPlace.value
  let out = base.value
  if (d)
    out = out.map((i) => {
      const o = d.orig.get(i.key)
      return o ? { ...i, geometry: { ...o.g, x: o.g.x + d.dx, y: o.g.y + d.dy } } : i
    })
  const z = sizing.value
  if (z) out = out.map((i) => (i.key === z.key ? { ...i, geometry: z.g } : i))
  if (p && pointer.value) {
    out = out.filter((i) => i.id !== p.id)
    out = [
      ...out,
      {
        key: '__ghost',
        id: p.id,
        kind: p.kind === 'spot' ? 'spot' : 'container',
        name: p.name,
        icon: p.icon,
        color: '',
        geometry: ghostOf(p, pointer.value.x, pointer.value.y),
      },
    ]
  }
  return out
})

/** The room something would land in. */
function roomFor(g: Geometry, key: string) {
  return roomUnder(
    base.value.filter((i) => i.key !== key),
    g,
  )
}
/** Containers and spots on the map: what Arrange mode can pick up. */
const movable = computed(() =>
  base.value.filter((i) => (i.kind === 'container' || i.kind === 'spot') && i.id && i.geometry),
)

function toPlan(e: { clientX: number; clientY: number }) {
  return svg.value?.toPlan(e) ?? { x: 0, y: 0 }
}

function hover(e: PointerEvent) {
  pointer.value = toPlan(e)
  const p = placingPlace.value
  if (p && !drag.value)
    dropTarget.value = roomFor(ghostOf(p, pointer.value.x, pointer.value.y), `p${p.id}`)?.key ?? null
}
function leave() {
  pointer.value = null
  if (!drag.value) dropTarget.value = null
}

/** Saves new geometry for one or several places (null: off the map) as one plan save,
 * remembering the old geometry for undo. */
async function save(changes: Change[], undoable = true) {
  changes = changes.filter((c) => places.get(c.id))
  if (!changes.length) return
  const before = changes.map((c) => ({ id: c.id, geometry: places.get(c.id)!.geometry ?? null }))
  const lv = props.level
  saving.value = true
  try {
    const res = await places.savePlan(lv.id, {
      bounds: lv.geometry ?? { shape: 'rect', x: 0, y: 0, ...bounds.value },
      shapes: lv.shapes ?? [],
      places: changes,
    })
    if (undoable) undoStack.value.push(before)
    if (res.moved.length) message.success(`Moved ${res.moved.join(', ')}`, { duration: 5000 })
    else if (changes.every((c) => !c.geometry)) {
      const p = places.get(changes[0]!.id)!
      message.info(
        changes.length === 1
          ? `${p.name} is off the map; it's still in ${places.get(p.parentId)?.name}.`
          : `${changes.length} things are off the map; they're still in their rooms.`,
      )
    }
  } catch (e) {
    message.error(errorText(e))
  } finally {
    saving.value = false
  }
}

/** A click while putting something down puts it there. Captured, so nothing under it opens. */
let swallowClick = false
function placeDown(e: PointerEvent) {
  const p = placingPlace.value
  if (!p || e.button !== 0 || (e.target as HTMLElement).closest('.arrange')) return
  e.stopPropagation()
  e.preventDefault()
  swallowClick = true
  const at = toPlan(e)
  placing.value = null
  dropTarget.value = null
  save([{ id: p.id, geometry: ghostOf(p, at.x, at.y) }])
}
function clickCapture(e: MouseEvent) {
  if (swallowClick) {
    swallowClick = false
    e.stopPropagation()
  }
}

function itemDown(e: PointerEvent, it: PlanItem, handle?: Handle) {
  if (!arranging.value || e.button !== 0) return
  // Rooms and shapes don't move here: pressing on one starts a selection box, like the bare floor.
  if ((it.kind !== 'container' && it.kind !== 'spot') || !it.id || !it.geometry) return startMarquee(e)
  if (handle) {
    sizing.value = { key: it.key, id: it.id, handle, orig: it.geometry, g: it.geometry }
    window.addEventListener('pointermove', sizeMove)
    window.addEventListener('pointerup', sizeUp, { once: true })
    return
  }
  if (e.shiftKey) {
    // Shift-click adds to the selection, or takes it back out.
    const on = selected.value.includes(it.key)
    selected.value = on ? selected.value.filter((k) => k !== it.key) : [...selected.value, it.key]
    if (on) return
  } else if (!selected.value.includes(it.key)) selected.value = [it.key]
  // Everything selected moves with the one grabbed.
  const orig = new Map<string, { id: number; g: Geometry }>()
  for (const i of movable.value) if (selected.value.includes(i.key)) orig.set(i.key, { id: i.id!, g: i.geometry! })
  drag.value = { grab: it.key, from: toPlan(e), orig, dx: 0, dy: 0 }
  window.addEventListener('pointermove', dragMove)
  window.addEventListener('pointerup', dragUp, { once: true })
}
function dragMove(e: PointerEvent) {
  const d = drag.value
  if (!d) return
  const p = toPlan(e)
  // The one grabbed snaps to the grid; the rest keep their places around it.
  const g = d.orig.get(d.grab)!.g
  const to = moveTo(g, g.x + p.x - d.from.x, g.y + p.y - d.from.y, !e.altKey)
  d.dx = to.x - g.x
  d.dy = to.y - g.y
  dropTarget.value = roomFor(to, d.grab)?.key ?? null
}
function dragUp() {
  window.removeEventListener('pointermove', dragMove)
  const d = drag.value
  dropTarget.value = null
  if (!d) return
  // Keep them drawn where they were dropped until the save reloads the plan.
  if (d.dx || d.dy)
    save(
      [...d.orig.values()].map((o) => ({ id: o.id, geometry: moveTo(o.g, o.g.x + d.dx, o.g.y + d.dy, false) })),
    ).finally(() => (drag.value = null))
  else drag.value = null
}

function sizeMove(e: PointerEvent) {
  const z = sizing.value
  if (!z) return
  const p = toPlan(e)
  z.g = resize(z.orig, z.handle, p.x, p.y, !e.altKey, e.altKey ? 1 : 3)
}
function sizeUp() {
  window.removeEventListener('pointermove', sizeMove)
  const z = sizing.value
  if (!z) return
  const same = z.g.x === z.orig.x && z.g.y === z.orig.y && z.g.w === z.orig.w && z.g.h === z.orig.h
  if (same) sizing.value = null
  else save([{ id: z.id, geometry: z.g }]).finally(() => (sizing.value = null))
}

function startMarquee(e: PointerEvent) {
  if (e.button !== 0) return
  const at = toPlan(e)
  marquee.value = { from: at, to: at, before: e.shiftKey ? selected.value : [] }
  selected.value = marquee.value.before
  window.addEventListener('pointermove', marqueeMove)
  window.addEventListener('pointerup', marqueeUp, { once: true })
}
const marqueeBox = computed(() => (marquee.value ? boxBetween(marquee.value.from, marquee.value.to) : null))
function marqueeMove(e: PointerEvent) {
  const m = marquee.value
  if (!m) return
  m.to = toPlan(e)
  const b = boxBetween(m.from, m.to)
  const hits = movable.value.filter((i) => overlaps(b, i.geometry!)).map((i) => i.key)
  selected.value = [...new Set([...m.before, ...hits])]
}
function marqueeUp() {
  window.removeEventListener('pointermove', marqueeMove)
  marquee.value = null
}

function click(it: PlanItem) {
  if (arranging.value) return // in Arrange mode, a click selects (itemDown) and never opens
  if (it.id) emit('open', it.id)
  else emit('open', props.level.id) // a drawn shape: back to the floor
}
function bgDown(e: PointerEvent) {
  if (arranging.value) startMarquee(e)
  else emit('open', props.level.id)
}

const selectedItems = computed(() => movable.value.filter((i) => selected.value.includes(i.key)))

async function undo() {
  const step = undoStack.value.pop()
  if (step) await save(step, false)
}

function keys(e: KeyboardEvent) {
  const t = e.target as HTMLElement | null
  if (t?.closest('input, textarea, [contenteditable], .n-modal, .n-drawer')) return
  if (document.querySelector('.n-modal-container .n-modal')) return
  const k = e.key.toLowerCase()
  if ((e.ctrlKey || e.metaKey) && k === 'z' && arranging.value && !e.shiftKey) {
    e.preventDefault()
    undo()
    return
  }
  if ((e.ctrlKey || e.metaKey) && k === 'a' && arranging.value) {
    e.preventDefault()
    selected.value = movable.value.map((i) => i.key)
    return
  }
  if (e.ctrlKey || e.metaKey || e.altKey) return
  if (placingPlace.value) {
    if (k === 'escape') {
      e.preventDefault()
      placing.value = null
      dropTarget.value = null
    } else if (k === 'r') {
      turns.value++
    }
    return
  }
  if (k === 'a') {
    arranging.value = !arranging.value
  } else if (arranging.value) {
    const sel = selectedItems.value
    if (k === 'escape') {
      e.preventDefault()
      if (selected.value.length) selected.value = []
      else arranging.value = false
    } else if (k === 'r' && sel.length) {
      // Each turns about its own middle.
      save(sel.map((i) => ({ id: i.id!, geometry: turn(i.geometry!) })))
    } else if ((k === 'delete' || k === 'backspace') && sel.length) {
      e.preventDefault()
      selected.value = []
      save(sel.map((i) => ({ id: i.id!, geometry: null })))
    }
  }
}

// ---- Tiles dragged onto the map ----

function dragOver(e: DragEvent) {
  if (!e.dataTransfer?.types.includes(DRAG_PLACE)) return
  e.preventDefault()
  e.dataTransfer.dropEffect = 'move'
  pointer.value = toPlan(e)
}
function drop(e: DragEvent) {
  const id = Number(e.dataTransfer?.getData(DRAG_PLACE))
  const p = id ? places.get(id) : undefined
  if (!p) return
  e.preventDefault()
  if (places.levelOf(p.id)?.id !== props.level.id) {
    message.warning(`${p.name} is on another floor. Move it there first.`)
    return
  }
  const at = toPlan(e)
  placing.value = null
  save([{ id: p.id, geometry: p.geometry ? centerAt(p.geometry, at.x, at.y) : ghostOf(p, at.x, at.y) }])
}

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
  window.addEventListener('keydown', keys)
})
onBeforeUnmount(() => {
  ro?.disconnect()
  stop?.()
  window.removeEventListener('keydown', keys)
  window.removeEventListener('pointermove', dragMove)
  window.removeEventListener('pointermove', marqueeMove)
  window.removeEventListener('pointermove', sizeMove)
  placing.value = null
  arranging.value = false
})

/** Bright while a room is in focus: the room, what stands in it, and shapes drawn inside it. */
const bright = computed(() => {
  const r = roomItem.value
  if (!r || arranging.value) return null
  const inRoom = new Set(places.children(r.id!).map((c) => `p${c.id}`))
  return items.value
    .filter((i) => {
      if (i.key === r.key || inRoom.has(i.key) || i.key === '__ghost') return true
      if (i.kind !== 'shape' || !i.geometry) return false
      const c = center(i.geometry)
      return contains(r.geometry!, c.x, c.y)
    })
    .map((i) => i.key)
})
/** What's being shown (Show me) glows in the color of whoever asked: the place itself if it's on the
 * map, else the container or room it's in. */
const lit = computed(() => {
  const out: Record<string, string> = {}
  const onMap = new Set(base.value.filter((i) => i.geometry && i.id).map((i) => i.id!))
  for (const s of devices.lit.signals) {
    let p = places.get(s.placeId)
    for (let n = 0; p && !onMap.has(p.id) && n < 8; n++) p = places.get(p.parentId)
    if (p) out[`p${p.id}`] = s.color
  }
  return out
})
const highlight = computed(() => {
  const keys = props.glow.map((id) => `p${id}`)
  if (placingPlace.value) keys.push('__ghost')
  return keys.length ? { keys, color: people.me?.color ?? '#f59e0b' } : null
})
</script>

<template>
  <div
    ref="box"
    class="stage"
    :class="{ placing: !!placingPlace, arranging }"
    @pointermove="hover"
    @pointerleave="leave"
    @pointerdown.capture="placeDown"
    @click.capture="clickCapture"
    @dragover="dragOver"
    @dragleave="leave"
    @drop="drop"
  >
    <plan-svg
      ref="svg"
      :items="items"
      :bounds="bounds"
      :view-box="view"
      :highlight="highlight"
      :bright="bright"
      :selected="arranging && selected.length === 1 ? selected[0] : null"
      :marked="arranging && selected.length > 1 ? selected : []"
      :marquee="marqueeBox"
      :floor-color="level.color"
      :lit="lit"
      :drop-target="dropTarget"
      :editable="arranging"
      clickable
      @item-down="itemDown"
      @item-click="click"
      @bg-down="bgDown"
    />
    <p v-if="placingPlace" class="bar" role="status">
      Click to put <b>{{ placingPlace.icon }} {{ placingPlace.name }}</b> down · <kbd>R</kbd> turns · <kbd>Esc</kbd> for
      later
    </p>
    <p v-else-if="arranging" class="bar" role="status">
      <template v-if="selected.length > 1">{{ selected.length }} selected · drag one to move them all · </template>
      <template v-else-if="selected.length === 1">Drag to move · handles resize · </template>
      <template v-else>Drag to move · drag on the floor to select several · </template>
      <kbd>R</kbd> turns · <kbd>Delete</kbd> takes off the map · <kbd>Ctrl Z</kbd> undoes
    </p>
    <n-button
      class="arrange"
      size="small"
      :type="arranging ? 'primary' : 'default'"
      :aria-pressed="arranging"
      title="Move and turn furniture on the map (A)"
      @pointerdown.stop
      @click.stop="arranging = !arranging"
    >
      <template #icon><n-icon :component="HandMove" /></template>
      {{ arranging ? 'Done arranging' : 'Arrange' }}
    </n-button>
  </div>
</template>

<style scoped>
.stage {
  position: relative;
  width: 100%;
  height: 100%;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--bg);
  overflow: hidden;
}
.stage.arranging {
  border-color: var(--accent);
}
.stage.placing,
.stage.placing :deep(.item) {
  cursor: crosshair;
}
.bar {
  position: absolute;
  top: 10px;
  left: 50%;
  transform: translateX(-50%);
  margin: 0;
  padding: 6px 12px;
  border: 1px solid var(--line);
  border-radius: 999px;
  background: var(--card);
  box-shadow: 0 2px 8px rgb(0 0 0 / 0.12);
  font-size: 0.85rem;
  white-space: nowrap;
  pointer-events: none;
}
kbd {
  padding: 0 4px;
  border: 1px solid var(--line);
  border-radius: 4px;
  font: inherit;
  font-size: 0.78rem;
}
.arrange {
  position: absolute;
  right: 10px;
  bottom: 10px;
}
</style>
