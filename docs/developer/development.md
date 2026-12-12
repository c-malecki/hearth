# Development

You need Go 1.27+, Node 26+ and Google Chrome (for the end-to-end tests). The firmware also needs
ESP-IDF v5.5; [agents.md](agents.md) covers setting up a machine, and working with Claude's agents.

| Command | What it does |
|---|---|
| `make` | Builds `./hearth` with the web app embedded |
| `make dev` | Runs the Go server on :8081 and Vite on :5173 (open :5173; it hot-reloads and proxies `/api`) |
| `make demo` | A fresh made-up household in `./demo-data`, served on :8081 (sign in as Sam, passphrase `hearth-demo`), with a virtual jewel node on the hutch |
| `make check` | gofmt, `go vet`, Go tests, `vue-tsc`, Vitest, ESLint and Prettier |
| `make e2e` | Builds, then runs Playwright in Chrome against a fresh demo on :8099 (desktop + a narrow 390px window) |
| `make api-types` | Regenerates `web/src/api/schema.d.ts` after changing `internal/api/openapi.yaml` |
| `make fmt` | Formats Go and web code |
| `make firmware` | Builds the jewel node firmware with ESP-IDF v5.5 (`firmware/jewel-node`). It never flashes; see [agents.md](agents.md) for installing ESP-IDF and flashing. |

## Conventions

- **Test only on demo or scratch data.** `make dev` uses `./data`; `make demo` and the e2e tests use
  their own folders.
- **Every API route is in `openapi.yaml`.** `TestEveryRouteIsDocumented` fails otherwise.
- **Schema changes are new migration files**, never edits to applied ones.
- **Logic goes in pure packages** with table-driven tests. The `app` layer wires them to the store.
- **Every route has an access level** (`open`, `adult`, `admin` in `internal/api/server.go`). Anything
  structural (places, layouts, people, devices) is `admin`. Item changes will be `adult`, so the
  client apps can make them.
- **Every write logs an event** (`Tx.Log`) with refs to what it touched, so the dashboard's live Activity
  and history stay complete.

## Trying it

Run `make demo`, then open `http://127.0.0.1:8081/admin`: the dashboard. Sign in as Sam with the
passphrase `hearth-demo`.
- **Show me:** open the Hutch, then the Left door, and click **Show me**. The demo's virtual
  "Hutch jewels" node lights its jewel on the left door. You can see it on the hutch's front and
  on the Devices page.
- **A new node:** on Devices, **Add a virtual node**, adopt it onto a container, and **Map jewels**.

## Devices and MQTT

- The hub's MQTT broker listens on `:1883` (`-mqtt`). Jewel nodes on the home network connect
  there; the protocol is in `device-protocol.md`.
- Only one hub can have the port: a second one (`make demo` while `make serve` runs) logs "devices
  are off" and runs without them. Give it another port with `-mqtt :1884`, or turn devices off with
  `-mqtt ""`.
- The e2e tests use `127.0.0.1:18899`.

## Admins and the first sign-in

- **A new data folder** has no admin. Opening `/admin` **in a browser on the hub itself** offers
  "Set up Hearth": your name, color and passphrase. From any other computer the dashboard says to
  set it up on the hub, so nobody else on the network can claim it first.
- **A forgotten passphrase, or a hub without a browser:** run
  `./hearth admin -data DIR -person NAME` on the hub. It asks for the passphrase twice, hidden, or
  reads one line from a pipe. That person becomes an admin (added as an adult if they're new), and
  their other sessions end.
- **From the laptop:** reach the hub through `tailscale serve` and sign in. Over HTTPS the session
  cookie is `Secure`.
