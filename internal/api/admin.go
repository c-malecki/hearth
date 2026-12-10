package api

import (
	"net"
	"net/http"
	"strings"

	"hearth/internal/app"
	"hearth/internal/domain"
)

// sessionCookie holds a dashboard session's token.
const sessionCookie = "hearth_admin"

var errNotOnHub = &apiError{http.StatusForbidden, "not_on_hub",
	"set Hearth up from the computer it runs on: open http://127.0.0.1:8080/admin there"}

type session struct {
	Person domain.Person `json:"person"`
}

// setCookie gives the browser a session token (an empty token removes it).
func setCookie(w http.ResponseWriter, r *http.Request, token string) {
	ck := &http.Cookie{
		Name: sessionCookie, Value: token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode,
		Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
		MaxAge: int(app.SessionLife.Seconds()),
	}
	if token == "" {
		ck.MaxAge = -1
	}
	http.SetCookie(w, ck)
}

// onHub reports whether a request comes from the computer Hearth runs on, typed straight into
// its browser: a loopback address and host, and nothing in between (tailscale serve and other
// proxies also connect from loopback, but they add forwarding headers or keep the outside host).
func onHub(r *http.Request) bool {
	for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Real-Ip", "Forwarded",
		"Tailscale-User-Login"} {
		if r.Header.Get(h) != "" {
			return false
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		return false
	}
	h := r.Host
	if hh, _, err := net.SplitHostPort(h); err == nil {
		h = hh
	}
	h = strings.Trim(h, "[]")
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// getSession handles GET /admin/session: who's signed in to the dashboard on this browser.
func (s *Server) getSession(w http.ResponseWriter, r *http.Request, c *call) error {
	if !c.admin {
		if _, err := r.Cookie(sessionCookie); err == nil {
			setCookie(w, r, "") // an old cookie
		}
		return app.ErrSignIn
	}
	p, err := s.app.Person(r.Context(), c.actor.PersonID)
	if err != nil {
		return err
	}
	setCookie(w, r, c.token) // keep the cookie as long as the session
	return writeJSON(w, http.StatusOK, session{Person: p})
}

// signIn handles POST /admin/session.
func (s *Server) signIn(w http.ResponseWriter, r *http.Request, _ *call) error {
	var in struct {
		PersonID   domain.ID `json:"personId"`
		Passphrase string    `json:"passphrase"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	token, p, err := s.app.SignIn(r.Context(), in.PersonID, in.Passphrase)
	if err != nil {
		return err
	}
	setCookie(w, r, token)
	return writeJSON(w, http.StatusOK, session{Person: p})
}

// signOut handles DELETE /admin/session.
func (s *Server) signOut(w http.ResponseWriter, r *http.Request, _ *call) error {
	if ck, err := r.Cookie(sessionCookie); err == nil {
		if err := s.app.SignOut(r.Context(), ck.Value); err != nil {
			return err
		}
	}
	setCookie(w, r, "")
	return noContent(w)
}

// setup handles POST /admin/setup: the first admin of a new household, only from the hub itself.
func (s *Server) setup(w http.ResponseWriter, r *http.Request, _ *call) error {
	if !onHub(r) {
		return errNotOnHub
	}
	var in struct {
		Name       string `json:"name"`
		Color      string `json:"color"`
		Passphrase string `json:"passphrase"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	token, p, err := s.app.Setup(r.Context(), in.Name, in.Color, in.Passphrase)
	if err != nil {
		return err
	}
	setCookie(w, r, token)
	return writeJSON(w, http.StatusCreated, session{Person: p})
}

// setPassphrase handles PUT /people/{id}/passphrase.
func (s *Server) setPassphrase(w http.ResponseWriter, r *http.Request, c *call) error {
	id, err := pathID(r, "id")
	if err != nil {
		return err
	}
	var in struct {
		Passphrase string `json:"passphrase"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if err := s.app.SetPassphrase(r.Context(), c.actor, id, in.Passphrase, c.token); err != nil {
		return err
	}
	return noContent(w)
}
