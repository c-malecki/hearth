package api

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"hearth/internal/app"
	"hearth/internal/store"
)

// testServer is a Hearth server on a fresh database in a temporary folder.
type testServer struct {
	t   *testing.T
	srv *httptest.Server
	who string // X-Hearth-Person to send
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "hearth.db"))
	if err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	a, err := app.New(context.Background(), db, dir, log)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(New(a, log, nil).Handler())
	t.Cleanup(func() {
		srv.Close()
		db.Close()
	})
	return &testServer{t: t, srv: srv}
}

// do sends a request with the client header (and the picked person, when set) and decodes the
// JSON answer into out (when not nil). It returns the status code.
func (ts *testServer) do(method, path string, body any, out any) int {
	ts.t.Helper()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			ts.t.Fatal(err)
		}
		rd = strings.NewReader(string(b))
	}
	req, err := http.NewRequest(method, ts.srv.URL+"/api/v1"+path, rd)
	if err != nil {
		ts.t.Fatal(err)
	}
	req.Header.Set("X-Hearth-Client", "test")
	if ts.who != "" {
		req.Header.Set("X-Hearth-Person", ts.who)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		ts.t.Fatal(err)
	}
	defer res.Body.Close()
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			ts.t.Fatalf("%s %s: decoding: %v", method, path, err)
		}
	}
	return res.StatusCode
}

type apiErr struct {
	Error struct{ Code, Message, Field string } `json:"error"`
}

func TestPeopleFlow(t *testing.T) {
	ts := newTestServer(t)
	var p struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	// Anyone may add the first person.
	if st := ts.do("POST", "/people", map[string]any{"name": "  Sam ", "role": "adult", "color": "#2563EB"}, &p); st != 201 {
		t.Fatalf("adding the first person: status %d", st)
	}
	if p.Name != "Sam" || p.Color != "#2563eb" {
		t.Fatalf("not cleaned: %+v", p)
	}
	// After that, changes need someone picked.
	var e apiErr
	if st := ts.do("POST", "/people", map[string]any{"name": "Robin", "color": "#db2777"}, &e); st != 401 || e.Error.Code != "who" {
		t.Fatalf("adding without a person: status %d, %+v", st, e)
	}
	ts.who = "1"
	if st := ts.do("POST", "/people", map[string]any{"name": "sam", "color": "#db2777"}, &e); st != 409 {
		t.Fatalf("a duplicate name: status %d", st)
	}
	if st := ts.do("POST", "/people", map[string]any{"name": "Kid A", "role": "kid", "color": "green"}, &e); st != 422 || e.Error.Field != "color" {
		t.Fatalf("a bad color: status %d, %+v", st, e)
	}
	if st := ts.do("POST", "/people", map[string]any{"name": "Kid A", "role": "kid", "color": "#16a34a"}, nil); st != 201 {
		t.Fatalf("adding a kid: status %d", st)
	}
	var people []map[string]any
	ts.do("GET", "/people", nil, &people)
	if len(people) != 2 || people[1]["role"] != "kid" {
		t.Fatalf("people = %v", people)
	}
	// A person who doesn't exist can't be picked.
	ts.who = "99"
	if st := ts.do("DELETE", "/people/2", nil, &e); st != 401 {
		t.Fatalf("deleting as nobody: status %d", st)
	}
	ts.who = "1"
	if st := ts.do("DELETE", "/people/2", nil, nil); st != 204 {
		t.Fatalf("deleting: status %d", st)
	}
	var events []map[string]any
	ts.do("GET", "/events?ref=person:2", nil, &events)
	if len(events) != 2 || events[0]["type"] != "person.deleted" || events[1]["summary"] != "Added Kid A" {
		t.Fatalf("events about person 2 = %v", events)
	}
}

func TestChangesNeedTheClientHeader(t *testing.T) {
	ts := newTestServer(t)
	res, err := http.Post(ts.srv.URL+"/api/v1/people", "application/json", strings.NewReader(`{"name":"X","color":"#000000"}`))
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("status %d, want 403", res.StatusCode)
	}
}

func TestStreamDeliversEvents(t *testing.T) {
	ts := newTestServer(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", ts.srv.URL+"/api/v1/stream?topic=events", nil)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if ct := res.Header.Get("Content-Type"); ct != "text/event-stream" {
		t.Fatalf("Content-Type %q", ct)
	}
	lines := bufio.NewScanner(res.Body)
	waitFor := func(prefix string) string {
		for lines.Scan() {
			if strings.HasPrefix(lines.Text(), prefix) {
				return lines.Text()
			}
		}
		t.Fatalf("stream ended before %q: %v", prefix, lines.Err())
		return ""
	}
	waitFor("event: ready")
	waitFor("data: ") // the ready event's own (empty) data
	ts.do("POST", "/people", map[string]any{"name": "Sam", "color": "#2563eb"}, nil)
	line := waitFor("data: ")
	var m struct {
		Topic string
		Data  struct{ Type, Summary string }
	}
	if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &m); err != nil {
		t.Fatal(err)
	}
	if m.Topic != "events" || m.Data.Type != "person.saved" || m.Data.Summary != "Added Sam" {
		t.Fatalf("message = %+v", m)
	}
}

func TestStreamRejectsUnknownTopics(t *testing.T) {
	ts := newTestServer(t)
	var e apiErr
	if st := ts.do("GET", "/stream?topic=secrets", nil, &e); st != 422 {
		t.Fatalf("status %d", st)
	}
}

func TestEveryRouteIsDocumented(t *testing.T) {
	spec := specRoutes(t)
	have := map[string]bool{}
	for _, rt := range (&Server{}).routes() {
		key := rt.method + " " + strings.TrimPrefix(rt.pattern, "/api/v1")
		have[key] = true
		if !spec[key] {
			t.Errorf("%s isn't in openapi.yaml", key)
		}
	}
	for key := range spec {
		if !have[key] {
			t.Errorf("openapi.yaml lists %s, which has no route", key)
		}
	}
}

// specRoutes reads "METHOD /path" pairs from openapi.yaml's paths section: a path is a line
// indented two spaces starting with "/", its methods the lines under it indented four.
func specRoutes(t *testing.T) map[string]bool {
	f, err := os.Open("openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := map[string]bool{}
	inPaths, path := false, ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == "paths:":
			inPaths = true
		case inPaths && line != "" && !strings.HasPrefix(line, " "):
			inPaths = false
		case inPaths && strings.HasPrefix(line, "  /"):
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		case inPaths && path != "" && len(line) > 4 && line[:4] == "    " && line[4] != ' ':
			m := strings.TrimSuffix(strings.TrimSpace(line), ":")
			switch m {
			case "get", "post", "put", "patch", "delete":
				out[strings.ToUpper(m)+" "+path] = true
			}
		}
	}
	return out
}
