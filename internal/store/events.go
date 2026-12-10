package store

import (
	"encoding/json"
	"strings"

	"hearth/internal/domain"
)

// Log records an event as part of this write, by the transaction's actor. data is any JSON-able
// detail (nil for none). The event reaches the live stream once the write commits.
func (t *Tx) Log(typ, summary string, refs []domain.Ref, data any) (domain.Event, error) {
	ev := domain.Event{At: t.now, PersonID: t.actor.PersonID, Type: typ, Summary: summary, Refs: uniqueRefs(refs)}
	var raw any
	if data != nil {
		b, err := json.Marshal(data)
		if err != nil {
			return ev, err
		}
		ev.Data = b
		raw = string(b)
	}
	id, err := t.insert(`INSERT INTO events (at, person_id, type, summary, data) VALUES (?, ?, ?, ?, ?)`,
		stamp(t.now), ev.PersonID, typ, summary, raw)
	if err != nil {
		return ev, err
	}
	ev.ID = id
	for _, r := range ev.Refs {
		if _, err := t.exec(`INSERT INTO event_refs (ref, event_id) VALUES (?, ?)`, string(r), id); err != nil {
			return ev, err
		}
	}
	t.logged = append(t.logged, ev)
	return ev, nil
}

// uniqueRefs drops repeated and empty refs, and refs to id 0 (such as the top of the place tree,
// which isn't a record).
func uniqueRefs(refs []domain.Ref) []domain.Ref {
	seen := map[domain.Ref]bool{}
	out := []domain.Ref{}
	for _, r := range refs {
		if r != "" && !strings.HasSuffix(string(r), ":0") && !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	return out
}

// EventQuery picks events from the log, newest first.
type EventQuery struct {
	Limit  int        // at most this many (default 50, max 500)
	Before domain.ID  // only events older than this one (paging)
	Ref    domain.Ref // only events about this record
	Prefix string     // only events whose type starts with this ("place.")
}

// Events lists events, newest first.
func (t *Tx) Events(q EventQuery) ([]domain.Event, error) {
	if q.Limit <= 0 {
		q.Limit = 50
	}
	if q.Limit > 500 {
		q.Limit = 500
	}
	where, args := []string{"1 = 1"}, []any{}
	if q.Before > 0 {
		where, args = append(where, "e.id < ?"), append(args, q.Before)
	}
	if q.Ref != "" {
		where, args = append(where, "e.id IN (SELECT event_id FROM event_refs WHERE ref = ?)"), append(args, string(q.Ref))
	}
	if q.Prefix != "" {
		where, args = append(where, "e.type >= ? AND e.type < ?"), append(args, q.Prefix, q.Prefix+"￿")
	}
	args = append(args, q.Limit)
	rows, err := t.query(`SELECT e.id, e.at, e.person_id, e.type, e.summary, e.data,
		(SELECT group_concat(ref, ' ') FROM event_refs WHERE event_id = e.id)
		FROM events e WHERE `+strings.Join(where, " AND ")+` ORDER BY e.id DESC LIMIT ?`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.Event{}
	for rows.Next() {
		var ev domain.Event
		var at string
		var data, refs *string
		if err := rows.Scan(&ev.ID, &at, &ev.PersonID, &ev.Type, &ev.Summary, &data, &refs); err != nil {
			return nil, err
		}
		ev.At = parseStamp(at)
		if data != nil {
			ev.Data = json.RawMessage(*data)
		}
		ev.Refs = []domain.Ref{}
		if refs != nil {
			for _, r := range strings.Fields(*refs) {
				ev.Refs = append(ev.Refs, domain.Ref(r))
			}
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}
