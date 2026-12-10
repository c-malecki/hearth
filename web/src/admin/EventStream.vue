<script setup lang="ts">
// The household's event log as it happens: the latest events, with new ones arriving live.
import { NButton, NEmpty } from 'naive-ui'
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { api } from '@/api/client'
import { listen } from '@/api/live'
import type { HearthEvent } from '@/api/types'
import PersonDot from '@/components/PersonDot.vue'
import { usePeople } from '@/stores/people'
import { whenText } from '@/utils/time'

const props = withDefaults(defineProps<{ limit?: number }>(), { limit: 100 })

const people = usePeople()
const events = ref<HearthEvent[]>([])
const fresh = ref(new Set<number>())
const loading = ref(true)
const more = ref(true)
const tick = ref(0) // re-renders the relative times
let timer: ReturnType<typeof setInterval>
let stop: (() => void) | null = null

async function load() {
  loading.value = true
  try {
    events.value = await api.get<HearthEvent[]>('/events', { limit: props.limit })
    more.value = events.value.length === props.limit
  } finally {
    loading.value = false
  }
}

async function older() {
  const last = events.value[events.value.length - 1]
  if (!last) return
  const page = await api.get<HearthEvent[]>('/events', { limit: props.limit, before: last.id })
  events.value.push(...page)
  more.value = page.length === props.limit
}

onMounted(() => {
  load()
  stop = listen(
    'events',
    (m) => {
      const ev = m.data as HearthEvent
      if (events.value.some((e) => e.id === ev.id)) return
      events.value.unshift(ev)
      fresh.value.add(ev.id)
      setTimeout(() => fresh.value.delete(ev.id), 2500)
    },
    load,
  )
  timer = setInterval(() => tick.value++, 30_000)
})
onBeforeUnmount(() => {
  stop?.()
  clearInterval(timer)
})
</script>

<template>
  <div class="stream">
    <n-empty v-if="!loading && !events.length" description="Nothing has happened yet." />
    <ol>
      <li v-for="e in events" :key="e.id" :class="{ fresh: fresh.has(e.id) }" :data-type="e.type">
        <person-dot
          :name="people.byId(e.personId)?.name ?? 'Hearth'"
          :color="people.byId(e.personId)?.color ?? '#57534e'"
          :size="24"
        />
        <div class="grow">
          <div class="summary">{{ e.summary }}</div>
          <div class="faint small">
            <span :key="tick">{{ whenText(e.at) }}</span> · <code>{{ e.type }}</code>
            <template v-if="e.refs.length"> · {{ e.refs.join(', ') }}</template>
          </div>
        </div>
      </li>
    </ol>
    <n-button v-if="more && events.length" quaternary size="small" @click="older">Older</n-button>
  </div>
</template>

<style scoped>
ol {
  list-style: none;
  margin: 0;
  padding: 0;
}
li {
  display: flex;
  gap: 10px;
  align-items: flex-start;
  padding: 9px 4px;
  border-bottom: 1px solid var(--line);
  transition: background 1.5s;
}
li.fresh {
  background: var(--accent-soft);
  transition: none;
}
code {
  font-size: 0.8rem;
}
</style>
