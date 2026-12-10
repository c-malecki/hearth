package domain

import (
	"encoding/json"
	"strings"
	"time"
)

// Ref points at any record across subsystems: "place:12", "item:40", "node:3", "person:1". Events,
// search results and answers use refs so each part of the app can show what it knows about.
type Ref string

// RefOf makes a ref.
func RefOf(kind string, id ID) Ref { return Ref(kind + ":" + id.String()) }

// Kind is the part before the colon ("place").
func (r Ref) Kind() string {
	k, _, _ := strings.Cut(string(r), ":")
	return k
}

// Event is one thing that happened, digital or physical: a place was edited, someone asked where
// the cat food is, a cabinet door opened. The event log is the household's history and feeds the
// console's live stream.
type Event struct {
	ID       ID              `json:"id"`
	At       time.Time       `json:"at"`
	PersonID ID              `json:"personId"`
	Type     string          `json:"type"`
	Summary  string          `json:"summary"`
	Refs     []Ref           `json:"refs"`
	Data     json.RawMessage `json:"data,omitempty"`
}
