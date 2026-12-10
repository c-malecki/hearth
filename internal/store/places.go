package store

import (
	"database/sql"
	"encoding/json"
	"errors"

	"hearth/internal/domain"
)

const placeCols = `id, parent_id, kind, name, aliases, icon, color, sort, view, cell_type, layout, geometry, shapes,
	width, height, depth, role, notes, template, verified_at, updated_at`

func scanPlace(row interface{ Scan(...any) error }) (domain.Place, error) {
	var p domain.Place
	var aliases string
	var layout, geometry, shapes, verified sql.NullString
	var w, h, d sql.NullFloat64
	var updated string
	err := row.Scan(&p.ID, &p.ParentID, &p.Kind, &p.Name, &aliases, &p.Icon, &p.Color, &p.Sort, &p.View, &p.CellType,
		&layout, &geometry, &shapes, &w, &h, &d, &p.Role, &p.Notes, &p.Template, &verified, &updated)
	if err != nil {
		return p, err
	}
	if err := json.Unmarshal([]byte(aliases), &p.Aliases); err != nil || p.Aliases == nil {
		p.Aliases = []string{}
	}
	if layout.Valid {
		p.Layout = &domain.Cell{}
		if err := json.Unmarshal([]byte(layout.String), p.Layout); err != nil {
			return p, err
		}
	}
	if geometry.Valid {
		p.Geometry = &domain.Geometry{}
		if err := json.Unmarshal([]byte(geometry.String), p.Geometry); err != nil {
			return p, err
		}
	}
	if shapes.Valid {
		if err := json.Unmarshal([]byte(shapes.String), &p.Shapes); err != nil {
			return p, err
		}
	}
	if w.Valid || h.Valid || d.Valid {
		p.Size = &domain.Size{W: w.Float64, H: h.Float64, D: d.Float64}
	}
	if verified.Valid {
		t := parseStamp(verified.String)
		p.VerifiedAt = &t
	}
	p.UpdatedAt = parseStamp(updated)
	return p, nil
}

func (t *Tx) placeRows(query string, args ...any) ([]domain.Place, error) {
	rows, err := t.query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Place{}
	for rows.Next() {
		p, err := scanPlace(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Places lists every place, parents before children isn't guaranteed: build the tree from ParentID.
// Siblings come in their order.
func (t *Tx) Places() ([]domain.Place, error) {
	return t.placeRows(`SELECT ` + placeCols + ` FROM places ORDER BY parent_id NULLS FIRST, sort, id`)
}

// Place loads one place.
func (t *Tx) Place(id domain.ID) (domain.Place, error) {
	p, err := scanPlace(t.queryRow(`SELECT `+placeCols+` FROM places WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return p, domain.ErrNotFound
	}
	return p, err
}

// Children lists the places directly inside parent (0 for the top: the levels), in order.
func (t *Tx) Children(parent domain.ID) ([]domain.Place, error) {
	if parent == 0 {
		return t.placeRows(`SELECT ` + placeCols + ` FROM places WHERE parent_id IS NULL ORDER BY sort, id`)
	}
	return t.placeRows(`SELECT `+placeCols+` FROM places WHERE parent_id = ? ORDER BY sort, id`, parent)
}

// Descendants lists every place inside id, at any depth.
func (t *Tx) Descendants(id domain.ID) ([]domain.Place, error) {
	return t.placeRows(`WITH RECURSIVE sub(id) AS (
			SELECT id FROM places WHERE parent_id = ?
			UNION ALL SELECT p.id FROM places p JOIN sub ON p.parent_id = sub.id)
		SELECT `+placeCols+` FROM places WHERE id IN (SELECT id FROM sub) ORDER BY sort, id`, id)
}

// IsInside reports whether place id is inside ancestor (at any depth), or is it.
func (t *Tx) IsInside(id, ancestor domain.ID) (bool, error) {
	var n int
	err := t.queryRow(`WITH RECURSIVE up(id, parent_id) AS (
			SELECT id, parent_id FROM places WHERE id = ?
			UNION ALL SELECT p.id, p.parent_id FROM places p JOIN up ON p.id = up.parent_id)
		SELECT COUNT(*) FROM up WHERE id = ?`, id, ancestor).Scan(&n)
	return n > 0, err
}

func jsonOrNil(v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// SavePlace adds p (ID 0) or updates it. p must be Clean.
func (t *Tx) SavePlace(p *domain.Place) error {
	aliases, err := json.Marshal(p.Aliases)
	if err != nil {
		return err
	}
	var layout any
	if p.Layout != nil {
		if layout, err = jsonOrNil(p.Layout); err != nil {
			return err
		}
	}
	var geometry, shapes any
	if p.Geometry != nil {
		if geometry, err = jsonOrNil(p.Geometry); err != nil {
			return err
		}
	}
	if len(p.Shapes) > 0 {
		if shapes, err = jsonOrNil(p.Shapes); err != nil {
			return err
		}
	}
	var w, h, d any
	if p.Size != nil {
		w, h, d = p.Size.W, p.Size.H, p.Size.D
	}
	var verified any
	if p.VerifiedAt != nil {
		verified = stamp(*p.VerifiedAt)
	}
	args := []any{p.ParentID, p.Kind, p.Name, string(aliases), p.Icon, p.Color, p.Sort, p.View, p.CellType, layout,
		geometry, shapes, w, h, d, p.Role, p.Notes, p.Template, verified, stamp(t.now)}
	if p.ID == 0 {
		p.ID, err = t.insert(`INSERT INTO places (parent_id, kind, name, aliases, icon, color, sort, view, cell_type,
			layout, geometry, shapes, width, height, depth, role, notes, template, verified_at, updated_at, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, append(args, stamp(t.now))...)
	} else {
		err = t.changed(`UPDATE places SET parent_id = ?, kind = ?, name = ?, aliases = ?, icon = ?, color = ?, sort = ?,
			view = ?, cell_type = ?, layout = ?, geometry = ?, shapes = ?, width = ?, height = ?, depth = ?,
			role = ?, notes = ?, template = ?, verified_at = ?, updated_at = ? WHERE id = ?`, append(args, p.ID)...)
	}
	p.UpdatedAt = t.now
	return err
}

// SetPlaceSort puts a place at position sort among its siblings.
func (t *Tx) SetPlaceSort(id domain.ID, sort int) error {
	return t.changed(`UPDATE places SET sort = ?, updated_at = ? WHERE id = ?`, sort, stamp(t.now), id)
}

// DeletePlace removes a place and everything inside it.
func (t *Tx) DeletePlace(id domain.ID) error {
	return t.changed(`DELETE FROM places WHERE id = ?`, id)
}
