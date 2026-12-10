-- Places (levels, rooms, containers, compartments, spots) and the photos that show them.

CREATE TABLE photos (
  id         INTEGER PRIMARY KEY,
  width      INTEGER NOT NULL,
  height     INTEGER NOT NULL,
  person_id  INTEGER REFERENCES persons (id) ON DELETE SET NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE places (
  id          INTEGER PRIMARY KEY,
  parent_id   INTEGER REFERENCES places (id) ON DELETE CASCADE,
  kind        TEXT NOT NULL CHECK (kind IN ('level', 'room', 'container', 'compartment', 'spot')),
  name        TEXT NOT NULL,
  aliases     TEXT NOT NULL DEFAULT '[]', -- JSON array of other names
  icon        TEXT NOT NULL DEFAULT '',
  color       TEXT NOT NULL DEFAULT '',
  sort        INTEGER NOT NULL DEFAULT 0,
  view        TEXT NOT NULL DEFAULT 'front' CHECK (view IN ('front', 'top')),
  cell_type   TEXT NOT NULL DEFAULT '',   -- a compartment's type: drawer, door, shelf, …
  layout      TEXT,                       -- JSON split tree (domain.Cell)
  geometry    TEXT,                       -- JSON floor-plan shape
  width       REAL,
  height      REAL,
  depth       REAL,
  photo_id    INTEGER REFERENCES photos (id) ON DELETE SET NULL,
  photo_fit   TEXT,                       -- JSON {x, y, w, h}, fractions of the photo
  role        TEXT NOT NULL DEFAULT '' CHECK (role IN ('', 'overstock')),
  notes       TEXT NOT NULL DEFAULT '',
  template    TEXT NOT NULL DEFAULT '',
  verified_at TEXT,
  created_at  TEXT NOT NULL,
  updated_at  TEXT NOT NULL
);
CREATE INDEX places_parent ON places (parent_id, sort);
