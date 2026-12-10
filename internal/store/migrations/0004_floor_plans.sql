-- hearth: foreign keys off
-- Floor plans. Places can now be buildings (the house), which hold levels (floors); a level's
-- geometry is its plan's bounds and its `shapes` are drawn things that aren't places (stairs, a
-- table). Container photos are gone, so their columns and the photos table go too.
-- SQLite can't change the kind CHECK in place, so the table is rebuilt.

CREATE TABLE places_new (
  id          INTEGER PRIMARY KEY,
  parent_id   INTEGER REFERENCES places_new (id) ON DELETE CASCADE,
  kind        TEXT NOT NULL CHECK (kind IN ('building', 'level', 'room', 'container', 'compartment', 'spot')),
  name        TEXT NOT NULL,
  aliases     TEXT NOT NULL DEFAULT '[]', -- JSON array of other names
  icon        TEXT NOT NULL DEFAULT '',
  color       TEXT NOT NULL DEFAULT '',
  sort        INTEGER NOT NULL DEFAULT 0,
  view        TEXT NOT NULL DEFAULT 'front' CHECK (view IN ('front', 'top')),
  cell_type   TEXT NOT NULL DEFAULT '',   -- a compartment's type: drawer, door, shelf, …
  layout      TEXT,                       -- JSON split tree (domain.Cell)
  geometry    TEXT,                       -- JSON floor-plan shape (domain.Geometry), in the level's inches
  shapes      TEXT,                       -- a level's JSON drawn shapes that aren't places (domain.PlanShape)
  width       REAL,
  height      REAL,
  depth       REAL,
  role        TEXT NOT NULL DEFAULT '' CHECK (role IN ('', 'overstock')),
  notes       TEXT NOT NULL DEFAULT '',
  template    TEXT NOT NULL DEFAULT '',
  verified_at TEXT,
  created_at  TEXT NOT NULL,
  updated_at  TEXT NOT NULL
);

INSERT INTO places_new (id, parent_id, kind, name, aliases, icon, color, sort, view, cell_type, layout, geometry,
  width, height, depth, role, notes, template, verified_at, created_at, updated_at)
SELECT id, parent_id, kind, name, aliases, icon, color, sort, view, cell_type, layout, NULL,
  width, height, depth, role, notes, template, verified_at, created_at, updated_at
FROM places;

DROP TABLE places;
ALTER TABLE places_new RENAME TO places;
CREATE INDEX places_parent ON places (parent_id, sort);

DROP TABLE photos;
