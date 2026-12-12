// Package app is Hearth's use cases: everything a person (or a device) can do, each as one method
// that checks the request, loads what it needs from the store, applies the domain logic and saves
// the result in one database transaction. The HTTP layer (package api) only translates requests
// and responses; nothing in here knows about HTTP.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"hearth/internal/domain"
	"hearth/internal/live"
	"hearth/internal/store"
)

// App is the running application.
type App struct {
	db      *store.DB
	dataDir string
	log     *slog.Logger
	now     func() time.Time
	live    *live.Broker
	tries   *tries // wrong passphrases, for the sign-in lockout
	dev     *devs  // device nodes: who's online, what's lit
}

// New wires the application to its database and data directory.
func New(ctx context.Context, db *store.DB, dataDir string, log *slog.Logger) (*App, error) {
	a := &App{db: db, dataDir: dataDir, log: log, now: time.Now, live: live.New(), tries: newTries(), dev: newDevs()}
	db.OnCommit(a.publishEvents)
	return a, nil
}

// Live is the message broker the API's stream endpoint subscribes to.
func (a *App) Live() *live.Broker { return a.live }

// SetClock replaces the clock (tests only). It also sets the database's.
func (a *App) SetClock(now func() time.Time) {
	a.now = now
	a.db.SetClock(now)
}

// path is a file inside the data directory.
func (a *App) path(elem ...string) string {
	return filepath.Join(append([]string{a.dataDir}, elem...)...)
}

func (a *App) read(ctx context.Context, fn func(tx *store.Tx) error) error { return a.db.Read(ctx, fn) }

func (a *App) write(ctx context.Context, who domain.Actor, fn func(tx *store.Tx) error) error {
	return a.db.Write(ctx, who, fn)
}

func (a *App) publishEvents(evs []domain.Event) {
	for _, ev := range evs {
		a.live.Publish(live.Message{Topic: "events", Type: "event", Data: ev})
	}
}

// ErrNoPerson means a change was asked for without saying who's using the app.
var ErrNoPerson = errors.New(`pick who's using this device first`)

// Backup writes a copy of the database into data/backups and returns its path.
func (a *App) Backup(ctx context.Context) (string, error) {
	dir := a.path("backups")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	name := filepath.Join(dir, fmt.Sprintf("hearth-%s.db", a.now().Format("20060102-150405")))
	return name, a.db.Backup(ctx, name)
}
