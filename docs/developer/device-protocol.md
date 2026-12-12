# Device protocol

How jewel nodes talk to the hub. A **jewel node** is an ESP32 (a Seeed XIAO ESP32-C6) driving a
chain of WS2812B LED "jewels" on one container: one jewel per drawer or door, through one channel
of a 74AHCT125 so the 3.3 V data line reaches the 5 V jewels cleanly. For now nodes only show
light: no sensors, buttons or sound.

The hub embeds an MQTT broker (`mochi-mqtt`), so there's nothing else to install. It listens on
`-mqtt` (default `:1883`) on the home network. A node needs the hub computer's address and port, and
its own Wi-Fi settings.

## Ids

Every node has a **hardware id** (`hwid`): its board's own id, `c6-` plus its MAC address in lowercase
hex (`c6-a1b2c3d4e5f6`). It's at most 40 letters, digits, `-` or `_`, and it is the node's MQTT
**client id** and, once adopted, its **username**.

## Pairing

1. A new node connects **without a username or password**. It may only publish its hello and
   subscribe to its pairing topic:
   - publishes `hearth/hello/<hwid>` every few seconds: `{"fw": "0.1.0", "leds": 4}`;
   - subscribes to `hearth/pair/<hwid>`.
2. It shows on the dashboard's Devices page under **Waiting to be adopted**. An admin adopts it:
   names it and says which container it's on.
3. The hub publishes on `hearth/pair/<hwid>`: `{"type": "token", "token": "…"}`. The node saves the
   token (in flash/NVS), disconnects, and from then on signs in with it.

Adopting again (after a node was reset) gives it a new token and keeps its jewels' mapping.

## Signed in

The node connects with **username** `<hwid>` and **password** the token. It may only:
- publish `hearth/node/<hwid>/hello` (the same hello), once on every connect; a new LED count or
  firmware version updates the hub's record;
- subscribe to `hearth/node/<hwid>/cmd`.

A wrong token is refused (the node should go back to pairing after a few refusals). The hub marks a
node online while its connection is open; nothing else is needed for that.

## Commands (hub → node, `hearth/node/<hwid>/cmd`, QoS 1)

**`state`** is everything the node shows. Any jewel not listed is **off**.

```json
{"type": "state", "leds": [
  {"led": 2, "pattern": "breathe", "color": "#2563eb", "ms": 30000}
]}
```

- `led` counts from 0, along the chain.
- `pattern`:
  - `off`;
  - `glow`: steady and dim;
  - `breathe`: slowly brighter and dimmer, a cycle of about 2.4 s (Show me);
  - `flash`: on and off about twice a second.
- `color` is `#rrggbb`. Keep jewels gentle: they're indicators, not lamps. The node caps brightness.
- `ms` is how long the jewel stays lit **from when the node gets the message**. Nodes need no clock,
  and a node that loses the hub turns its jewels off by itself.

The hub sends a `state` whenever what a node shows changes, and again every time the node connects.

**`identify`**: blink every jewel white for about 3 seconds, then go back to the last `state`.

```json
{"type": "identify"}
```

**`map-step`**: light only jewel `led`, steady white, while an admin maps jewels to drawers on the
Devices page. It lasts until the next command. The hub sends a `state` when mapping ends.

```json
{"type": "map-step", "led": 1}
```

**`forget`**: the node was removed from the hub. It erases its token and goes back to pairing.

```json
{"type": "forget"}
```

## What the hub does with it

- **Mapping:** each jewel marks a place (`segments`: a compartment of the node's container, or the
  container itself).
- **Show me** on a place lights the jewels that mark it (`devices.LEDsFor`):
  1. the place's own;
  2. otherwise all of those on places inside it (a whole container);
  3. otherwise the nearest place around it that has one (a shelf behind the left door lights the
     door's jewel).
- **Which signal wins:** `internal/signals` decides when two signals want one jewel. The stronger
  one wins, then the newer; every signal times out.
- **The virtual node** (`devices.Virtual`) is an MQTT client in the hub that follows this protocol
  exactly. It's for trying everything out, and for the tests, without hardware.
