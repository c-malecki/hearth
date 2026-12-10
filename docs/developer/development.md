# Development

You need Go 1.27+, Node 26+ and Google Chrome (for the end-to-end tests).

| Command | What it does |
|---|---|
| `make` | Builds `./hearth` with the web app embedded |
| `make dev` | Runs the Go server on :8080 and Vite on :5173 (open :5173; it hot-reloads and proxies `/api`) |
| `make demo` | A fresh made-up household in `./demo-data`, served on :8080 |
| `make check` | gofmt, `go vet`, Go tests, `vue-tsc`, Vitest, ESLint and Prettier |
| `make e2e` | Builds, then runs Playwright in Chrome against a fresh demo on :8099 (desktop + 390px phone) |
| `make api-types` | Regenerates `web/src/api/schema.d.ts` after changing `internal/api/openapi.yaml` |
| `make fmt` | Formats Go and web code |

## Conventions

- **Test only on demo or scratch data.** `make dev` uses `./data`; `make demo` and the e2e tests use
  their own folders.
- **Every API route is in `openapi.yaml`.** `TestEveryRouteIsDocumented` fails otherwise.
- **Schema changes are new migration files**, never edits to applied ones.
- **Logic goes in pure packages** with table-driven tests. The `app` layer wires them to the store.
- **Every write logs an event** (`Tx.Log`) with refs to what it touched, so the console's live stream
  and history stay complete.

## Trying the three surfaces together

Run `make demo`, then open these side by side:
- `http://127.0.0.1:8080/`: the app (pick a person);
- `/console`: the master console;
- `/virtual`: the virtual house (click **Start sound** once).

A phone on the same tailnet can open the app through `tailscale serve`.
