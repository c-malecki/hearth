# Hearth

A household system you run yourself. It knows **where things are**, and it uses the house itself
(LED "jewels" on cabinets, buzzers, speakers) to show you. Later cuts add quests for the kids, the
kitchen, real ESP32 hardware and AI. "Hearth" is a working name.

**Cut 1 (in progress) is the inventory system on its own, with every piece of hardware mocked in the
browser:**
- the floor plan;
- containers built from their real fronts (drawers, doors, shelves);
- items;
- an Ask bar ("where is the cat food?") that answers aloud and lights the right cabinet in the
  virtual house;
- a master console with flash-and-beep and a device lab.

| Milestone | State |
|---|---|
| M1 · Skeleton: hub, people, live stream, the three surfaces | ✅ done |
| M2 · Places + container editor | ✅ done: check-in |
| M3 · Items + Ask | next |
| M4 · Virtual hardware + console | |
| M5 · Floor plan drawing | |
| M6 · Finish the cut | |

## Quick start

You need Go 1.27+ and Node 26+.

```sh
make            # builds ./hearth (the web app is embedded)
./hearth        # serves http://127.0.0.1:8080, data in ./data
make demo       # or: a made-up household in ./demo-data
```

Then open three tabs side by side:
- `/` is the app;
- `/console` is the master console;
- `/virtual` is the virtual house.

## Documentation

- Design:
  - [Design draft](docs/design/design.md): what Hearth is, decisions, the build order;
  - [Brainstorm](docs/design/brainstorm.md): the full idea catalog it came from;
  - [Family feedback kit](docs/design/family-feedback.md): finding out what everyone wants.
- Developers:
  - [Architecture](docs/developer/architecture.md);
  - [Development](docs/developer/development.md);
  - [Data model](docs/developer/data-model.md).
