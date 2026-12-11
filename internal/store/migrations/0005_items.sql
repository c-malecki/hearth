-- Items: what's kept in a place, as a text label with an optional count. They live in compartments,
-- loose in containers, at spots, or just in rooms.

CREATE TABLE items (
  id         INTEGER PRIMARY KEY,
  place_id   INTEGER NOT NULL REFERENCES places (id) ON DELETE CASCADE,
  name       TEXT NOT NULL,
  count      INTEGER,          -- NULL: not counted
  sort       INTEGER NOT NULL DEFAULT 0,
  notes      TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE INDEX items_place ON items (place_id, sort);
