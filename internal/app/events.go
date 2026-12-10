package app

import (
	"context"

	"hearth/internal/domain"
	"hearth/internal/store"
)

// Events lists the event log, newest first.
func (a *App) Events(ctx context.Context, q store.EventQuery) ([]domain.Event, error) {
	var out []domain.Event
	err := a.read(ctx, func(tx *store.Tx) (err error) {
		out, err = tx.Events(q)
		return err
	})
	return out, err
}
