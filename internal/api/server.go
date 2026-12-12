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
// Two kinds of caller:
//   - the admin dashboard: an admin signs in with a passphrase and the browser keeps a session
//     cookie (hearth_admin). Changing the house's structure needs it.
//   - client apps (from cut 2): the browser says who is using it (the "who's using this?" picker)
//     in the X-Hearth-Person header, which is enough for an adult to change items.
//
// The server is meant to listen on localhost or a tailnet only.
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
	open  access = iota // anyone on the network (reads, the stream, signing in, device reports)
	adult               // an adult picked in a client, or an admin signed in to the dashboard (items)
	admin               // an admin signed in to the dashboard (the house's structure, people, devices)
)

// call is what a handler knows about who's calling.
type call struct {
	actor domain.Actor
	admin bool   // signed in to the dashboard
	token string // the dashboard session's token, when signed in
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

		{"GET", "/api/v1/admin/session", open, s.getSession},
		{"POST", "/api/v1/admin/session", open, s.signIn},
		{"DELETE", "/api/v1/admin/session", open, s.signOut},
		{"POST", "/api/v1/admin/setup", open, s.setup},

		{"GET", "/api/v1/people", open, s.listPeople},
		{"POST", "/api/v1/people", admin, s.savePerson},
		{"PUT", "/api/v1/people/{id}", admin, s.savePerson},
		{"DELETE", "/api/v1/people/{id}", admin, s.deletePerson},
		{"PUT", "/api/v1/people/{id}/passphrase", admin, s.setPassphrase},

		{"GET", "/api/v1/events", open, s.listEvents},

		{"GET", "/api/v1/places", open, s.listPlaces},
		{"POST", "/api/v1/places", admin, s.addPlace},
		{"PUT", "/api/v1/places/order", admin, s.reorderPlaces},
		{"PUT", "/api/v1/places/{id}", admin, s.savePlace},
		{"DELETE", "/api/v1/places/{id}", admin, s.deletePlace},
		{"PUT", "/api/v1/places/{id}/layout", admin, s.saveLayout},
		{"POST", "/api/v1/places/{id}/template", admin, s.applyTemplate},
		{"PUT", "/api/v1/places/{id}/plan", admin, s.savePlan},
		{"GET", "/api/v1/templates", open, s.listTemplates},

		{"GET", "/api/v1/items", open, s.listItems},
		{"POST", "/api/v1/places/{id}/items", adult, s.addItems},
		{"PUT", "/api/v1/items/{id}", adult, s.saveItem},
		{"DELETE", "/api/v1/items/{id}", adult, s.deleteItem},

		{"POST", "/api/v1/places/{id}/show", adult, s.showPlace},
		{"DELETE", "/api/v1/places/{id}/show", adult, s.stopShowing},
		{"GET", "/api/v1/signals", open, s.listLit},

		{"GET", "/api/v1/nodes", open, s.listNodes},
		{"POST", "/api/v1/nodes", admin, s.adoptNode},
		{"POST", "/api/v1/nodes/virtual", admin, s.addVirtualNode},
		{"PUT", "/api/v1/nodes/{id}", admin, s.saveNode},
		{"DELETE", "/api/v1/nodes/{id}", admin, s.deleteNode},
		{"PUT", "/api/v1/nodes/{id}/leds/{led}", admin, s.mapLED},
		{"POST", "/api/v1/nodes/{id}/identify", admin, s.identifyNode},
		{"POST", "/api/v1/nodes/{id}/map-step", admin, s.mapStep},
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
	setup, err := s.app.SetupNeeded(r.Context())
	if err != nil {
		return err
	}
	return writeJSON(w, http.StatusOK, map[string]any{
		"version": s.Version, "people": len(people), "setupNeeded": setup, "onHub": onHub(r),
	})
}
