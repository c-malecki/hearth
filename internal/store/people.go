package store

import (
	"database/sql"
	"errors"

	"hearth/internal/domain"
)

const personCols = `id, name, role, color, sort, admin, pass_hash IS NOT NULL`

func scanPerson(row interface{ Scan(...any) error }) (domain.Person, error) {
	var p domain.Person
	err := row.Scan(&p.ID, &p.Name, &p.Role, &p.Color, &p.Sort, &p.Admin, &p.HasPassphrase)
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
		p.ID, err = t.insert(`INSERT INTO persons (name, role, color, sort, admin, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, p.Name, p.Role, p.Color, p.Sort, boolInt(p.Admin), stamp(t.now), stamp(t.now))
	} else {
		err = t.changed(`UPDATE persons SET name = ?, role = ?, color = ?, sort = ?, admin = ?, updated_at = ? WHERE id = ?`,
			p.Name, p.Role, p.Color, p.Sort, boolInt(p.Admin), stamp(t.now), p.ID)
	}
	if isUnique(err) {
		return domain.Conflict("someone is already called %s", p.Name)
	}
	return err
}

// PersonNamed finds a person by name, ignoring case.
func (t *Tx) PersonNamed(name string) (domain.Person, error) {
	p, err := scanPerson(t.queryRow(`SELECT `+personCols+` FROM persons WHERE name = ? COLLATE NOCASE`, name))
	if errors.Is(err, sql.ErrNoRows) {
		return p, domain.ErrNotFound
	}
	return p, err
}

// CountAdmins counts the admins; withPassphrase counts only those who can sign in.
func (t *Tx) CountAdmins(withPassphrase bool) (int, error) {
	q := `SELECT COUNT(*) FROM persons WHERE admin = 1`
	if withPassphrase {
		q += ` AND pass_hash IS NOT NULL`
	}
	var n int
	err := t.queryRow(q).Scan(&n)
	return n, err
}

// PassHash is a person's stored passphrase hash ("" when none is set).
func (t *Tx) PassHash(id domain.ID) (string, error) {
	var h sql.NullString
	err := t.queryRow(`SELECT pass_hash FROM persons WHERE id = ?`, id).Scan(&h)
	if errors.Is(err, sql.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	return h.String, err
}

// SetPassHash stores a person's passphrase hash ("" removes it).
func (t *Tx) SetPassHash(id domain.ID, hash string) error {
	var v any
	if hash != "" {
		v = hash
	}
	return t.changed(`UPDATE persons SET pass_hash = ?, updated_at = ? WHERE id = ?`, v, stamp(t.now), id)
}

// DeletePerson removes a person. Their events stay, without a name.
func (t *Tx) DeletePerson(id domain.ID) error {
	return t.changed(`DELETE FROM persons WHERE id = ?`, id)
}
