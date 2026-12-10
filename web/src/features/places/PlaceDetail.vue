<script setup lang="ts">
// One place, shown the way that suits its kind:
//   level      its rooms
//   room       its containers, each drawn small, and its spots
//   container  its front, big; tap a compartment to open it
//   compartment  where it sits in its container (glowing), and its own inside if it has one
import { Edit, LayoutGrid, Plus, Trash } from '@vicons/tabler'
import { NButton, NIcon, NPopselect, useDialog, useMessage } from 'naive-ui'
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ApiError, errorText } from '@/api/client'
import type { Place, PlaceKind } from '@/api/types'
import { usePeople } from '@/stores/people'
import { childKinds, kindLabels, photoUrl, usePlaces } from '@/stores/places'
import AddPlaceDialog from './AddPlaceDialog.vue'
import EditPlaceDialog from './EditPlaceDialog.vue'
import { storageCount, typeLabel } from './layout'
import LayoutView from './LayoutView.vue'
import SplitEditor from './SplitEditor.vue'

const props = defineProps<{ place: Place }>()

const places = usePlaces()
const people = usePeople()
const router = useRouter()
const message = useMessage()
const dialog = useDialog()

const adding = ref<PlaceKind | null>(null)
const editing = ref(false)
const editingLayout = ref(false)

const kids = computed(() => places.children(props.place.id))
const compartments = computed(() => kids.value.filter((k) => k.kind === 'compartment'))
const others = computed(() => kids.value.filter((k) => k.kind !== 'compartment'))
const crumbs = computed(() => places.path(props.place.id).slice(0, -1))
const parent = computed(() => places.get(props.place.parentId))
const hasLayout = computed(() => props.place.kind === 'container' || !!props.place.layout)
const addable = computed(() => childKinds[props.place.kind])

const names = (p: Place) => new Map(places.children(p.id).map((c) => [c.id, c.name]))
const interiors = (p: Place) =>
  new Set(
    places
      .children(p.id)
      .filter((c) => !!c.layout)
      .map((c) => c.id),
  )
const aspect = (p: Place) => (p.size?.w && p.size?.h ? p.size.w / p.size.h : 1)
const myColor = computed(() => people.me?.color ?? '#f59e0b')

// The container a compartment belongs to (its nearest ancestor with this compartment in its layout).
const host = computed(() => (props.place.kind === 'compartment' ? parent.value : undefined))

function open(id: number | null | undefined) {
  if (id) router.push(`/places/${id}`)
}

const templateOptions = computed(() => places.templates.map((t) => ({ label: `${t.icon} ${t.name}`, value: t.key })))
function useTemplate(key: string) {
  const t = places.templates.find((x) => x.key === key)
  dialog.warning({
    title: `Make ${props.place.name} a ${t?.name.toLowerCase()}?`,
    content:
      'The layout is replaced by the template’s. Anything in the current compartments is moved into ' +
      `${props.place.name} itself, so nothing is lost.`,
    positiveText: 'Replace the layout',
    negativeText: 'Cancel',
    onPositiveClick: async () => {
      try {
        const res = await places.applyTemplate(props.place.id, key)
        message.success(res.moved ? `Done. ${res.moved} things moved into ${props.place.name}.` : 'Done')
      } catch (e) {
        message.error(errorText(e))
      }
    },
  })
}

async function remove(withContents = false) {
  const up = props.place.parentId
  try {
    await places.remove(props.place.id, withContents)
    message.success(`Removed ${props.place.name}`)
    router.replace(up ? `/places/${up}` : '/places')
  } catch (e) {
    if (e instanceof ApiError && e.code === 'conflict') {
      dialog.error({
        title: `Remove everything in ${props.place.name}?`,
        content: `${e.message}. Removing it removes all of that too.`,
        positiveText: 'Remove everything',
        negativeText: 'Cancel',
        onPositiveClick: () => remove(true),
      })
    } else {
      message.error(errorText(e))
    }
  }
}
function confirmRemove() {
  const isComp = props.place.kind === 'compartment'
  dialog.warning({
    title: `Remove ${props.place.name}?`,
    content: isComp
      ? `It's taken out of ${parent.value?.name}'s layout. Anything in it moves into ${parent.value?.name}.`
      : 'This can’t be undone.',
    positiveText: 'Remove',
    negativeText: 'Cancel',
    onPositiveClick: () => remove(),
  })
}
</script>

<template>
  <section class="detail">
    <nav v-if="crumbs.length" class="crumbs small" aria-label="Where it is">
      <template v-for="(c, i) in crumbs" :key="c.id">
        <router-link :to="`/places/${c.id}`">{{ c.name }}</router-link>
        <span v-if="i < crumbs.length - 1" class="faint"> › </span>
      </template>
    </nav>
    <header class="row head">
      <span class="big-icon">{{ place.icon }}</span>
      <div class="grow">
        <h1>{{ place.name }}</h1>
        <div class="faint small">
          {{ place.kind === 'compartment' ? typeLabel(place.cellType) : kindLabels[place.kind] }}
          <template v-if="place.aliases.length"> · also “{{ place.aliases.join('”, “') }}”</template>
          <template v-if="place.role === 'overstock'"> · holds spares</template>
          <template v-if="hasLayout && place.layout"> · {{ storageCount(place.layout) }} compartments</template>
        </div>
      </div>
      <n-button v-if="hasLayout" @click="editingLayout = true">
        <template #icon><n-icon :component="LayoutGrid" /></template>
        {{ place.kind === 'compartment' ? (place.layout ? 'Edit inside' : 'Divide inside') : 'Edit layout' }}
      </n-button>
      <n-popselect
        v-if="place.kind === 'container'"
        :options="templateOptions"
        trigger="click"
        scrollable
        @update:value="useTemplate"
        @update:show="(s: boolean) => s && places.loadTemplates()"
      >
        <n-button quaternary>Template…</n-button>
      </n-popselect>
      <n-button quaternary aria-label="Edit details" @click="editing = true">
        <template #icon><n-icon :component="Edit" /></template>
      </n-button>
      <n-button quaternary aria-label="Remove" @click="confirmRemove">
        <template #icon><n-icon :component="Trash" /></template>
      </n-button>
    </header>
    <p v-if="place.notes" class="notes muted">{{ place.notes }}</p>

    <!-- A compartment: where it is in its container. -->
    <div v-if="host?.layout" class="block">
      <h3 class="muted small">In {{ host.name }}</h3>
      <layout-view
        :root="host.layout"
        :aspect="aspect(host)"
        :view="host.view"
        :photo-url="photoUrl(host.photoId)"
        :fit="host.photoFit"
        :names="names(host)"
        :interiors="interiors(host)"
        :glow="{ ids: [place.id], color: myColor }"
        :max-height="260"
        clickable
        @select="(_, c) => open(c.placeId)"
      />
    </div>

    <!-- A container's front, or a compartment's inside. -->
    <div v-if="place.layout" class="block">
      <h3 v-if="place.kind === 'compartment'" class="muted small">Inside</h3>
      <layout-view
        :root="place.layout"
        :aspect="aspect(place)"
        :view="place.view"
        :photo-url="photoUrl(place.photoId)"
        :fit="place.photoFit"
        :names="names(place)"
        :interiors="interiors(place)"
        :max-height="place.kind === 'container' ? 460 : 300"
        clickable
        @select="(_, c) => open(c.placeId)"
      />
      <p class="faint small center">Tap a drawer, door or shelf to open it.</p>
    </div>

    <!-- A level's rooms, a room's containers and spots, bins in a container… -->
    <div v-if="others.length || addable.length" class="block">
      <div class="row">
        <h2 class="grow">
          {{ place.kind === 'level' ? 'Rooms' : place.kind === 'room' ? 'Containers and spots' : 'Bins and boxes' }}
        </h2>
        <n-button v-for="k in addable" :key="k" size="small" @click="adding = k">
          <template #icon><n-icon :component="Plus" /></template>
          {{ k === 'container' && place.kind !== 'room' ? 'Bin or box' : kindLabels[k] }}
        </n-button>
      </div>
      <div v-if="others.length" class="cards">
        <router-link v-for="o in others" :key="o.id" :to="`/places/${o.id}`" class="card place-card">
          <div v-if="o.layout" class="mini">
            <layout-view
              :root="o.layout"
              :aspect="aspect(o)"
              :view="o.view"
              :photo-url="photoUrl(o.photoId, true)"
              :fit="o.photoFit"
              :max-height="110"
              :show-names="false"
            />
          </div>
          <div class="pc-name">
            <span>{{ o.icon }}</span> {{ o.name }}
          </div>
          <div class="faint small">
            {{ kindLabels[o.kind] }}
            <template v-if="o.kind === 'room' || o.kind === 'level'">
              · {{ places.children(o.id).length }} inside
            </template>
          </div>
        </router-link>
      </div>
      <p v-else class="faint small">Nothing here yet.</p>
    </div>

    <div v-if="compartments.length && place.kind === 'container'" class="block">
      <h2>Compartments</h2>
      <ul class="comp-list">
        <li v-for="c in compartments" :key="c.id">
          <router-link :to="`/places/${c.id}`">{{ c.name }}</router-link>
          <span class="faint small"> · {{ typeLabel(c.cellType) }}</span>
          <span v-if="c.layout" class="faint small"> · {{ storageCount(c.layout) }} inside</span>
        </li>
      </ul>
    </div>

    <add-place-dialog
      v-if="adding"
      :parent="place"
      :kind="adding"
      @close="adding = null"
      @added="(p) => ((adding = null), open(p.id))"
    />
    <edit-place-dialog v-if="editing" :place="place" @close="editing = false" />
    <split-editor v-if="editingLayout" :place="place" @close="editingLayout = false" />
  </section>
</template>

<style scoped>
.detail {
  display: grid;
  gap: 18px;
  min-width: 0;
}
.crumbs a {
  color: var(--muted);
  text-decoration: none;
}
.crumbs a:hover {
  color: var(--accent);
}
.head {
  flex-wrap: wrap;
}
.head > .grow {
  flex: 1 1 240px;
}
.big-icon {
  font-size: 1.8rem;
}
.notes {
  margin: 0;
  white-space: pre-wrap;
}
.block {
  display: grid;
  gap: 10px;
}
.center {
  text-align: center;
  margin: 0;
}
.cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(170px, 1fr));
  gap: 10px;
}
.place-card {
  padding: 10px;
  display: grid;
  gap: 4px;
  color: var(--text);
  text-decoration: none;
}
.place-card:hover {
  border-color: var(--accent);
}
.mini {
  height: 116px;
  display: grid;
  place-items: center;
  pointer-events: none;
}
.pc-name {
  font-weight: 600;
}
.comp-list {
  margin: 0;
  padding-left: 18px;
  columns: 2 220px;
}
.comp-list li {
  margin-bottom: 4px;
}
</style>
