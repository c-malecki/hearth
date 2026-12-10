// The live stream (GET /api/v1/stream, Server-Sent Events): one connection per page, carrying every
// topic some part of the page listens to. Subscribing to a new topic reconnects with the larger set;
// a dropped connection reconnects by itself (EventSource does that), and after a reconnect or an
// `event: resync` each listener's `resync` runs so it can reload what it shows.
import { ref } from 'vue'
import type { LiveMessage } from './types'

type Listener = { topic: string; fn: (m: LiveMessage) => void; resync?: () => void }

const listeners = new Set<Listener>()
let source: EventSource | null = null
let openTopics = ''
let reopenTimer: ReturnType<typeof setTimeout> | null = null

/** Whether the stream is connected right now (the console shows it). */
export const liveConnected = ref(false)

function topics(): string[] {
  return [...new Set([...listeners].map((l) => l.topic))].sort()
}

function resyncAll() {
  for (const l of listeners) l.resync?.()
}

function reopen() {
  reopenTimer = null
  const want = topics()
  if (want.join(' ') === openTopics && source) return
  source?.close()
  source = null
  liveConnected.value = false
  openTopics = want.join(' ')
  if (!want.length) return
  const q = new URLSearchParams()
  for (const t of want) q.append('topic', t)
  const es = new EventSource('/api/v1/stream?' + q.toString())
  source = es
  let first = true
  es.addEventListener('ready', () => {
    liveConnected.value = true
    // After a reconnect, anything published while we were away was missed.
    if (!first) resyncAll()
    first = false
  })
  es.addEventListener('resync', resyncAll)
  es.onmessage = (e) => {
    let m: LiveMessage
    try {
      m = JSON.parse(e.data)
    } catch {
      return
    }
    for (const l of listeners) if (l.topic === m.topic) l.fn(m)
  }
  es.onerror = () => {
    liveConnected.value = false
  }
}

function scheduleReopen() {
  if (reopenTimer) return
  reopenTimer = setTimeout(reopen, 0)
}

/**
 * Listen to one topic ("events", "signals", "node:3"). Returns a function that stops listening.
 * `resync` runs when messages may have been missed.
 */
export function listen(topic: string, fn: (m: LiveMessage) => void, resync?: () => void): () => void {
  const l: Listener = { topic, fn, resync }
  listeners.add(l)
  if (!openTopics.split(' ').includes(topic)) scheduleReopen()
  return () => {
    listeners.delete(l)
    if (!topics().includes(topic)) scheduleReopen()
  }
}
