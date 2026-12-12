# Hearth: notes for Claude

Hearth is a household system: an inventory of the house, a floor plan, and LED "jewels" that light
up a drawer or door. One Go binary (the hub) serves a Vue web app and runs an MQTT broker for the
jewel nodes (ESP32-C6 boards).

- **The hub:** Go + SQLite (modernc) in `cmd/` and `internal/`; Vue 3 + TypeScript + Naive UI in
  `web/`.
- **The firmware:** ESP-IDF v5.5, C, in `firmware/jewel-node/` (created by the first firmware task).
- **Docs:** `docs/developer/` has the architecture, the data model, development, the device protocol
  and the agent setup (`agents.md`).

## Commands

| Command | Does |
|---|---|
| `make check` | gofmt, vet, Go tests, vue-tsc, Vitest, eslint. Run before saying something works. |
| `make e2e` | Playwright against a fresh demo on :8099 (its own temp data) |
| `make demo` | wipes and seeds `./demo-data`, serves on :8081 |
| `make firmware` | `idf.py build` for the jewel node. It never flashes. |
| `make api-types` | regenerates the web types after `internal/api/openapi.yaml` changes |

## Standing rules

- **Never commit or push.** The user handles git.
- **Test only on demo or scratch data**, never `./data`: that's the user's real house.
- **Keep the user's personal details private:** none in code, docs, commits or requests to outside
  services.
- **The budget is out of scope.** No budget links anywhere.
- **Jewels are LEDs only:** a XIAO ESP32-C6, a 74AHCT125 (one channel), 4× WS2812B, a 5 V supply.
  No sensors, buttons or sound until the user asks.
- **Never flash, monitor or erase a board.** Agents build; the user runs `idf.py flash monitor`.

## How we work (the user's principles)

1. **Smallest real thing first, then let real use decide.** Propose the minimal version; mention
   extras in one line at most. Working and usable beats complete.
2. **One clear place for each thing.** One way to do a task, one place for a rule. Simple, but it
   should look finished: the minimal art and palette do the work.
3. **Understand why, and work from what's there.** Explain the reason behind a choice, reuse
   existing code and parts, and say plainly when something is uncertain.

## Agents (3 in total)

- **Main (the orchestrator):** talks with the user, plans, writes the hub, briefs the subagents,
  checks their reports, and tells the user the result and what to do on the hardware.
- **`firmware`** (`.claude/agents/firmware.md`): ESP-IDF code in `firmware/jewel-node/`, to
  `docs/developer/device-protocol.md`.
- **`checker`** (`.claude/agents/checker.md`): verifies a finished change and reports. It never
  edits.

Delegate only when the job is separate and big enough: a subagent starts with no memory of the
conversation, so its brief must carry the goal, the spec section and what "done" means. Small tasks
stay with the main agent. The other agent types are denied in `.claude/settings.json`.
