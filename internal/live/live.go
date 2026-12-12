// Package live passes messages from the hub to whoever is watching right now: the console's event
// stream, the virtual house, and (in cut 4) real nodes. A subscriber names the topics it wants;
// Publish never blocks, so a slow subscriber misses messages and is told to resync instead.
//
// Topics:
//
//	events     every logged event (domain.Event)
//	signals    what's lit changed: the signals in force and every lit jewel (app.Lit)
//	nodes      a device node came, went, or changed (the Devices page reloads)
//	node:<id>  what a virtual node's jewels show (devices.VirtualState)
package live

import "sync"

// Message is one thing sent to subscribers.
type Message struct {
	Topic string `json:"topic"`
	Type  string `json:"type"`
	Data  any    `json:"data"`
}

// Sub is one subscriber. Read C until Done is closed.
type Sub struct {
	C      chan Message
	topics map[string]bool
	mu     sync.Mutex
	lagged bool
}

// Lagged reports (and clears) whether messages were dropped because the subscriber fell behind.
func (s *Sub) Lagged() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.lagged
	s.lagged = false
	return l
}

// Broker fans messages out to subscribers.
type Broker struct {
	mu   sync.RWMutex
	subs map[*Sub]struct{}
}

// New makes a broker.
func New() *Broker { return &Broker{subs: map[*Sub]struct{}{}} }

// Subscribe starts receiving the given topics.
func (b *Broker) Subscribe(topics ...string) *Sub {
	s := &Sub{C: make(chan Message, 64), topics: map[string]bool{}}
	for _, t := range topics {
		s.topics[t] = true
	}
	b.mu.Lock()
	b.subs[s] = struct{}{}
	b.mu.Unlock()
	return s
}

// Unsubscribe stops a subscriber.
func (b *Broker) Unsubscribe(s *Sub) {
	b.mu.Lock()
	delete(b.subs, s)
	b.mu.Unlock()
}

// Publish sends m to every subscriber of its topic without waiting.
func (b *Broker) Publish(m Message) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for s := range b.subs {
		if !s.topics[m.Topic] {
			continue
		}
		select {
		case s.C <- m:
		default:
			s.mu.Lock()
			s.lagged = true
			s.mu.Unlock()
		}
	}
}

// Watching reports how many subscribers listen to a topic (the console shows a node as connected
// when something is watching its topic).
func (b *Broker) Watching(topic string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	n := 0
	for s := range b.subs {
		if s.topics[topic] {
			n++
		}
	}
	return n
}
