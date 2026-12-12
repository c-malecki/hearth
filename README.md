# Hearth

A household system you run yourself. It knows **where things are**, and it uses the house itself
(LED "jewels" on cabinets, buzzers, speakers) to show you. Later cuts add quests for the kids, the
kitchen, real ESP32 hardware and AI. "Hearth" is a working name.

Hearth has two kinds of app:
- **the admin dashboard**, on the PC or a laptop, where the house, containers, people and devices
  are built and managed;
- **client apps** on everyone's own devices: one for the kids, an accessible one for phones. They
  arrive with quests in cut 2.

**Cut 1 (in progress) is the inventory system in the dashboard, with every piece of hardware mocked
in the browser:**
- the house, its floors, and a floor plan of each floor: rooms and the containers standing in them,
  seen from above;
- containers built from their real fronts (drawers, doors, shelves);
- items;
- an Ask bar ("where is the cat food?") that answers aloud and lights the right cabinet in the
  virtual house;
- live controls with flash-and-beep, and a device lab.

| Milestone | State |
|---|---|
| M1 · Skeleton: hub, people, live stream, the three surfaces | ✅ done |
| M2 · Places + container editor | ✅ done |
| M2.5 · Admin dashboard and roles | ✅ done |
| M5 · Floor plans (moved ahead) | ✅ done: check-in |
| M4 · Jewels: Show me, Devices, virtual node, MQTT (lights only) | ✅ hub side done; firmware next |
| M3 · Items + Ask | items done; Ask next |
| M6 · Finish the cut | |

## Quick start

You need Go 1.27+ and Node 26+.

```sh
make            # builds ./hearth (the web app is embedded)
./hearth        # serves http://127.0.0.1:8081, data in ./data
make demo       # or: a made-up household in ./demo-data (sign in as Sam: hearth-demo)
```

- **The dashboard:** open `http://127.0.0.1:8081/admin` on the computer Hearth runs on. The first
  time, it asks you to set up Hearth: your name, color and a passphrase. Later, sign in from there
  or from a laptop over the tailnet.
- **Forgot the passphrase?** Run `./hearth admin -person YOUR-NAME` on that computer.
- **The virtual house:** open `/virtual` beside the dashboard.

## Documentation

- Design:
  - [Design draft](docs/design/design.md): what Hearth is, decisions, the build order;
  - [Brainstorm](docs/design/brainstorm.md): the full idea catalog it came from;
  - [Family feedback kit](docs/design/family-feedback.md): finding out what everyone wants.
- Developers:
  - [Architecture](docs/developer/architecture.md);
  - [Development](docs/developer/development.md);
  - [Data model](docs/developer/data-model.md);
  - [Device protocol](docs/developer/device-protocol.md);
  - [Working with Claude's agents](docs/developer/agents.md): the setup, and a new machine (ESP-IDF).
