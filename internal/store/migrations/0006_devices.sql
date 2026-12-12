-- Devices: jewel nodes (an ESP32 with a chain of LED jewels on one container) and which place each
-- jewel marks. Whether a node is online is only known while the hub runs, so it isn't stored.

CREATE TABLE nodes (
  id         INTEGER PRIMARY KEY,
  hwid       TEXT NOT NULL UNIQUE,   -- the board's own id; also its MQTT client id and username
  name       TEXT NOT NULL,
  virtual    INTEGER NOT NULL DEFAULT 0,
  leds       INTEGER NOT NULL,
  place_id   INTEGER REFERENCES places (id) ON DELETE SET NULL, -- the container it's on
  firmware   TEXT NOT NULL DEFAULT '',
  token_hash TEXT NOT NULL,          -- SHA-256 of its MQTT password (the token given when adopted)
  last_seen  TEXT,
  created_at TEXT NOT NULL
);

CREATE TABLE segments (
  node_id  INTEGER NOT NULL REFERENCES nodes (id) ON DELETE CASCADE,
  led      INTEGER NOT NULL,
  place_id INTEGER NOT NULL REFERENCES places (id) ON DELETE CASCADE,
  PRIMARY KEY (node_id, led)
);
CREATE INDEX segments_place ON segments (place_id);
