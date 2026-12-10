package api

import (
	"errors"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"hearth/internal/app"
	"hearth/internal/domain"
)

// endpoint wraps a handler with the checks its route asks for.
func (s *Server) endpoint(rt route) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := s.identify(r, rt.access)
		if err == nil {
			err = rt.h(w, r, c)
		}
		if err != nil {
			s.writeError(w, r, err)
		}
	})
}

// identify works out who's calling and whether they may use an endpoint with this access.
//
// Every request that changes something must carry the X-Hearth-Client header, which other websites
// can't add without the server's permission (no CORS is ever allowed), so a page elsewhere can't
// make changes through someone's browser. The dashboard's session cookie is also SameSite=Strict.
//
// A valid session cookie makes the caller its admin. Otherwise X-Hearth-Person is the id of the
// person picked on this device (a client app); it must be someone in the household.
func (s *Server) identify(r *http.Request, need access) (*call, error) {
	unsafe := r.Method != http.MethodGet && r.Method != http.MethodHead
	if unsafe && r.Header.Get("X-Hearth-Client") == "" {
		return nil, errCrossSite
	}
	c := &call{}
	if ck, err := r.Cookie(sessionCookie); err == nil && ck.Value != "" {
		p, err := s.app.SessionPerson(r.Context(), ck.Value)
		switch {
		case err == nil:
			c.actor.PersonID, c.admin, c.token = p.ID, true, ck.Value
		case errors.Is(err, app.ErrSignIn): // an old cookie: as if signed out
		default:
			return nil, err
		}
	}
	var role domain.Role
	if !c.admin {
		if v := strings.TrimSpace(r.Header.Get("X-Hearth-Person")); v != "" {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n <= 0 {
				return nil, errWho
			}
			p, err := s.app.Person(r.Context(), domain.ID(n))
			if errors.Is(err, domain.ErrNotFound) {
				return nil, errWho
			}
			if err != nil {
				return nil, err
			}
			c.actor.PersonID, role = p.ID, p.Role
		}
	}
	switch {
	case need == admin && !c.admin && c.actor.PersonID == 0:
		return nil, app.ErrSignIn
	case need == admin && !c.admin:
		return nil, app.ErrNotAdmin
	case need == adult && !c.admin && c.actor.PersonID == 0:
		return nil, errWho
	case need == adult && !c.admin && role != domain.Adult:
		return nil, app.ErrNotAdult
	}
	return c, nil
}

// securityHeaders asks browsers to refuse framing, sniffing and outside scripts.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("X-Frame-Options", "DENY")
		// Naive UI writes its styles at run time, hence 'unsafe-inline' for styles only.
		h.Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; "+
			"img-src 'self' data: blob:; media-src 'self' blob:; connect-src 'self'; font-src 'self' data:; "+
			"frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

// statusWriter remembers the status code for the request log.
type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// logRequests logs each API request (the web app's files aren't worth a line each, and the live
// stream is one long request).
func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)
		if strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/api/v1/stream" {
			s.log.Info("api", "method", r.Method, "path", r.URL.Path, "status", sw.status,
				"ms", time.Since(start).Milliseconds())
		}
	})
}

// recoverer turns a panic into a 500 and a log entry with the stack, instead of a dropped connection.
func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				s.log.Error("panic", "path", r.URL.Path, "panic", v, "stack", string(debug.Stack()))
				s.writeError(w, r, errors.New("panic"))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
