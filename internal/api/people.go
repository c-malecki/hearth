package api

import (
	"net/http"

	"hearth/internal/domain"
	"hearth/internal/store"
)

func (s *Server) listPeople(w http.ResponseWriter, r *http.Request, _ *call) error {
	people, err := s.app.People(r.Context())
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, people)
}

// savePerson handles POST /people (add) and PUT /people/{id} (change).
func (s *Server) savePerson(w http.ResponseWriter, r *http.Request, c *call) error {
	var p domain.Person
	if err := decode(r, &p); err != nil {
		return err
	}
	p.ID = 0
	status := http.StatusCreated
	if r.PathValue("id") != "" {
		id, err := pathID(r, "id")
		if err != nil {
			return err
		}
		p.ID, status = id, http.StatusOK
	}
	p, err := s.app.SavePerson(r.Context(), c.actor, p)
	if err != nil {
		return err
	}
	return writeJSON(w, status, p)
}

func (s *Server) deletePerson(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.DeletePerson(r.Context(), c.actor, id); err != nil {
		return err
	}
	return noContent(w)
}

// listEvents handles GET /events?limit=&before=&ref=&type=.
func (s *Server) listEvents(w http.ResponseWriter, r *http.Request, _ *call) error {
	limit, err := queryInt(r, "limit", 50)
	if err != nil {
		return err
	}
	before, err := queryID(r, "before")
	if err != nil {
		return err
	}
	q := r.URL.Query()
	evs, err := s.app.Events(r.Context(), store.EventQuery{
		Limit: limit, Before: before, Ref: domain.Ref(q.Get("ref")), Prefix: q.Get("type"),
	})
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, evs)
}
