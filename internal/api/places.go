package api

import (
	"net/http"

	"hearth/internal/app"
	"hearth/internal/domain"
)

func (s *Server) listPlaces(w http.ResponseWriter, r *http.Request, _ *call) error {
	places, err := s.app.Places(r.Context())
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, places)
}

func (s *Server) listTemplates(w http.ResponseWriter, _ *http.Request, _ *call) error {
	return writeJSON(w, http.StatusOK, s.app.Templates())
}

func (s *Server) addPlace(w http.ResponseWriter, r *http.Request, c *call) error {
	var np app.NewPlace
	if err := decode(r, &np); err != nil {
		return err
	}
	p, err := s.app.AddPlace(r.Context(), c.actor, np)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, p)
}

func (s *Server) savePlace(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var ch app.PlaceChange
	if err := decode(r, &ch); err != nil {
		return err
	}
	p, err := s.app.SavePlace(r.Context(), c.actor, id, ch)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, p)
}

func (s *Server) deletePlace(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.DeletePlace(r.Context(), c.actor, id, r.URL.Query().Get("withContents") == "true"); err != nil {
		return err
	}
	return noContent(w)
}

func (s *Server) saveLayout(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var ch app.LayoutChange
	if err := decode(r, &ch); err != nil {
		return err
	}
	res, err := s.app.SaveLayout(r.Context(), c.actor, id, ch)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, res)
}

func (s *Server) savePlan(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var ch app.PlanChange
	if err := decode(r, &ch); err != nil {
		return err
	}
	res, err := s.app.SavePlan(r.Context(), c.actor, id, ch)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, res)
}

func (s *Server) applyTemplate(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var body struct {
		Template string `json:"template"`
	}
	if err := decode(r, &body); err != nil {
		return err
	}
	res, err := s.app.ApplyTemplate(r.Context(), c.actor, id, body.Template)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, res)
}

func (s *Server) reorderPlaces(w http.ResponseWriter, r *http.Request, c *call) error {
	var body struct {
		ParentID domain.ID   `json:"parentId"`
		IDs      []domain.ID `json:"ids"`
	}
	if err := decode(r, &body); err != nil {
		return err
	}
	if err := s.app.ReorderPlaces(r.Context(), c.actor, body.ParentID, body.IDs); err != nil {
		return err
	}
	return noContent(w)
}
