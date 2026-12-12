# Architecture

Hearth is one Go program (the **hub**) that serves a JSON API, a live message stream and an
embedded single-page web app, with all data in one SQLite file. It runs on an always-on home
computer. Browsers, phones and ESP32 jewel nodes are its satellites; the nodes connect to an MQTT
broker built into the hub (`docs/developer/device-protocol.md`).

```
One Vue web app, by surface:
  /admin     the admin dashboard (PC or laptop, signed in):  ─┐  REST /api/v1
             house and floor plans · people · activity;       │
             items, Ask, live house, devices from M3–M4       ├─────────────►  hearth (Go)  ──► data/hearth.db
  /virtual   the virtual house: mock nodes                    │  SSE /api/v1/stream
  /          landing page; the client apps (kids, phones)    ─┘ ◄──────────
             arrive with quests in cut 2
```

**The dashboard and the clients.** All the detailed work happens on the **admin dashboard**: building
the house, containers, people, devices, and managing every sub-system. The **client apps** (cut 2)
are for everyone's own devices. They send and receive data, like getting a quest and doing it.
Adults using a client can create quests and change items, but never the house's structure.

## Layers

The Go code is in layers. Each layer only calls the one below it:

| Layer | Package | Knows about | Doesn't know about |
|---|---|---|---|
| HTTP | `internal/api` | requests, JSON, the SSE stream, status codes | SQL, business rules |
| Use cases | `internal/app` | what a person or device can do; transactions across records | HTTP |
| Logic | `internal/layout` (split trees, automatic names, templates); `internal/geom` (floor plans: which room a container stands in, turning, footprints); `internal/signals` (what every jewel shows: priorities, timeouts); `search` and `ask` arrive in M3 | pure functions over domain types | storage, HTTP |
| Devices | `internal/devices` | which jewels mark a place (pure), the MQTT messages, the embedded broker, the virtual node | HTTP, SQL |
| Records | `internal/domain` | the records and their own invariants | everything else |
| Storage | `internal/store` | SQL, migrations, the event log | HTTP, use cases |
| Live | `internal/live` | fanning messages out to subscribers | everything else |

- **A request's path.** An `api` handler decodes the request and calls one `app` method. That method
  opens a database transaction (`store.DB.Write`), loads records through the `store.Tx` repository
  methods, applies the logic packages and the domain types' `Clean()` checks, saves the results and
  logs events (`Tx.Log`). The transaction commits.
- **Live updates.** After a write commits, its events are published to the `live` broker on the
  `events` topic. The API's `/api/v1/stream` endpoint relays topics to browsers as Server-Sent
  Events:
  - `signals`: what's lit changed;
  - `nodes`: a device came, went or changed;
  - `node:<id>`: what a virtual node's jewels show.
- **Devices.** `serve` starts the MQTT broker (`-mqtt :1883`; if it can't, the hub still runs, with
  devices off). The app keeps the live device state:
  - who's online, and who's waiting to be adopted;
  - the signals in force.

  On every change it sends each connected node its new `state`, and a timer re-resolves when the next
  signal ends (`app/devices.go`).
- **Errors** travel back as `domain.ValidationError`, `domain.ConflictError`, `domain.ErrNotFound`
  or `app.ErrNoPerson`. `api.writeError` maps them to HTTP statuses and one JSON error shape.
- **The logic packages are pure.** They take domain records and return results, so they're simple to
  test with table-driven tests.

## Who's calling

Every route in `internal/api/server.go` has an access level:

| Level | Who | Used for |
|---|---|---|
| `open` | anyone who can reach the hub | reads, the live stream, signing in, (later) device reports |
| `adult` | an adult picked in a client app, or a signed-in admin | item changes, from M3 |
| `admin` | an admin signed in to the dashboard | places, layouts, floor plans, templates, people; devices from M4 |

- **The dashboard** signs in with a passphrase:
  - `persons.admin` marks admins;
  - `internal/auth` hashes passphrases with PBKDF2-SHA256;
  - a session is a random token in the `hearth_admin` cookie (HttpOnly, SameSite=Strict, Secure
    over HTTPS), stored only as its SHA-256;
  - sessions last 30 days from last use;
  - five wrong passphrases lock a person out for a minute.
- **Client apps** pick a person ("who's using this?"), remembered in that browser and sent as
  `X-Hearth-Person`. That's trust, not security, so it never unlocks `admin` routes.
- **The first admin** is made by `POST /admin/setup`. It works only while nobody can sign in, and
  only from a browser on the hub itself: a loopback address and host, with no proxy headers
  (`onHub` in `internal/api/admin.go`). `hearth admin` does the same from a terminal.
- **Every change** must also carry `X-Hearth-Client`, so another website can't make changes through
  someone's browser.
- The server listens on localhost by default. Reach it from other devices through
  `tailscale serve` (tailnet members only).

## Data

- SQLite through `modernc.org/sqlite` (pure Go, so the build is one static binary).
- **Two connection pools.** One connection does every write (`BEGIN IMMEDIATE`); a pool of read-only
  connections sees consistent snapshots (WAL mode).
- **Schema:** `internal/store/migrations/*.sql`, applied in order at start-up and recorded in
  `schema_migrations`. A change is always a new numbered file; an applied file is never edited.
- **The event log** (`events` + `event_refs`) is the household's history: who did what, about which
  records (refs such as `place:12`). It feeds the dashboard's Activity page, "last seen", and history views.
- Timestamps are UTC RFC 3339, to the second.

## Web app

`web/` is Vue 3 + TypeScript + Naive UI, built by Vite into `internal/webui/dist/app/` and embedded
with `go:embed`.

- **`src/api/`:**
  - `client.ts` is the only code that calls the REST API;
  - `live.ts` holds the page's one live-stream connection;
  - `schema.d.ts` is generated from `internal/api/openapi.yaml` (`make api-types`), and `types.ts`
    gives the generated types friendly names.
- **`src/stores/`:** Pinia stores for state shared across pages:
  - the people and who's using this;
  - the dashboard session;
  - the places.
- **`src/admin/`:** the dashboard's frame (`AdminShell.vue`), sign-in and setup, and the pages only
  the dashboard has.
- **`src/features/<area>/`:** pieces the client apps will reuse:
  - places, the layout view and the people form; `features/places/links.ts` says where place pages
    live;
  - `features/plan/`: the floor plan's drawing (`PlanSvg.vue`), the editor page, and `plan.ts`, the
    pure geometry that mirrors `internal/geom`. The editor draws the house's structure only: rooms,
    doorways and windows (which snap onto walls), objects, and the floor's and rooms' colors. A box
    (or Shift-click) selects several to move together, and a room carries its containers, spots,
    objects and openings along. Containers and spots show faded there; they're arranged on the
    House view;
  - `features/house/`: the House view (`/admin/house/:id`). It's one screen built from the chain
    from the house down to the place in the URL:
    - the "you are here" bar;
    - floor tabs;
    - the map (`MapStage.vue`), whose camera glides to the room in focus;
    - an inventory dock with a card for the room or floor and a window for each container,
      compartment or bin, older ones squeezed into tabs;
    - the places drawer (T) and quick search (Ctrl+K);
    - **arranging furniture on the map**: a new container or spot is put down right after it's
      added (its outline follows the pointer; R turns, Esc leaves it for later); tiles not on the
      map are dashed with a badge and can be dragged onto it; Arrange mode (A) drags and turns
      what's there, with undo; a box dragged out on the floor (or Shift-click) selects several to
      move, turn or take off together. Each change is one plan save, however many places it moves
      (`MapStage.vue`).

    Esc, a window's close button and the browser's Back all go up one step.
- **`src/device/`:** the virtual house. It's always dark, since LEDs read best on dark.
- **`src/app/`:** the router (with the dashboard's sign-in guard) and the theme.
