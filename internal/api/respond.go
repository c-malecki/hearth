package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"hearth/internal/app"
	"hearth/internal/domain"
)

// apiError is an error with its HTTP status and machine-readable code.
type apiError struct {
	status  int
	code    string
	message string
}

func (e *apiError) Error() string { return e.message }

var (
	errNoEndpoint = &apiError{http.StatusNotFound, "no_endpoint", "there's no such API endpoint"}
	errBadJSON    = &apiError{http.StatusBadRequest, "bad_json", "the request body isn't valid JSON for this endpoint"}
	errCrossSite  = &apiError{http.StatusForbidden, "cross_site", "missing the X-Hearth-Client header"}
	errWho        = &apiError{http.StatusUnauthorized, "who", app.ErrNoPerson.Error()}
)

func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}

// noContent answers a request that has nothing to return.
func noContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// writeError turns any error a handler returned into the API's error response.
func (s *Server) writeError(w http.ResponseWriter, r *http.Request, err error) {
	body := struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Field   string `json:"field,omitempty"`
	}{}
	status := http.StatusInternalServerError
	var ae *apiError
	var ve *domain.ValidationError
	var ce *domain.ConflictError
	switch {
	case errors.As(err, &ae):
		status, body.Code, body.Message = ae.status, ae.code, ae.message
	case errors.As(err, &ve):
		status, body.Code, body.Message, body.Field = http.StatusUnprocessableEntity, "invalid", ve.Message, ve.Field
	case errors.As(err, &ce):
		status, body.Code, body.Message = http.StatusConflict, "conflict", ce.Message
	case errors.Is(err, domain.ErrNotFound):
		status, body.Code, body.Message = http.StatusNotFound, "not_found", "that doesn't exist (any more)"
	case errors.Is(err, app.ErrNoPerson):
		status, body.Code, body.Message = errWho.status, errWho.code, errWho.message
	case errors.Is(err, app.ErrSignIn):
		status, body.Code, body.Message = http.StatusUnauthorized, "signin", err.Error()
	case errors.Is(err, app.ErrNotAdmin):
		status, body.Code, body.Message = http.StatusForbidden, "not_admin", err.Error()
	case errors.Is(err, app.ErrNotAdult):
		status, body.Code, body.Message = http.StatusForbidden, "not_adult", err.Error()
	case errors.Is(err, app.ErrBadPassphrase):
		status, body.Code, body.Message, body.Field = http.StatusUnauthorized, "passphrase", err.Error(), "passphrase"
	case errors.Is(err, app.ErrTooManyTries):
		status, body.Code, body.Message = http.StatusTooManyRequests, "locked", err.Error()
	default:
		s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		body.Code, body.Message = "internal", "something went wrong on the server; the details are in its log"
	}
	writeJSON(w, status, map[string]any{"error": body})
}

// maxBody is the largest JSON request accepted (uploads have their own limits).
const maxBody = 1 << 20

// decode reads a JSON request body into v.
func decode(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, maxBody))
	if err := dec.Decode(v); err != nil {
		var ve *domain.ValidationError
		if errors.As(err, &ve) {
			return ve
		}
		var ute *json.UnmarshalTypeError
		if errors.As(err, &ute) && ute.Field != "" {
			return domain.Invalid(ute.Field, "has the wrong type")
		}
		if errors.Is(err, io.EOF) {
			return errBadJSON
		}
		return &apiError{http.StatusBadRequest, "bad_json", "the request body isn't valid JSON: " + err.Error()}
	}
	return nil
}

// pathID reads the {id} in the URL.
func pathID(r *http.Request, name string) (domain.ID, error) {
	n, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || n <= 0 {
		return 0, &apiError{http.StatusNotFound, "not_found", "that doesn't exist"}
	}
	return domain.ID(n), nil
}

// queryID reads an optional id from the query string (0 when absent).
func queryID(r *http.Request, name string) (domain.ID, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n <= 0 {
		return 0, domain.Invalid(name, "must be an id")
	}
	return domain.ID(n), nil
}

// queryInt reads an optional whole number from the query string.
func queryInt(r *http.Request, name string, def int) (int, error) {
	v := r.URL.Query().Get(name)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, domain.Invalid(name, "must be a whole number")
	}
	return n, nil
}
