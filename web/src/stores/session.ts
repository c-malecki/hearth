// The admin dashboard's session: who's signed in on this browser (the server keeps the session; the
// browser holds its cookie). The router asks `check()` before any dashboard page.
import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api, ApiError } from '@/api/client'
import type { Person, Status } from '@/api/types'
import { usePeople } from './people'

type Session = { person: Person }

export const useSession = defineStore('session', () => {
  const admin = ref<Person | null>(null)
  const checked = ref(false)
  const status = ref<Status | null>(null)
  const people = usePeople()

  function set(p: Person | null) {
    admin.value = p
    checked.value = true
    people.signedIn(p?.id ?? null)
  }

  /** Who's signed in (asks the server once, until signing in or out). */
  async function check(): Promise<Person | null> {
    if (checked.value) return admin.value
    try {
      set((await api.get<Session>('/admin/session')).person)
    } catch (e) {
      if (!(e instanceof ApiError && e.code === 'signin')) throw e
      set(null)
    }
    return admin.value
  }

  /** Whether setup is needed, and whether this browser is on the hub itself. */
  async function loadStatus() {
    status.value = await api.get<Status>('/status')
    return status.value
  }

  async function signIn(personId: number, passphrase: string) {
    set((await api.post<Session>('/admin/session', { personId, passphrase })).person)
    await people.load()
  }

  async function setup(name: string, color: string, passphrase: string) {
    set((await api.post<Session>('/admin/setup', { name, color, passphrase })).person)
    await people.load()
  }

  async function signOut() {
    await api.del('/admin/session')
    set(null)
  }

  /** Forget the session after the server said it ran out (the router then asks to sign in). */
  function expired() {
    set(null)
  }

  async function setPassphrase(personId: number, passphrase: string) {
    await api.put(`/people/${personId}/passphrase`, { passphrase })
    await people.load()
  }

  return { admin, checked, status, check, loadStatus, signIn, setup, signOut, expired, setPassphrase }
})
