-- Admins and their dashboard sessions. Only an admin changes the house's structure; an admin
-- signs in to the dashboard with a passphrase, and the browser keeps a session cookie.

ALTER TABLE persons ADD COLUMN admin INTEGER NOT NULL DEFAULT 0;
ALTER TABLE persons ADD COLUMN pass_hash TEXT;

-- token_hash is the SHA-256 of the cookie's token; the token itself is never stored.
CREATE TABLE sessions (
  token_hash   TEXT PRIMARY KEY,
  person_id    INTEGER NOT NULL REFERENCES persons (id) ON DELETE CASCADE,
  created_at   TEXT NOT NULL,
  last_used_at TEXT NOT NULL,
  expires_at   TEXT NOT NULL
) WITHOUT ROWID;
CREATE INDEX sessions_person ON sessions (person_id);
