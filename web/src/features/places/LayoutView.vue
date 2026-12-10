<script setup lang="ts">
// Draws a container's layout: its front (or top) with every drawer, door and shelf where it really
// is, optionally over a photo of the real thing. Used everywhere a container is shown: the places
// pages, the editor (with draggable dividers), answers to "where is…?" (with the compartment
// glowing), and later the virtual house.
import { computed, ref } from 'vue'
import type { Cell, Fit, View } from '@/api/types'
import { leaves, samePath, splits, type Path, type Placed, type SplitPlaced } from './layout'

const props = withDefaults(
  defineProps<{
    root: Cell
    /** Width ÷ height of the front. */
    aspect?: number
    view?: View
    photoUrl?: string
    fit?: Fit | null
    /** Show the photo at this opacity (0..1) and make the cells see-through over it. */
    photoOpacity?: number
    /** Largest height in pixels. */
    maxHeight?: number
    /** Compartment names by id (the server's names, automatic or given). */
    names?: Map<number, string>
    /** Compartments that open onto their own layout (drawn with a small marker). */
    interiors?: Set<number>
    selected?: Path | null
    /** Compartments to make glow, in a person's color. */
    glow?: { ids: number[]; color: string } | null
    editable?: boolean
    clickable?: boolean
    showNames?: boolean
  }>(),
  {
    aspect: 1,
    view: 'front',
    photoUrl: undefined,
    fit: null,
    photoOpacity: 1,
    maxHeight: 420,
    names: undefined,
    interiors: undefined,
    selected: null,
    glow: null,
    editable: false,
    clickable: false,
    showNames: true,
  },
)
const emit = defineEmits<{
  select: [path: Path, cell: Cell]
  divider: [path: Path, index: number, fraction: number]
  dragStart: []
  dragEnd: []
}>()

const frame = ref<HTMLElement | null>(null)
const placedLeaves = computed(() => leaves(props.root))
const placedSplits = computed<SplitPlaced[]>(() => (props.editable ? splits(props.root) : []))
const selectedSplit = computed(() => {
  if (!props.selected) return null
  return placedSplits.value.find((s) => samePath(s.path, props.selected)) ?? null
})
const glowing = computed(() => new Set(props.glow?.ids ?? []))

const pct = (n: number) => `${n * 100}%`
function boxStyle(r: { x: number; y: number; w: number; h: number }) {
  return { left: pct(r.x), top: pct(r.y), width: pct(r.w), height: pct(r.h) }
}

const photoStyle = computed(() => {
  const f = props.fit ?? { x: 0, y: 0, w: 1, h: 1 }
  return {
    width: pct(1 / f.w),
    height: pct(1 / f.h),
    left: pct(-f.x / f.w),
    top: pct(-f.y / f.h),
    opacity: props.photoOpacity,
  }
})

function label(p: Placed): string {
  const id = p.cell.placeId
  return (id && props.names?.get(id)) || p.cell.name || ''
}

/** Doors open on the side away from their handle: handle toward the middle of the front. */
const handleRight = (p: Placed) => p.rect.x + p.rect.w / 2 < 0.5

function click(p: Placed) {
  if (props.editable || props.clickable) emit('select', p.path, p.cell)
}

// Dragging a divider between parts i and i+1 of a split.
let drag: { split: SplitPlaced; i: number } | null = null
function startDrag(e: PointerEvent, split: SplitPlaced, i: number) {
  drag = { split, i }
  ;(e.target as HTMLElement).setPointerCapture(e.pointerId)
  emit('dragStart')
}
function moveDrag(e: PointerEvent) {
  if (!drag || !frame.value) return
  const box = frame.value.getBoundingClientRect()
  const a = drag.split.parts[drag.i]!
  const b = drag.split.parts[drag.i + 1]!
  const f =
    drag.split.cell.split === 'rows'
      ? ((e.clientY - box.top) / box.height - a.y) / (a.h + b.h)
      : ((e.clientX - box.left) / box.width - a.x) / (a.w + b.w)
  emit('divider', drag.split.path, drag.i, f)
}
function endDrag() {
  if (drag) emit('dragEnd')
  drag = null
}

function dividerStyle(s: SplitPlaced, i: number) {
  const a = s.parts[i]!
  if (s.cell.split === 'rows') {
    return { left: pct(s.rect.x), width: pct(s.rect.w), top: `calc(${pct(a.y + a.h)} - 5px)`, height: '10px' }
  }
  return { top: pct(s.rect.y), height: pct(s.rect.h), left: `calc(${pct(a.x + a.w)} - 5px)`, width: '10px' }
}
</script>

<template>
  <div
    ref="frame"
    class="frame"
    :class="[`view-${view}`, { photo: !!photoUrl, editable }]"
    :style="{ aspectRatio: String(aspect), width: `min(100%, ${maxHeight * aspect}px)` }"
  >
    <img v-if="photoUrl" :src="photoUrl" class="bg" :style="photoStyle" alt="" draggable="false" />
    <div
      v-for="p in placedLeaves"
      :key="p.cell.key ?? p.path.join('.')"
      class="cell"
      :class="[
        `t-${p.cell.type ?? 'open'}`,
        {
          sel: samePath(p.path, selected),
          glow: !!p.cell.placeId && glowing.has(p.cell.placeId),
          hit: editable || clickable,
        },
      ]"
      :style="{ ...boxStyle(p.rect), '--glow': glow?.color ?? 'transparent' }"
      :data-place="p.cell.placeId ?? undefined"
      :data-path="p.path.join('.')"
      :role="editable || clickable ? 'button' : undefined"
      :tabindex="editable || clickable ? 0 : undefined"
      :aria-label="label(p) || p.cell.type"
      :title="label(p) || undefined"
      @click="click(p)"
      @keydown.enter.prevent="click(p)"
    >
      <div class="box">
        <span v-if="p.cell.type === 'drawer' && view === 'front'" class="pull" />
        <span v-if="p.cell.type === 'door'" class="handle" :class="handleRight(p) ? 'right' : 'left'" />
        <span v-if="p.cell.type === 'hook'" class="hook" />
        <span v-if="showNames && label(p)" class="name">{{ label(p) }}</span>
        <span v-if="p.cell.placeId && interiors?.has(p.cell.placeId)" class="inner" title="Opens onto more compartments"
          >▸</span
        >
      </div>
    </div>
    <div v-if="selectedSplit" class="split-sel" :style="boxStyle(selectedSplit.rect)" />
    <template v-for="s in placedSplits" :key="'d' + s.path.join('.')">
      <div
        v-for="(_, i) in s.parts.slice(0, -1)"
        :key="i"
        class="divider"
        :class="s.cell.split"
        :style="dividerStyle(s, i)"
        role="separator"
        :aria-orientation="s.cell.split === 'rows' ? 'horizontal' : 'vertical'"
        @pointerdown.prevent="startDrag($event, s, i)"
        @pointermove="moveDrag"
        @pointerup="endDrag"
        @pointercancel="endDrag"
      />
    </template>
  </div>
</template>

<style scoped>
.frame {
  position: relative;
  margin: 0 auto;
  border-radius: 6px;
  background: color-mix(in srgb, var(--text) 6%, var(--card));
  border: 2px solid color-mix(in srgb, var(--text) 30%, transparent);
  overflow: hidden;
  user-select: none;
  touch-action: none;
}
.frame.view-top {
  border-style: dashed;
}
.bg {
  position: absolute;
  max-width: none;
  pointer-events: none;
}
.cell {
  position: absolute;
  padding: 3px;
  container-type: size;
}
/* A name that can't fit is left out (it's still the cell's label for screen readers and the hover title). */
@container (max-width: 58px) {
  .name {
    display: none;
  }
}
@container (max-height: 18px) {
  .name {
    display: none;
  }
}
.box {
  position: relative;
  width: 100%;
  height: 100%;
  border-radius: 4px;
  border: 1.5px solid color-mix(in srgb, var(--text) 35%, transparent);
  background: var(--card);
  display: grid;
  place-items: center;
  overflow: hidden;
  transition:
    box-shadow 0.2s,
    border-color 0.2s;
}
.photo .box {
  background: color-mix(in srgb, var(--card) 18%, transparent);
  border-color: rgb(255 255 255 / 70%);
  box-shadow: 0 0 0 1px rgb(0 0 0 / 35%);
}
.hit .box {
  cursor: pointer;
}
.hit:hover .box {
  border-color: var(--accent);
}
.cell:focus-visible {
  outline: none;
}
.cell:focus-visible .box,
.sel .box {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 45%, transparent);
}

/* Types */
.t-shelf .box {
  border-width: 0 0 5px;
  border-radius: 0;
  border-color: color-mix(in srgb, var(--text) 45%, transparent);
  background: color-mix(in srgb, var(--card) 70%, transparent);
}
.t-bin .box {
  border-radius: 9px;
  background: color-mix(in srgb, var(--text) 8%, var(--card));
}
.t-cubby .box {
  box-shadow: inset 0 0 12px rgb(0 0 0 / 18%);
}
.t-open .box {
  border-style: dashed;
  background: transparent;
}
.t-gap .box {
  border-style: dotted;
  background: repeating-linear-gradient(
    45deg,
    transparent 0 6px,
    color-mix(in srgb, var(--text) 9%, transparent) 6px 8px
  );
}
.t-gap.hit .box {
  cursor: default;
}
.photo .t-shelf .box,
.photo .t-open .box,
.photo .t-gap .box {
  background: transparent;
}
.pull {
  position: absolute;
  top: clamp(4px, 16%, 14px);
  left: 50%;
  width: min(36%, 60px);
  height: 5px;
  transform: translateX(-50%);
  border-radius: 3px;
  background: color-mix(in srgb, var(--text) 45%, transparent);
}
.handle {
  position: absolute;
  top: 50%;
  width: 5px;
  height: min(24%, 50px);
  transform: translateY(-50%);
  border-radius: 3px;
  background: color-mix(in srgb, var(--text) 45%, transparent);
}
.handle.right {
  right: 9%;
}
.handle.left {
  left: 9%;
}
.hook {
  position: absolute;
  top: 18%;
  width: 10px;
  height: 14px;
  border: 3px solid color-mix(in srgb, var(--text) 50%, transparent);
  border-top: none;
  border-radius: 0 0 8px 8px;
}
.name {
  max-width: 92%;
  padding: 1px 5px;
  border-radius: 4px;
  font-size: clamp(9px, 1.6vw, 12.5px);
  line-height: 1.2;
  text-align: center;
  color: var(--muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.t-drawer .name {
  margin-top: 10px;
}
.photo .name {
  color: #fff;
  background: rgb(0 0 0 / 50%);
}
.inner {
  position: absolute;
  right: 4px;
  bottom: 2px;
  font-size: 11px;
  color: var(--faint);
}

/* A compartment lit for someone: their color, breathing like the LED jewel will. */
.glow .box {
  border-color: var(--glow);
  box-shadow:
    0 0 0 3px var(--glow),
    0 0 22px 6px var(--glow);
  animation: breathe 1.8s ease-in-out infinite;
}
@keyframes breathe {
  50% {
    box-shadow:
      0 0 0 2px var(--glow),
      0 0 8px 1px var(--glow);
  }
}
@media (prefers-reduced-motion: reduce) {
  .glow .box {
    animation: none;
  }
}

.split-sel {
  position: absolute;
  border: 2px dashed var(--accent);
  border-radius: 6px;
  pointer-events: none;
}
.divider {
  position: absolute;
  z-index: 2;
  display: grid;
  place-items: center;
}
.divider.rows {
  cursor: row-resize;
}
.divider.cols {
  cursor: col-resize;
}
.divider::after {
  content: '';
  border-radius: 3px;
  background: var(--accent);
  opacity: 0;
  transition: opacity 0.15s;
}
.divider.rows::after {
  width: 34px;
  height: 4px;
}
.divider.cols::after {
  width: 4px;
  height: 34px;
}
.editable:hover .divider::after,
.divider:active::after {
  opacity: 0.85;
}
</style>
