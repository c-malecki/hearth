<script setup lang="ts">
// Draws a container's layout: its front (or top) with every drawer, door and shelf where it really
// is. Used everywhere a container is shown: the places
// pages, the editor (with draggable dividers), answers to "where is…?" (with the compartment
// glowing), and later the virtual house.
import { computed, ref } from 'vue'
import type { Cell, View } from '@/api/types'
import { leaves, samePath, splits, type Path, type Placed, type SplitPlaced } from './layout'

const props = withDefaults(
  defineProps<{
    root: Cell
    /** Width ÷ height of the front. */
    aspect?: number
    view?: View
    /** Largest height in pixels. */
    maxHeight?: number
    /** Compartment names by id (the server's names, automatic or given). */
    names?: Map<number, string>
    /** Compartments that open onto their own layout (drawn with a small marker). */
    interiors?: Set<number>
    /** How many items each compartment holds (shown as a small badge). */
    counts?: Map<number, number>
    selected?: Path | null
    /** Compartments to make glow, in a person's color. */
    glow?: { ids: number[]; color: string } | null
    /** LED jewels by the place each marks (a compartment, or the container: containerId), drawn as
     * small dots, lit in their color and pattern. */
    jewels?: Map<number, { lit: { pattern: string; color: string } | null }>
    containerId?: number | null
    editable?: boolean
    clickable?: boolean
    showNames?: boolean
  }>(),
  {
    aspect: 1,
    view: 'front',
    maxHeight: 420,
    names: undefined,
    interiors: undefined,
    counts: undefined,
    selected: null,
    glow: null,
    jewels: undefined,
    containerId: null,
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
const jewelOf = (id: number | null | undefined) => (id ? props.jewels?.get(id) : undefined)
const frameJewel = computed(() => jewelOf(props.containerId))

const pct = (n: number) => `${n * 100}%`
function boxStyle(r: { x: number; y: number; w: number; h: number }) {
  return { left: pct(r.x), top: pct(r.y), width: pct(r.w), height: pct(r.h) }
}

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
    :class="[`view-${view}`, { editable }]"
    :style="{ aspectRatio: String(aspect), width: `min(100%, ${maxHeight * aspect}px)` }"
  >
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
        <span
          v-if="p.cell.placeId && counts?.get(p.cell.placeId)"
          class="count"
          :title="`${counts.get(p.cell.placeId)} items`"
          >{{ counts.get(p.cell.placeId) }}</span
        >
        <span v-if="p.cell.placeId && interiors?.has(p.cell.placeId)" class="inner" title="Opens onto more compartments"
          >▸</span
        >
        <span
          v-if="jewelOf(p.cell.placeId)"
          class="jewel"
          :class="jewelOf(p.cell.placeId)!.lit ? ['on', `p-${jewelOf(p.cell.placeId)!.lit!.pattern}`] : []"
          :style="{ '--jewel': jewelOf(p.cell.placeId)!.lit?.color }"
          :data-lit="jewelOf(p.cell.placeId)!.lit?.color ?? ''"
          :title="jewelOf(p.cell.placeId)!.lit ? 'Jewel: lit' : 'Jewel'"
        />
      </div>
    </div>
    <span
      v-if="frameJewel"
      class="jewel frame-jewel"
      :class="frameJewel.lit ? ['on', `p-${frameJewel.lit.pattern}`] : []"
      :style="{ '--jewel': frameJewel.lit?.color }"
      :data-lit="frameJewel.lit?.color ?? ''"
      title="Jewel for the whole container"
    />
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
.count {
  position: absolute;
  top: 3px;
  left: 3px;
  min-width: 17px;
  height: 17px;
  padding: 0 4px;
  border-radius: 9px;
  background: var(--accent);
  color: #fff;
  font-size: 10.5px;
  font-weight: 700;
  line-height: 17px;
  text-align: center;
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

/* An LED jewel: a small ring when off; lit, its color glows like the real one. */
.jewel {
  position: absolute;
  top: 5px;
  right: 5px;
  width: 9px;
  height: 9px;
  border-radius: 50%;
  border: 1.5px solid color-mix(in srgb, var(--text) 35%, transparent);
  background: var(--card);
  pointer-events: none;
}
.frame-jewel {
  z-index: 3;
  top: 3px;
  right: 50%;
  transform: translateX(50%);
}
.jewel.on {
  border-color: var(--jewel);
  background: var(--jewel);
  box-shadow: 0 0 6px 2px var(--jewel);
}
.jewel.p-breathe {
  animation: jewel-breathe 2.4s ease-in-out infinite;
}
.jewel.p-flash {
  animation: jewel-flash 0.5s steps(1) infinite;
}
.jewel.p-glow {
  box-shadow: 0 0 3px 1px var(--jewel);
}
@keyframes jewel-breathe {
  50% {
    box-shadow: 0 0 1px 0 var(--jewel);
    opacity: 0.55;
  }
}
@keyframes jewel-flash {
  50% {
    opacity: 0.15;
  }
}
@media (prefers-reduced-motion: reduce) {
  .jewel.on {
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
