package api

import (
	"net/http"
	"strconv"

	"hearth/internal/app"
	"hearth/internal/domain"
)

func (s *Server) listNodes(w http.ResponseWriter, r *http.Request, _ *call) error {
	l, err := s.app.Nodes(r.Context())
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, l)
}

func (s *Server) adoptNode(w http.ResponseWriter, r *http.Request, c *call) error {
	var in app.NodeAdopt
	if err := decode(r, &in); err != nil {
		return err
	}
	n, err := s.app.AdoptNode(r.Context(), c.actor, in)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, n)
}

func (s *Server) addVirtualNode(w http.ResponseWriter, r *http.Request, c *call) error {
	var in struct {
		LEDs int `json:"leds"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	hwid, err := s.app.AddVirtualNode(r.Context(), c.actor, in.LEDs)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusCreated, map[string]string{"hwid": hwid})
}

func (s *Server) saveNode(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var ch app.NodeChange
	if err := decode(r, &ch); err != nil {
		return err
	}
	n, err := s.app.SaveNode(r.Context(), c.actor, id, ch)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, n)
}

func (s *Server) mapLED(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	led, err := strconv.Atoi(r.PathValue("led"))
	if err != nil {
		return domain.Invalid("led", "a jewel's number")
	}
	var in struct {
		PlaceID domain.ID `json:"placeId"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	n, err := s.app.MapLED(r.Context(), c.actor, id, led, in.PlaceID)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, n)
}

func (s *Server) deleteNode(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.RemoveNode(r.Context(), c.actor, id); err != nil {
		return err
	}
	return noContent(w)
}

func (s *Server) identifyNode(w http.ResponseWriter, r *http.Request, _ *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.IdentifyNode(r.Context(), id); err != nil {
		return err
	}
	return noContent(w)
}

func (s *Server) mapStep(w http.ResponseWriter, r *http.Request, _ *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		LED *int `json:"led"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if err := s.app.MapStep(r.Context(), id, in.LED); err != nil {
		return err
	}
	return noContent(w)
}

func (s *Server) showPlace(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	out, err := s.app.ShowMe(r.Context(), c.actor, id)
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, out)
}

func (s *Server) stopShowing(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	if err := s.app.StopShowing(r.Context(), c.actor, id); err != nil {
		return err
	}
	return noContent(w)
}

func (s *Server) listLit(w http.ResponseWriter, _ *http.Request, _ *call) error {
	return writeJSON(w, http.StatusOK, s.app.Lit())
}
