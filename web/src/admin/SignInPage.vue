<script setup lang="ts">
// Signing in to the admin dashboard: pick an admin, type the passphrase. A brand-new household
// sets up its first admin here instead, but only in a browser on the computer Hearth runs on, so
// nobody else on the network can claim it first.
import { NButton, NInput, NSpin } from 'naive-ui'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { errorText } from '@/api/client'
import PersonDot from '@/components/PersonDot.vue'
import { personColors, usePeople } from '@/stores/people'
import { useSession } from '@/stores/session'

const session = useSession()
const people = usePeople()
const route = useRoute()
const router = useRouter()

const loading = ref(true)
const busy = ref(false)
const error = ref<string | null>(null)
const who = ref<number | null>(null)
const pass = ref('')
const setupForm = reactive({ name: '', color: personColors[0]!, pass: '', again: '' })

const setupNeeded = computed(() => session.status?.setupNeeded ?? false)
const onHub = computed(() => session.status?.onHub ?? false)
const setupProblem = computed(() =>
  !setupForm.name.trim()
    ? 'Enter your name.'
    : setupForm.pass.length < 8
      ? 'The passphrase needs at least 8 characters.'
      : setupForm.pass !== setupForm.again
        ? "The two passphrases don't match yet."
        : null,
)

onMounted(async () => {
  try {
    await Promise.all([session.loadStatus(), people.load()])
    if (people.admins.length === 1) who.value = people.admins[0]!.id!
  } catch (e) {
    error.value = errorText(e)
  } finally {
    loading.value = false
  }
})

function next() {
  const n = route.query.next
  router.replace(typeof n === 'string' && n.startsWith('/admin') ? n : '/admin')
}

async function signIn() {
  if (!who.value || !pass.value) return
  busy.value = true
  error.value = null
  try {
    await session.signIn(who.value, pass.value)
    next()
  } catch (e) {
    error.value = errorText(e)
    pass.value = ''
  } finally {
    busy.value = false
  }
}

async function setup() {
  if (setupProblem.value) return
  busy.value = true
  error.value = null
  try {
    await session.setup(setupForm.name.trim(), setupForm.color, setupForm.pass)
    next()
  } catch (e) {
    error.value = errorText(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="signin">
    <div class="card box">
      <div class="brand">
        <img src="/icon.svg" alt="" width="34" height="34" />
        <div>
          <h1>Hearth</h1>
          <p class="faint small">The admin dashboard</p>
        </div>
      </div>

      <n-spin v-if="loading" />

      <!-- A new household, on the hub itself: make the first admin. -->
      <form v-else-if="setupNeeded && onHub" class="form" @submit.prevent="setup">
        <h2>Set up Hearth</h2>
        <p class="muted small">
          You'll be the first admin: the one who builds the house here and adds everyone else. Others use the client
          apps.
        </p>
        <label class="field">
          <span>Your name</span>
          <n-input v-model:value="setupForm.name" placeholder="e.g. Sam" :maxlength="40" autofocus />
        </label>
        <div class="field">
          <span>Your color</span>
          <div class="swatches" role="radiogroup" aria-label="Your color">
            <button
              v-for="c in personColors"
              :key="c"
              type="button"
              role="radio"
              :aria-checked="setupForm.color === c"
              :aria-label="c"
              :class="{ on: setupForm.color === c }"
              :style="{ background: c }"
              @click="setupForm.color = c"
            />
          </div>
        </div>
        <label class="field">
          <span>Passphrase</span>
          <n-input
            v-model:value="setupForm.pass"
            type="password"
            show-password-on="click"
            placeholder="A few words you'll remember"
            :input-props="{ autocomplete: 'new-password' }"
          />
        </label>
        <label class="field">
          <span>Passphrase again</span>
          <n-input
            v-model:value="setupForm.again"
            type="password"
            placeholder="The same again"
            :input-props="{ autocomplete: 'new-password' }"
          />
        </label>
        <p v-if="error" class="error small">{{ error }}</p>
        <p v-else-if="setupForm.pass && setupProblem" class="faint small">{{ setupProblem }}</p>
        <n-button type="primary" attr-type="submit" block :loading="busy" :disabled="!!setupProblem">
          Set up and sign in
        </n-button>
      </form>

      <!-- A new household, from another computer: it has to start on the hub. -->
      <div v-else-if="setupNeeded" class="form">
        <h2>Not set up yet</h2>
        <p class="muted">
          Set Hearth up from the computer it runs on: open <code>http://127.0.0.1:8080/admin</code> in a browser there.
          Or, in a terminal on it, run <code>hearth admin -person YOUR-NAME</code>.
        </p>
        <p class="faint small">That way nobody else on the network can make themselves the admin first.</p>
      </div>

      <!-- Signing in. -->
      <form v-else class="form" @submit.prevent="signIn">
        <h2>Sign in</h2>
        <div v-if="people.admins.length > 1" class="admins" role="radiogroup" aria-label="Who's signing in">
          <button
            v-for="p in people.admins"
            :key="p.id!"
            type="button"
            role="radio"
            class="admin"
            :aria-checked="who === p.id"
            :class="{ on: who === p.id }"
            @click="who = p.id"
          >
            <person-dot :name="p.name" :color="p.color" :size="36" />
            <span>{{ p.name }}</span>
          </button>
        </div>
        <div v-else-if="people.admins.length === 1" class="row">
          <person-dot :name="people.admins[0]!.name" :color="people.admins[0]!.color" :size="36" />
          <b>{{ people.admins[0]!.name }}</b>
        </div>
        <label class="field">
          <span>Passphrase</span>
          <n-input
            v-model:value="pass"
            type="password"
            show-password-on="click"
            placeholder=""
            :input-props="{ autocomplete: 'current-password' }"
            :autofocus="people.admins.length === 1"
          />
        </label>
        <p v-if="error" class="error small" role="alert">{{ error }}</p>
        <n-button type="primary" attr-type="submit" block :loading="busy" :disabled="!who || !pass">Sign in</n-button>
        <p class="faint small">
          Forgot it? On the computer Hearth runs on, run <code>hearth admin -person YOUR-NAME</code> to set a new one.
        </p>
      </form>
    </div>
    <p class="faint small foot"><a href="/">Hearth home</a> · <a href="/virtual">The virtual house</a></p>
  </div>
</template>

<style scoped>
.signin {
  min-height: 100vh;
  display: grid;
  place-content: center;
  justify-items: center;
  gap: 14px;
  padding: 24px 16px;
}
.box {
  width: min(420px, calc(100vw - 32px));
  padding: 24px;
  display: grid;
  gap: 18px;
}
.brand {
  display: flex;
  align-items: center;
  gap: 12px;
}
.brand h1 {
  margin: 0;
  font-size: 1.4rem;
}
.brand p {
  margin: 0;
}
.form {
  display: grid;
  gap: 14px;
}
.form h2 {
  margin: 0;
  font-size: 1.1rem;
}
.form p {
  margin: 0;
}
.field {
  display: grid;
  gap: 6px;
}
.field > span {
  font-size: 0.85rem;
  color: var(--muted);
}
.swatches {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.swatches button {
  width: 30px;
  height: 30px;
  border-radius: 50%;
  border: 3px solid transparent;
  cursor: pointer;
}
.swatches button.on {
  border-color: var(--text);
}
.admins {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(100px, 1fr));
  gap: 8px;
}
.admin {
  display: grid;
  justify-items: center;
  gap: 6px;
  padding: 10px 6px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--bg);
  color: var(--text);
  font: inherit;
  cursor: pointer;
}
.admin.on {
  border-color: var(--accent);
  background: var(--accent-soft);
}
code {
  white-space: nowrap;
  font-size: 0.85em;
  background: var(--bg);
  padding: 1px 4px;
  border-radius: 4px;
}
</style>
