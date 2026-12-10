package store

import (
	"database/sql"
	"errors"

	"hearth/internal/domain"
)

const personCols = `id, name, role, color, sort`

func scanPerson(row interface{ Scan(...any) error }) (domain.Person, error) {
	var p domain.Person
	err := row.Scan(&p.ID, &p.Name, &p.Role, &p.Color, &p.Sort)
	return p, err
}

// People lists everyone, in their chosen order.
func (t *Tx) People() ([]domain.Person, error) {
	rows, err := t.query(`SELECT ` + personCols + ` FROM persons ORDER BY sort, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Person{}
	for rows.Next() {
		p, err := scanPerson(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Person loads one person.
func (t *Tx) Person(id domain.ID) (domain.Person, error) {
	p, err := scanPerson(t.queryRow(`SELECT `+personCols+` FROM persons WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return p, domain.ErrNotFound
	}
	return p, err
}

// SavePerson adds p (ID 0) or updates it. p must be Clean.
func (t *Tx) SavePerson(p *domain.Person) error {
	var err error
	if p.ID == 0 {
		p.ID, err = t.insert(`INSERT INTO persons (name, role, color, sort, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`, p.Name, p.Role, p.Color, p.Sort, stamp(t.now), stamp(t.now))
	} else {
		err = t.changed(`UPDATE persons SET name = ?, role = ?, color = ?, sort = ?, updated_at = ? WHERE id = ?`,
			p.Name, p.Role, p.Color, p.Sort, stamp(t.now), p.ID)
	}
	if isUnique(err) {
		return domain.Conflict("someone is already called %s", p.Name)
	}
	return err
}

// DeletePerson removes a person. Their events stay, without a name.
func (t *Tx) DeletePerson(id domain.ID) error {
	return t.changed(`DELETE FROM persons WHERE id = ?`, id)
}
