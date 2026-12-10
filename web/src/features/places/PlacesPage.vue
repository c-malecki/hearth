<script setup lang="ts">
// Places: the house as a tree on the left and the chosen place on the right. On a phone the tree is
// its own screen, and choosing a place opens it.
import { ArrowLeft, Plus } from '@vicons/tabler'
import { NButton, NIcon, NSpin } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { errorText } from '@/api/client'
import { usePlaces } from '@/stores/places'
import AddPlaceDialog from './AddPlaceDialog.vue'
import PlaceDetail from './PlaceDetail.vue'
import PlaceTree from './PlaceTree.vue'

const places = usePlaces()
const route = useRoute()
const router = useRouter()
const error = ref<string | null>(null)
const addingLevel = ref(false)
const quick = ref(false)

const id = computed(() => (route.params.id ? Number(route.params.id) : null))
const place = computed(() => places.get(id.value))
const levels = computed(() => places.children(null))

onMounted(async () => {
  try {
    await places.load()
  } catch (e) {
    error.value = errorText(e)
  }
})

// A new household: add the usual levels in one go.
const usual = ['Main floor', 'Upstairs', 'Basement', 'Garage', 'Yard']
const picked = ref(new Set(['Main floor']))
async function addLevels() {
  quick.value = true
  try {
    for (const name of usual.filter((n) => picked.value.has(n))) {
      await places.add({ parentId: null, kind: 'level', name })
    }
    const first = places.children(null)[0]
    if (first) router.push(`/places/${first.id}`)
  } catch (e) {
    error.value = errorText(e)
  } finally {
    quick.value = false
  }
}
function toggle(n: string) {
  const s = new Set(picked.value)
  if (s.has(n)) s.delete(n)
  else s.add(n)
  picked.value = s
}
</script>

<template>
  <div class="page places" :class="{ chosen: !!id }">
    <p v-if="error" class="error">{{ error }}</p>
    <n-spin v-if="!places.loaded && !error" />
    <template v-else-if="places.loaded && !levels.length">
      <div class="start card">
        <h1>Let's map the house</h1>
        <p class="muted">Start with the floors and areas. Rooms go in them, then the furniture.</p>
        <div class="chips">
          <button
            v-for="n in usual"
            :key="n"
            type="button"
            class="chip"
            :class="{ on: picked.has(n) }"
            :aria-pressed="picked.has(n)"
            @click="toggle(n)"
          >
            {{ n }}
          </button>
        </div>
        <div class="row">
          <n-button type="primary" :loading="quick" :disabled="!picked.size" @click="addLevels">
            Add {{ picked.size }} {{ picked.size === 1 ? 'level' : 'levels' }}
          </n-button>
          <n-button quaternary @click="addingLevel = true">Another name…</n-button>
        </div>
      </div>
    </template>
    <div v-else-if="places.loaded" class="split">
      <aside class="side">
        <div class="row side-head">
          <h2 class="grow">Places</h2>
          <n-button size="small" quaternary aria-label="Add a level" title="Add a level" @click="addingLevel = true">
            <template #icon><n-icon :component="Plus" /></template>
          </n-button>
        </div>
        <place-tree :parent-id="null" :selected-id="id" />
      </aside>
      <main class="main">
        <router-link v-if="id" to="/places" class="back small">
          <n-icon :component="ArrowLeft" /> All places
        </router-link>
        <place-detail v-if="place" :key="place.id" :place="place" />
        <p v-else-if="id" class="muted">That place doesn't exist any more.</p>
        <div v-else class="pick muted">Choose a place on the left.</div>
      </main>
    </div>
    <add-place-dialog
      v-if="addingLevel"
      :parent="null"
      kind="level"
      @close="addingLevel = false"
      @added="(p) => ((addingLevel = false), router.push(`/places/${p.id}`))"
    />
  </div>
</template>

<style scoped>
.places {
  max-width: 1280px;
}
.split {
  display: grid;
  grid-template-columns: 260px 1fr;
  gap: 24px;
  align-items: start;
}
.side {
  position: sticky;
  top: 64px;
  max-height: calc(100vh - 84px);
  overflow: auto;
  padding-right: 6px;
}
.side-head {
  margin-bottom: 8px;
}
.main {
  min-width: 0;
}
.back {
  display: none;
  align-items: center;
  gap: 4px;
  margin-bottom: 10px;
  color: var(--muted);
  text-decoration: none;
}
.pick {
  padding: 40px 0;
  text-align: center;
}
.start {
  max-width: 620px;
  margin: 24px auto;
  padding: 24px;
  display: grid;
  gap: 14px;
}
.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.chip {
  padding: 7px 14px;
  border-radius: 18px;
  border: 1px solid var(--line);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  cursor: pointer;
}
.chip.on {
  border-color: var(--accent);
  background: var(--accent-soft);
  font-weight: 600;
}
.error {
  color: var(--bad);
}
@media (max-width: 800px) {
  .split {
    grid-template-columns: 1fr;
  }
  .side {
    position: static;
    max-height: none;
  }
  .chosen .side {
    display: none;
  }
  .places:not(.chosen) .main {
    display: none;
  }
  .back {
    display: inline-flex;
  }
}
</style>
