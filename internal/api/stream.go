package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"hearth/internal/domain"
)

// streamPing is how often an idle stream sends a comment, so proxies keep it open and the browser
// notices a dead connection.
var streamPing = 25 * time.Second

// stream sends live messages as Server-Sent Events: GET /api/v1/stream?topic=events&topic=node:3.
// Each message is one `data:` line of JSON (live.Message). When the client falls behind and misses
// messages, it gets an `event: resync` and should reload what it shows.
func (s *Server) stream(w http.ResponseWriter, r *http.Request, _ *call) error {
	topics := r.URL.Query()["topic"]
	if len(topics) == 0 {
		return domain.Invalid("topic", "name at least one topic")
	}
	for _, t := range topics {
		if !validTopic(t) {
			return domain.Invalid("topic", fmt.Sprintf("%q isn't a topic (events, signals, nodes, node:<id>)", t))
		}
	}
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{}) // the server's write timeout would end the stream
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	sub := s.app.Live().Subscribe(topics...)
	defer s.app.Live().Unsubscribe(sub)
	// Say hello once subscribed, so a client (or test) knows nothing published from now on is missed.
	fmt.Fprint(w, "retry: 2000\nevent: ready\ndata: {}\n\n")
	if err := rc.Flush(); err != nil {
		return nil
	}

	ping := time.NewTicker(streamPing)
	defer ping.Stop()
	for {
		select {
		case <-r.Context().Done():
			return nil
		case m := <-sub.C:
			if sub.Lagged() {
				fmt.Fprint(w, "event: resync\ndata: {}\n\n")
			}
			b, err := json.Marshal(m)
			if err != nil {
				s.log.Error("stream: encoding a message", "err", err)
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", b)
		case <-ping.C:
			if sub.Lagged() {
				fmt.Fprint(w, "event: resync\ndata: {}\n\n")
			}
			fmt.Fprint(w, ": ping\n\n")
		}
		if err := rc.Flush(); err != nil {
			return nil // the client went away
		}
	}
}

func validTopic(t string) bool {
	switch t {
	case "events", "signals", "nodes":
		return true
	}
	if n, ok := strings.CutPrefix(t, "node:"); ok {
		id, err := strconv.ParseInt(n, 10, 64)
		return err == nil && id > 0
	}
	return false
}
