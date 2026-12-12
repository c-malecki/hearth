<script setup lang="ts">
// Draws a level's floor plan as SVG: the floor, a grid, rooms, drawn shapes, containers (with a bar
// on their front side) and spots. The plan view and the editor both use it; the editor adds the
// selection with its resize handles and listens to the pointer events. Coordinates are inches.
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import type { Geometry } from '@/api/types'
import { center, drawOrder, floatLabel, GRID, roomFills, type Box, type Handle, type PlanItem } from './plan'

const props = withDefaults(
  defineProps<{
    items: PlanItem[]
    bounds: { w: number; h: number }
    viewBox: Box
    selected?: string | null
    editable?: boolean
    /** Places to make glow, in a person's color. */
    highlight?: { keys: string[]; color: string } | null
    /** A room to mark while something is dragged over it. */
    dropTarget?: string | null
    grid?: boolean
    clickable?: boolean
    /** When set, only these stay bright; everything else is dimmed (the room in focus). */
    bright?: string[] | null
    /** Resize handles on the selection (the editor); without them only its outline shows. */
    handles?: boolean
    /** Several selected at once (Arrange mode on the map): each gets the selection outline. */
    marked?: string[]
    /** The box being dragged out to select several. */
    marquee?: Box | null
    /** The floor's color; plain when empty. */
    floorColor?: string
    /** More places to glow, each in its own color (what's being shown, by plan key). */
    lit?: Record<string, string>
  }>(),
  {
    selected: null,
    editable: false,
    highlight: null,
    dropTarget: null,
    grid: true,
    clickable: false,
    bright: null,
    handles: true,
    marked: () => [],
    marquee: null,
    floorColor: '',
    lit: () => ({}),
  },
)
const emit = defineEmits<{
  itemDown: [e: PointerEvent, item: PlanItem, handle?: Handle]
  bgDown: [e: PointerEvent]
  itemClick: [item: PlanItem]
}>()

const svg = ref<SVGSVGElement | null>(null)
const widthPx = ref(600)
let ro: ResizeObserver | null = null
onMounted(() => {
  ro = new ResizeObserver(([e]) => (widthPx.value = e!.contentRect.width || 600))
  if (svg.value) ro.observe(svg.value)
})
onBeforeUnmount(() => ro?.disconnect())

/** Inches per screen pixel: text and handles keep a steady size on screen at any zoom. */
const ipp = computed(() => props.viewBox.w / Math.max(widthPx.value, 1))
const px = (n: number) => n * ipp.value

const ordered = computed(() => drawOrder(props.items))
const roomColor = computed(() => {
  const m = new Map<string, string>()
  let i = 0
  for (const it of props.items) if (it.kind === 'room') m.set(it.key, it.color || roomFills[i++ % roomFills.length]!)
  return m
})
const glowing = computed(() => new Set(props.highlight?.keys ?? []))
const brightSet = computed(() => (props.bright ? new Set(props.bright) : null))
const dim = (key: string) => !!brightSet.value && !brightSet.value.has(key)
const sel = computed(() => props.items.find((i) => i.key === props.selected && i.geometry))
const markedItems = computed(() => {
  const keys = new Set(props.marked)
  return props.items.filter((i) => keys.has(i.key) && i.geometry)
})

/** A room's name, cut to fit its width (characters are about 0.6 of the font size wide), by whole
 * characters so an emoji is never cut in half. Everything else floats its label (floatLabel). */
function roomLabel(it: PlanItem, g: Geometry) {
  const size = px(13)
  const max = Math.floor((g.w - px(8)) / (size * 0.6))
  const chars = Array.from(it.name)
  const text = max < 2 ? '' : chars.length <= max ? it.name : chars.slice(0, max - 1).join('') + '…'
  return { text, size }
}
const rooms = computed(() => ordered.value.filter((i) => i.kind === 'room'))
/** A shape's label stays in its own layer, so what stands on it (a spot on the couch) covers it. */
const shapeLabel = (it: PlanItem) => floatLabel(it, it.geometry!, ipp.value)
/** Labels for containers and spots, drawn last so they float over whatever is beside them. */
const floating = computed(() =>
  ordered.value
    .filter((i) => i.kind === 'container' || i.kind === 'spot')
    .map((it) => ({ it, ...floatLabel(it, it.geometry!, ipp.value) }))
    .filter((l) => l.lines.length),
)

/** The bar along a container's front. */
function frontBar(g: Geometry) {
  const inset = Math.min(g.w, g.h) * 0.12
  switch (g.front) {
    case 'top':
      return { x1: g.x + inset, y1: g.y, x2: g.x + g.w - inset, y2: g.y }
    case 'left':
      return { x1: g.x, y1: g.y + inset, x2: g.x, y2: g.y + g.h - inset }
    case 'right':
      return { x1: g.x + g.w, y1: g.y + inset, x2: g.x + g.w, y2: g.y + g.h - inset }
    default:
      return { x1: g.x + inset, y1: g.y + g.h, x2: g.x + g.w - inset, y2: g.y + g.h }
  }
}

const allHandles: Handle[] = ['nw', 'n', 'ne', 'e', 'se', 's', 'sw', 'w']
/** A doorway or window only gets longer or shorter, by its ends. */
const handleKeys = computed<Handle[]>(() => {
  const g = sel.value?.geometry
  if (!props.handles || !g) return []
  if (sel.value!.opening) return g.w >= g.h ? ['w', 'e'] : ['n', 's']
  return allHandles
})

/** A doorway's or window's line along its wall, and the short jambs across its ends. */
function openingLines(g: Geometry) {
  const c = center(g)
  if (g.w >= g.h)
    return {
      line: { x1: g.x, y1: c.y, x2: g.x + g.w, y2: c.y },
      jambs: [
        { x1: g.x, y1: g.y, x2: g.x, y2: g.y + g.h },
        { x1: g.x + g.w, y1: g.y, x2: g.x + g.w, y2: g.y + g.h },
      ],
    }
  return {
    line: { x1: c.x, y1: g.y, x2: c.x, y2: g.y + g.h },
    jambs: [
      { x1: g.x, y1: g.y, x2: g.x + g.w, y2: g.y },
      { x1: g.x, y1: g.y + g.h, x2: g.x + g.w, y2: g.y + g.h },
    ],
  }
}
function handlePos(g: Geometry, h: Handle) {
  const x = h.includes('w') ? g.x : h.includes('e') ? g.x + g.w : g.x + g.w / 2
  const y = h.includes('n') ? g.y : h.includes('s') ? g.y + g.h : g.y + g.h / 2
  return { x, y }
}
const cursors: Record<Handle, string> = {
  n: 'ns-resize',
  s: 'ns-resize',
  e: 'ew-resize',
  w: 'ew-resize',
  ne: 'nesw-resize',
  sw: 'nesw-resize',
  nw: 'nwse-resize',
  se: 'nwse-resize',
}

/** A point on the plan from a pointer event. */
function toPlan(e: { clientX: number; clientY: number }) {
  const el = svg.value
  const m = el?.getScreenCTM()
  if (!el || !m) return { x: 0, y: 0 }
  const p = new DOMPoint(e.clientX, e.clientY).matrixTransform(m.inverse())
  return { x: p.x, y: p.y }
}
defineExpose({ toPlan, ipp })

const vb = computed(() => `${props.viewBox.x} ${props.viewBox.y} ${props.viewBox.w} ${props.viewBox.h}`)
</script>

<template>
  <svg
    ref="svg"
    class="plan"
    :class="{ editable, clickable }"
    :style="{ '--floor-tint': floorColor || 'transparent' }"
    :viewBox="vb"
    preserveAspectRatio="xMidYMid meet"
    @pointerdown.self="(e) => emit('bgDown', e)"
  >
    <defs>
      <pattern id="plan-grid-small" :width="GRID" :height="GRID" patternUnits="userSpaceOnUse">
        <path :d="`M ${GRID} 0 L 0 0 0 ${GRID}`" fill="none" class="grid-minor" vector-effect="non-scaling-stroke" />
      </pattern>
      <pattern id="plan-grid" width="60" height="60" patternUnits="userSpaceOnUse">
        <rect v-if="px(1) < GRID / 6" width="60" height="60" fill="url(#plan-grid-small)" />
        <path d="M 60 0 L 0 0 0 60" fill="none" class="grid-major" vector-effect="non-scaling-stroke" />
      </pattern>
    </defs>

    <!-- The floor. -->
    <rect
      class="floor"
      x="0"
      y="0"
      :width="bounds.w"
      :height="bounds.h"
      vector-effect="non-scaling-stroke"
      @pointerdown="(e) => emit('bgDown', e)"
    />
    <rect v-if="grid" x="0" y="0" :width="bounds.w" :height="bounds.h" fill="url(#plan-grid)" pointer-events="none" />

    <g
      v-for="it in ordered"
      :key="it.key"
      :class="[
        'item',
        `k-${it.kind}`,
        {
          sel: it.key === selected,
          glow: glowing.has(it.key) || !!lit[it.key],
          drop: it.key === dropTarget,
          dim: dim(it.key),
          solid: it.kind === 'shape' && it.solid,
          [`o-${it.opening}`]: !!it.opening,
        },
      ]"
      :data-key="it.key"
      :data-name="it.name"
      :style="{
        '--fill': it.kind === 'room' ? roomColor.get(it.key) : it.kind === 'shape' && it.color ? it.color : undefined,
        '--glow': lit[it.key] ?? highlight?.color,
      }"
      @pointerdown.stop="(e) => emit('itemDown', e, it)"
      @click.stop="emit('itemClick', it)"
    >
      <title>{{ it.name || (it.opening === 'door' ? 'Doorway' : it.opening === 'window' ? 'Window' : '') }}</title>
      <template v-if="it.opening">
        <rect class="hit" :x="it.geometry!.x" :y="it.geometry!.y" :width="it.geometry!.w" :height="it.geometry!.h" />
        <line class="o-gap" v-bind="openingLines(it.geometry!).line" vector-effect="non-scaling-stroke" />
        <line
          v-if="it.opening === 'window'"
          class="o-pane"
          v-bind="openingLines(it.geometry!).line"
          vector-effect="non-scaling-stroke"
        />
        <line
          v-for="(j, n) in openingLines(it.geometry!).jambs"
          :key="n"
          class="o-jamb"
          v-bind="j"
          vector-effect="non-scaling-stroke"
        />
      </template>
      <ellipse
        v-else-if="it.geometry!.shape === 'ellipse'"
        class="body"
        :cx="it.geometry!.x + it.geometry!.w / 2"
        :cy="it.geometry!.y + it.geometry!.h / 2"
        :rx="it.geometry!.w / 2"
        :ry="it.geometry!.h / 2"
        vector-effect="non-scaling-stroke"
      />
      <rect
        v-else
        class="body"
        :x="it.geometry!.x"
        :y="it.geometry!.y"
        :width="it.geometry!.w"
        :height="it.geometry!.h"
        vector-effect="non-scaling-stroke"
      />
      <line
        v-if="it.kind === 'container' && it.geometry!.front"
        class="front"
        v-bind="frontBar(it.geometry!)"
        vector-effect="non-scaling-stroke"
      />
      <text
        v-if="it.kind === 'shape' && it.name"
        class="label float f-shape"
        :x="shapeLabel(it).x"
        :y="shapeLabel(it).y"
        :font-size="shapeLabel(it).size"
        :stroke-width="px(3)"
        text-anchor="middle"
        dominant-baseline="central"
      >
        <tspan
          v-for="(t, i) in shapeLabel(it).lines"
          :key="i"
          :x="shapeLabel(it).x"
          :dy="i ? shapeLabel(it).lh : 0"
          dominant-baseline="central"
        >
          {{ t }}
        </tspan>
      </text>
      <text
        v-if="it.kind === 'spot' && it.icon"
        class="label spot-icon"
        :x="it.geometry!.x + it.geometry!.w / 2"
        :y="it.geometry!.y + it.geometry!.h / 2"
        :font-size="Math.min(px(12), it.geometry!.h * 0.7)"
        text-anchor="middle"
        dominant-baseline="central"
      >
        {{ it.icon }}
      </text>
    </g>

    <!-- Room names, on top of what stands in the rooms. -->
    <g class="room-names" pointer-events="none">
      <text
        v-for="it in rooms"
        :key="it.key"
        class="label room-name"
        :class="{ dim: dim(it.key) }"
        :style="{ '--fill': roomColor.get(it.key) }"
        :x="it.geometry!.x + px(7)"
        :y="it.geometry!.y + px(18)"
        :font-size="roomLabel(it, it.geometry!).size"
        :stroke-width="px(3)"
      >
        {{ roomLabel(it, it.geometry!).text }}
      </text>
    </g>

    <!-- Containers' and spots' names float on top, whatever the shape or which way it was turned. -->
    <g class="float-names" pointer-events="none">
      <text
        v-for="l in floating"
        :key="l.it.key"
        class="label float"
        :class="[`f-${l.it.kind}`, { dim: dim(l.it.key) }]"
        :x="l.x"
        :y="l.y"
        :font-size="l.size"
        :stroke-width="px(3)"
        text-anchor="middle"
        dominant-baseline="central"
      >
        <tspan v-for="(t, i) in l.lines" :key="i" :x="l.x" :dy="i ? l.lh : 0" dominant-baseline="central">
          {{ t }}
        </tspan>
      </text>
    </g>

    <!-- Several selected, and the box that selects them. -->
    <g v-if="markedItems.length" class="selection" data-testid="marked">
      <rect
        v-for="it in markedItems"
        :key="it.key"
        class="outline"
        :data-key="it.key"
        :x="it.geometry!.x - px(3)"
        :y="it.geometry!.y - px(3)"
        :width="it.geometry!.w + px(6)"
        :height="it.geometry!.h + px(6)"
        vector-effect="non-scaling-stroke"
      />
    </g>
    <rect
      v-if="marquee"
      class="marquee"
      :x="marquee.x"
      :y="marquee.y"
      :width="marquee.w"
      :height="marquee.h"
      vector-effect="non-scaling-stroke"
    />

    <!-- The selection, with its resize handles. -->
    <g v-if="sel && editable" class="selection">
      <rect
        class="outline"
        :x="sel.geometry!.x"
        :y="sel.geometry!.y"
        :width="sel.geometry!.w"
        :height="sel.geometry!.h"
        vector-effect="non-scaling-stroke"
      />
      <rect
        v-for="h in handleKeys"
        :key="h"
        class="handle"
        :data-handle="h"
        :x="handlePos(sel.geometry!, h).x - px(5)"
        :y="handlePos(sel.geometry!, h).y - px(5)"
        :width="px(10)"
        :height="px(10)"
        :style="{ cursor: cursors[h] }"
        vector-effect="non-scaling-stroke"
        @pointerdown.stop="(e) => emit('itemDown', e, sel!, h)"
      />
    </g>
  </svg>
</template>

<style scoped>
.plan {
  display: block;
  width: 100%;
  height: 100%;
  touch-action: none;
  user-select: none;
}
.floor {
  fill: color-mix(in srgb, var(--floor-tint) 16%, var(--card));
  stroke: var(--line);
  stroke-width: 1.5;
}
.grid-minor {
  stroke: var(--line);
  stroke-width: 0.5;
  opacity: 0.6;
}
.grid-major {
  stroke: var(--line);
  stroke-width: 1;
}
.item .body {
  stroke-width: 1.5;
}
.k-room .body {
  fill: color-mix(in srgb, var(--fill) 14%, transparent);
  stroke: color-mix(in srgb, var(--fill) 75%, var(--text));
  stroke-width: 2.5;
}
.room-name {
  font-weight: 650;
  fill: color-mix(in srgb, var(--fill) 55%, var(--text));
  stroke: var(--card);
  stroke-linejoin: round;
  paint-order: stroke;
}
.k-room.drop .body {
  fill: color-mix(in srgb, var(--fill) 30%, transparent);
  stroke-width: 4;
}
.k-shape .body {
  fill: color-mix(in srgb, var(--fill, var(--muted)) 12%, transparent);
  stroke: color-mix(in srgb, var(--fill, var(--muted)) 70%, transparent);
  stroke-dasharray: 5 4;
}
.k-shape.solid .body {
  fill: color-mix(in srgb, var(--fill, var(--muted)) 45%, var(--card));
  stroke: color-mix(in srgb, var(--fill, var(--muted)) 80%, var(--text));
  stroke-dasharray: none;
}
/* Doorways and windows: a doorway is a gap cut in the wall, in the floor's color, between two
   jambs; a window is a pale blue pane along it. */
.hit {
  fill: transparent;
}
.o-gap {
  stroke: color-mix(in srgb, var(--floor-tint) 16%, var(--card));
  stroke-width: 6;
}
.o-window .o-gap {
  stroke: color-mix(in srgb, #38bdf8 75%, var(--card));
  stroke-width: 5;
}
.o-pane {
  stroke: var(--card);
  stroke-width: 1.5;
}
.o-jamb {
  stroke: var(--text);
  stroke-width: 2;
  stroke-linecap: round;
}
.o-window .o-jamb {
  stroke: color-mix(in srgb, #0284c7 70%, var(--text));
}
.float {
  stroke: var(--card);
  stroke-linejoin: round;
  paint-order: stroke;
  transition: opacity 0.25s;
}
.f-container {
  font-weight: 550;
}
.float.f-shape {
  fill: var(--muted);
  font-style: italic;
}
.k-container .body {
  fill: var(--bg);
  stroke: var(--text);
}
.k-container .front {
  stroke: var(--accent);
  stroke-width: 4;
  stroke-linecap: round;
}
.k-spot .body {
  fill: var(--accent-soft);
  stroke: var(--accent);
}
.label {
  fill: var(--text);
  pointer-events: none;
}
.item,
.room-name {
  transition: opacity 0.25s;
}
.dim {
  opacity: 0.35;
}
.glow .body {
  stroke: var(--glow);
  stroke-width: 4;
  animation: breathe 2.4s ease-in-out infinite;
}
@keyframes breathe {
  50% {
    stroke-width: 8;
    stroke-opacity: 0.5;
  }
}
.clickable .item:not(.k-shape),
.editable .item {
  cursor: pointer;
}
.clickable .item:not(.k-shape):hover .body {
  stroke: var(--accent);
  stroke-width: 3;
}
.selection .outline {
  fill: none;
  stroke: var(--accent);
  stroke-width: 1.5;
  stroke-dasharray: 6 4;
  pointer-events: none;
}
.marquee {
  fill: color-mix(in srgb, var(--accent) 10%, transparent);
  stroke: var(--accent);
  stroke-width: 1;
  stroke-dasharray: 4 3;
  pointer-events: none;
}
.selection .handle {
  fill: var(--card);
  stroke: var(--accent);
  stroke-width: 1.5;
}
</style>
