<script setup lang="ts">
// Lining a container's layout up with its photo: drag the box (or its corners) onto the real
// cabinet's front. The box is stored as fractions of the photo (Fit).
import { computed, ref } from 'vue'
import type { Cell, Fit } from '@/api/types'
import { leaves } from './layout'

const props = defineProps<{ url: string; fit: Fit | null; root: Cell }>()
const emit = defineEmits<{ 'update:fit': [fit: Fit]; size: [w: number, h: number] }>()

const box = ref<HTMLElement | null>(null)
const f = computed<Fit>(() => props.fit ?? { x: 0.1, y: 0.1, w: 0.8, h: 0.8 })
const lines = computed(() => leaves(props.root).map((l) => l.rect))

type Grip = 'move' | 'tl' | 'tr' | 'bl' | 'br'
let drag: { grip: Grip; start: Fit; px: number; py: number } | null = null

function down(e: PointerEvent, grip: Grip) {
  drag = { grip, start: { ...f.value }, px: e.clientX, py: e.clientY }
  ;(e.currentTarget as HTMLElement).setPointerCapture(e.pointerId)
}
function move(e: PointerEvent) {
  if (!drag || !box.value) return
  const r = box.value.getBoundingClientRect()
  const dx = (e.clientX - drag.px) / r.width
  const dy = (e.clientY - drag.py) / r.height
  const s = drag.start
  let { x, y, w, h } = s
  const min = 0.05
  if (drag.grip === 'move') {
    x = clamp(s.x + dx, 0, 1 - s.w)
    y = clamp(s.y + dy, 0, 1 - s.h)
  } else {
    if (drag.grip === 'tl' || drag.grip === 'bl') {
      x = clamp(s.x + dx, 0, s.x + s.w - min)
      w = s.x + s.w - x
    } else {
      w = clamp(s.w + dx, min, 1 - s.x)
    }
    if (drag.grip === 'tl' || drag.grip === 'tr') {
      y = clamp(s.y + dy, 0, s.y + s.h - min)
      h = s.y + s.h - y
    } else {
      h = clamp(s.h + dy, min, 1 - s.y)
    }
  }
  emit('update:fit', { x: r4(x), y: r4(y), w: r4(w), h: r4(h) })
}
function up() {
  drag = null
}
const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v))
const r4 = (n: number) => Math.round(n * 10000) / 10000
const pct = (n: number) => `${n * 100}%`

function loaded(e: Event) {
  const img = e.target as HTMLImageElement
  emit('size', img.naturalWidth, img.naturalHeight)
  if (!props.fit) emit('update:fit', f.value)
}
</script>

<template>
  <div ref="box" class="align">
    <img :src="url" alt="The container's photo" draggable="false" @load="loaded" />
    <div
      class="fit"
      :style="{ left: pct(f.x), top: pct(f.y), width: pct(f.w), height: pct(f.h) }"
      @pointerdown.prevent="down($event, 'move')"
      @pointermove="move"
      @pointerup="up"
      @pointercancel="up"
    >
      <div
        v-for="(r, i) in lines"
        :key="i"
        class="line"
        :style="{ left: pct(r.x), top: pct(r.y), width: pct(r.w), height: pct(r.h) }"
      />
      <span
        v-for="g in ['tl', 'tr', 'bl', 'br'] as const"
        :key="g"
        class="grip"
        :class="g"
        @pointerdown.prevent.stop="down($event, g)"
        @pointermove="move"
        @pointerup="up"
        @pointercancel="up"
      />
    </div>
  </div>
</template>

<style scoped>
.align {
  position: relative;
  user-select: none;
  touch-action: none;
  line-height: 0;
}
img {
  width: 100%;
  border-radius: 6px;
}
.fit {
  position: absolute;
  border: 2px solid var(--accent);
  box-shadow: 0 0 0 9999px rgb(0 0 0 / 35%);
  cursor: move;
}
.line {
  position: absolute;
  border: 1px solid rgb(255 255 255 / 85%);
  box-shadow: 0 0 0 1px rgb(0 0 0 / 40%);
  pointer-events: none;
}
.grip {
  position: absolute;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background: var(--accent);
  border: 2px solid #fff;
}
.tl {
  left: -10px;
  top: -10px;
  cursor: nwse-resize;
}
.tr {
  right: -10px;
  top: -10px;
  cursor: nesw-resize;
}
.bl {
  left: -10px;
  bottom: -10px;
  cursor: nesw-resize;
}
.br {
  right: -10px;
  bottom: -10px;
  cursor: nwse-resize;
}
</style>
