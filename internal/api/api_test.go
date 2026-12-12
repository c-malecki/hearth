package api

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"hearth/internal/app"
	"hearth/internal/auth"
	"hearth/internal/store"
)

func init() { auth.Iterations = 1000 } // fast hashes for tests

// testServer is a Hearth server on a fresh database in a temporary folder. Its client keeps
// cookies, like a browser on the dashboard.
type testServer struct {
	t      *testing.T
	srv    *httptest.Server
	client *http.Client
	who    string            // X-Hearth-Person to send
	header map[string]string // more headers to send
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
	jar, _ := cookiejar.New(nil)
	return &testServer{t: t, srv: srv, client: &http.Client{Jar: jar}, header: map[string]string{}}
}

// anotherBrowser is a client on the same server without the dashboard's cookie.
func (ts *testServer) anotherBrowser() *testServer {
	jar, _ := cookiejar.New(nil)
	return &testServer{t: ts.t, srv: ts.srv, client: &http.Client{Jar: jar}, header: map[string]string{}}
}

// setup makes Sam the first admin, signed in on this client.
func (ts *testServer) setup() {
	ts.t.Helper()
	if st := ts.do("POST", "/admin/setup", map[string]any{"name": "Sam", "color": "#2563eb", "passphrase": "sam's passphrase"}, nil); st != 201 {
		ts.t.Fatalf("setup: status %d", st)
	}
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
	for k, v := range ts.header {
		req.Header.Set(k, v)
	}
	res, err := ts.client.Do(req)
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

func TestSetupAndPeople(t *testing.T) {
	ts := newTestServer(t)
	var st struct {
		SetupNeeded, OnHub bool
	}
	ts.do("GET", "/status", nil, &st)
	if !st.SetupNeeded || !st.OnHub {
		t.Fatalf("a new server's status: %+v", st)
	}
	var e apiErr
	if code := ts.do("POST", "/people", map[string]any{"name": "Robin", "color": "#db2777"}, &e); code != 401 || e.Error.Code != "signin" {
		t.Fatalf("adding someone before setup: status %d, %+v", code, e)
	}
	// Setup only from the hub itself: not through a proxy such as tailscale serve.
	ts.header["X-Forwarded-For"] = "100.64.0.7"
	if code := ts.do("POST", "/admin/setup", map[string]any{"name": "Sam", "passphrase": "sam's passphrase"}, &e); code != 403 || e.Error.Code != "not_on_hub" {
		t.Fatalf("setup through a proxy: status %d, %+v", code, e)
	}
	delete(ts.header, "X-Forwarded-For")
	ts.setup()
	var sess struct {
		Person struct {
			ID    int
			Name  string
			Admin bool
		}
	}
	if code := ts.do("GET", "/admin/session", nil, &sess); code != 200 || sess.Person.Name != "Sam" || !sess.Person.Admin {
		t.Fatalf("the session after setup: status %d, %+v", code, sess)
	}
	if code := ts.do("POST", "/admin/setup", map[string]any{"name": "Robin", "passphrase": "robin's passphrase"}, &e); code != 409 {
		t.Fatalf("a second setup: status %d", code)
	}

	// The admin manages people.
	var p struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Color string `json:"color"`
	}
	if code := ts.do("POST", "/people", map[string]any{"name": "  Robin ", "role": "adult", "color": "#DB2777"}, &p); code != 201 {
		t.Fatalf("adding Robin: status %d", code)
	}
	if p.Name != "Robin" || p.Color != "#db2777" {
		t.Fatalf("not cleaned: %+v", p)
	}
	if code := ts.do("POST", "/people", map[string]any{"name": "sam", "color": "#db2777"}, &e); code != 409 {
		t.Fatalf("a duplicate name: status %d", code)
	}
	if code := ts.do("POST", "/people", map[string]any{"name": "Kid A", "role": "kid", "color": "green"}, &e); code != 422 || e.Error.Field != "color" {
		t.Fatalf("a bad color: status %d, %+v", code, e)
	}
	if code := ts.do("POST", "/people", map[string]any{"name": "Kid A", "role": "kid", "color": "#16a34a"}, &p); code != 201 {
		t.Fatalf("adding a kid: status %d", code)
	}
	kid := p.ID
	var people []map[string]any
	ts.do("GET", "/people", nil, &people)
	if len(people) != 3 || people[0]["admin"] != true || people[0]["hasPassphrase"] != true || people[2]["role"] != "kid" {
		t.Fatalf("people = %v", people)
	}
	if code := ts.do("DELETE", "/people/"+itoa(kid), nil, nil); code != 204 {
		t.Fatalf("removing the kid: status %d", code)
	}
	var events []map[string]any
	ts.do("GET", "/events?ref=person:"+itoa(kid), nil, &events)
	if len(events) != 2 || events[0]["type"] != "person.deleted" || events[1]["summary"] != "Added Kid A" {
		t.Fatalf("events about the kid = %v", events)
	}
}

func TestAccessLevels(t *testing.T) {
	ts := newTestServer(t)
	ts.setup()
	var p struct{ ID int }
	ts.do("POST", "/people", map[string]any{"name": "Robin", "color": "#db2777"}, &p)
	robin := itoa(p.ID)
	ts.do("POST", "/people", map[string]any{"name": "Kid A", "role": "kid", "color": "#16a34a"}, &p)
	kid := itoa(p.ID)
	room := map[string]any{"kind": "level", "name": "Main floor"}

	client := ts.anotherBrowser() // a client app: no dashboard cookie
	var e apiErr
	cases := []struct {
		who          string
		method, path string
		body         any
		status       int
		code         string
	}{
		{"", "POST", "/places", room, 401, "signin"},
		{robin, "POST", "/places", room, 403, "not_admin"},
		{kid, "POST", "/places", room, 403, "not_admin"},
		{robin, "PUT", "/people/" + robin, map[string]any{"name": "Robin", "color": "#db2777", "admin": true}, 403, "not_admin"},
		{robin, "PUT", "/places/1/plan", map[string]any{"bounds": map[string]any{"w": 100, "h": 100}}, 403, "not_admin"},
		{"", "POST", "/places/1/items", map[string]any{"lines": []string{"Tape"}}, 401, "who"},
		{kid, "POST", "/places/1/items", map[string]any{"lines": []string{"Tape"}}, 403, "not_adult"},
		{"99", "PUT", "/items/1", map[string]any{"name": "Tape"}, 401, "who"},
		{kid, "POST", "/places/1/show", nil, 403, "not_adult"},
		{robin, "POST", "/nodes", map[string]any{"hwid": "c6-1", "name": "X"}, 403, "not_admin"},
		{robin, "POST", "/nodes/virtual", map[string]any{"leds": 4}, 403, "not_admin"},
		{robin, "PUT", "/nodes/1/leds/0", map[string]any{"placeId": 1}, 403, "not_admin"},
		{robin, "POST", "/nodes/1/identify", nil, 403, "not_admin"},
		{robin, "DELETE", "/nodes/1", nil, 403, "not_admin"},
	}
	for _, c := range cases {
		client.who = c.who
		e = apiErr{}
		if code := client.do(c.method, c.path, c.body, &e); code != c.status || e.Error.Code != c.code {
			t.Errorf("%s %s as %q: status %d %q, want %d %q", c.method, c.path, c.who, code, e.Error.Code, c.status, c.code)
		}
	}
	// The admin's session is enough, with or without a picked person.
	if code := ts.do("POST", "/places", room, nil); code != 201 {
		t.Errorf("the admin adding a level: status %d", code)
	}
	var kitchen struct{ ID int }
	ts.do("POST", "/places", map[string]any{"kind": "room", "name": "Kitchen", "parentId": 1}, &kitchen)
	// An adult picked in a client changes items, but not the house.
	client.who = robin
	var added []struct {
		ID    int
		Name  string
		Count *int
	}
	if code := client.do("POST", "/places/"+itoa(kitchen.ID)+"/items", map[string]any{"lines": []string{"Tape x3", "Scissors"}}, &added); code != 201 ||
		len(added) != 2 || added[0].Name != "Tape" || *added[0].Count != 3 || added[1].Count != nil {
		t.Fatalf("Robin adding items: status %d, %+v", code, added)
	}
	if code := client.do("PUT", "/items/"+itoa(added[0].ID), map[string]any{"placeId": kitchen.ID, "name": "Tape", "count": 2}, nil); code != 200 {
		t.Errorf("Robin changing an item: status %d", code)
	}
	if code := client.do("DELETE", "/items/"+itoa(added[1].ID), nil, nil); code != 204 {
		t.Errorf("Robin removing an item: status %d", code)
	}
	// An adult can Show me; anyone can see what's lit and which devices there are.
	var shown struct{ Jewels int }
	if code := client.do("POST", "/places/"+itoa(kitchen.ID)+"/show", nil, &shown); code != 200 || shown.Jewels != 0 {
		t.Errorf("Robin showing the kitchen: status %d, %+v", code, shown)
	}
	var lit struct{ Signals []map[string]any }
	if code := client.do("GET", "/signals", nil, &lit); code != 200 || len(lit.Signals) != 1 || lit.Signals[0]["color"] != "#db2777" {
		t.Errorf("what's lit: status %d, %+v", code, lit)
	}
	var nodes struct{ Nodes, Waiting []any }
	if code := client.do("GET", "/nodes", nil, &nodes); code != 200 || nodes.Nodes == nil || nodes.Waiting == nil {
		t.Errorf("the devices: status %d, %+v", code, nodes)
	}
	var all []map[string]any
	client.do("GET", "/items", nil, &all)
	if len(all) != 1 || all[0]["count"] != float64(2) {
		t.Errorf("items = %v", all)
	}
}

func TestSignInAndOut(t *testing.T) {
	ts := newTestServer(t)
	ts.setup()
	ts.do("POST", "/people", map[string]any{"name": "Robin", "color": "#db2777"}, nil)
	laptop := ts.anotherBrowser()
	var e apiErr
	if code := laptop.do("GET", "/admin/session", nil, &e); code != 401 || e.Error.Code != "signin" {
		t.Fatalf("not signed in: status %d %+v", code, e)
	}
	if code := laptop.do("POST", "/admin/session", map[string]any{"personId": 1, "passphrase": "guess"}, &e); code != 401 || e.Error.Code != "passphrase" {
		t.Fatalf("a wrong passphrase: status %d %+v", code, e)
	}
	// Robin isn't an admin, so has no passphrase to sign in with.
	if code := laptop.do("POST", "/admin/session", map[string]any{"personId": 2, "passphrase": "sam's passphrase"}, &e); code != 401 {
		t.Fatalf("Robin signing in: status %d", code)
	}
	if code := laptop.do("POST", "/admin/session", map[string]any{"personId": 1, "passphrase": "sam's passphrase"}, nil); code != 200 {
		t.Fatalf("signing in: status %d", code)
	}
	if code := laptop.do("POST", "/places", map[string]any{"kind": "level", "name": "Upstairs"}, nil); code != 201 {
		t.Fatalf("a change after signing in: status %d", code)
	}
	// Changing the passphrase on the laptop signs the PC's browser out, not the laptop.
	if code := laptop.do("PUT", "/people/1/passphrase", map[string]any{"passphrase": "short"}, &e); code != 422 {
		t.Fatalf("a short passphrase: status %d", code)
	}
	if code := laptop.do("PUT", "/people/1/passphrase", map[string]any{"passphrase": "a newer passphrase"}, nil); code != 204 {
		t.Fatalf("changing the passphrase: status %d", code)
	}
	if code := ts.do("GET", "/admin/session", nil, nil); code != 401 {
		t.Fatalf("the other browser after the change: status %d", code)
	}
	if code := laptop.do("GET", "/admin/session", nil, nil); code != 200 {
		t.Fatalf("this browser after the change: status %d", code)
	}
	if code := laptop.do("DELETE", "/admin/session", nil, nil); code != 204 {
		t.Fatalf("signing out: status %d", code)
	}
	if code := laptop.do("POST", "/places", map[string]any{"kind": "level", "name": "Attic"}, &e); code != 401 || e.Error.Code != "signin" {
		t.Fatalf("a change after signing out: status %d %+v", code, e)
	}
}

func TestOnHub(t *testing.T) {
	req := func(remote, host string, hdr ...string) *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr, r.Host = remote, host
		for i := 0; i+1 < len(hdr); i += 2 {
			r.Header.Set(hdr[i], hdr[i+1])
		}
		return r
	}
	for _, c := range []struct {
		r    *http.Request
		want bool
	}{
		{req("127.0.0.1:5555", "127.0.0.1:8080"), true},
		{req("[::1]:5555", "localhost:8080"), true},
		{req("[::1]:5555", "[::1]:8080"), true},
		{req("192.168.1.20:5555", "192.168.1.5:8080"), false},
		{req("127.0.0.1:5555", "hub.tail1234.ts.net"), false},
		{req("127.0.0.1:5555", "127.0.0.1:8080", "X-Forwarded-For", "100.64.0.7"), false},
		{req("127.0.0.1:5555", "127.0.0.1:8080", "Tailscale-User-Login", "someone"), false},
	} {
		if got := onHub(c.r); got != c.want {
			t.Errorf("onHub(%s, host %s, %v) = %v", c.r.RemoteAddr, c.r.Host, c.r.Header, got)
		}
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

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
	ts.setup()
	line := waitFor("data: ")
	var m struct {
		Topic string
		Data  struct{ Type, Summary string }
	}
	if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &m); err != nil {
		t.Fatal(err)
	}
	if m.Topic != "events" || m.Data.Type != "admin.setup" || m.Data.Summary != "Set up Hearth with Sam as admin" {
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
