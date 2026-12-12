<script setup lang="ts">
// The floor plan editor for one level: the house's structure. Draw rooms, doorways and windows in
// their walls, and objects that take up floor but aren't places (stairs, a couch). Drag a box (or
// Shift-click) to select several and move them together; a room carries what's in it along.
// Containers and spots are arranged on the House view's map instead: here they show faded, and
// move only with their rooms. Everything stays here, with undo, until Save.
import {
  ArrowBackUp,
  ArrowForwardUp,
  Circle,
  CircleDashed,
  Click,
  Door,
  Maximize,
  RotateClockwise,
  Square,
  Rectangle,
  Trash,
  Window,
  ZoomIn,
  ZoomOut,
} from '@vicons/tabler'
import { NButton, NButtonGroup, NIcon, NInput, NInputNumber, NSpin, useDialog, useMessage } from 'naive-ui'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { errorText } from '@/api/client'
import type { Geometry, PlanChange, Place } from '@/api/types'
import { placeHref } from '@/features/places/links'
import { usePlaces } from '@/stores/places'
import {
  boxBetween,
  boxFrom,
  carried,
  center,
  defaultSize,
  feet,
  fit,
  GRID,
  inside,
  moveTo,
  OPENING,
  onWall,
  planItems,
  resize,
  roomFills,
  snap,
  turn,
  wallsOf,
  type Box,
  type Handle,
  type Opening,
  type PlanItem,
} from './plan'
import PlanSvg from './PlanSvg.vue'

type Tool =
  { kind: 'select' } | { kind: 'room' | 'shape'; shape: 'rect' | 'ellipse' } | { kind: 'opening'; opening: Opening }
type Pt = { x: number; y: number }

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
const floor = ref('') // the floor's color
const items = ref<PlanItem[]>([])
const selected = ref<string[]>([])
const tool = ref<Tool>({ kind: 'select' })
const view = ref<Box>({ x: 0, y: 0, w: 600, h: 420 })
const past = ref<string[]>([])
const future = ref<string[]>([])
const saved = ref('')
const saving = ref(false)
const preview = ref<PlanItem | null>(null)
const marquee = ref<Box | null>(null)
const pointer = ref<Pt | null>(null)
const spaceDown = ref(false)
let counter = 0

const plan = ref<InstanceType<typeof PlanSvg> | null>(null)
const canvas = ref<HTMLElement | null>(null)
const nameInput = ref<InstanceType<typeof NInput> | null>(null)
const canvasPx = ref({ w: 800, h: 560 })

// ---- Loading, undo and saving ----

function snapshot() {
  return JSON.stringify({ bounds: bounds.value, floor: floor.value, items: items.value })
}
function restore(s: string) {
  const d = JSON.parse(s) as { bounds: { w: number; h: number }; floor: string; items: PlanItem[] }
  bounds.value = d.bounds
  floor.value = d.floor
  items.value = d.items
  selected.value = selected.value.filter((k) => items.value.some((i) => i.key === k && i.geometry))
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
    await places.load()
    const l = places.get(levelId.value)
    if (!l || l.kind !== 'level') throw new Error('That isn’t a floor or area.')
    level.value = l
    if (l.geometry) bounds.value = { w: l.geometry.w, h: l.geometry.h }
    floor.value = l.color ?? ''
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

/** Rooms, objects, doorways and windows: what this editor changes. Containers and spots aren't. */
const editable = (it: PlanItem) => it.kind === 'room' || it.kind === 'shape'
const byKey = (key: string) => items.value.find((i) => i.key === key)
const selItems = computed(() => selected.value.map(byKey).filter((i): i is PlanItem => !!i?.geometry))
const sel = computed(() => (selItems.value.length === 1 ? selItems.value[0]! : null))
const onPlan = computed(() => items.value.filter((i) => i.geometry))
const shown = computed(() => (preview.value ? [...items.value, preview.value] : items.value))
/** Only the structure is bright; the furniture shows faded behind it. */
const bright = computed(() => shown.value.filter(editable).map((i) => i.key))

/** The room a container or spot is in, as a plan key. */
function roomKey(it: PlanItem) {
  const p = it.id ? places.get(it.id) : undefined
  return p ? `p${p.parentId}` : undefined
}
/** Everything that moves when these move: themselves, plus what's in the rooms among them. */
function moving(keys: string[]) {
  const rooms = keys.filter((k) => byKey(k)?.kind === 'room')
  return [...new Set([...keys, ...carried(items.value, rooms, roomKey)])]
}

/** What a thing is called in the panel. */
function kindName(it: PlanItem) {
  if (it.opening) return it.opening === 'door' ? 'Doorway' : 'Window'
  return it.kind === 'room' ? 'Room' : 'Object'
}
const counts = computed(() => {
  const n = (f: (i: PlanItem) => boolean, one: string, many: string) => {
    const c = onPlan.value.filter(f).length
    return `${c} ${c === 1 ? one : many}`
  }
  return [
    n((i) => i.kind === 'room', 'room', 'rooms'),
    n((i) => i.opening === 'door', 'doorway', 'doorways'),
    n((i) => i.opening === 'window', 'window', 'windows'),
    n((i) => i.kind === 'shape' && !i.opening, 'object', 'objects'),
  ].join(', ')
})

async function save() {
  const unnamed = items.value.find((i) => !i.id && i.kind === 'room' && i.geometry && !i.name.trim())
  if (unnamed) {
    selected.value = [unnamed.key]
    message.error('Give the new room a name first.')
    return
  }
  const ch: PlanChange = {
    bounds: { shape: 'rect', x: 0, y: 0, w: bounds.value.w, h: bounds.value.h },
    color: floor.value,
    shapes: items.value
      .filter((i) => i.kind === 'shape' && i.geometry)
      .map((i) => ({
        key: i.key,
        kind: i.opening ?? '',
        label: i.name,
        color: i.color,
        solid: !!i.solid,
        ...i.geometry!,
      })),
    places: items.value
      .filter((i) => i.kind !== 'shape' && (i.id || i.geometry))
      .map((i) =>
        i.id
          ? { id: i.id, geometry: i.geometry, ...(i.kind === 'room' ? { color: i.color } : {}) }
          : { key: i.key, kind: i.kind as Place['kind'], name: i.name, color: i.color, geometry: i.geometry },
      ),
  }
  saving.value = true
  try {
    const res = await places.savePlan(levelId.value, ch)
    saved.value = snapshot()
    const added = Object.keys(res.added).length
    message.success(
      'Saved the floor plan' +
        (added ? ` with ${added} new room${added === 1 ? '' : 's'}` : '') +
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
const ipp = () => view.value.w / Math.max(canvasPx.value.w, 1)
function fitAll() {
  const things = onPlan.value.map((i) => i.geometry!)
  const all = [{ x: 0, y: 0, ...bounds.value }, ...things]
  const x1 = Math.min(...all.map((b) => b.x))
  const y1 = Math.min(...all.map((b) => b.y))
  const x2 = Math.max(...all.map((b) => b.x + b.w))
  const y2 = Math.max(...all.map((b) => b.y + b.h))
  view.value = fit({ x: x1, y: y1, w: x2 - x1, h: y2 - y1 }, aspect(), 30)
}
function zoom(factor: number, at?: Pt) {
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

// ---- Doorways and windows ----

/** How far from a wall a doorway or window still jumps onto it: 24 inches, or 16 pixels. */
const reach = () => Math.max(24, 16 * ipp())
const walls = () => wallsOf(items.value, bounds.value)

/** A doorway or window clicked at `from` (its usual length on the nearest wall), or dragged along
 * the wall to `to`. Off every wall, it lies across where it was clicked. */
function openingAt(from: Pt, to: Pt, snapping: boolean): Geometry {
  const first = onWall(OPENING.length, from.x, from.y, walls(), reach(), snapping)
  if (!first) {
    const l = OPENING.length
    return { shape: 'rect', x: snap(from.x - l / 2), y: snap(from.y) - OPENING.thick / 2, w: l, h: OPENING.thick }
  }
  const horizontal = first.w >= first.h
  const d = Math.abs(horizontal ? to.x - from.x : to.y - from.y)
  if (d < GRID) return first
  const mid = horizontal ? { x: (from.x + to.x) / 2, y: from.y } : { x: from.x, y: (from.y + to.y) / 2 }
  return onWall(snapping ? snap(d) : d, mid.x, mid.y, walls(), reach(), snapping) ?? first
}

// ---- Pointer gestures: select, move, resize, draw, pan ----

type Gesture =
  | { type: 'pan'; cx: number; cy: number; from: Box }
  | { type: 'move'; grab: string; from: Pt; orig: Map<string, Geometry>; before: string }
  | { type: 'resize'; key: string; handle: Handle; orig: Geometry; before: string }
  | { type: 'draw'; from: Pt }
  | { type: 'box'; from: Pt; base: string[]; toggle?: string }
let gesture: Gesture | null = null

function setGeometry(key: string, g: Geometry | null) {
  const it = byKey(key)
  if (it) it.geometry = g
}
const toPlan = (e: { clientX: number; clientY: number }) => plan.value!.toPlan(e)

function startPan(e: PointerEvent) {
  gesture = { type: 'pan', cx: e.clientX, cy: e.clientY, from: { ...view.value } }
  listen()
}
function startBox(e: PointerEvent, toggle?: string) {
  const base = e.shiftKey ? [...selected.value] : []
  selected.value = base
  gesture = { type: 'box', from: toPlan(e), base, toggle }
  listen()
}
function bgDown(e: PointerEvent) {
  if (e.button === 1 || (e.button === 0 && spaceDown.value)) return startPan(e)
  if (e.button !== 0) return
  if (tool.value.kind !== 'select') return startDraw(e)
  startBox(e)
}
function itemDown(e: PointerEvent, it: PlanItem, handle?: Handle) {
  if (e.button === 1 || (e.button === 0 && spaceDown.value)) return startPan(e)
  if (e.button !== 0) return
  if (tool.value.kind !== 'select') return startDraw(e)
  if (!editable(it)) return startBox(e)
  // Shift: a click adds it to the selection (or takes it out); a drag selects with a box.
  if (e.shiftKey && !handle) return startBox(e, it.key)
  const before = snapshot()
  if (handle) {
    selected.value = [it.key]
    gesture = { type: 'resize', key: it.key, handle, orig: { ...it.geometry! }, before }
  } else {
    if (!selected.value.includes(it.key)) selected.value = [it.key]
    const orig = new Map<string, Geometry>()
    for (const k of moving(selected.value)) {
      const g = byKey(k)?.geometry
      if (g) orig.set(k, { ...g })
    }
    gesture = { type: 'move', grab: it.key, from: toPlan(e), orig, before }
  }
  listen()
}
function startDraw(e: PointerEvent) {
  gesture = { type: 'draw', from: toPlan(e) }
  preview.value = null
  listen()
}

function onMove(e: PointerEvent) {
  pointer.value = plan.value?.toPlan(e) ?? null
  if (!gesture) return
  const snapping = !e.altKey
  const p = toPlan(e)
  switch (gesture.type) {
    case 'pan': {
      view.value = {
        ...gesture.from,
        x: gesture.from.x - (e.clientX - gesture.cx) * ipp(),
        y: gesture.from.y - (e.clientY - gesture.cy) * ipp(),
      }
      break
    }
    case 'move': {
      const { orig, grab, from } = gesture
      const g0 = orig.get(grab)!
      const dx0 = p.x - from.x
      const dy0 = p.y - from.y
      // A doorway or window moved on its own slides along walls, and jumps to the nearest one.
      if (orig.size === 1 && byKey(grab)?.opening) {
        const c = center(g0)
        const g = onWall(Math.max(g0.w, g0.h), c.x + dx0, c.y + dy0, walls(), reach(), snapping)
        setGeometry(grab, g ?? moveTo(g0, g0.x + dx0, g0.y + dy0, snapping))
        break
      }
      // The one grabbed snaps to the grid; the rest keep their places around it.
      const to = moveTo(g0, g0.x + dx0, g0.y + dy0, snapping)
      const dx = to.x - g0.x
      const dy = to.y - g0.y
      for (const [k, o] of orig) setGeometry(k, moveTo(o, o.x + dx, o.y + dy, false))
      break
    }
    case 'resize':
      setGeometry(gesture.key, resize(gesture.orig, gesture.handle, p.x, p.y, snapping, snapping ? GRID : 1))
      break
    case 'box': {
      const b = boxBetween(gesture.from, p)
      marquee.value = b
      // A box picks up what lies wholly inside it, so starting one inside a big room doesn't grab it.
      const hits = onPlan.value.filter((i) => editable(i) && inside(b, i.geometry!)).map((i) => i.key)
      selected.value = [...new Set([...gesture.base, ...hits])]
      break
    }
    case 'draw': {
      const t = tool.value
      if (t.kind === 'select') break
      if (t.kind === 'opening') {
        preview.value = {
          key: '__draw',
          kind: 'shape',
          opening: t.opening,
          name: '',
          icon: '',
          color: '',
          geometry: openingAt(gesture.from, p, snapping),
        }
        break
      }
      const b = boxFrom(gesture.from.x, gesture.from.y, p.x, p.y, snapping)
      preview.value = {
        key: '__draw',
        kind: t.kind,
        name: '',
        icon: '',
        color: '',
        geometry: b.w >= GRID && b.h >= GRID ? { shape: t.shape, ...b } : null,
      }
      break
    }
  }
}

function onUp(e: PointerEvent) {
  const g = gesture
  gesture = null
  unlisten()
  if (!g) return
  if (g.type === 'move' || g.type === 'resize') {
    if (snapshot() !== g.before) {
      past.value.push(g.before)
      future.value = []
    }
  } else if (g.type === 'box') {
    const b = marquee.value
    marquee.value = null
    // A Shift-click without a drag adds or removes the one clicked.
    if (g.toggle && (!b || (b.w < 4 * ipp() && b.h < 4 * ipp()))) {
      selected.value = g.base.includes(g.toggle) ? g.base.filter((k) => k !== g.toggle) : [...g.base, g.toggle]
    }
  } else if (g.type === 'draw') {
    preview.value = null
    const p = toPlan(e)
    create(g.from, p, !e.altKey)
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

/** Makes what the tool draws: from the dragged box, or at its usual size where you clicked. */
function create(from: Pt, to: Pt, snapping: boolean) {
  const t = tool.value
  if (t.kind === 'select') return
  const n = ++counter
  const shapeKey = `s${Date.now().toString(36)}${n}`
  if (t.kind === 'opening') {
    const it: PlanItem = {
      key: shapeKey,
      kind: 'shape',
      opening: t.opening,
      name: '',
      icon: '',
      color: '',
      geometry: openingAt(from, to, snapping),
    }
    change(() => items.value.push(it))
    selected.value = [it.key]
    return // the tool stays on: doorways and windows come in runs
  }
  const dragged = boxFrom(from.x, from.y, to.x, to.y, snapping)
  const big = dragged.w >= GRID && dragged.h >= GRID
  const [w, h] = defaultSize[t.kind]
  const b: Box = big ? dragged : { x: snap(from.x - w / 2), y: snap(from.y - h / 2), w, h }
  const it: PlanItem = {
    key: t.kind === 'room' ? `n${n}` : shapeKey,
    kind: t.kind,
    name: '',
    icon: '',
    color: '',
    geometry: { shape: t.shape, ...b },
  }
  change(() => items.value.push(it))
  selected.value = [it.key]
  tool.value = { kind: 'select' }
  nextTick(() => nameInput.value?.focus())
}

// ---- Changing the selection ----

function removeSelected() {
  const doomed = new Set(selItems.value.map((i) => i.key))
  if (!doomed.size) return
  change(() => {
    for (const it of items.value) if (doomed.has(it.key) && it.id) it.geometry = null // stays in the house
    items.value = items.value.filter((i) => !doomed.has(i.key) || i.id)
  })
  selected.value = []
}
function turnSelected() {
  const list = selItems.value
  if (list.length) change(() => list.forEach((it) => (it.geometry = turn(it.geometry!))))
}
function nudge(dx: number, dy: number) {
  const keys = moving(selItems.value.map((i) => i.key))
  if (!keys.length) return
  change(() => {
    for (const k of keys) {
      const g = byKey(k)?.geometry
      if (g) setGeometry(k, moveTo(g, g.x + dx, g.y + dy, false))
    }
  })
}
function selectAll() {
  selected.value = onPlan.value.filter(editable).map((i) => i.key)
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
/** A doorway's or window's length along its wall, keeping its middle where it was. */
function setLength(v: number | null) {
  const it = sel.value
  const g = it?.geometry
  if (!g || !v || v < 1) return
  const c = center(g)
  change(() => {
    it.geometry =
      g.w >= g.h
        ? { ...g, x: Math.round((c.x - v / 2) * 10) / 10, w: v }
        : { ...g, y: Math.round((c.y - v / 2) * 10) / 10, h: v }
  })
}
function setOpening(o: Opening) {
  const it = sel.value
  if (it?.opening && it.opening !== o) change(() => (it.opening = o))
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

// The palette does the work: a handful of colors that sit well together, light and dark.
const shapeColors = ['', '#64748b', '#a16207', '#15803d', '#1d4ed8', '#b91c1c']
const roomColors = ['', ...roomFills]
const floorColors = [
  { c: '', name: 'Plain' },
  { c: '#b7791f', name: 'Oak' },
  { c: '#7c4a1e', name: 'Walnut' },
  { c: '#78716c', name: 'Stone' },
  { c: '#475569', name: 'Slate' },
  { c: '#4d7c0f', name: 'Sage' },
]
function setColor(c: string) {
  const it = sel.value
  if (it && it.color !== c) change(() => (it.color = c))
}
function setFloor(c: string) {
  if (floor.value !== c) change(() => (floor.value = c))
}
function setSolid(solid: boolean) {
  const it = sel.value
  if (it && !!it.solid !== solid) change(() => (it.solid = solid))
}

/** What moves along with the selected room. */
const comesAlong = computed(() => {
  const it = sel.value
  if (it?.kind !== 'room') return []
  return carried(items.value, [it.key], roomKey)
    .map(byKey)
    .filter((i): i is PlanItem => !!i)
})
const alongText = computed(() => {
  const list = comesAlong.value
  const furniture = list.filter((i) => i.kind === 'container' || i.kind === 'spot').length
  const rest = list.length - furniture
  const parts = []
  if (furniture) parts.push(`${furniture} container${furniture === 1 ? '' : 's'} and spot${furniture === 1 ? '' : 's'}`)
  if (rest)
    parts.push(
      `${rest} doorway${rest === 1 ? '' : 's'}, window${rest === 1 ? '' : 's'} or object${rest === 1 ? '' : 's'}`,
    )
  return parts.join(' and ')
})

// ---- Keys ----

function keys(e: KeyboardEvent) {
  const inField = (e.target as HTMLElement)?.closest('input, textarea, [contenteditable]')
  const mod = e.ctrlKey || e.metaKey
  const k = e.key.toLowerCase()
  if (mod && k === 's') {
    e.preventDefault()
    save()
    return
  }
  if (inField) return
  if (e.key === ' ') {
    e.preventDefault()
    spaceDown.value = true
  } else if (mod && k === 'z') {
    e.preventDefault()
    if (e.shiftKey) redo()
    else undo()
  } else if (mod && k === 'y') {
    e.preventDefault()
    redo()
  } else if (mod && k === 'a') {
    e.preventDefault()
    selectAll()
  } else if (e.key === 'Delete' || e.key === 'Backspace') {
    if (selItems.value.length) {
      e.preventDefault()
      removeSelected()
    }
  } else if (e.key.startsWith('Arrow') && selItems.value.length) {
    e.preventDefault()
    const step = e.shiftKey ? 1 : GRID
    const d = { ArrowLeft: [-step, 0], ArrowRight: [step, 0], ArrowUp: [0, -step], ArrowDown: [0, step] }[e.key]
    if (d) nudge(d[0]!, d[1]!)
  } else if (mod) {
    return
  } else if (k === 'r') {
    turnSelected()
  } else if (k === 'escape') {
    if (tool.value.kind !== 'select') tool.value = { kind: 'select' }
    else selected.value = []
  } else if (k === 'v') {
    tool.value = { kind: 'select' }
  } else if (k === 'd') {
    tool.value = { kind: 'opening', opening: 'door' }
  } else if (k === 'w') {
    tool.value = { kind: 'opening', opening: 'window' }
  } else if (e.key === '+' || e.key === '=') {
    zoom(1 / 1.25)
  } else if (e.key === '-') {
    zoom(1.25)
  } else if (e.key === '0') {
    fitAll()
  }
}
function keyUp(e: KeyboardEvent) {
  if (e.key === ' ') spaceDown.value = false
}
onMounted(() => {
  window.addEventListener('keydown', keys)
  window.addEventListener('keyup', keyUp)
  window.addEventListener('beforeunload', beforeUnload)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', keys)
  window.removeEventListener('keyup', keyUp)
  window.removeEventListener('beforeunload', beforeUnload)
  unlisten()
  ro?.disconnect()
})

// ---- The palette ----

const isTool = (kind: Tool['kind'], variant?: string) =>
  tool.value.kind === kind &&
  (!variant ||
    ('shape' in tool.value && tool.value.shape === variant) ||
    ('opening' in tool.value && tool.value.opening === variant))
const hint = computed(() => {
  switch (tool.value.kind) {
    case 'select':
      return selected.value.length > 1
        ? `${selected.value.length} selected · drag one to move them all · arrows nudge · Delete removes`
        : 'Click to select · drag the empty floor to select several (Shift adds) · Space or middle-drag pans · scroll zooms'
    case 'opening':
      return `Click a wall for a ${tool.value.opening === 'door' ? 'doorway' : 'window'}, or drag along it for its length. Esc stops.`
    default:
      return 'Drag to draw it, or click for the usual size. Hold Alt to draw off the grid. Esc stops drawing.'
  }
})
</script>

<template>
  <div class="plan-editor" :class="[`tool-${tool.kind}`, { panning: spaceDown }]">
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
      <!-- The palette: the house's structure. -->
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
          <button
            :class="{ on: isTool('opening', 'door') }"
            title="A doorway in a wall (D)"
            @click="tool = { kind: 'opening', opening: 'door' }"
          >
            <n-icon :component="Door" :size="18" />Doorway
          </button>
          <button
            :class="{ on: isTool('opening', 'window') }"
            title="A window in a wall (W)"
            @click="tool = { kind: 'opening', opening: 'window' }"
          >
            <n-icon :component="Window" :size="18" />Window
          </button>
          <button :class="{ on: isTool('shape', 'rect') }" @click="tool = { kind: 'shape', shape: 'rect' }">
            <n-icon :component="Rectangle" :size="18" />Object
          </button>
          <button :class="{ on: isTool('shape', 'ellipse') }" @click="tool = { kind: 'shape', shape: 'ellipse' }">
            <n-icon :component="CircleDashed" :size="18" />Round object
          </button>
        </div>
        <p class="faint small">Objects take up floor but hold nothing: stairs, a couch, a table.</p>
        <p class="faint small">
          Containers and spots are arranged on the House view (<b>Arrange</b>). Here they show faded, and move with
          their room.
        </p>
      </aside>

      <!-- The canvas. -->
      <div class="canvas-wrap">
        <div ref="canvas" class="canvas" @wheel="wheel" @pointermove="hover" @pointerleave="pointer = null">
          <plan-svg
            ref="plan"
            :items="shown"
            :bounds="bounds"
            :view-box="view"
            :selected="sel?.key ?? null"
            :marked="selItems.length > 1 ? selected : []"
            :marquee="marquee"
            :bright="bright"
            :floor-color="floor"
            editable
            @bg-down="bgDown"
            @item-down="itemDown"
          />
        </div>
        <p class="faint small hint">
          <span class="grow" :title="hint">{{ hint }}</span>
          <span v-if="pointer" class="coords"
            >{{ feet(Math.max(pointer.x, 0)) }}, {{ feet(Math.max(pointer.y, 0)) }}</span
          >
        </p>
      </div>

      <!-- The inspector: the selection, several, or the floor itself. -->
      <aside class="inspector">
        <template v-if="sel && sel.geometry">
          <h3>{{ kindName(sel) }}</h3>
          <label v-if="!sel.id" class="field">
            <span>{{ sel.kind === 'shape' ? 'Label' : 'Name' }}</span>
            <n-input
              ref="nameInput"
              v-model:value="sel.name"
              :placeholder="
                sel.opening ? 'e.g. Patio door (optional)' : sel.kind === 'shape' ? 'e.g. Couch' : 'e.g. Kitchen'
              "
              :maxlength="sel.kind === 'shape' ? 40 : 60"
              @focus="nameFocus"
              @blur="nameBlur"
            />
          </label>
          <p v-else class="existing">
            <b>{{ sel.icon }} {{ sel.name }}</b>
            <span class="faint small"> · already in the house</span>
          </p>

          <div v-if="sel.opening" class="field">
            <span>Kind</span>
            <n-button-group size="small">
              <n-button :type="sel.opening === 'door' ? 'primary' : 'default'" @click="setOpening('door')">
                <template #icon><n-icon :component="Door" /></template>
                Doorway
              </n-button>
              <n-button :type="sel.opening === 'window' ? 'primary' : 'default'" @click="setOpening('window')">
                <template #icon><n-icon :component="Window" /></template>
                Window
              </n-button>
            </n-button-group>
          </div>
          <div v-if="sel.opening" class="field">
            <span>Length (inches)</span>
            <n-input-number
              :value="Math.max(sel.geometry.w, sel.geometry.h)"
              :min="6"
              :max="2400"
              :step="GRID"
              size="small"
              aria-label="Length"
              @update:value="setLength"
            />
            <span class="faint small">{{ feet(Math.max(sel.geometry.w, sel.geometry.h)) }} along the wall</span>
          </div>

          <div v-else class="field">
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

          <div v-if="!sel.opening" class="field">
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

          <div v-if="!sel.opening" class="field">
            <span>Color</span>
            <div class="swatches" role="radiogroup" aria-label="Color">
              <button
                v-for="c in sel.kind === 'room' ? roomColors : shapeColors"
                :key="c"
                type="button"
                role="radio"
                :aria-checked="sel.color === c"
                :aria-label="c || (sel.kind === 'room' ? 'Automatic' : 'Plain')"
                :class="{ on: sel.color === c, auto: !c }"
                :style="{ background: c || 'var(--bg)' }"
                :title="!c ? (sel.kind === 'room' ? 'Automatic' : 'Plain') : undefined"
                @click="setColor(c)"
              />
            </div>
          </div>

          <div v-if="sel.kind === 'shape' && !sel.opening" class="field">
            <span>Fill</span>
            <n-button-group size="small">
              <n-button :type="sel.solid ? 'default' : 'primary'" @click="setSolid(false)">Outline</n-button>
              <n-button :type="sel.solid ? 'primary' : 'default'" @click="setSolid(true)">Solid</n-button>
            </n-button-group>
          </div>

          <p v-if="sel.kind === 'room' && comesAlong.length" class="faint small">Moving it brings {{ alongText }}.</p>
          <p v-if="sel.opening === 'window'" class="faint small">
            A window shows where nothing tall should stand. A spot can sit on its ledge.
          </p>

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
          <router-link v-if="sel.id" :to="placeHref(sel.id)" class="small">Open {{ sel.name }}</router-link>
        </template>

        <template v-else-if="selItems.length > 1">
          <h3>{{ selItems.length }} selected</h3>
          <p class="faint small">Drag any of them to move them all; what's in the rooms comes along.</p>
          <div class="actions">
            <n-button size="small" quaternary type="error" @click="removeSelected">
              <template #icon><n-icon :component="Trash" /></template>
              Remove
            </n-button>
          </div>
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
          <div class="field">
            <span>Floor color</span>
            <div class="swatches" role="radiogroup" aria-label="Floor color">
              <button
                v-for="f in floorColors"
                :key="f.c"
                type="button"
                role="radio"
                :aria-checked="floor === f.c"
                :aria-label="f.name"
                :title="f.name"
                :class="{ on: floor === f.c, auto: !f.c }"
                :style="{ background: f.c ? `color-mix(in srgb, ${f.c} 45%, var(--card))` : 'var(--card)' }"
                @click="setFloor(f.c)"
              />
            </div>
          </div>
          <p class="faint small">{{ counts }} drawn.</p>
          <p class="faint small">
            Draw the rooms, then their doorways and windows. Containers and spots go on the House view's map with
            <b>Arrange</b>.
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
.tool-opening .canvas,
.tool-room .canvas :deep(.item),
.tool-shape .canvas :deep(.item),
.tool-opening .canvas :deep(.item) {
  cursor: crosshair;
}
.panning .canvas,
.panning .canvas :deep(.item) {
  cursor: grab;
}
/* Containers and spots are only shown here: clicks go through to the room under them. */
.canvas :deep(.k-container),
.canvas :deep(.k-spot) {
  pointer-events: none;
}
.hint {
  display: flex;
  gap: 12px;
  margin: 0;
}
/* One line, always: if the hint wrapped, the canvas would change height and the plan would jump. */
.hint .grow {
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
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
.swatches {
  flex-wrap: wrap;
}
.swatches button.auto {
  border-style: dashed;
}
.swatches button.on {
  border-color: var(--text);
  box-shadow: 0 0 0 2px var(--card) inset;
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
