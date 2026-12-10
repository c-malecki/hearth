// Package store keeps Hearth's data in one SQLite file.
//
// Every access goes through a callback that runs in a database transaction:
//
//	err := db.Read(ctx, func(tx *store.Tx) error { people, err = tx.People(); return err })
//	err := db.Write(ctx, actor, func(tx *store.Tx) error { return tx.SavePerson(&p) })
//
// Writes go through a single connection, so they never wait on each other inside the process.
// Reads use their own pool and see a consistent snapshot (SQLite WAL mode). A write records what
// happened in the event log (Tx.Log); once it commits, those events go to the OnCommit hook,
// which the app uses to feed the live stream.
package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver

	"hearth/internal/domain"
)

//go:embed migrations/*.sql
var migrations embed.FS

// DB is an open Hearth database.
type DB struct {
	write    *sql.DB // one connection: every write is serialised here
	read     *sql.DB // several read-only connections
	path     string
	now      func() time.Time
	onCommit func([]domain.Event)
}

func dsn(path string, readOnly bool) string {
	q := url.Values{}
	q.Add("_pragma", "busy_timeout(10000)")
	q.Add("_pragma", "foreign_keys(1)")
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "synchronous(NORMAL)")
	if readOnly {
		q.Add("_pragma", "query_only(1)")
	} else {
		q.Set("_txlock", "immediate")
	}
	return "file:" + path + "?" + q.Encode()
}

// Open opens (creating if need be) the database at path and brings its schema up to date.
func Open(path string) (*DB, error) {
	w, err := sql.Open("sqlite", dsn(path, false))
	if err != nil {
		return nil, err
	}
	w.SetMaxOpenConns(1)
	w.SetConnMaxIdleTime(0)
	db := &DB{write: w, path: path, now: time.Now}
	if err := db.migrate(); err != nil {
		w.Close()
		return nil, fmt.Errorf("upgrading the database: %w", err)
	}
	r, err := sql.Open("sqlite", dsn(path, true))
	if err != nil {
		w.Close()
		return nil, err
	}
	r.SetMaxOpenConns(4)
	db.read = r
	return db, nil
}

// Close closes the database.
func (db *DB) Close() error {
	return errors.Join(db.read.Close(), db.write.Close())
}

// Path is the database file.
func (db *DB) Path() string { return db.path }

// SetClock replaces the clock used for timestamps (tests only).
func (db *DB) SetClock(now func() time.Time) { db.now = now }

// OnCommit sets the function that receives the events of each committed write.
func (db *DB) OnCommit(fn func([]domain.Event)) { db.onCommit = fn }

func (db *DB) migrate() error {
	ctx := context.Background()
	if _, err := db.write.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version INTEGER PRIMARY KEY, name TEXT NOT NULL, applied_at TEXT NOT NULL)`); err != nil {
		return err
	}
	names, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)
	for i, name := range names {
		version := i + 1
		var n int
		if err := db.write.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, version).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		body, err := migrations.ReadFile(name)
		if err != nil {
			return err
		}
		if err := db.apply(ctx, version, name, string(body)); err != nil {
			return err
		}
	}
	return nil
}

// noForeignKeys marks a migration that rebuilds a table (SQLite can't change a column's CHECK or
// drop a referenced column in place): it runs with foreign keys off, as SQLite's documented
// procedure for table changes asks, and the keys are checked afterwards.
const noForeignKeys = "-- hearth: foreign keys off"

// apply runs one migration in a transaction on a connection of its own.
func (db *DB) apply(ctx context.Context, version int, name, body string) error {
	conn, err := db.write.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	rebuild := strings.Contains(body, noForeignKeys)
	if rebuild {
		if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys = OFF`); err != nil {
			return err
		}
		defer conn.ExecContext(ctx, `PRAGMA foreign_keys = ON`)
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, body); err != nil {
		tx.Rollback()
		return fmt.Errorf("%s: %w", name, err)
	}
	if rebuild {
		rows, err := tx.QueryContext(ctx, `PRAGMA foreign_key_check`)
		if err != nil {
			tx.Rollback()
			return err
		}
		bad := rows.Next()
		rows.Close()
		if bad {
			tx.Rollback()
			return fmt.Errorf("%s: leaves broken references", name)
		}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO schema_migrations (version, name, applied_at) VALUES (?, ?, ?)`,
		version, strings.TrimPrefix(name, "migrations/"), stamp(db.now())); err != nil {
		tx.Rollback()
		return err
	}
	return tx.Commit()
}

// Tx is one database transaction. Its methods (in this package's other files) are the repository:
// one file per kind of record. A Tx is only valid inside the Read or Write callback that made it.
type Tx struct {
	ctx      context.Context
	tx       *sql.Tx
	actor    domain.Actor
	now      time.Time
	writable bool
	logged   []domain.Event
}

// Read runs fn in a read-only transaction.
func (db *DB) Read(ctx context.Context, fn func(tx *Tx) error) error {
	stx, err := db.read.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return err
	}
	defer stx.Rollback()
	return fn(&Tx{ctx: ctx, tx: stx, now: db.now().UTC().Truncate(time.Second)})
}

// Write runs fn in a transaction on behalf of actor, committing when fn returns nil. The events it
// logged go to the OnCommit hook after the commit.
func (db *DB) Write(ctx context.Context, actor domain.Actor, fn func(tx *Tx) error) error {
	stx, err := db.write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	t := &Tx{ctx: ctx, tx: stx, actor: actor, now: db.now().UTC().Truncate(time.Second), writable: true}
	if err := fn(t); err != nil {
		stx.Rollback()
		return err
	}
	if err := stx.Commit(); err != nil {
		return err
	}
	if db.onCommit != nil && len(t.logged) > 0 {
		db.onCommit(t.logged)
	}
	return nil
}

// Now is the time this transaction started (UTC); every timestamp it writes uses it.
func (t *Tx) Now() time.Time { return t.now }

// Actor is who this write is for.
func (t *Tx) Actor() domain.Actor { return t.actor }

func (t *Tx) exec(query string, args ...any) (sql.Result, error) {
	if !t.writable {
		return nil, errors.New("store: write in a read transaction")
	}
	return t.tx.ExecContext(t.ctx, query, args...)
}

func (t *Tx) query(query string, args ...any) (*sql.Rows, error) {
	return t.tx.QueryContext(t.ctx, query, args...)
}

func (t *Tx) queryRow(query string, args ...any) *sql.Row {
	return t.tx.QueryRowContext(t.ctx, query, args...)
}

// insert runs an INSERT and returns the new row's id.
func (t *Tx) insert(query string, args ...any) (domain.ID, error) {
	res, err := t.exec(query, args...)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return domain.ID(id), err
}

// changed runs an UPDATE or DELETE and returns domain.ErrNotFound when it touched no row.
func (t *Tx) changed(query string, args ...any) error {
	res, err := t.exec(query, args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// stamp writes a timestamp as stored: UTC, to the second.
func stamp(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05Z") }

func parseStamp(s string) time.Time {
	t, _ := time.Parse("2006-01-02T15:04:05Z", s)
	return t
}

// nullStamp reads an optional timestamp column.
func nullStamp(ns sql.NullString) time.Time {
	if !ns.Valid {
		return time.Time{}
	}
	return parseStamp(ns.String)
}

// optStamp stores an optional timestamp (the zero time as NULL).
func optStamp(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return stamp(t)
}

// boolInt stores a bool as 0/1.
func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// isUnique reports whether err is a UNIQUE constraint failure.
func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

// Backup writes a consistent copy of the whole database to path (which must not exist yet).
func (db *DB) Backup(ctx context.Context, path string) error {
	_, err := db.write.ExecContext(ctx, `VACUUM INTO ?`, path)
	return err
}

// ActAs changes who the rest of this write is for (setting up the first admin, who doesn't exist
// when the write starts).
func (t *Tx) ActAs(a domain.Actor) { t.actor = a }
