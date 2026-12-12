<script setup lang="ts">
// The floor plan editor for one level: draw rooms and shapes (rectangles and circles), put
// containers and spots on the floor, drag things around on a 6-inch grid, resize them by their
// handles, turn containers to face the right way. Everything stays here, with undo, until Save; the
// server then puts each container and spot in the drawn room it stands in.
import {
  ArrowBackUp,
  ArrowForwardUp,
  Box as BoxIcon,
  Circle,
  CircleDashed,
  Click,
  MapPin,
  Maximize,
  RotateClockwise,
  Square,
  Rectangle,
  Trash,
  ZoomIn,
  ZoomOut,
} from '@vicons/tabler'
import { NButton, NButtonGroup, NIcon, NInput, NInputNumber, NPopover, NSpin, useDialog, useMessage } from 'naive-ui'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { errorText } from '@/api/client'
import type { Geometry, PlanChange, Place } from '@/api/types'
import SlotGrid from '@/features/house/SlotGrid.vue'
import { placeHref } from '@/features/places/links'
import TemplateGallery from '@/features/places/TemplateGallery.vue'
import { usePlaces } from '@/stores/places'
import {
  boxFrom,
  center,
  centerAt,
  defaultSize,
  DRAG_PLACE,
  DRAG_TEMPLATE,
  feet,
  fit,
  ghostAt,
  GRID,
  moveTo,
  planItems,
  resize,
  roomUnder,
  turn,
  type Box,
  type Handle,
  type Kind,
  type PlanItem,
} from './plan'
import PlanSvg from './PlanSvg.vue'

type Tool =
  | { kind: 'select' }
  | { kind: 'room' | 'shape'; shape: 'rect' | 'ellipse' }
  | { kind: 'container'; template: string }
  | { kind: 'spot' }
  | { kind: 'place'; key: string } // something in the house, not drawn yet, being put down

const route = useRoute()
const router = useRouter()
const places = usePlaces()
const message = useMessage()
const dialog = useDialog()

const levelId = computed(() => Number(route.params.id))
const level = ref<Place | null>(null)
const loading = ref(true)
const error = ref<string | null>(null)

const bounds = ref({ w: 600, h: 420 })
const items = ref<PlanItem[]>([])
const selected = ref<string | null>(null)
const tool = ref<Tool>({ kind: 'select' })
const view = ref<Box>({ x: 0, y: 0, w: 600, h: 420 })
const past = ref<string[]>([])
const future = ref<string[]>([])
const saved = ref('')
const saving = ref(false)
const dropTarget = ref<string | null>(null)
const preview = ref<PlanItem | null>(null)
const pointer = ref<{ x: number; y: number } | null>(null)
let counter = 0
/** Quarter turns for what's being put down (R), before it's down. */
const ghostTurns = ref(0)
watch(tool, () => (ghostTurns.value = 0))

const plan = ref<InstanceType<typeof PlanSvg> | null>(null)
const canvas = ref<HTMLElement | null>(null)
const nameInput = ref<InstanceType<typeof NInput> | null>(null)
const canvasPx = ref({ w: 800, h: 560 })

// ---- Loading, undo and saving ----

function snapshot() {
  return JSON.stringify({ bounds: bounds.value, items: items.value })
}
function restore(s: string) {
  const d = JSON.parse(s) as { bounds: { w: number; h: number }; items: PlanItem[] }
  bounds.value = d.bounds
  items.value = d.items
  if (selected.value && !items.value.some((i) => i.key === selected.value && i.geometry)) selected.value = null
}
const dirty = computed(() => snapshot() !== saved.value)

/** Runs fn as one undoable step. */
function change(fn: () => void) {
  const before = snapshot()
  fn()
  if (snapshot() !== before) {
    past.value.push(before)
    future.value = []
  }
}
function undo() {
  const prev = past.value.pop()
  if (prev === undefined) return
  future.value.push(snapshot())
  restore(prev)
}
function redo() {
  const next = future.value.pop()
  if (next === undefined) return
  past.value.push(snapshot())
  restore(next)
}

onMounted(async () => {
  try {
    await Promise.all([places.load(), places.loadTemplates()])
    const l = places.get(levelId.value)
    if (!l || l.kind !== 'level') throw new Error('That isn’t a floor or area.')
    level.value = l
    if (l.geometry) bounds.value = { w: l.geometry.w, h: l.geometry.h }
    items.value = planItems(l, (id) => places.children(id))
    saved.value = snapshot()
    await nextTick()
    fitAll()
  } catch (e) {
    error.value = errorText(e)
  } finally {
    loading.value = false
  }
})

const sel = computed(() => items.value.find((i) => i.key === selected.value) ?? null)
const onPlan = computed(() => items.value.filter((i) => i.geometry))
const offPlan = computed(() => items.value.filter((i) => !i.geometry && i.id))
/** Where a container, spot or room would land if put down at x, y. */
function ghostFor(kind: Kind, size: Place['size'], view: Place['view'], x: number, y: number): Geometry {
  if (kind === 'container' || kind === 'spot') return ghostAt(kind, size, view, x, y, ghostTurns.value)
  const [w, h] = defaultSize[kind]
  return centerAt({ shape: 'rect', x: 0, y: 0, w, h }, x, y)
}
/** The outline following the pointer while a container is picked or something is being put down. */
const ghost = computed<PlanItem | null>(() => {
  const t = tool.value
  const at = pointer.value
  if (!at || preview.value) return null
  if (t.kind === 'container') {
    const tpl = places.templates.find((x) => x.key === t.template)
    const g = ghostFor('container', tpl?.size ?? null, tpl?.view ?? 'front', at.x, at.y)
    return { key: '__ghost', kind: 'container', name: tpl?.name ?? '', icon: tpl?.icon ?? '', color: '', geometry: g }
  }
  if (t.kind === 'place') {
    const it = items.value.find((i) => i.key === t.key)
    const p = it?.id ? places.get(it.id) : undefined
    if (!it || !p) return null
    return { ...it, key: '__ghost', geometry: ghostFor(it.kind, p.size, p.view, at.x, at.y) }
  }
  return null
})
const shown = computed(() => {
  const extra = preview.value ?? ghost.value
  return extra ? [...items.value, extra] : items.value
})

function counted(kind: Kind) {
  const n = onPlan.value.filter((i) => i.kind === kind).length
  return `${n} ${kind}${n === 1 ? '' : 's'}`
}

const kindNames: Record<Kind, string> = { room: 'Room', container: 'Container', spot: 'Spot', shape: 'Shape' }

async function save() {
  const unnamed = items.value.find((i) => !i.id && i.kind !== 'shape' && i.geometry && !i.name.trim())
  if (unnamed) {
    selected.value = unnamed.key
    message.error(`Give the new ${unnamed.kind} a name first.`)
    return
  }
  const ch: PlanChange = {
    bounds: { shape: 'rect', x: 0, y: 0, w: bounds.value.w, h: bounds.value.h },
    shapes: items.value
      .filter((i) => i.kind === 'shape' && i.geometry)
      .map((i) => ({ key: i.key, label: i.name, color: i.color, solid: !!i.solid, ...i.geometry! })),
    places: items.value
      .filter((i) => i.kind !== 'shape' && (i.id || i.geometry))
      .map((i) =>
        i.id
          ? { id: i.id, geometry: i.geometry }
          : {
              key: i.key,
              kind: i.kind as Place['kind'],
              name: i.name,
              icon: i.icon,
              template: i.template,
              geometry: i.geometry,
            },
      ),
  }
  saving.value = true
  try {
    const res = await places.savePlan(levelId.value, ch)
    saved.value = snapshot()
    const added = Object.keys(res.added).length
    message.success(
      'Saved the floor plan' +
        (added ? ` with ${added} new place${added === 1 ? '' : 's'}` : '') +
        (res.moved.length ? `. Moved ${res.moved.join(', ')}.` : ''),
      { duration: res.moved.length ? 6000 : 3000 },
    )
    router.push(placeHref(levelId.value))
  } catch (e) {
    message.error(errorText(e))
  } finally {
    saving.value = false
  }
}

onBeforeRouteLeave(
  () =>
    !dirty.value ||
    new Promise<boolean>((resolve) => {
      dialog.warning({
        title: 'Leave without saving?',
        content: 'Your changes to the floor plan will be lost.',
        positiveText: 'Leave',
        negativeText: 'Keep drawing',
        onPositiveClick: () => resolve(true),
        onNegativeClick: () => resolve(false),
        onClose: () => resolve(false),
        onMaskClick: () => resolve(false),
      })
    }),
)
function beforeUnload(e: BeforeUnloadEvent) {
  if (dirty.value) e.preventDefault()
}

// ---- The view: zoom, pan, fit ----

const aspect = () => canvasPx.value.w / Math.max(canvasPx.value.h, 1)
function fitAll() {
  const things = onPlan.value.map((i) => i.geometry!)
  const all = [{ x: 0, y: 0, ...bounds.value }, ...things]
  const x1 = Math.min(...all.map((b) => b.x))
  const y1 = Math.min(...all.map((b) => b.y))
  const x2 = Math.max(...all.map((b) => b.x + b.w))
  const y2 = Math.max(...all.map((b) => b.y + b.h))
  view.value = fit({ x: x1, y: y1, w: x2 - x1, h: y2 - y1 }, aspect(), 30)
}
function zoom(factor: number, at?: { x: number; y: number }) {
  const v = view.value
  const w = Math.min(Math.max(v.w * factor, 48), 4 * 2400)
  const f = w / v.w
  const p = at ?? center(v)
  view.value = { x: p.x - (p.x - v.x) * f, y: p.y - (p.y - v.y) * f, w, h: v.h * f }
}
function wheel(e: WheelEvent) {
  e.preventDefault()
  zoom(Math.exp(e.deltaY * 0.0015), plan.value?.toPlan(e))
}
let ro: ResizeObserver | null = null
let sized = false
watch(canvas, (el) => {
  ro?.disconnect()
  if (!el) return
  ro = new ResizeObserver(([entry]) => {
    const { width, height } = entry!.contentRect
    if (!width || !height) return
    const first = !sized
    sized = true
    canvasPx.value = { w: width, h: height }
    if (first) fitAll()
    else view.value = { ...view.value, h: view.value.w / (width / height) }
  })
  ro.observe(el)
})

// ---- Drawing, moving, resizing (pointer gestures) ----

type Gesture =
  | { type: 'pan'; cx: number; cy: number; from: Box }
  | { type: 'move'; key: string; from: { x: number; y: number }; orig: Geometry; before: string }
  | { type: 'resize'; key: string; handle: Handle; orig: Geometry; before: string }
  | { type: 'draw'; from: { x: number; y: number } }
let gesture: Gesture | null = null

const others = (key: string) => items.value.filter((i) => i.key !== key)
function setGeometry(key: string, g: Geometry | null) {
  const it = items.value.find((i) => i.key === key)
  if (it) it.geometry = g
}

function bgDown(e: PointerEvent) {
  if (e.button !== 0 && e.button !== 1) return
  if (tool.value.kind !== 'select' && e.button === 0) return startDraw(e)
  selected.value = null
  gesture = { type: 'pan', cx: e.clientX, cy: e.clientY, from: { ...view.value } }
  listen()
}
function itemDown(e: PointerEvent, it: PlanItem, handle?: Handle) {
  if (e.button === 1) return bgDown(e)
  if (e.button !== 0) return
  if (tool.value.kind !== 'select') return startDraw(e)
  selected.value = it.key
  const p = plan.value!.toPlan(e)
  const before = snapshot()
  gesture = handle
    ? { type: 'resize', key: it.key, handle, orig: { ...it.geometry! }, before }
    : { type: 'move', key: it.key, from: p, orig: { ...it.geometry! }, before }
  listen()
}
function startDraw(e: PointerEvent) {
  const p = plan.value!.toPlan(e)
  gesture = { type: 'draw', from: p }
  preview.value = null
  listen()
}

function onMove(e: PointerEvent) {
  pointer.value = plan.value?.toPlan(e) ?? null
  if (!gesture) return
  const snapping = !e.altKey
  const p = plan.value!.toPlan(e)
  switch (gesture.type) {
    case 'pan': {
      const ipp = view.value.w / canvasPx.value.w
      view.value = {
        ...gesture.from,
        x: gesture.from.x - (e.clientX - gesture.cx) * ipp,
        y: gesture.from.y - (e.clientY - gesture.cy) * ipp,
      }
      break
    }
    case 'move': {
      const { orig: o, key } = gesture
      const g = moveTo(o, o.x + p.x - gesture.from.x, o.y + p.y - gesture.from.y, snapping)
      setGeometry(key, g)
      const it = items.value.find((i) => i.key === key)
      dropTarget.value =
        it && (it.kind === 'container' || it.kind === 'spot') ? (roomUnder(others(it.key), g)?.key ?? null) : null
      break
    }
    case 'resize':
      setGeometry(gesture.key, resize(gesture.orig, gesture.handle, p.x, p.y, snapping, snapping ? GRID : 1))
      break
    case 'draw': {
      const b = boxFrom(gesture.from.x, gesture.from.y, p.x, p.y, snapping)
      const t = tool.value
      if (t.kind === 'place') break // put down where the click lands, at its own size
      const shape = t.kind === 'room' || t.kind === 'shape' ? t.shape : t.kind === 'spot' ? 'ellipse' : 'rect'
      preview.value = {
        key: '__draw',
        kind: t.kind === 'select' ? 'shape' : t.kind,
        name: '',
        icon: '',
        color: '',
        geometry: b.w >= GRID && b.h >= GRID ? { shape, ...b } : null,
      }
      break
    }
  }
}

function onUp(e: PointerEvent) {
  const g = gesture
  gesture = null
  dropTarget.value = null
  unlisten()
  if (!g) return
  if (g.type === 'move' || g.type === 'resize') {
    if (snapshot() !== g.before) {
      past.value.push(g.before)
      future.value = []
    }
  } else if (g.type === 'draw') {
    preview.value = null
    const p = plan.value!.toPlan(e)
    create(g.from, boxFrom(g.from.x, g.from.y, p.x, p.y, !e.altKey))
  }
}
function listen() {
  window.addEventListener('pointermove', onMove)
  window.addEventListener('pointerup', onUp)
}
function unlisten() {
  window.removeEventListener('pointermove', onMove)
  window.removeEventListener('pointerup', onUp)
}
function hover(e: PointerEvent) {
  if (!gesture) pointer.value = plan.value?.toPlan(e) ?? null
}

/** Makes what the tool draws: from the dragged box, or at its first size where you clicked. */
function create(at: { x: number; y: number }, dragged: Box) {
  const t = tool.value
  if (t.kind === 'select') return
  if (t.kind === 'place') {
    const it = items.value.find((i) => i.key === t.key)
    const p = it?.id ? places.get(it.id) : undefined
    if (it && p) {
      const g = ghostFor(it.kind, p.size, p.view, at.x, at.y)
      change(() => setGeometry(it.key, g))
      selected.value = it.key
    }
    tool.value = { kind: 'select' }
    return
  }
  const big = dragged.w >= GRID && dragged.h >= GRID
  const sized = (w: number, h: number): Box =>
    big ? dragged : { x: Math.round((at.x - w / 2) / GRID) * GRID, y: Math.round((at.y - h / 2) / GRID) * GRID, w, h }
  let it: PlanItem
  const n = ++counter
  switch (t.kind) {
    case 'room': {
      const b = sized(...defaultSize.room)
      it = { key: `n${n}`, kind: 'room', name: '', icon: '', color: '', geometry: { shape: t.shape, ...b } }
      break
    }
    case 'shape': {
      const b = sized(...defaultSize.shape)
      const key = `s${Date.now().toString(36)}${n}`
      it = { key, kind: 'shape', name: '', icon: '', color: '', geometry: { shape: t.shape, ...b } }
      break
    }
    case 'spot': {
      const g = big ? { shape: 'ellipse' as const, ...dragged } : ghostFor('spot', null, 'front', at.x, at.y)
      it = { key: `n${n}`, kind: 'spot', name: '', icon: '📍', color: '', geometry: g }
      break
    }
    case 'container': {
      const tpl = places.templates.find((x) => x.key === t.template)
      const g: Geometry = big
        ? { shape: 'rect', ...dragged, front: 'bottom' }
        : ghostFor('container', tpl?.size ?? null, tpl?.view ?? 'front', at.x, at.y)
      it = {
        key: `n${n}`,
        kind: 'container',
        name: tpl && tpl.key !== 'blank' ? tpl.name : '',
        icon: tpl?.icon ?? '',
        color: '',
        template: t.template,
        geometry: g,
      }
      break
    }
  }
  change(() => items.value.push(it))
  selected.value = it.key
  tool.value = { kind: 'select' }
  nextTick(() => nameInput.value?.focus())
}

/** Starts putting down something that's in the house but not drawn yet: its outline follows the
 * pointer until a click. */
function putOnPlan(it: PlanItem) {
  tool.value = { kind: 'place', key: it.key }
}
/** The things not drawn yet, as tiles grouped by the room they're in. */
const toPlace = computed(() => {
  const groups = new Map<string, Place[]>()
  for (const it of offPlan.value) {
    const p = places.get(it.id!)
    if (!p) continue
    const room = p.parentId === levelId.value ? 'On the floor' : (places.get(p.parentId)?.name ?? '')
    groups.set(room, [...(groups.get(room) ?? []), p])
  }
  return [...groups].map(([room, list]) => ({ room, list }))
})
function placeById(id: number) {
  const it = items.value.find((i) => i.id === id)
  if (it) putOnPlan(it)
}

/** A tile or preset dropped on the canvas goes down where it was dropped. */
function dragOver(e: DragEvent) {
  const types = e.dataTransfer?.types ?? []
  if (!types.includes(DRAG_PLACE) && !types.includes(DRAG_TEMPLATE)) return
  e.preventDefault()
  pointer.value = plan.value?.toPlan(e) ?? null
}
function drop(e: DragEvent) {
  const dt = e.dataTransfer
  if (!dt) return
  const at = plan.value!.toPlan(e)
  const template = dt.getData(DRAG_TEMPLATE)
  const id = Number(dt.getData(DRAG_PLACE))
  if (template) tool.value = { kind: 'container', template }
  else if (id) {
    const it = items.value.find((i) => i.id === id)
    if (!it) return
    tool.value = { kind: 'place', key: it.key }
  } else return
  e.preventDefault()
  create(at, { x: at.x, y: at.y, w: 0, h: 0 })
}

// ---- Changing the selection ----

function removeSelected() {
  const it = sel.value
  if (!it) return
  change(() => {
    if (it.id)
      it.geometry = null // stays in the house, off the plan
    else items.value = items.value.filter((i) => i.key !== it.key)
  })
  selected.value = null
}
function turnSelected() {
  const it = sel.value
  if (!it?.geometry) return
  change(() => (it.geometry = turn(it.geometry!)))
}
function nudge(dx: number, dy: number) {
  const it = sel.value
  if (!it?.geometry) return
  change(() => (it.geometry = moveTo(it.geometry!, it.geometry!.x + dx, it.geometry!.y + dy, false)))
}
function setShape(shape: 'rect' | 'ellipse') {
  const it = sel.value
  if (it?.geometry) change(() => (it.geometry = { ...it.geometry!, shape }))
}
function setSize(dim: 'w' | 'h', v: number | null) {
  const it = sel.value
  if (!it?.geometry || !v || v < 1) return
  change(() => (it.geometry = { ...it.geometry!, [dim]: v }))
}
function setBounds(dim: 'w' | 'h', ft: number | null) {
  if (!ft || ft < 4) return
  change(() => (bounds.value = { ...bounds.value, [dim]: Math.round(ft * 12) }))
}
// Names and labels: one undo step per edit, not per keystroke.
let nameBefore: string | null = null
function nameFocus() {
  nameBefore = snapshot()
}
function nameBlur() {
  if (nameBefore !== null && snapshot() !== nameBefore) {
    past.value.push(nameBefore)
    future.value = []
  }
  nameBefore = null
}
const shapeColors = ['', '#64748b', '#a16207', '#15803d', '#1d4ed8', '#b91c1c']
function setColor(c: string) {
  const it = sel.value
  if (it) change(() => (it.color = c))
}
function setSolid(solid: boolean) {
  const it = sel.value
  if (it && !!it.solid !== solid) change(() => (it.solid = solid))
}

/** Which room a selected container or spot will be in after saving. */
const willBeIn = computed(() => {
  const it = sel.value
  if (!it?.geometry || (it.kind !== 'container' && it.kind !== 'spot')) return null
  const r = roomUnder(others(it.key), it.geometry)
  if (r) return r.name || 'the new room'
  const now = it.id ? places.get(places.get(it.id)?.parentId) : undefined
  if (now?.kind === 'room' && !items.value.find((i) => i.id === now.id)?.geometry) return now.name
  return `${level.value?.name} (in no room)`
})

// ---- Keys ----

function keys(e: KeyboardEvent) {
  const inField = (e.target as HTMLElement)?.closest('input, textarea, [contenteditable]')
  const mod = e.ctrlKey || e.metaKey
  if (mod && e.key.toLowerCase() === 's') {
    e.preventDefault()
    save()
    return
  }
  if (inField) return
  if (mod && e.key.toLowerCase() === 'z') {
    e.preventDefault()
    if (e.shiftKey) redo()
    else undo()
  } else if (mod && e.key.toLowerCase() === 'y') {
    e.preventDefault()
    redo()
  } else if (e.key === 'Delete' || e.key === 'Backspace') {
    if (sel.value) {
      e.preventDefault()
      removeSelected()
    }
  } else if (e.key.startsWith('Arrow') && sel.value) {
    e.preventDefault()
    const step = e.shiftKey ? 1 : GRID
    const d = { ArrowLeft: [-step, 0], ArrowRight: [step, 0], ArrowUp: [0, -step], ArrowDown: [0, step] }[e.key]
    if (d) nudge(d[0]!, d[1]!)
  } else if (e.key === 'r' || e.key === 'R') {
    if (tool.value.kind === 'container' || tool.value.kind === 'place' || tool.value.kind === 'spot') ghostTurns.value++
    else turnSelected()
  } else if (e.key === 'Escape') {
    if (tool.value.kind !== 'select') tool.value = { kind: 'select' }
    else selected.value = null
  } else if (e.key === 'v' || e.key === 'V') {
    tool.value = { kind: 'select' }
  } else if (e.key === '+' || e.key === '=') {
    zoom(1 / 1.25)
  } else if (e.key === '-') {
    zoom(1.25)
  } else if (e.key === '0') {
    fitAll()
  }
}
onMounted(() => {
  window.addEventListener('keydown', keys)
  window.addEventListener('beforeunload', beforeUnload)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', keys)
  window.removeEventListener('beforeunload', beforeUnload)
  unlisten()
  ro?.disconnect()
})

// ---- The palette ----

const isTool = (kind: Tool['kind'], shape?: string) =>
  tool.value.kind === kind && (!shape || ('shape' in tool.value && tool.value.shape === shape))
const galleryOpen = ref(false)
function pickTemplate(key: string) {
  tool.value = { kind: 'container', template: key }
  galleryOpen.value = false
}
const containerTemplate = computed(() => (tool.value.kind === 'container' ? tool.value.template : null))
const hint = computed(() => {
  switch (tool.value.kind) {
    case 'select':
      return 'Click to select · drag to move · drag the empty floor to pan · scroll to zoom · R turns · Delete removes'
    case 'container':
      return 'Click where it stands (or drag its size). R turns it. Esc stops.'
    case 'place':
      return 'Click where it stands. R turns it. Esc for later.'
    case 'spot':
      return 'Click where the spot is. Esc stops drawing.'
    default:
      return 'Drag to draw it, or click for the usual size. Hold Alt to draw off the grid. Esc stops drawing.'
  }
})
</script>

<template>
  <div class="plan-editor" :class="`tool-${tool.kind}`">
    <header class="bar row">
      <router-link :to="placeHref(levelId)" class="back small">← {{ level?.name ?? 'Back' }}</router-link>
      <h1 class="grow">
        Floor plan
        <span v-if="level" class="faint small">· {{ feet(bounds.w) }} × {{ feet(bounds.h) }}</span>
      </h1>
      <n-button-group size="small">
        <n-button :disabled="!past.length" aria-label="Undo" title="Undo (Ctrl+Z)" @click="undo">
          <template #icon><n-icon :component="ArrowBackUp" /></template>
        </n-button>
        <n-button :disabled="!future.length" aria-label="Redo" title="Redo (Ctrl+Shift+Z)" @click="redo">
          <template #icon><n-icon :component="ArrowForwardUp" /></template>
        </n-button>
      </n-button-group>
      <n-button-group size="small">
        <n-button aria-label="Zoom out" title="Zoom out (−)" @click="zoom(1.25)">
          <template #icon><n-icon :component="ZoomOut" /></template>
        </n-button>
        <n-button aria-label="Zoom in" title="Zoom in (+)" @click="zoom(1 / 1.25)">
          <template #icon><n-icon :component="ZoomIn" /></template>
        </n-button>
        <n-button aria-label="Fit" title="Show it all (0)" @click="fitAll">
          <template #icon><n-icon :component="Maximize" /></template>
        </n-button>
      </n-button-group>
      <n-button quaternary @click="router.push(placeHref(levelId))">Cancel</n-button>
      <n-button type="primary" :loading="saving" :disabled="!dirty && !!level?.geometry" @click="save">Save</n-button>
    </header>

    <n-spin v-if="loading" class="center" />
    <p v-else-if="error" class="error">{{ error }}</p>
    <div v-else class="body">
      <!-- The palette: what to draw, and what's in the house but not drawn yet. -->
      <aside class="palette">
        <h3 class="faint small">Draw</h3>
        <div class="tools" role="toolbar" aria-label="Tools">
          <button :class="{ on: isTool('select') }" title="Select and move (V)" @click="tool = { kind: 'select' }">
            <n-icon :component="Click" :size="18" />Select
          </button>
          <button :class="{ on: isTool('room', 'rect') }" @click="tool = { kind: 'room', shape: 'rect' }">
            <n-icon :component="Square" :size="18" />Room
          </button>
          <button :class="{ on: isTool('room', 'ellipse') }" @click="tool = { kind: 'room', shape: 'ellipse' }">
            <n-icon :component="Circle" :size="18" />Round room
          </button>
          <n-popover v-model:show="galleryOpen" trigger="click" placement="right-start" :show-arrow="false">
            <template #trigger>
              <button :class="{ on: isTool('container') }"><n-icon :component="BoxIcon" :size="18" />Container…</button>
            </template>
            <div class="gallery-pop">
              <p class="faint small">Click one, then click the plan. Or drag it onto the plan.</p>
              <template-gallery :model-value="containerTemplate ?? ''" compact @update:model-value="pickTemplate" />
            </div>
          </n-popover>
          <button :class="{ on: isTool('spot') }" @click="tool = { kind: 'spot' }">
            <n-icon :component="MapPin" :size="18" />Spot
          </button>
          <button :class="{ on: isTool('shape', 'rect') }" @click="tool = { kind: 'shape', shape: 'rect' }">
            <n-icon :component="Rectangle" :size="18" />Shape
          </button>
          <button :class="{ on: isTool('shape', 'ellipse') }" @click="tool = { kind: 'shape', shape: 'ellipse' }">
            <n-icon :component="CircleDashed" :size="18" />Round shape
          </button>
        </div>
        <p class="faint small">Shapes are things that aren't places: stairs, a table, a doorway.</p>

        <template v-if="toPlace.length">
          <h3 class="faint small">To place</h3>
          <p class="faint small">In the house, not on the plan yet. Click one, or drag it onto the plan.</p>
          <div v-for="g in toPlace" :key="g.room" class="to-place">
            <h4 class="faint small">{{ g.room }}</h4>
            <slot-grid :things="g.list" :min-slots="0" mapped @open="placeById" @place="placeById" />
          </div>
        </template>
      </aside>

      <!-- The canvas. -->
      <div class="canvas-wrap">
        <div
          ref="canvas"
          class="canvas"
          @wheel="wheel"
          @pointermove="hover"
          @pointerleave="pointer = null"
          @dragover="dragOver"
          @drop="drop"
        >
          <plan-svg
            ref="plan"
            :items="shown"
            :bounds="bounds"
            :view-box="view"
            :selected="selected"
            :drop-target="dropTarget"
            editable
            @bg-down="bgDown"
            @item-down="itemDown"
          />
        </div>
        <p class="faint small hint">
          <span class="grow">{{ hint }}</span>
          <span v-if="pointer" class="coords"
            >{{ feet(Math.max(pointer.x, 0)) }}, {{ feet(Math.max(pointer.y, 0)) }}</span
          >
        </p>
      </div>

      <!-- The inspector: the selection, or the floor itself. -->
      <aside class="inspector">
        <template v-if="sel && sel.geometry">
          <h3>{{ kindNames[sel.kind] }}</h3>
          <label v-if="!sel.id" class="field">
            <span>{{ sel.kind === 'shape' ? 'Label' : 'Name' }}</span>
            <n-input
              ref="nameInput"
              v-model:value="sel.name"
              :placeholder="sel.kind === 'shape' ? 'e.g. Stairs' : sel.kind === 'room' ? 'e.g. Kitchen' : 'Name'"
              :maxlength="60"
              @focus="nameFocus"
              @blur="nameBlur"
            />
          </label>
          <p v-else class="existing">
            <b>{{ sel.icon }} {{ sel.name }}</b>
            <span class="faint small"> · already in the house</span>
          </p>
          <p v-if="sel.kind === 'container' && !sel.id" class="faint small">
            A {{ places.templates.find((t) => t.key === sel!.template)?.name.toLowerCase() ?? 'container' }}: its
            drawers and doors come from the template.
          </p>
          <p v-if="willBeIn" class="small">
            Will be in <b>{{ willBeIn }}</b>
          </p>

          <div class="field">
            <span>Size (inches)</span>
            <div class="row">
              <n-input-number
                :value="sel.geometry.w"
                :min="1"
                :max="2400"
                :step="GRID"
                size="small"
                aria-label="Width"
                @update:value="(v) => setSize('w', v)"
              />
              <span class="faint">×</span>
              <n-input-number
                :value="sel.geometry.h"
                :min="1"
                :max="2400"
                :step="GRID"
                size="small"
                aria-label="Depth"
                @update:value="(v) => setSize('h', v)"
              />
            </div>
            <span class="faint small">{{ feet(sel.geometry.w) }} across, {{ feet(sel.geometry.h) }} down the page</span>
          </div>

          <div v-if="sel.kind === 'room' || sel.kind === 'shape'" class="field">
            <span>Shape</span>
            <n-button-group size="small">
              <n-button :type="sel.geometry.shape === 'rect' ? 'primary' : 'default'" @click="setShape('rect')">
                <template #icon><n-icon :component="Square" /></template>
                Rectangle
              </n-button>
              <n-button :type="sel.geometry.shape === 'ellipse' ? 'primary' : 'default'" @click="setShape('ellipse')">
                <template #icon><n-icon :component="Circle" /></template>
                Circle
              </n-button>
            </n-button-group>
          </div>

          <div v-if="sel.kind === 'shape'" class="field">
            <span>Color</span>
            <div class="swatches">
              <button
                v-for="c in shapeColors"
                :key="c"
                type="button"
                :aria-label="c || 'Plain'"
                :class="{ on: sel.color === c }"
                :style="{ background: c || 'var(--bg)' }"
                @click="setColor(c)"
              />
            </div>
          </div>

          <div v-if="sel.kind === 'shape'" class="field">
            <span>Fill</span>
            <n-button-group size="small">
              <n-button :type="sel.solid ? 'default' : 'primary'" @click="setSolid(false)">Outline</n-button>
              <n-button :type="sel.solid ? 'primary' : 'default'" @click="setSolid(true)">Solid</n-button>
            </n-button-group>
          </div>

          <div class="actions">
            <n-button size="small" @click="turnSelected">
              <template #icon><n-icon :component="RotateClockwise" /></template>
              Turn (R)
            </n-button>
            <n-button size="small" quaternary type="error" @click="removeSelected">
              <template #icon><n-icon :component="Trash" /></template>
              {{ sel.id ? 'Take off the plan' : 'Delete' }}
            </n-button>
          </div>
          <p v-if="sel.kind === 'container'" class="faint small">
            The orange bar is its front, where the doors and drawers open.
          </p>
          <router-link v-if="sel.id" :to="placeHref(sel.id)" class="small">Open {{ sel.name }}</router-link>
        </template>

        <template v-else>
          <h3>The floor</h3>
          <div class="field">
            <span>Size (feet)</span>
            <div class="row">
              <n-input-number
                :value="Math.round(bounds.w / 12)"
                :min="4"
                :max="200"
                size="small"
                aria-label="Floor width in feet"
                @update:value="(v) => setBounds('w', v)"
              />
              <span class="faint">×</span>
              <n-input-number
                :value="Math.round(bounds.h / 12)"
                :min="4"
                :max="200"
                size="small"
                aria-label="Floor depth in feet"
                @update:value="(v) => setBounds('h', v)"
              />
            </div>
          </div>
          <p class="faint small">{{ counted('room') }}, {{ counted('container') }} and {{ counted('spot') }} drawn.</p>
          <p class="faint small">
            Draw the rooms first, then put containers in them. A container belongs to the room it stands in: drag the
            hutch into the dining room and it moves there.
          </p>
        </template>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.plan-editor {
  display: flex;
  flex-direction: column;
  height: calc(100vh - 32px);
  min-height: 480px;
  gap: 10px;
  padding: 0 8px;
}
.bar {
  flex-wrap: wrap;
  gap: 10px;
}
.bar h1 {
  margin: 0;
  font-size: 1.25rem;
}
.back {
  color: var(--muted);
  text-decoration: none;
}
.back:hover {
  color: var(--accent);
}
.center {
  margin: 40px auto;
}
.body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 170px minmax(0, 1fr) 250px;
  gap: 12px;
}
.palette,
.inspector {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-height: 0;
  overflow: auto;
}
.palette h3,
.inspector h3 {
  margin: 4px 0 0;
}
.palette p,
.inspector p {
  margin: 0;
}
.tools {
  display: grid;
  gap: 4px;
}
.tools button {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 7px 10px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--card);
  color: var(--text);
  font: inherit;
  font-size: 0.92rem;
  cursor: pointer;
  text-align: left;
}
.tools button:hover {
  border-color: var(--accent);
}
.tools button.on {
  border-color: var(--accent);
  background: var(--accent-soft);
  font-weight: 600;
}
.to-place h4 {
  margin: 6px 0 4px;
  font-weight: 600;
}
.gallery-pop {
  width: min(480px, 80vw);
  max-height: 70vh;
  overflow-y: auto;
  padding: 4px;
}
.gallery-pop > p {
  margin: 0 0 8px;
}
.canvas-wrap {
  display: flex;
  flex-direction: column;
  min-height: 0;
  gap: 4px;
}
.canvas {
  flex: 1;
  min-height: 0;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--bg);
  overflow: hidden;
}
.tool-room .canvas,
.tool-shape .canvas,
.tool-container .canvas,
.tool-spot .canvas {
  cursor: crosshair;
}
.tool-room .canvas :deep(.item),
.tool-shape .canvas :deep(.item),
.tool-container .canvas :deep(.item),
.tool-spot .canvas :deep(.item) {
  cursor: crosshair;
}
.hint {
  display: flex;
  gap: 12px;
  margin: 0;
}
.coords {
  font-variant-numeric: tabular-nums;
}
.inspector {
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--card);
}
.field {
  display: grid;
  gap: 6px;
}
.field > span {
  font-size: 0.85rem;
  color: var(--muted);
}
.field .row {
  gap: 6px;
  flex-wrap: nowrap;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.existing {
  margin: 0;
}
.swatches {
  display: flex;
  gap: 6px;
}
.swatches button {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  border: 2px solid var(--line);
  cursor: pointer;
}
.swatches button.on {
  border-color: var(--text);
}
@media (max-width: 1000px) {
  .body {
    grid-template-columns: 1fr;
    grid-template-rows: auto minmax(360px, 1fr) auto;
  }
  .tools {
    grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
  }
}
</style>
