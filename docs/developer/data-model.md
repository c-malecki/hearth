# Data model

All data is in one SQLite file (`data/hearth.db`). The schema is in
`internal/store/migrations/`. Timestamps are UTC RFC 3339, to the second.

## People

`persons` has:
- name (unique, ignoring case);
- role (`adult` or `kid`, which picks the interface);
- color (`#rrggbb`), which marks everything meant for that person, including the LED jewel that a
  "Show me" lights;
- `admin` (adults only): signs in to the dashboard and changes the house's structure;
- `pass_hash`: the admin's passphrase as `pbkdf2-sha256$<iterations>$<salt>$<hash>` (never sent
  out; the API shows `hasPassphrase` instead).

Rules:
- the last admin can't be removed or stop being an admin;
- someone who stops being an admin loses their passphrase and sessions.

`sessions` holds the signed-in dashboards:
- the SHA-256 of the cookie's token (the token itself isn't stored);
- the person;
- when it was created and last used;
- when it expires (30 days after its last use).

Changing a passphrase ends that person's other sessions.

## The event log

`events`: when, who (`person_id`, NULL for the system or a device), a type (`place.added`,
`place.layout`, `person.saved`, `admin.signin`, …), a one-line summary and optional JSON data.
Passphrases and tokens are never in events.

`event_refs`: what each event was about, as refs (`place:12`, `person:3`). `GET /events?ref=place:12`
is a place's history.

Every write logs at least one event (`Tx.Log`). After the write commits, the events go out on the
live stream's `events` topic.

## Places

One table, `places`, holds the whole house as a tree (`parent_id`):

| Kind | May sit in | Example |
|---|---|---|
| `building` | nothing (the top) | House |
| `level` | a building (a floor), or nothing (an area) | Main floor, Upstairs; Garage, Yard |
| `room` | a level | Kitchen |
| `spot` | a room or a level | Cat bowl (a point on the floor plan) |
| `container` | a room or a level (furniture stands on the floor) | Hutch, Fridge, the car |
| `compartment` | a container or a compartment | Left drawer; a shelf inside the left door |

A container or spot sits right on a level when it's on the floor plan but in no room, like the car
in a garage with no rooms drawn.

**The depth stops at the furniture.**
- No container goes inside another container or a compartment. A box in a drawer is an item
  ("Box of hair ties").
- A compartment may have one interior level (the hutch's Left door opens onto shelves). A
  compartment inside a compartment can't be divided again (`app.SaveLayout`).

Compartments are never added directly. They come from **layouts**.

### Layouts (split trees)

A container's `layout` column holds a JSON split tree (`domain.Cell`). A compartment's layout is its
interior, like a door opening onto shelves.

```json
{ "split": "rows", "sizes": [1, 2.5], "children": [
    { "split": "cols", "sizes": [1, 1], "children": [
        { "key": "a1", "type": "drawer", "placeId": 12 },
        { "key": "b2", "type": "drawer", "placeId": 13 } ] },
    { "split": "cols", "sizes": [1, 1], "children": [
        { "key": "c3", "type": "door", "placeId": 14 },
        { "key": "d4", "type": "door", "placeId": 15, "name": "Treats" } ] } ] }
```

- A **split** has `rows` (stacked top to bottom) or `cols` (side by side), with relative `sizes`.
- A **leaf** has a `type`: drawer, door, shelf, bin, cubby, hook, open (open space) or gap (not
  storage: a counter, a sink).
- Every leaf except a gap has a compartment (`placeId`).
- A leaf's `name` is only set when someone named it. Otherwise the compartment gets an **automatic
  name** from its position among unnamed leaves of the same type (`layout.AutoNames`):
  - "Drawer" when it's the only one;
  - "Left door" and "Right door";
  - "Top shelf", "Middle shelf", "Bottom shelf";
  - "Shelf 3" for the middle shelves when there are more than three;
  - "Top-left bin";
  - plain numbers when positions can't tell the leaves apart.

  A leaf that spans every column (a full-width drawer under two small ones) gets no left/right word.

**Saving a layout** (`app.applyLayout`) makes the compartments match the tree:
1. A leaf naming one of the container's compartments keeps it, and so keeps whatever is in it.
   Splitting a leaf keeps its compartment in the first part.
2. A leaf without one gets a new compartment.
3. Compartments no leaf names any more are deleted, but **first** what's inside them (bins, boxes,
   and from M3 items) is moved into the container itself. Nothing is lost by editing a layout.
4. Each compartment takes its leaf's name (or the automatic one), type and reading order (`sort`).

**Templates** (`internal/layout/templates.go`) are ready-made trees, each in a gallery group:
- **Kitchen:** the kitchen cabinet (a wall cabinet over the counter, a drawer and two doors, all as
  one container, since the plan has no heights), wide kitchen cabinet, base, wall, sink and corner
  cabinets, drawer stack, stove, pantry cabinet and closet, the kitchen wall, four fridges and the
  hutch.
- **Living & dining:** shelves, bookcase with doors, cube shelf, TV stand, sideboard, entry bench.
- **Bedrooms & closets:** three dressers, nightstand, wardrobe, two closets, toy bins, desk.
- **Bathroom & laundry:** vanity, medicine cabinet, linen closet, laundry area.
- **Garage & storage:** tote shelving, garage cabinet, workbench, tool chest, pegboard, toolbox,
  two freezers, the car.
- **Other:** file cabinet, hook rail, blank.

A template leaf can carry an **interior** (the hutch's doors open onto two shelves each), which
becomes that compartment's own layout. Interiors are only ever one level deep
(`TestEveryTemplateIsValid`).

### Floor plans

Every level can have a floor plan. Everything on it is measured in inches from the plan's top-left
corner, and nothing is ever tilted.

- **The level's `geometry`** is the plan's bounds: `{shape: "rect", x: 0, y: 0, w, h}`. The
  level's `color` is the floor's color (plain when empty), drawn as a light tint.
- **A room's, container's or spot's `geometry`** is its shape on its level's plan:
  - `{shape: "rect" | "ellipse", x, y, w, h}`;
  - for a container, also `front` (`bottom`, `left`, `top`, `right`), the side its doors open
    toward.

  Turning a container a quarter turn swaps `w` and `h` and moves the front on (`geom.Turn`).
- **The level's `shapes`** are drawn things that aren't places: each a geometry plus `key`, `kind`,
  `label` and `color`. The `kind` is:
  - empty: an **object** on the floor (stairs, a couch, a table);
  - `door`: a **doorway**, drawn as a gap in the wall between two jambs;
  - `window`: a **window**, drawn as a pale blue pane, so nothing tall goes against it (a spot can
    still sit on its ledge).

  A doorway or window is a rectangle along a wall: its length one way and 6 inches (a wall) the
  other, with the wall line through its middle. It's never solid or round.
- **A `solid` shape** is drawn opaque, for furniture that takes up the floor. Shapes draw above
  rooms and below containers and spots, so a spot ("Remote basket") can sit on the couch. A shape
  isn't a place, so the spot still belongs to the room.
- **Labels float.** A container's or spot's name is drawn over it, in a top layer, whatever its
  shape or which way it was turned (`floatLabel` in `web/src/features/plan/plan.ts`). Words wrap at
  about the object's width (10 to 18 characters a line), onto two lines at most; past that the
  second line ends in "…" (`wrapLabel`).
- **Only floor-standing places are drawn.** A bin on a shelf isn't drawn, and neither are buildings
  or compartments.

**Saving a plan** (`app.SavePlan`, `PUT /places/{level}/plan`) is one write for a whole editing
session:
1. It saves the bounds and shapes, and the floor's color when one is sent (`color`; left out, it's
   kept).
2. It saves the geometry of the places listed, and a room's color when one is sent. `null` takes a
   place off the plan, but it stays in the house.
3. It adds new rooms, then new containers and spots, each straight into the drawn room it stands in.
4. **Every container and spot then belongs to the drawn room its middle is in** (`geom.RoomUnder`;
   where drawn rooms overlap, the smallest wins). Dragging the hutch into the dining room on the
   plan moves it there, with everything in it. Outside every drawn room, it stands on the level
   itself, unless its room isn't drawn yet: then it stays in that room.
5. It logs one `place.plan` event that names what moved.

**The House view saves its changes the same way.** Putting a container down or moving things in
Arrange mode sends the level's bounds and shapes unchanged plus the places that changed (several
when a selection moves together), so the same room rule applies.

**Moving a place to another level** (through the tree, not the plan) takes it and everything in it
off the plan, because its shape was drawn on the old level.

### Other place columns

| Column | Meaning |
|---|---|
| `aliases` | JSON array of other names ("pet pantry"), so Ask finds the place |
| `icon`, `color` | An emoji; a room's color on the floor plan |
| `view` | `front` or `top`: how the layout is seen (a chest freezer and a tray are seen from above) |
| `cell_type` | A compartment's type, copied from its leaf |
| `width`, `height`, `depth` | Inches. A container's width and height give its front's shape. |
| `role` | `overstock` for places that hold spares (answers mention them after the place in use) |
| `template` | The template it started from |
| `verified_at` | When someone last confirmed its contents (M3) |

## Devices

`nodes` are jewel nodes: an ESP32 with a chain of LED jewels on one container
(`docs/developer/device-protocol.md`). Each has:
- `hwid`: the board's own id, unique; also its MQTT client id and username;
- `name`;
- `virtual`: run by the hub itself, for trying things without hardware;
- `leds`: how many jewels are chained on it;
- `place_id`: the container it's on (NULL until said; set to NULL if the container is removed);
- `firmware`: the version it last reported;
- `token_hash`: SHA-256 of its MQTT password, the token it was given when adopted;
- `last_seen`.

Whether a node is online, and which nodes are waiting to be adopted, is only known while the hub
runs, so neither is stored.

`segments` map jewels to places: `(node_id, led) → place_id`. The place is a compartment of the
node's container, or the container itself. Moving a node to another container clears its segments,
and so does a smaller LED count (for the jewels past the end).

**What's lit isn't stored either.** "Show me" signals last 30 seconds; the app holds them in memory
(`signals.Set`). Each Show me logs a `place.shown` event.

## Items

`items` are what's kept in a place:
- `place_id` (a compartment, a container (loose inside), a room or a spot: `domain.CanHoldItems`);
- `name`;
- an optional `count` (NULL when it isn't counted);
- `sort` and `notes`.

**Typing them in:** quick add takes one line per item. `items.ParseLine` reads "AA batteries x12",
"AA batteries × 12", "AA batteries (12)" or "12 AA batteries" as a name with a count.

**Nothing is lost.** When a layout change removes a compartment, its items move into the container,
like everything else (`evacuate`). Removing a place with items inside asks first, and the question
counts them.
