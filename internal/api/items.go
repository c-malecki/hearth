package api

import (
	"net/http"

	"hearth/internal/app"
)

func (s *Server) listItems(w http.ResponseWriter, r *http.Request, _ *call) error {
	items, err := s.app.Items(r.Context())
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, items)
}

// addItems handles POST /places/{id}/items: a quick add, one item per line.
func (s *Server) addItems(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Lines []string `json:"lines"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	items, err := s.app.AddItems(r.Context(), c.actor, id, in.Lines)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, items)
}

func (s *Server) saveItem(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var ch app.ItemChange
	if err := decode(r, &ch); err != nil {
		return err
	}
	it, err := s.app.SaveItem(r.Context(), c.actor, id, ch)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, it)
}

func (s *Server) deleteItem(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.DeleteItem(r.Context(), c.actor, id); err != nil {
		return err
	}
	return noContent(w)
}
