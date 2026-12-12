<script setup lang="ts">
// Device nodes: a jewel node is an ESP32 with a chain of LED jewels on one container. A new node
// connects to this hub over MQTT and waits here to be adopted; adopted, each of its jewels is
// mapped to a drawer or door. A virtual node does the same in software, for trying it all out.
import { Bulb, Plus } from '@vicons/tabler'
import { NButton, NIcon, NInput, NInputNumber, NModal, NPopconfirm, NSelect, NTag, useMessage } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import { errorText } from '@/api/client'
import type { Node, Waiting } from '@/api/types'
import JewelRow from '@/features/devices/JewelRow.vue'
import MapJewelsDialog from '@/features/devices/MapJewelsDialog.vue'
import { placeHref } from '@/features/places/links'
import { useDevices } from '@/stores/devices'
import { usePlaces } from '@/stores/places'

const devices = useDevices()
const places = usePlaces()
const message = useMessage()
const error = ref<string | null>(null)

onMounted(async () => {
  try {
    await Promise.all([devices.load(), devices.loadLit(), places.load()])
  } catch (e) {
    error.value = errorText(e)
  }
})

const containers = computed(() =>
  places.all
    .filter((p) => p.kind === 'container')
    .map((p) => ({ label: `${p.icon} ${places.pathText(p.id)}`.trim(), value: p.id }))
    .sort((a, b) => a.label.localeCompare(b.label)),
)
const port = computed(() => devices.mqtt.split(':').pop())

function seen(n: Node) {
  if (n.online) return 'Online'
  if (!n.lastSeen) return 'Never connected'
  return `Last seen ${new Date(n.lastSeen).toLocaleString()}`
}

// ---- Adopting a waiting node, or changing an adopted one ----
const form = ref<{ hwid: string; id?: number; name: string; placeId: number | null } | null>(null)
const saving = ref(false)
function adopt(w: Waiting) {
  form.value = { hwid: w.hwid, name: '', placeId: null }
}
function edit(n: Node) {
  form.value = { hwid: n.hwid, id: n.id, name: n.name, placeId: n.placeId || null }
}
const editingNode = computed(() => devices.nodes.find((n) => n.id === form.value?.id))
async function submit() {
  const f = form.value
  if (!f) return
  saving.value = true
  try {
    if (f.id) await devices.save(f.id, f.name, f.placeId ?? 0)
    else {
      const n = await devices.adopt(f.hwid, f.name, f.placeId ?? 0)
      message.success(`Adopted ${n.name}. Map its jewels next.`)
    }
    form.value = null
  } catch (e) {
    message.error(errorText(e))
  } finally {
    saving.value = false
  }
}
function placeChosen(id: number | null) {
  const f = form.value
  if (!f) return
  // Name it after its container, unless it already has a name.
  const was = places.get(f.placeId)
  if (id && (!f.name || (was && f.name === `${was.name} jewels`))) f.name = `${places.get(id)?.name} jewels`
  f.placeId = id
}

// ---- Actions ----
const mapping = ref<Node | null>(null)
async function identify(n: Node) {
  try {
    await devices.identify(n.id)
  } catch (e) {
    message.warning(errorText(e))
  }
}
async function remove(n: Node) {
  try {
    await devices.remove(n.id)
    message.success(`Removed ${n.name}`)
  } catch (e) {
    message.error(errorText(e))
  }
}
const virtualLEDs = ref(4)
const adding = ref(false)
async function addVirtual() {
  adding.value = true
  try {
    await devices.addVirtual(virtualLEDs.value)
    message.info('A virtual node is starting. It shows up under "Waiting" in a moment.')
  } catch (e) {
    message.error(errorText(e))
  } finally {
    adding.value = false
  }
}
</script>

<template>
  <div class="page narrow devices">
    <div class="row head">
      <h1 class="grow">Devices</h1>
    </div>
    <p v-if="error" class="error">{{ error }}</p>
    <p v-else-if="devices.loaded" class="muted small">
      <template v-if="devices.mqtt">
        Jewel nodes connect to this computer over MQTT on port <b>{{ port }}</b>. A new one shows up here to be adopted.
      </template>
      <template v-else>Devices are off on this hub (it was started without MQTT).</template>
    </p>

    <section v-if="devices.waiting.length" class="card waiting">
      <h2>Waiting to be adopted</h2>
      <div v-for="w in devices.waiting" :key="w.hwid" class="row item" :data-hwid="w.hwid">
        <div class="grow">
          <b>{{ w.hwid }}</b>
          <n-tag v-if="w.virtual" size="small" round :bordered="false">Virtual</n-tag>
          <div class="faint small">{{ w.leds }} jewel{{ w.leds === 1 ? '' : 's' }} · firmware {{ w.firmware }}</div>
        </div>
        <n-button type="primary" size="small" @click="adopt(w)">Adopt</n-button>
      </div>
    </section>

    <section v-for="n in devices.nodes" :key="n.id" class="card node" :data-node="n.name">
      <header class="row">
        <span class="status" :class="{ on: n.online }" :title="seen(n)" />
        <div class="grow">
          <h2>
            {{ n.name }}
            <n-tag v-if="n.virtual" size="small" round :bordered="false">Virtual</n-tag>
          </h2>
          <div class="faint small">
            {{ seen(n) }} ·
            <router-link v-if="n.placeId && places.get(n.placeId)" :to="placeHref(n.placeId)">
              on {{ places.get(n.placeId)?.name }}
            </router-link>
            <span v-else>not on a container yet</span>
            · {{ n.hwid }}
          </div>
        </div>
      </header>
      <jewel-row :jewels="devices.jewelsOf(n)" />
      <div class="row actions">
        <n-button size="small" :disabled="!n.online" @click="identify(n)">
          <template #icon><n-icon :component="Bulb" /></template>
          Identify
        </n-button>
        <n-button size="small" :disabled="!n.online || !n.placeId" @click="mapping = n">Map jewels</n-button>
        <n-button size="small" quaternary @click="edit(n)">Edit</n-button>
        <span class="grow" />
        <n-popconfirm @positive-click="remove(n)">
          <template #trigger>
            <n-button size="small" quaternary type="error">Remove</n-button>
          </template>
          {{
            n.virtual
              ? `Remove ${n.name}? It stops.`
              : `Remove ${n.name}? It forgets this hub and waits to be adopted again.`
          }}
        </n-popconfirm>
      </div>
    </section>

    <p v-if="devices.loaded && !devices.nodes.length && !devices.waiting.length" class="card empty muted">
      No devices yet. Power on a jewel node on the home network, or add a virtual one below to try it out.
    </p>

    <section v-if="devices.mqtt" class="row virtual">
      <span class="muted small">A virtual node with</span>
      <n-input-number v-model:value="virtualLEDs" size="small" :min="1" :max="64" class="leds" aria-label="Jewels" />
      <span class="muted small">jewels</span>
      <n-button size="small" :loading="adding" @click="addVirtual">
        <template #icon><n-icon :component="Plus" /></template>
        Add a virtual node
      </n-button>
    </section>

    <n-modal
      :show="!!form"
      preset="card"
      :title="form?.id ? `Edit ${editingNode?.name ?? ''}` : `Adopt ${form?.hwid ?? ''}`"
      :style="{ width: 'min(440px, 94vw)' }"
      @update:show="(v: boolean) => !v && (form = null)"
    >
      <form v-if="form" class="form" @submit.prevent="submit">
        <label class="field">
          <span>The container its jewels are on</span>
          <n-select
            :value="form.placeId"
            :options="containers"
            filterable
            clearable
            placeholder="Pick a container"
            @update:value="placeChosen"
          />
        </label>
        <label class="field">
          <span>Name</span>
          <n-input v-model:value="form.name" placeholder="e.g. Hutch jewels" :maxlength="60" />
        </label>
        <p v-if="form.id && editingNode && form.placeId !== (editingNode.placeId || null)" class="faint small">
          On another container, its jewels need mapping again.
        </p>
        <div class="row end">
          <n-button quaternary @click="form = null">Cancel</n-button>
          <n-button type="primary" attr-type="submit" :loading="saving" :disabled="!form.name.trim()">
            {{ form.id ? 'Save' : 'Adopt' }}
          </n-button>
        </div>
      </form>
    </n-modal>

    <map-jewels-dialog :node="mapping" @close="mapping = null" />
  </div>
</template>

<style scoped>
.devices {
  display: grid;
  gap: 14px;
}
.devices > p {
  margin: 0;
}
.card {
  padding: 14px 16px;
  display: grid;
  gap: 12px;
}
h2 {
  margin: 0;
  font-size: 1.05rem;
  display: flex;
  align-items: center;
  gap: 8px;
}
.item {
  gap: 10px;
}
.status {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: color-mix(in srgb, var(--text) 25%, transparent);
  flex: none;
}
.status.on {
  background: #22c55e;
  box-shadow: 0 0 6px #22c55e;
}
.node header {
  gap: 10px;
}
.actions,
.virtual {
  gap: 6px;
  flex-wrap: wrap;
}
.leds {
  width: 90px;
}
.form {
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
.end {
  justify-content: flex-end;
  gap: 8px;
}
.empty {
  margin: 0;
}
</style>
