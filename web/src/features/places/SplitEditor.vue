<script setup lang="ts">
// The layout editor: build a container's front the way the real one is made, by splitting it into
// rows and columns, giving each part a type (drawer, door, shelf…) and dragging the dividers to the
// right sizes. Changes stay here (with undo) until Save; the server then makes the compartments
// match, keeping the contents of every part that survives.
import { ArrowBackUp, ArrowForwardUp, Camera, Trash } from '@vicons/tabler'
import {
  NButton,
  NButtonGroup,
  NIcon,
  NInput,
  NInputNumber,
  NModal,
  NRadioButton,
  NRadioGroup,
  NSlider,
  NTabPane,
  NTabs,
  useDialog,
  useMessage,
} from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { errorText } from '@/api/client'
import type { Cell, CellType, Fit, Place, Size, View } from '@/api/types'
import { photoUrl, usePlaces } from '@/stores/places'
import { uploadPhoto } from '@/utils/photo'
import {
  at,
  cellTypes,
  clone,
  equalize,
  isLeaf,
  merge,
  moveDivider,
  remove,
  setLeaf,
  split,
  storageCount,
  type Path,
} from './layout'
import LayoutView from './LayoutView.vue'
import PhotoAlign from './PhotoAlign.vue'

const props = defineProps<{ place: Place }>()
const emit = defineEmits<{ close: [] }>()

const places = usePlaces()
const message = useMessage()
const dialog = useDialog()

const tree = ref<Cell>(clone(props.place.layout ?? { type: 'open' }))
const past = ref<Cell[]>([])
const future = ref<Cell[]>([])
const selected = ref<Path | null>(null)
const size = ref<Size>({ w: props.place.size?.w || 36, h: props.place.size?.h || 36, d: props.place.size?.d || 0 })
const view = ref<View>(props.place.view)
const photoId = ref<number | null>(props.place.photoId)
const fit = ref<Fit | null>(props.place.photoFit ? { ...props.place.photoFit } : null)
const photoPx = ref<{ w: number; h: number } | null>(null)
const opacity = ref(0.85)
const tab = ref('part')
const saving = ref(false)
const uploading = ref(false)
const fileInput = ref<HTMLInputElement | null>(null)

const aspect = computed(() => (size.value.w > 0 && size.value.h > 0 ? size.value.w / size.value.h : 1))
const names = computed(() => new Map(places.children(props.place.id).map((c) => [c.id, c.name])))
const interiors = computed(
  () =>
    new Set(
      places
        .children(props.place.id)
        .filter((c) => !!c.layout)
        .map((c) => c.id),
    ),
)
const sel = computed(() => (selected.value ? at(tree.value, selected.value) : undefined))
const selLeaf = computed(() => (sel.value && isLeaf(sel.value) ? sel.value : null))
const dirty = computed(
  () =>
    past.value.length > 0 ||
    view.value !== props.place.view ||
    size.value.w !== (props.place.size?.w || 36) ||
    size.value.h !== (props.place.size?.h || 36) ||
    photoId.value !== props.place.photoId ||
    JSON.stringify(fit.value) !== JSON.stringify(props.place.photoFit),
)

function change(next: Cell, select?: Path | null) {
  past.value.push(tree.value)
  future.value = []
  tree.value = next
  if (select !== undefined) selected.value = select
}
function undo() {
  const prev = past.value.pop()
  if (!prev) return
  future.value.push(tree.value)
  tree.value = prev
  if (selected.value && !at(tree.value, selected.value)) selected.value = null
}
function redo() {
  const next = future.value.pop()
  if (!next) return
  past.value.push(tree.value)
  tree.value = next
  if (selected.value && !at(tree.value, selected.value)) selected.value = null
}

function select(path: Path) {
  selected.value = path
  tab.value = 'part'
}
function doSplit(dir: 'rows' | 'cols', n: number) {
  if (!selected.value) return
  change(split(tree.value, selected.value, dir, n))
}
function addPart() {
  const s = sel.value
  if (!s || isLeaf(s) || !selected.value) return
  change(split(tree.value, selected.value, s.split!, (s.children?.length ?? 0) + 1))
}
function doRemove() {
  if (!selected.value?.length) return
  const res = remove(tree.value, selected.value)
  change(res.root, res.select)
}
function doMerge() {
  if (!selected.value) return
  change(merge(tree.value, selected.value))
}
function setType(t: CellType) {
  if (selected.value) change(setLeaf(tree.value, selected.value, { type: t }))
}
let nameTimer: ReturnType<typeof setTimeout> | null = null
function setName(name: string) {
  if (!selected.value) return
  // Typing a name is one undo step, not one per letter.
  if (nameTimer) {
    tree.value = setLeaf(tree.value, selected.value, { name })
  } else {
    change(setLeaf(tree.value, selected.value, { name }))
  }
  if (nameTimer) clearTimeout(nameTimer)
  nameTimer = setTimeout(() => (nameTimer = null), 800)
}
function parent() {
  if (selected.value?.length) selected.value = selected.value.slice(0, -1)
}

// Dragging a divider: one undo step per drag.
let dragBase: Cell | null = null
function dragStart() {
  dragBase = tree.value
}
function dragDivider(path: Path, i: number, fraction: number) {
  tree.value = moveDivider(tree.value, path, i, fraction)
}
function dragEnd() {
  if (dragBase && dragBase !== tree.value) {
    past.value.push(dragBase)
    future.value = []
  }
  dragBase = null
}

async function pickPhoto(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  uploading.value = true
  try {
    const ph = await uploadPhoto(file)
    photoId.value = ph.id
    photoPx.value = { w: ph.width, h: ph.height }
    fit.value = null
    tab.value = 'photo'
  } catch (err) {
    message.error(errorText(err))
  } finally {
    uploading.value = false
    if (fileInput.value) fileInput.value.value = ''
  }
}
function matchPhotoShape() {
  if (!fit.value || !photoPx.value) return
  const ratio = (fit.value.w * photoPx.value.w) / (fit.value.h * photoPx.value.h)
  size.value = { ...size.value, h: Math.round((size.value.w / ratio) * 10) / 10 }
}

async function save() {
  saving.value = true
  try {
    const res = await places.saveLayout(props.place.id, { layout: tree.value, view: view.value, size: size.value })
    if (photoId.value !== props.place.photoId || JSON.stringify(fit.value) !== JSON.stringify(props.place.photoFit)) {
      const fresh = places.get(props.place.id) ?? res.place
      await places.save(props.place.id, { ...places.changeOf(fresh), photoId: photoId.value, photoFit: fit.value })
    }
    const n = storageCount(res.place.layout)
    message.success(
      `Saved ${n} compartment${n === 1 ? '' : 's'}` +
        (res.moved ? `. ${res.moved} thing${res.moved === 1 ? '' : 's'} moved into ${props.place.name}.` : ''),
    )
    emit('close')
  } catch (e) {
    message.error(errorText(e))
  } finally {
    saving.value = false
  }
}

function close() {
  if (!dirty.value) return emit('close')
  dialog.warning({
    title: 'Leave without saving?',
    content: 'Your changes to the layout will be lost.',
    positiveText: 'Leave',
    negativeText: 'Keep editing',
    onPositiveClick: () => emit('close'),
  })
}

function keys(e: KeyboardEvent) {
  const inField = (e.target as HTMLElement)?.closest('input, textarea')
  if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'z' && !inField) {
    e.preventDefault()
    if (e.shiftKey) redo()
    else undo()
  } else if ((e.key === 'Delete' || e.key === 'Backspace') && !inField && selected.value?.length) {
    e.preventDefault()
    doRemove()
  } else if (e.key === 'Escape' && !inField && selected.value) {
    e.stopPropagation()
    selected.value = null
  }
}
onMounted(() => window.addEventListener('keydown', keys, true))
onBeforeUnmount(() => window.removeEventListener('keydown', keys, true))
</script>

<template>
  <n-modal
    :show="true"
    preset="card"
    :mask-closable="false"
    :close-on-esc="false"
    :closable="false"
    class="editor"
    content-style="padding: 0; display: flex; flex-direction: column; min-height: 0"
    header-style="padding: 10px 14px"
    @update:show="close"
  >
    <template #header>
      <span>
        Layout of {{ place.name }}
        <span class="faint small">· {{ storageCount(tree) }} compartments</span>
      </span>
    </template>
    <template #header-extra>
      <div class="row">
        <n-button-group size="small">
          <n-button :disabled="!past.length" aria-label="Undo" title="Undo (Ctrl+Z)" @click="undo">
            <template #icon><n-icon :component="ArrowBackUp" /></template>
          </n-button>
          <n-button :disabled="!future.length" aria-label="Redo" title="Redo (Ctrl+Shift+Z)" @click="redo">
            <template #icon><n-icon :component="ArrowForwardUp" /></template>
          </n-button>
        </n-button-group>
        <n-button quaternary @click="close">Cancel</n-button>
        <n-button type="primary" :loading="saving" @click="save">Save</n-button>
      </div>
    </template>
    <div class="body">
      <div class="canvas" @click.self="selected = null">
        <photo-align
          v-if="tab === 'photo' && photoId"
          v-model:fit="fit"
          :url="photoUrl(photoId)!"
          :root="tree"
          @size="(w, h) => (photoPx = { w, h })"
        />
        <layout-view
          v-else
          :root="tree"
          :aspect="aspect"
          :view="view"
          :photo-url="photoUrl(photoId)"
          :fit="fit"
          :photo-opacity="opacity"
          :names="names"
          :interiors="interiors"
          :selected="selected"
          :max-height="560"
          editable
          @select="select"
          @divider="dragDivider"
          @drag-start="dragStart"
          @drag-end="dragEnd"
        />
        <p class="faint small hint">Tap a part to change it · drag the lines between parts to resize · Ctrl+Z undoes</p>
      </div>
      <aside class="panel">
        <n-tabs v-model:value="tab" type="line" size="small">
          <n-tab-pane name="part" tab="Part">
            <div v-if="!sel" class="faint">Tap a part of the front to change it.</div>
            <div v-else class="stack">
              <template v-if="selLeaf">
                <div class="field">
                  <span>What is it?</span>
                  <div class="types">
                    <button
                      v-for="t in cellTypes"
                      :key="t.type"
                      type="button"
                      :class="{ on: (selLeaf.type ?? 'open') === t.type }"
                      @click="setType(t.type)"
                    >
                      {{ t.label }}
                    </button>
                  </div>
                </div>
                <label v-if="selLeaf.type !== 'gap'" class="field">
                  <span>Name</span>
                  <n-input
                    :value="selLeaf.name ?? ''"
                    :placeholder="(selLeaf.placeId && names.get(selLeaf.placeId)) || 'Automatic, from where it is'"
                    clearable
                    @update:value="setName"
                  />
                </label>
                <p v-if="selLeaf.placeId && interiors.has(selLeaf.placeId)" class="faint small">
                  This opens onto its own compartments. Edit those from its own page.
                </p>
                <div class="field">
                  <span>Split it</span>
                  <div class="row wrap">
                    <span class="small muted">Rows</span>
                    <n-button v-for="n in [2, 3, 4, 5]" :key="'r' + n" size="small" @click="doSplit('rows', n)">
                      {{ n }}
                    </n-button>
                  </div>
                  <div class="row wrap">
                    <span class="small muted">Columns</span>
                    <n-button v-for="n in [2, 3, 4]" :key="'c' + n" size="small" @click="doSplit('cols', n)">
                      {{ n }}
                    </n-button>
                  </div>
                </div>
              </template>
              <template v-else>
                <p>
                  <b>{{ sel.split === 'rows' ? 'Rows' : 'Columns' }}</b>
                  <span class="muted"> · {{ sel.children?.length }} parts</span>
                </p>
                <div class="row wrap">
                  <n-button size="small" @click="addPart">Add a part</n-button>
                  <n-button size="small" @click="change(equalize(tree, selected!))">Make them equal</n-button>
                  <n-button size="small" @click="doMerge">Merge into one</n-button>
                </div>
                <p class="faint small">
                  Merging keeps the first compartment. Anything in the others is moved into
                  {{ place.name }}.
                </p>
              </template>
              <div class="row wrap">
                <n-button v-if="selected?.length" size="small" quaternary @click="parent">
                  Select the part around it
                </n-button>
                <n-button v-if="selected?.length" size="small" quaternary type="error" @click="doRemove">
                  <template #icon><n-icon :component="Trash" /></template>
                  Remove
                </n-button>
              </div>
            </div>
          </n-tab-pane>
          <n-tab-pane name="size" tab="Size">
            <div class="stack">
              <div class="row">
                <label class="field grow">
                  <span>Width (in)</span>
                  <n-input-number v-model:value="size.w" :min="1" :max="2400" :show-button="false" />
                </label>
                <label class="field grow">
                  <span>Height (in)</span>
                  <n-input-number v-model:value="size.h" :min="1" :max="2400" :show-button="false" />
                </label>
              </div>
              <p class="faint small">Only the shape matters; rough numbers are fine.</p>
              <div class="field">
                <span>Seen from</span>
                <n-radio-group v-model:value="view" size="small">
                  <n-radio-button value="front">The front</n-radio-button>
                  <n-radio-button value="top">Above</n-radio-button>
                </n-radio-group>
                <p class="faint small">Above suits chest freezers, trays and drawer organizers.</p>
              </div>
            </div>
          </n-tab-pane>
          <n-tab-pane name="photo" tab="Photo">
            <div class="stack">
              <input
                ref="fileInput"
                type="file"
                accept="image/*"
                capture="environment"
                class="sr-only"
                @change="pickPhoto"
              />
              <n-button :loading="uploading" @click="fileInput?.click()">
                <template #icon><n-icon :component="Camera" /></template>
                {{ photoId ? 'Replace the photo' : 'Take or choose a photo' }}
              </n-button>
              <template v-if="photoId">
                <p class="faint small">Drag the box (and its corners) onto the front of the real thing.</p>
                <n-button size="small" :disabled="!fit || !photoPx" @click="matchPhotoShape">
                  Match the photo's shape
                </n-button>
                <div class="field">
                  <span>Photo strength on the layout</span>
                  <n-slider v-model:value="opacity" :min="0.2" :max="1" :step="0.05" />
                </div>
                <n-button size="small" quaternary type="error" @click="((photoId = null), (fit = null))">
                  Remove the photo
                </n-button>
              </template>
              <p v-else class="faint small">
                A photo of the real front makes the layout look like the actual cabinet, which helps everyone
                (especially kids) see which drawer is meant.
              </p>
            </div>
          </n-tab-pane>
        </n-tabs>
      </aside>
    </div>
  </n-modal>
</template>

<style>
/* The modal card itself (teleported, so not scoped). */
.n-card.editor {
  width: min(1200px, calc(100vw - 24px));
  height: min(820px, calc(100vh - 24px));
  display: flex;
  flex-direction: column;
}
@media (max-width: 760px) {
  .n-card.editor {
    height: calc(100vh - 16px);
  }
}
</style>

<style scoped>
.body {
  flex: 1;
  min-height: 0;
  display: grid;
  grid-template-columns: 1fr 320px;
}
.canvas {
  padding: 20px;
  overflow: auto;
  background: var(--bg);
}
.hint {
  text-align: center;
  margin: 10px 0 0;
}
.panel {
  border-left: 1px solid var(--line);
  padding: 6px 14px 14px;
  overflow: auto;
}
.stack {
  display: grid;
  gap: 12px;
}
.field {
  display: grid;
  gap: 6px;
}
.field > span {
  font-size: 0.85rem;
  color: var(--muted);
}
.wrap {
  flex-wrap: wrap;
}
.types {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}
.types button {
  padding: 5px 10px;
  border-radius: 16px;
  border: 1px solid var(--line);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  font-size: 0.88rem;
  cursor: pointer;
}
.types button.on {
  border-color: var(--accent);
  background: var(--accent-soft);
  font-weight: 600;
}
@media (max-width: 760px) {
  .body {
    grid-template-columns: 1fr;
    grid-template-rows: auto 1fr;
    overflow: auto;
  }
  .canvas {
    padding: 12px;
  }
  .panel {
    border-left: none;
    border-top: 1px solid var(--line);
  }
}
</style>
