package store

import (
	"database/sql"
	"errors"
	"time"

	"hearth/internal/domain"
)

// Session is a signed-in dashboard browser. Only the token's hash is stored.
type Session struct {
	TokenHash  string
	PersonID   domain.ID
	CreatedAt  time.Time
	LastUsedAt time.Time
	ExpiresAt  time.Time
}

// AddSession stores a new session.
func (t *Tx) AddSession(s Session) error {
	_, err := t.exec(`INSERT INTO sessions (token_hash, person_id, created_at, last_used_at, expires_at)
		VALUES (?, ?, ?, ?, ?)`, s.TokenHash, s.PersonID, stamp(s.CreatedAt), stamp(s.LastUsedAt), stamp(s.ExpiresAt))
	return err
}

// Session loads a session by its token's hash.
func (t *Tx) Session(tokenHash string) (Session, error) {
	s := Session{TokenHash: tokenHash}
	var created, used, expires string
	err := t.queryRow(`SELECT person_id, created_at, last_used_at, expires_at FROM sessions WHERE token_hash = ?`,
		tokenHash).Scan(&s.PersonID, &created, &used, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return s, domain.ErrNotFound
	}
	s.CreatedAt, s.LastUsedAt, s.ExpiresAt = parseStamp(created), parseStamp(used), parseStamp(expires)
	return s, err
}

// TouchSession records a session's use and moves its expiry.
func (t *Tx) TouchSession(tokenHash string, used, expires time.Time) error {
	return t.changed(`UPDATE sessions SET last_used_at = ?, expires_at = ? WHERE token_hash = ?`,
		stamp(used), stamp(expires), tokenHash)
}

// DeleteSession ends one session (no error when it's already gone).
func (t *Tx) DeleteSession(tokenHash string) error {
	_, err := t.exec(`DELETE FROM sessions WHERE token_hash = ?`, tokenHash)
	return err
}

// DeleteSessions ends a person's sessions, except the one with keep's hash (when not empty).
func (t *Tx) DeleteSessions(person domain.ID, keep string) error {
	_, err := t.exec(`DELETE FROM sessions WHERE person_id = ? AND token_hash != ?`, person, keep)
	return err
}

// DeleteExpiredSessions removes sessions that ran out.
func (t *Tx) DeleteExpiredSessions() error {
	_, err := t.exec(`DELETE FROM sessions WHERE expires_at <= ?`, stamp(t.now))
	return err
}
