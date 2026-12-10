// Package api is Hearth's HTTP interface: a JSON API under /api/v1 (described in openapi.yaml,
// next to this file), a live stream of messages (Server-Sent Events, /api/v1/stream) and the web
// app's files for every other path.
//
// Handlers are thin: they decode the request, call one app method and encode the result. They
// return errors instead of writing them; one place (writeError) turns errors into responses, so
// every endpoint reports problems the same way:
//
//	{"error": {"code": "invalid", "message": "enter a name", "field": "name"}}
//
// Cut 1 has no passwords: the browser says who is using it (the "who's using this?" picker) in the
// X-Hearth-Person header, and the server is meant to listen on localhost or a tailnet only.
package api

import (
	"io/fs"
	"log/slog"
	"net/http"

	"hearth/internal/app"
	"hearth/internal/domain"
)

// Server serves the API and the web app.
type Server struct {
	app *app.App
	log *slog.Logger
	web fs.FS // the built web app; nil or empty serves a "not built" page
	// Version is reported by /api/v1/status.
	Version string
}

// New makes a server. web is the built web app (see package webui).
func New(a *app.App, log *slog.Logger, web fs.FS) *Server {
	return &Server{app: a, log: log, web: web, Version: "dev"}
}

// access is what a route needs from the caller.
type access int

const (
	open   access = iota // anyone on the network (reads, the first person, device reports)
	picked               // someone picked in the "who's using this?" picker
)

// call is what a handler knows about who's calling.
type call struct {
	actor domain.Actor
}

type handler func(w http.ResponseWriter, r *http.Request, c *call) error

type route struct {
	method, pattern string
	access          access
	h               handler
}

// routes is every API endpoint. TestEveryRouteIsDocumented (api_test.go) checks they match openapi.yaml.
func (s *Server) routes() []route {
	return []route{
		{"GET", "/api/v1/status", open, s.status},
		{"GET", "/api/v1/stream", open, s.stream},

		{"GET", "/api/v1/people", open, s.listPeople},
		{"POST", "/api/v1/people", open, s.savePerson},
		{"PUT", "/api/v1/people/{id}", picked, s.savePerson},
		{"DELETE", "/api/v1/people/{id}", picked, s.deletePerson},

		{"GET", "/api/v1/events", open, s.listEvents},

		{"GET", "/api/v1/places", open, s.listPlaces},
		{"POST", "/api/v1/places", picked, s.addPlace},
		{"PUT", "/api/v1/places/order", picked, s.reorderPlaces},
		{"PUT", "/api/v1/places/{id}", picked, s.savePlace},
		{"DELETE", "/api/v1/places/{id}", picked, s.deletePlace},
		{"PUT", "/api/v1/places/{id}/layout", picked, s.saveLayout},
		{"POST", "/api/v1/places/{id}/template", picked, s.applyTemplate},
		{"GET", "/api/v1/templates", open, s.listTemplates},

		{"POST", "/api/v1/photos", picked, s.addPhoto},
		{"GET", "/api/v1/photos/{id}", open, s.getPhoto},
	}
}

// Handler is the whole site: the API, then the web app for every other path.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	for _, rt := range s.routes() {
		mux.Handle(rt.method+" "+rt.pattern, s.endpoint(rt))
	}
	mux.Handle("/api/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.writeError(w, r, errNoEndpoint)
	}))
	mux.Handle("/", s.webApp())
	return s.recoverer(s.logRequests(securityHeaders(mux)))
}

func (s *Server) status(w http.ResponseWriter, r *http.Request, _ *call) error {
	people, err := s.app.People(r.Context())
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]any{"version": s.Version, "people": len(people)})
}
