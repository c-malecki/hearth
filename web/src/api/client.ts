// The one place the web app talks to the server. Every call goes through `request`, which sends
// the X-Hearth-Client header the server requires on changes (see internal/api/middleware.go) and the
// person picked on this device (X-Hearth-Person, for client apps), decodes JSON and turns error
// responses into ApiError. The dashboard's session is a cookie the browser sends by itself.

/** An error answer from the API: `{"error": {"code", "message", "field"?}}`. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
    readonly field?: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

/** Who is using this device: set by the people store, sent with every request. */
let personId: number | null = null
export function setPerson(id: number | null) {
  personId = id
}

/** Called when the server says the picked person isn't valid, so the app can ask again. */
let onWho: (() => void) | null = null
export function whenWhoNeeded(fn: () => void) {
  onWho = fn
}

/** Called when the server says the dashboard needs signing in to (the session ran out). */
let onSignIn: (() => void) | null = null
export function whenSignInNeeded(fn: () => void) {
  onSignIn = fn
}

type Query = Record<string, string | number | boolean | null | undefined>

function url(path: string, query?: Query): string {
  const u = '/api/v1' + path
  if (!query) return u
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(query)) if (v !== undefined && v !== null && v !== '') q.set(k, String(v))
  const s = q.toString()
  return s ? `${u}?${s}` : u
}

export async function request<T>(method: string, path: string, body?: unknown, query?: Query): Promise<T> {
  const headers: Record<string, string> = { 'X-Hearth-Client': 'web' }
  if (personId) headers['X-Hearth-Person'] = String(personId)
  const init: RequestInit = { method, headers, credentials: 'same-origin' }
  if (body instanceof FormData) {
    init.body = body
  } else if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    init.body = JSON.stringify(body)
  }
  let res: Response
  try {
    res = await fetch(url(path, query), init)
  } catch {
    throw new ApiError(0, 'offline', "Can't reach the Hearth hub. Check your connection and try again.")
  }
  if (res.status === 204) return undefined as T
  const data = await res.json().catch(() => null)
  if (!res.ok) {
    const e = data?.error ?? {}
    const err = new ApiError(res.status, e.code ?? 'unknown', e.message ?? `The hub answered ${res.status}.`, e.field)
    if (err.code === 'who') onWho?.()
    if (err.code === 'signin' && path !== '/admin/session') onSignIn?.()
    throw err
  }
  return data as T
}

export const api = {
  get: <T>(path: string, query?: Query) => request<T>('GET', path, undefined, query),
  post: <T>(path: string, body?: unknown, query?: Query) => request<T>('POST', path, body ?? {}, query),
  put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body ?? {}),
  del: (path: string, query?: Query) => request<void>('DELETE', path, undefined, query),
}

/** The message shown for any error, API or not. */
export function errorText(e: unknown): string {
  return e instanceof Error ? e.message : String(e)
}
