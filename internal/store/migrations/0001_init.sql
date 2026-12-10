-- People, the event log and settings. Places, items and devices come in later migrations.

CREATE TABLE persons (
  id         INTEGER PRIMARY KEY,
  name       TEXT NOT NULL,
  role       TEXT NOT NULL CHECK (role IN ('adult', 'kid')),
  color      TEXT NOT NULL,
  sort       INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE UNIQUE INDEX persons_name ON persons (name COLLATE NOCASE);

-- Everything that happened, digital or physical. refs (in event_refs) say what it was about.
CREATE TABLE events (
  id        INTEGER PRIMARY KEY,
  at        TEXT NOT NULL,
  person_id INTEGER REFERENCES persons (id) ON DELETE SET NULL,
  type      TEXT NOT NULL,
  summary   TEXT NOT NULL,
  data      TEXT
);
CREATE INDEX events_type ON events (type, id);

CREATE TABLE event_refs (
  ref      TEXT NOT NULL,
  event_id INTEGER NOT NULL REFERENCES events (id) ON DELETE CASCADE,
  PRIMARY KEY (ref, event_id)
) WITHOUT ROWID;

CREATE TABLE settings (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
