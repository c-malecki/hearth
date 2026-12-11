package store

import (
	"database/sql"
	"errors"

	"hearth/internal/domain"
)

const itemCols = `id, place_id, name, count, sort, notes, updated_at`

func scanItem(row interface{ Scan(...any) error }) (domain.Item, error) {
	var it domain.Item
	var count sql.NullInt64
	var updated string
	err := row.Scan(&it.ID, &it.PlaceID, &it.Name, &count, &it.Sort, &it.Notes, &updated)
	if count.Valid {
		n := int(count.Int64)
		it.Count = &n
	}
	it.UpdatedAt = parseStamp(updated)
	return it, err
}

func (t *Tx) itemRows(query string, args ...any) ([]domain.Item, error) {
	rows, err := t.query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Item{}
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// Items lists every item, by place and then in order.
func (t *Tx) Items() ([]domain.Item, error) {
	return t.itemRows(`SELECT ` + itemCols + ` FROM items ORDER BY place_id, sort, id`)
}

// ItemsIn lists the items in one place, in order.
func (t *Tx) ItemsIn(place domain.ID) ([]domain.Item, error) {
	return t.itemRows(`SELECT `+itemCols+` FROM items WHERE place_id = ? ORDER BY sort, id`, place)
}

// CountItemsIn counts the items in a place and everything inside it.
func (t *Tx) CountItemsIn(place domain.ID) (int, error) {
	var n int
	err := t.queryRow(`WITH RECURSIVE sub(id) AS (
			SELECT ? UNION ALL SELECT p.id FROM places p JOIN sub ON p.parent_id = sub.id)
		SELECT COUNT(*) FROM items WHERE place_id IN (SELECT id FROM sub)`, place).Scan(&n)
	return n, err
}

// Item loads one item.
func (t *Tx) Item(id domain.ID) (domain.Item, error) {
	it, err := scanItem(t.queryRow(`SELECT `+itemCols+` FROM items WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return it, domain.ErrNotFound
	}
	return it, err
}

// SaveItem adds it (ID 0) or updates it. it must be Clean.
func (t *Tx) SaveItem(it *domain.Item) error {
	var count any
	if it.Count != nil {
		count = *it.Count
	}
	var err error
	if it.ID == 0 {
		it.ID, err = t.insert(`INSERT INTO items (place_id, name, count, sort, notes, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, it.PlaceID, it.Name, count, it.Sort, it.Notes, stamp(t.now), stamp(t.now))
	} else {
		err = t.changed(`UPDATE items SET place_id = ?, name = ?, count = ?, sort = ?, notes = ?, updated_at = ? WHERE id = ?`,
			it.PlaceID, it.Name, count, it.Sort, it.Notes, stamp(t.now), it.ID)
	}
	it.UpdatedAt = t.now
	return err
}

// DeleteItem removes an item.
func (t *Tx) DeleteItem(id domain.ID) error {
	return t.changed(`DELETE FROM items WHERE id = ?`, id)
}

// MoveItems moves every item in one place to the end of another's, returning how many moved.
func (t *Tx) MoveItems(from, to domain.ID) (int, error) {
	var start int
	if err := t.queryRow(`SELECT COALESCE(MAX(sort) + 1, 0) FROM items WHERE place_id = ?`, to).Scan(&start); err != nil {
		return 0, err
	}
	res, err := t.exec(`UPDATE items SET place_id = ?, sort = sort + ?, updated_at = ? WHERE place_id = ?`,
		to, start, stamp(t.now), from)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
