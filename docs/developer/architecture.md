# Architecture

Hearth is one Go program (the **hub**) that serves a JSON API, a live message stream and an
embedded single-page web app, with all data in one SQLite file. It runs on an always-on home
computer. Browsers, phones and (from cut 4) ESP32 nodes are its satellites.

```
One Vue PWA, three surfaces (open them side by side):
  /          the app: places · floor plan · items · Ask      ─┐  REST /api/v1
  /console   the master console: live house · lab · events    ├─────────────►  hearth (Go)  ──► data/hearth.db
  /virtual   the virtual house: mock nodes                   ─┘  SSE /api/v1/stream            data/photos/
                                                                 ◄──────────
```

## Layers

The Go code is in layers. Each layer only calls the one below it:

| Layer | Package | Knows about | Doesn't know about |
|---|---|---|---|
| HTTP | `internal/api` | requests, JSON, the SSE stream, status codes | SQL, business rules |
| Use cases | `internal/app` | what a person or device can do; transactions across records | HTTP |
| Logic | `internal/layout` (split trees, automatic names, templates); `geom`, `search`, `ask`, `signals` arrive in M3–M5 | pure functions over domain types | storage, HTTP |
| Records | `internal/domain` | the records and their own invariants | everything else |
| Storage | `internal/store` | SQL, migrations, the event log | HTTP, use cases |
| Live | `internal/live` | fanning messages out to subscribers | everything else |

- **A request's path.** An `api` handler decodes the request and calls one `app` method. That method
  opens a database transaction (`store.DB.Write`), loads records through the `store.Tx` repository
  methods, applies the logic packages and the domain types' `Clean()` checks, saves the results and
  logs events (`Tx.Log`). The transaction commits.
- **Live updates.** After a write commits, its events are published to the `live` broker on the
  `events` topic. The API's `/api/v1/stream` endpoint relays topics to browsers as Server-Sent
  Events. Device commands use `node:<id>` topics (M4); the same messages go over MQTT to real nodes
  in cut 4.
- **Errors** travel back as `domain.ValidationError`, `domain.ConflictError`, `domain.ErrNotFound`
  or `app.ErrNoPerson`. `api.writeError` maps them to HTTP statuses and one JSON error shape.
- **The logic packages are pure.** They take domain records and return results, so they're simple to
  test with table-driven tests.

## Who's calling

Cut 1 has no passwords. Each browser picks a person ("who's using this?"), remembered in that
browser, and sends their id as `X-Hearth-Person`. Every change must also carry `X-Hearth-Client`, so
another website can't make changes through someone's browser. The server listens on localhost by
default; reach it from phones through `tailscale serve` (tailnet members only). Sign-in comes with
the quest cut.

## Data

- SQLite through `modernc.org/sqlite` (pure Go, so the build is one static binary).
- **Two connection pools.** One connection does every write (`BEGIN IMMEDIATE`); a pool of read-only
  connections sees consistent snapshots (WAL mode).
- **Schema:** `internal/store/migrations/*.sql`, applied in order at start-up and recorded in
  `schema_migrations`. A change is always a new numbered file; an applied file is never edited.
- **The event log** (`events` + `event_refs`) is the household's history: who did what, about which
  records (refs such as `place:12`). It feeds the console's stream, "last seen", and history views.
- Timestamps are UTC RFC 3339, to the second.

## Web app

`web/` is Vue 3 + TypeScript + Naive UI, built by Vite into `internal/webui/dist/app/` and embedded
with `go:embed`.

- **`src/api/`:**
  - `client.ts` is the only code that calls the REST API;
  - `live.ts` holds the page's one live-stream connection;
  - `schema.d.ts` is generated from `internal/api/openapi.yaml` (`make api-types`), and `types.ts`
    gives the generated types friendly names.
- **`src/stores/`:** Pinia stores for state shared across pages (the people and who's picked).
- **`src/features/<area>/`:** the pages and the components only they use.
- **`src/app/`:** the router, the theme and the app's frame. The console and the virtual house have
  their own frames, and both are always dark.
