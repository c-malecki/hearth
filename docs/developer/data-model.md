# Data model

All data is in one SQLite file (`data/hearth.db`), with photos in `data/photos/`. The schema is in
`internal/store/migrations/`. Timestamps are UTC RFC 3339, to the second.

## People

`persons`: name (unique, ignoring case), role (`adult` or `kid`, which picks the interface) and
color (`#rrggbb`). The color marks everything meant for that person, including the LED jewel that
a "Show me" lights.

## The event log

`events`: when, who (`person_id`, NULL for the system or a device), a type (`place.added`,
`place.layout`, `person.saved`, …), a one-line summary and optional JSON data.

`event_refs`: what each event was about, as refs (`place:12`, `person:3`). `GET /events?ref=place:12`
is a place's history.

Every write logs at least one event (`Tx.Log`). After the write commits, the events go out on the
live stream's `events` topic.

## Places

One table, `places`, holds the whole house as a tree (`parent_id`):

| Kind | May sit in | Example |
|---|---|---|
| `level` | nothing (the top) | Main floor, Garage, Yard |
| `room` | a level | Kitchen |
| `spot` | a room | Cat bowl (a point on the floor plan) |
| `container` | a room, a compartment, or another container | Hutch, Fridge, a bin on a shelf, the car |
| `compartment` | a container or a compartment | Left drawer; a shelf inside the left door |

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

**Templates** (`internal/layout/templates.go`) are ready-made trees: hutch, shelves, pantry, dresser,
three fridges, chest freezer, kitchen wall, closet, cube shelf, pegboard, toolbox, car and blank. A
template leaf can carry an **interior** (the hutch's doors open onto two shelves each), which
becomes that compartment's own layout.

### Other place columns

| Column | Meaning |
|---|---|
| `aliases` | JSON array of other names ("pet pantry"), so Ask finds the place |
| `icon`, `color` | An emoji; a room's color on the floor plan |
| `view` | `front` or `top`: how the layout is seen (a chest freezer and a tray are seen from above) |
| `cell_type` | A compartment's type, copied from its leaf |
| `width`, `height`, `depth` | Inches. A container's width and height give its front's shape. |
| `photo_id`, `photo_fit` | A photo of the real thing, and where the front sits in it (`{x, y, w, h}`, fractions of the photo), so the layout is drawn over the real cabinet |
| `role` | `overstock` for places that hold spares (answers mention them after the place in use) |
| `geometry` | Its shape on the floor plan (M5) |
| `template` | The template it started from |
| `verified_at` | When someone last confirmed its contents (M3) |

## Photos

`photos` records each stored photo's size and who added it. The files are `data/photos/<id>.jpg`
(at most 2400 px) and `<id>-thumb.jpg` (480 px). Every photo is re-encoded on the server, which drops
the camera's metadata, such as where the photo was taken. The browser turns photos the right way up
and shrinks them before uploading.
