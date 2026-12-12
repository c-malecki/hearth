// Package signals decides what every LED jewel shows. A signal asks for a pattern and color on some
// jewels until a time ("Show me" breathes the left door's jewel in Sam's color for 30 seconds).
// When two signals want the same jewel, the stronger one wins (finding something beats a waiting
// glow); between equals, the newer one. Signals end by themselves. Pure: the app holds a Set,
// sends the result to the nodes and re-resolves when the next signal ends.
package signals

import (
	"slices"
	"time"

	"hearth/internal/domain"
)

// Priorities: higher wins a jewel.
const (
	PriorityGlow = 1 // something here for later
	PriorityFind = 2 // Show me: it's here
)

// Target is one jewel: an LED on a node.
type Target struct {
	Node domain.ID `json:"nodeId"`
	LED  int       `json:"led"`
}

// Signal is one request to light jewels. A signal can have no jewels (nothing mapped yet): it
// still says the place is being shown, so the dashboard can mark it.
type Signal struct {
	Key      string         `json:"key"` // one signal per key: showing a place again replaces it
	PlaceID  domain.ID      `json:"placeId"`
	PersonID domain.ID      `json:"personId"`
	Targets  []Target       `json:"-"`
	Pattern  domain.Pattern `json:"pattern"`
	Color    string         `json:"color"`
	Priority int            `json:"-"`
	Until    time.Time      `json:"until"`
}

// LED is what one jewel shows now, and until when.
type LED struct {
	Target
	Pattern domain.Pattern `json:"pattern"`
	Color   string         `json:"color"`
	Until   time.Time      `json:"until"`
}

// Set is the signals in force. It isn't safe for concurrent use.
type Set struct {
	list []Signal // oldest first
}

// Put adds a signal, replacing any with the same key.
func (s *Set) Put(sig Signal) {
	s.Remove(sig.Key)
	s.list = append(s.list, sig)
}

// Remove ends the signal with a key, saying whether there was one.
func (s *Set) Remove(key string) bool {
	n := len(s.list)
	s.list = slices.DeleteFunc(s.list, func(x Signal) bool { return x.Key == key })
	return len(s.list) != n
}

// RemoveNode drops a node's jewels from every signal (the node was removed or remapped).
func (s *Set) RemoveNode(node domain.ID) {
	for i := range s.list {
		s.list[i].Targets = slices.DeleteFunc(slices.Clone(s.list[i].Targets), func(t Target) bool { return t.Node == node })
	}
}

// Prune drops the signals that have ended by now, saying whether any did.
func (s *Set) Prune(now time.Time) bool {
	n := len(s.list)
	s.list = slices.DeleteFunc(s.list, func(x Signal) bool { return !x.Until.After(now) })
	return len(s.list) != n
}

// Active lists the signals still in force at now, oldest first.
func (s *Set) Active(now time.Time) []Signal {
	out := []Signal{}
	for _, x := range s.list {
		if x.Until.After(now) {
			out = append(out, x)
		}
	}
	return out
}

// LEDs resolves what every jewel shows at now: for each jewel, the strongest signal on it, and the
// newest of equals. Jewels with no signal aren't listed (they're off). Sorted by node, then LED.
func (s *Set) LEDs(now time.Time) []LED {
	best := map[Target]int{} // jewel → index of its winning signal
	for i, x := range s.list {
		if !x.Until.After(now) {
			continue
		}
		for _, t := range x.Targets {
			if j, ok := best[t]; !ok || x.Priority >= s.list[j].Priority {
				best[t] = i
			}
		}
	}
	out := make([]LED, 0, len(best))
	for t, i := range best {
		x := s.list[i]
		out = append(out, LED{Target: t, Pattern: x.Pattern, Color: x.Color, Until: x.Until})
	}
	slices.SortFunc(out, func(a, b LED) int {
		if a.Node != b.Node {
			return int(a.Node - b.Node)
		}
		return a.LED - b.LED
	})
	return out
}

// Next is when the next signal still in force at now ends; false when none is.
func (s *Set) Next(now time.Time) (time.Time, bool) {
	var next time.Time
	for _, x := range s.list {
		if x.Until.After(now) && (next.IsZero() || x.Until.Before(next)) {
			next = x.Until
		}
	}
	return next, !next.IsZero()
}
