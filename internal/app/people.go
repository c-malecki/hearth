package app

import (
	"context"

	"hearth/internal/domain"
	"hearth/internal/store"
)

// People lists the household.
func (a *App) People(ctx context.Context) ([]domain.Person, error) {
	var out []domain.Person
	err := a.read(ctx, func(tx *store.Tx) (err error) {
		out, err = tx.People()
		return err
	})
	return out, err
}

// PersonExists reports whether id is someone in the household (the API checks the picked person).
func (a *App) PersonExists(ctx context.Context, id domain.ID) (bool, error) {
	err := a.read(ctx, func(tx *store.Tx) error {
		_, err := tx.Person(id)
		return err
	})
	if err == domain.ErrNotFound {
		return false, nil
	}
	return err == nil, err
}

// SavePerson adds or updates a person. Anyone may add the first person, so a new household can
// start; after that, changes need someone picked.
func (a *App) SavePerson(ctx context.Context, who domain.Actor, p domain.Person) (domain.Person, error) {
	if err := p.Clean(); err != nil {
		return p, err
	}
	err := a.write(ctx, who, func(tx *store.Tx) error {
		if who.PersonID == 0 {
			all, err := tx.People()
			if err != nil {
				return err
			}
			if len(all) > 0 {
				return ErrNoPerson
			}
		}
		added := p.ID == 0
		if added {
			all, err := tx.People()
			if err != nil {
				return err
			}
			p.Sort = len(all)
		}
		if err := tx.SavePerson(&p); err != nil {
			return err
		}
		verb := "Changed"
		if added {
			verb = "Added"
		}
		_, err := tx.Log("person.saved", verb+" "+p.Name, []domain.Ref{domain.RefOf("person", p.ID)}, p)
		return err
	})
	return p, err
}

// DeletePerson removes someone from the household.
func (a *App) DeletePerson(ctx context.Context, who domain.Actor, id domain.ID) error {
	if who.PersonID == 0 {
		return ErrNoPerson
	}
	return a.write(ctx, who, func(tx *store.Tx) error {
		p, err := tx.Person(id)
		if err != nil {
			return err
		}
		if err := tx.DeletePerson(id); err != nil {
			return err
		}
		_, err = tx.Log("person.deleted", "Removed "+p.Name, []domain.Ref{domain.RefOf("person", id)}, nil)
		return err
	})
}
