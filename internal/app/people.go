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

// Person loads one person.
func (a *App) Person(ctx context.Context, id domain.ID) (domain.Person, error) {
	var p domain.Person
	err := a.read(ctx, func(tx *store.Tx) (err error) {
		p, err = tx.Person(id)
		return err
	})
	return p, err
}

// SavePerson adds or updates a person (the API lets only admins do it; the first admin comes from
// Setup). The last admin can't stop being one, and someone who stops being an admin loses their
// passphrase and sessions.
func (a *App) SavePerson(ctx context.Context, who domain.Actor, p domain.Person) (domain.Person, error) {
	if who.PersonID == 0 {
		return p, ErrNoPerson
	}
	if err := p.Clean(); err != nil {
		return p, err
	}
	err := a.write(ctx, who, func(tx *store.Tx) error {
		added := p.ID == 0
		if !added {
			old, err := tx.Person(p.ID)
			if err != nil {
				return err
			}
			if old.Admin && !p.Admin {
				if err := lastAdmin(tx, old); err != nil {
					return err
				}
				if err := tx.SetPassHash(p.ID, ""); err != nil {
					return err
				}
				if err := tx.DeleteSessions(p.ID, ""); err != nil {
					return err
				}
			}
		}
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
		saved, err := tx.Person(p.ID)
		if err != nil {
			return err
		}
		p = saved
		verb := "Changed"
		if added {
			verb = "Added"
		}
		_, err = tx.Log("person.saved", verb+" "+p.Name, []domain.Ref{domain.RefOf("person", p.ID)}, p)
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
		if p.Admin {
			if err := lastAdmin(tx, p); err != nil {
				return err
			}
		}
		if err := tx.DeletePerson(id); err != nil {
			return err
		}
		_, err = tx.Log("person.deleted", "Removed "+p.Name, []domain.Ref{domain.RefOf("person", id)}, nil)
		return err
	})
}

// lastAdmin refuses to take away p's admin when nobody else is one.
func lastAdmin(tx *store.Tx, p domain.Person) error {
	n, err := tx.CountAdmins(false)
	if err != nil {
		return err
	}
	if n <= 1 {
		return domain.Conflict("%s is the only admin: make someone else an admin first", p.Name)
	}
	return nil
}
