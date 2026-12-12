package store

import (
	"database/sql"
	"errors"

	"hearth/internal/domain"
)

const nodeCols = `id, hwid, name, virtual, leds, place_id, firmware, token_hash, last_seen`

func scanNode(row interface{ Scan(...any) error }) (domain.Node, error) {
	var n domain.Node
	var place sql.NullInt64
	var seen sql.NullString
	err := row.Scan(&n.ID, &n.HWID, &n.Name, &n.Virtual, &n.LEDs, &place, &n.Firmware, &n.TokenHash, &seen)
	n.PlaceID = domain.ID(place.Int64)
	if seen.Valid {
		t := parseStamp(seen.String)
		n.LastSeen = &t
	}
	n.Segments = []domain.Segment{}
	return n, err
}

// Nodes lists every device node with its segments, in the order they were added.
func (t *Tx) Nodes() ([]domain.Node, error) {
	rows, err := t.query(`SELECT ` + nodeCols + ` FROM nodes ORDER BY id`)
	if err != nil {
		return nil, err
	}
	var out []domain.Node
	byID := map[domain.ID]int{}
	for rows.Next() {
		n, err := scanNode(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		byID[n.ID] = len(out)
		out = append(out, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	segs, err := t.query(`SELECT node_id, led, place_id FROM segments ORDER BY node_id, led`)
	if err != nil {
		return nil, err
	}
	defer segs.Close()
	for segs.Next() {
		var id domain.ID
		var s domain.Segment
		if err := segs.Scan(&id, &s.LED, &s.PlaceID); err != nil {
			return nil, err
		}
		if i, ok := byID[id]; ok {
			out[i].Segments = append(out[i].Segments, s)
		}
	}
	if out == nil {
		out = []domain.Node{}
	}
	return out, segs.Err()
}

// Node loads one node with its segments.
func (t *Tx) Node(id domain.ID) (domain.Node, error) {
	return t.nodeWhere(`id = ?`, id)
}

// NodeByHWID loads the node with a board id.
func (t *Tx) NodeByHWID(hwid string) (domain.Node, error) {
	return t.nodeWhere(`hwid = ?`, hwid)
}

func (t *Tx) nodeWhere(where string, arg any) (domain.Node, error) {
	n, err := scanNode(t.queryRow(`SELECT `+nodeCols+` FROM nodes WHERE `+where, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return n, domain.ErrNotFound
	}
	if err != nil {
		return n, err
	}
	rows, err := t.query(`SELECT led, place_id FROM segments WHERE node_id = ? ORDER BY led`, n.ID)
	if err != nil {
		return n, err
	}
	defer rows.Close()
	for rows.Next() {
		var s domain.Segment
		if err := rows.Scan(&s.LED, &s.PlaceID); err != nil {
			return n, err
		}
		n.Segments = append(n.Segments, s)
	}
	return n, rows.Err()
}

// SaveNode adds n (ID 0) or updates it (not its segments). n must be Clean.
func (t *Tx) SaveNode(n *domain.Node) error {
	var place any
	if n.PlaceID != 0 {
		place = n.PlaceID
	}
	var seen any
	if n.LastSeen != nil {
		seen = stamp(*n.LastSeen)
	}
	var err error
	if n.ID == 0 {
		n.ID, err = t.insert(`INSERT INTO nodes (hwid, name, virtual, leds, place_id, firmware, token_hash, last_seen, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, n.HWID, n.Name, boolInt(n.Virtual), n.LEDs, place, n.Firmware, n.TokenHash,
			seen, stamp(t.now))
	} else {
		err = t.changed(`UPDATE nodes SET hwid = ?, name = ?, virtual = ?, leds = ?, place_id = ?, firmware = ?, token_hash = ?,
			last_seen = ? WHERE id = ?`, n.HWID, n.Name, boolInt(n.Virtual), n.LEDs, place, n.Firmware, n.TokenHash, seen, n.ID)
	}
	if isUnique(err) {
		return domain.Conflict("that device is already adopted")
	}
	return err
}

// SetSegment says which place a node's LED marks; place 0 unmaps it.
func (t *Tx) SetSegment(node domain.ID, led int, place domain.ID) error {
	if place == 0 {
		_, err := t.exec(`DELETE FROM segments WHERE node_id = ? AND led = ?`, node, led)
		return err
	}
	_, err := t.exec(`INSERT INTO segments (node_id, led, place_id) VALUES (?, ?, ?)
		ON CONFLICT (node_id, led) DO UPDATE SET place_id = excluded.place_id`, node, led, place)
	return err
}

// ClearSegments unmaps every LED of a node from at or past led (a node that now has fewer jewels).
func (t *Tx) ClearSegments(node domain.ID, from int) error {
	_, err := t.exec(`DELETE FROM segments WHERE node_id = ? AND led >= ?`, node, from)
	return err
}

// DeleteNode removes a node and its segments.
func (t *Tx) DeleteNode(id domain.ID) error {
	return t.changed(`DELETE FROM nodes WHERE id = ?`, id)
}
