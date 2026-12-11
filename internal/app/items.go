package app

import (
	"context"
	"fmt"
	"strings"

	"hearth/internal/domain"
	"hearth/internal/items"
	"hearth/internal/store"
)

// MaxAddLines is how many items one quick add may add.
const MaxAddLines = 200

// Items lists every item in the house (the web app groups them by place).
func (a *App) Items(ctx context.Context) ([]domain.Item, error) {
	var out []domain.Item
	err := a.read(ctx, func(tx *store.Tx) (err error) {
		out, err = tx.Items()
		return err
	})
	return out, err
}

// holder loads the place an item goes in, which must be one that holds items.
func holder(tx *store.Tx, id domain.ID) (domain.Place, error) {
	p, err := tx.Place(id)
	if err == domain.ErrNotFound {
		return p, domain.Invalid("placeId", "that place doesn't exist")
	}
	if err != nil {
		return p, err
	}
	if !domain.CanHoldItems(p.Kind) {
		return p, domain.Invalid("placeId", fmt.Sprintf("items go in a compartment, container, room or spot, not a %s", p.Kind))
	}
	return p, nil
}

// AddItems adds items to a place, one per line as typed ("AA batteries × 12" has a count).
func (a *App) AddItems(ctx context.Context, who domain.Actor, placeID domain.ID, lines []string) ([]domain.Item, error) {
	if who.PersonID == 0 {
		return nil, ErrNoPerson
	}
	var add []domain.Item
	for _, l := range lines {
		name, count := items.ParseLine(l)
		if name == "" {
			continue
		}
		it := domain.Item{PlaceID: placeID, Name: name, Count: count}
		if err := it.Clean(); err != nil {
			return nil, err
		}
		add = append(add, it)
	}
	switch {
	case len(add) == 0:
		return nil, domain.Invalid("lines", "type what's there, one thing per line")
	case len(add) > MaxAddLines:
		return nil, domain.Invalid("lines", fmt.Sprintf("add at most %d at once", MaxAddLines))
	}
	err := a.write(ctx, who, func(tx *store.Tx) error {
		p, err := holder(tx, placeID)
		if err != nil {
			return err
		}
		have, err := tx.ItemsIn(placeID)
		if err != nil {
			return err
		}
		refs := []domain.Ref{p.Ref()}
		names := make([]string, 0, len(add))
		for i := range add {
			add[i].Sort = len(have) + i
			if err := tx.SaveItem(&add[i]); err != nil {
				return err
			}
			refs = append(refs, add[i].Ref())
			names = append(names, add[i].Name)
		}
		what := strings.Join(names, ", ")
		if len(names) > 3 {
			what = fmt.Sprintf("%d things", len(names))
		}
		_, err = tx.Log("item.added", "Added "+what+" to "+describe(tx, p), refs, nil)
		return err
	})
	return add, err
}

// ItemChange is the editable part of an item. A different PlaceID moves it there.
type ItemChange struct {
	PlaceID domain.ID `json:"placeId"`
	Name    string    `json:"name"`
	Count   *int      `json:"count"`
	Notes   string    `json:"notes"`
}

// SaveItem changes or moves an item.
func (a *App) SaveItem(ctx context.Context, who domain.Actor, id domain.ID, ch ItemChange) (domain.Item, error) {
	if who.PersonID == 0 {
		return domain.Item{}, ErrNoPerson
	}
	var it domain.Item
	err := a.write(ctx, who, func(tx *store.Tx) error {
		var err error
		if it, err = tx.Item(id); err != nil {
			return err
		}
		from := it.PlaceID
		it.Name, it.Count, it.Notes = ch.Name, ch.Count, ch.Notes
		if err := it.Clean(); err != nil {
			return err
		}
		moved := ch.PlaceID != 0 && ch.PlaceID != from
		if moved {
			if _, err := holder(tx, ch.PlaceID); err != nil {
				return err
			}
			have, err := tx.ItemsIn(ch.PlaceID)
			if err != nil {
				return err
			}
			it.PlaceID, it.Sort = ch.PlaceID, len(have)
		}
		if err := tx.SaveItem(&it); err != nil {
			return err
		}
		p, err := tx.Place(it.PlaceID)
		if err != nil {
			return err
		}
		if moved {
			_, err = tx.Log("item.moved", "Moved "+it.Name+" to "+describe(tx, p),
				[]domain.Ref{it.Ref(), domain.RefOf("place", from), p.Ref()}, nil)
		} else {
			_, err = tx.Log("item.saved", "Changed "+it.Name+" in "+describe(tx, p), []domain.Ref{it.Ref(), p.Ref()}, nil)
		}
		return err
	})
	return it, err
}

// DeleteItem removes an item.
func (a *App) DeleteItem(ctx context.Context, who domain.Actor, id domain.ID) error {
	if who.PersonID == 0 {
		return ErrNoPerson
	}
	return a.write(ctx, who, func(tx *store.Tx) error {
		it, err := tx.Item(id)
		if err != nil {
			return err
		}
		p, err := tx.Place(it.PlaceID)
		if err != nil {
			return err
		}
		if err := tx.DeleteItem(id); err != nil {
			return err
		}
		_, err = tx.Log("item.deleted", "Removed "+it.Name+" from "+describe(tx, p), []domain.Ref{it.Ref(), p.Ref()}, it)
		return err
	})
}
