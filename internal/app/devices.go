package app

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"sync"
	"time"

	"hearth/internal/auth"
	"hearth/internal/devices"
	"hearth/internal/domain"
	"hearth/internal/live"
	"hearth/internal/signals"
	"hearth/internal/store"
)

// Device nodes (jewel nodes: an ESP32 with LED jewels on one container) connect to the MQTT
// broker the hub embeds. An admin adopts a node that says hello, which gives it a token to sign in
// with, then maps each of its jewels to a drawer or door. "Show me" on a place lights its jewels in
// your color for ShowFor. What's lit is worked out by package signals; this file keeps the live
// state (who's online, who's waiting to be adopted, what's lit) and sends nodes their state.

// ShowFor is how long Show me lights a place's jewels.
const ShowFor = 30 * time.Second

// waitingFor is how long a node that said hello stays in the "waiting to be adopted" list.
const waitingFor = 30 * time.Second

// deviceBus is how the hub reaches nodes: the MQTT broker (devices.Broker).
type deviceBus interface {
	Send(hwid string, c devices.Command) error
	Pair(hwid string, c devices.Command) error
}

// Waiting is a node that said hello and isn't adopted yet.
type Waiting struct {
	HWID     string    `json:"hwid"`
	Firmware string    `json:"firmware"`
	LEDs     int       `json:"leds"`
	Virtual  bool      `json:"virtual"`
	Seen     time.Time `json:"seen"`
}

// NodeView is a node with what the hub knows about it right now.
type NodeView struct {
	domain.Node
	// Jewels is what a virtual node's jewels show (real nodes can't be seen from here).
	Jewels *devices.VirtualState `json:"jewels,omitempty"`
}

// NodeList is every node, the ones waiting to be adopted, and where nodes connect.
type NodeList struct {
	Nodes   []NodeView `json:"nodes"`
	Waiting []Waiting  `json:"waiting"`
	// MQTT is the address nodes connect to ("" when the broker is off).
	MQTT string `json:"mqtt"`
}

// Lit is what's being shown: the signals in force (for marking places), and every lit jewel.
type Lit struct {
	Signals []signals.Signal `json:"signals"`
	LEDs    []signals.LED    `json:"leds"`
}

type devs struct {
	mu      sync.Mutex
	bus     deviceBus
	addr    string // where virtual nodes connect to the broker
	signals signals.Set
	online  map[string]int     // adopted nodes' open connections, by hwid
	waiting map[string]Waiting // by hwid
	virtual map[string]*devices.Virtual
	vstate  map[string]devices.VirtualState
	sent    map[string]string // the last state sent to each node, to send only changes
	timer   *time.Timer
}

func newDevs() *devs {
	return &devs{online: map[string]int{}, waiting: map[string]Waiting{}, virtual: map[string]*devices.Virtual{},
		vstate: map[string]devices.VirtualState{}, sent: map[string]string{}}
}

// StartDevices starts the MQTT broker on addr (":1883") and the virtual nodes. The returned
// function stops them.
func (a *App) StartDevices(ctx context.Context, addr string) (func(), error) {
	b, err := devices.StartBroker(addr, a, a.log)
	if err != nil {
		return nil, err
	}
	local := addr
	if host, port, err := net.SplitHostPort(addr); err == nil && (host == "" || host == "0.0.0.0" || host == "::") {
		local = net.JoinHostPort("127.0.0.1", port)
	}
	a.dev.mu.Lock()
	a.dev.bus, a.dev.addr = b, local
	a.dev.mu.Unlock()

	// Virtual nodes come back with new tokens: the hub runs them, so it can.
	var nodes []domain.Node
	err = a.write(ctx, domain.Actor{}, func(tx *store.Tx) error {
		all, err := tx.Nodes()
		if err != nil {
			return err
		}
		for _, n := range all {
			if !n.Virtual {
				continue
			}
			token, hash, err := auth.NewToken()
			if err != nil {
				return err
			}
			n.TokenHash = hash
			if err := tx.SaveNode(&n); err != nil {
				return err
			}
			n.TokenHash = token // passed on below, never stored
			nodes = append(nodes, n)
		}
		return nil
	})
	if err != nil {
		b.Close()
		return nil, err
	}
	for _, n := range nodes {
		a.startVirtual(n.HWID, n.LEDs, n.TokenHash)
	}
	return func() {
		a.dev.mu.Lock()
		for _, v := range a.dev.virtual {
			v.Stop()
		}
		a.dev.bus = nil
		if a.dev.timer != nil {
			a.dev.timer.Stop()
		}
		a.dev.mu.Unlock()
		b.Close()
	}, nil
}

func (a *App) startVirtual(hwid string, leds int, token string) {
	a.dev.mu.Lock()
	addr := a.dev.addr
	a.dev.mu.Unlock()
	v := devices.StartVirtual(addr, hwid, leds, token, func(st devices.VirtualState) {
		a.dev.mu.Lock()
		a.dev.vstate[hwid] = st
		a.dev.mu.Unlock()
		var id domain.ID
		a.read(context.Background(), func(tx *store.Tx) error {
			if n, err := tx.NodeByHWID(hwid); err == nil {
				id = n.ID
			}
			return nil
		})
		if id != 0 {
			a.live.Publish(live.Message{Topic: "node:" + id.String(), Type: "jewels", Data: st})
		}
	})
	a.dev.mu.Lock()
	a.dev.virtual[hwid] = v
	a.dev.mu.Unlock()
}

// ---- What the broker asks (devices.Handler) ----

// Authenticate checks an adopted node's token.
func (a *App) Authenticate(hwid, token string) bool {
	var hash string
	a.read(context.Background(), func(tx *store.Tx) error {
		if n, err := tx.NodeByHWID(hwid); err == nil {
			hash = n.TokenHash
		}
		return nil
	})
	return hash != "" && subtle.ConstantTimeCompare([]byte(hash), []byte(auth.TokenHash(token))) == 1
}

// Hello is a node saying what it is: one waiting to be adopted, or an adopted one that connected.
func (a *App) Hello(hwid string, h devices.Hello, adopted bool) {
	leds := min(max(h.LEDs, 1), domain.MaxLEDs)
	if !adopted {
		a.dev.mu.Lock()
		_, known := a.dev.waiting[hwid]
		a.dev.waiting[hwid] = Waiting{HWID: hwid, Firmware: h.Firmware, LEDs: leds, Virtual: a.dev.virtual[hwid] != nil,
			Seen: a.now().UTC()}
		a.dev.mu.Unlock()
		if !known {
			a.nodesChanged()
		}
		return
	}
	changed := false
	a.write(context.Background(), domain.Actor{}, func(tx *store.Tx) error {
		n, err := tx.NodeByHWID(hwid)
		if err != nil || (n.Firmware == h.Firmware && n.LEDs == leds) {
			return err
		}
		n.Firmware, n.LEDs, changed = h.Firmware, leds, true
		if err := tx.ClearSegments(n.ID, leds); err != nil {
			return err
		}
		return tx.SaveNode(&n)
	})
	if changed {
		a.nodesChanged()
	}
}

// Connected marks an adopted node online and sends it what it should show.
func (a *App) Connected(hwid string) {
	a.dev.mu.Lock()
	a.dev.online[hwid]++
	delete(a.dev.waiting, hwid)
	delete(a.dev.sent, hwid) // it starts dark: send its state whatever was sent before
	a.dev.mu.Unlock()
	a.touchNode(hwid)
	a.refreshSignals()
	a.nodesChanged()
}

// Disconnected marks an adopted node offline once its last connection closes.
func (a *App) Disconnected(hwid string) {
	a.dev.mu.Lock()
	if a.dev.online[hwid]--; a.dev.online[hwid] <= 0 {
		delete(a.dev.online, hwid)
	}
	a.dev.mu.Unlock()
	a.touchNode(hwid)
	a.nodesChanged()
}

func (a *App) touchNode(hwid string) {
	a.write(context.Background(), domain.Actor{}, func(tx *store.Tx) error {
		n, err := tx.NodeByHWID(hwid)
		if err != nil {
			return nil
		}
		now := tx.Now()
		n.LastSeen = &now
		return tx.SaveNode(&n)
	})
}

func (a *App) nodesChanged() {
	a.live.Publish(live.Message{Topic: "nodes", Type: "changed", Data: struct{}{}})
}

// ---- Nodes, for the Devices page ----

// Nodes lists the adopted nodes, the ones waiting to be adopted, and where nodes connect.
func (a *App) Nodes(ctx context.Context) (NodeList, error) {
	var nodes []domain.Node
	if err := a.read(ctx, func(tx *store.Tx) (err error) {
		nodes, err = tx.Nodes()
		return err
	}); err != nil {
		return NodeList{}, err
	}
	a.dev.mu.Lock()
	defer a.dev.mu.Unlock()
	out := NodeList{Nodes: []NodeView{}, Waiting: []Waiting{}}
	if a.dev.bus != nil {
		out.MQTT = a.dev.addr
	}
	for _, n := range nodes {
		n.Online = a.dev.online[n.HWID] > 0
		v := NodeView{Node: n}
		if st, ok := a.dev.vstate[n.HWID]; ok && n.Virtual {
			v.Jewels = &st
		}
		out.Nodes = append(out.Nodes, v)
	}
	cutoff := a.now().UTC().Add(-waitingFor)
	for hwid, w := range a.dev.waiting {
		if w.Seen.Before(cutoff) {
			delete(a.dev.waiting, hwid)
			continue
		}
		out.Waiting = append(out.Waiting, w)
	}
	sort.Slice(out.Waiting, func(i, j int) bool { return out.Waiting[i].HWID < out.Waiting[j].HWID })
	return out, nil
}

// NodeAdopt adopts a node that's waiting: what to call it and the container it's on.
type NodeAdopt struct {
	HWID    string    `json:"hwid"`
	Name    string    `json:"name"`
	PlaceID domain.ID `json:"placeId"`
}

// checkContainer checks that id (if set) is a container.
func checkContainer(tx *store.Tx, id domain.ID) error {
	if id == 0 {
		return nil
	}
	p, err := tx.Place(id)
	if err == domain.ErrNotFound || (err == nil && p.Kind != domain.Container) {
		return domain.Invalid("placeId", "a node's jewels go on a container")
	}
	return err
}

// AdoptNode adopts a node that said hello: it's sent a token to sign in with from now on. Adopting
// a node that was adopted before (it was reset) keeps its jewels' mapping.
func (a *App) AdoptNode(ctx context.Context, who domain.Actor, in NodeAdopt) (domain.Node, error) {
	if who.PersonID == 0 {
		return domain.Node{}, ErrNoPerson
	}
	a.dev.mu.Lock()
	w, ok := a.dev.waiting[in.HWID]
	bus := a.dev.bus
	a.dev.mu.Unlock()
	if !ok {
		return domain.Node{}, domain.Invalid("hwid", "that device isn't asking to be adopted: check it's on and connected")
	}
	if bus == nil {
		return domain.Node{}, domain.Invalid("hwid", "devices are turned off on this hub")
	}
	token, hash, err := auth.NewToken()
	if err != nil {
		return domain.Node{}, err
	}
	var n domain.Node
	err = a.write(ctx, who, func(tx *store.Tx) error {
		if err := checkContainer(tx, in.PlaceID); err != nil {
			return err
		}
		n, err = tx.NodeByHWID(in.HWID)
		if err != nil && err != domain.ErrNotFound {
			return err
		}
		n.HWID, n.Name, n.PlaceID, n.LEDs, n.Firmware, n.Virtual, n.TokenHash = in.HWID, in.Name, in.PlaceID, w.LEDs,
			w.Firmware, w.Virtual, hash
		if err := n.Clean(); err != nil {
			return err
		}
		if err := tx.SaveNode(&n); err != nil {
			return err
		}
		if err := tx.ClearSegments(n.ID, n.LEDs); err != nil {
			return err
		}
		summary := "Adopted the device " + n.Name
		if in.PlaceID != 0 {
			if p, err := tx.Place(in.PlaceID); err == nil {
				summary += " on " + p.Name
			}
		}
		_, err := tx.Log("node.adopted", summary, []domain.Ref{n.Ref()}, map[string]any{"hwid": n.HWID})
		return err
	})
	if err != nil {
		return n, err
	}
	a.dev.mu.Lock()
	delete(a.dev.waiting, in.HWID)
	a.dev.mu.Unlock()
	if err := bus.Pair(in.HWID, devices.Command{Type: "token", Token: token}); err != nil {
		return n, err
	}
	a.nodesChanged()
	return n, nil
}

// NodeChange renames a node or moves it to another container (which forgets its jewels' mapping).
type NodeChange struct {
	Name    string    `json:"name"`
	PlaceID domain.ID `json:"placeId"`
}

// SaveNode changes a node's name or container.
func (a *App) SaveNode(ctx context.Context, who domain.Actor, id domain.ID, ch NodeChange) (domain.Node, error) {
	if who.PersonID == 0 {
		return domain.Node{}, ErrNoPerson
	}
	var n domain.Node
	err := a.write(ctx, who, func(tx *store.Tx) (err error) {
		if n, err = tx.Node(id); err != nil {
			return err
		}
		if err := checkContainer(tx, ch.PlaceID); err != nil {
			return err
		}
		moved := n.PlaceID != ch.PlaceID
		n.Name, n.PlaceID = ch.Name, ch.PlaceID
		if err := n.Clean(); err != nil {
			return err
		}
		if err := tx.SaveNode(&n); err != nil {
			return err
		}
		if moved {
			if err := tx.ClearSegments(n.ID, 0); err != nil {
				return err
			}
			n.Segments = []domain.Segment{}
		}
		_, err = tx.Log("node.saved", "Changed the device "+n.Name, []domain.Ref{n.Ref()}, nil)
		return err
	})
	if err == nil {
		a.nodesChanged()
	}
	return n, err
}

// MapLED says which drawer or door one of a node's jewels is on: a compartment of its container,
// or the container itself. Place 0 unmaps it.
func (a *App) MapLED(ctx context.Context, who domain.Actor, id domain.ID, led int, place domain.ID) (domain.Node, error) {
	if who.PersonID == 0 {
		return domain.Node{}, ErrNoPerson
	}
	var n domain.Node
	err := a.write(ctx, who, func(tx *store.Tx) (err error) {
		if n, err = tx.Node(id); err != nil {
			return err
		}
		if led < 0 || led >= n.LEDs {
			return domain.Invalid("led", fmt.Sprintf("%s has jewels 1 to %d", n.Name, n.LEDs))
		}
		what := "nothing"
		if place != 0 {
			if n.PlaceID == 0 {
				return domain.Invalid("placeId", "say which container "+n.Name+" is on first")
			}
			p, err := tx.Place(place)
			if err != nil {
				return domain.Invalid("placeId", "that place doesn't exist")
			}
			if !within(tx, p, n.PlaceID) {
				return domain.Invalid("placeId", "a jewel marks its own container or one of its drawers or doors")
			}
			what = p.Name
		}
		if err := tx.SetSegment(n.ID, led, place); err != nil {
			return err
		}
		if n, err = tx.Node(id); err != nil {
			return err
		}
		_, err = tx.Log("node.mapped", fmt.Sprintf("Jewel %d of %s marks %s", led+1, n.Name, what), []domain.Ref{n.Ref()}, nil)
		return err
	})
	if err == nil {
		a.nodesChanged()
	}
	return n, err
}

// within says whether p is the container c or inside it.
func within(tx *store.Tx, p domain.Place, c domain.ID) bool {
	for seen := 0; seen < 32; seen++ {
		if p.ID == c {
			return true
		}
		if p.ParentID == 0 {
			return false
		}
		var err error
		if p, err = tx.Place(p.ParentID); err != nil {
			return false
		}
	}
	return false
}

// RemoveNode removes an adopted node. A real one is told to forget its token (it goes back to
// waiting to be adopted); a virtual one stops.
func (a *App) RemoveNode(ctx context.Context, who domain.Actor, id domain.ID) error {
	if who.PersonID == 0 {
		return ErrNoPerson
	}
	var n domain.Node
	err := a.write(ctx, who, func(tx *store.Tx) (err error) {
		if n, err = tx.Node(id); err != nil {
			return err
		}
		if err := tx.DeleteNode(id); err != nil {
			return err
		}
		_, err = tx.Log("node.removed", "Removed the device "+n.Name, []domain.Ref{n.Ref()}, nil)
		return err
	})
	if err != nil {
		return err
	}
	a.dev.mu.Lock()
	bus := a.dev.bus
	v := a.dev.virtual[n.HWID]
	delete(a.dev.virtual, n.HWID)
	delete(a.dev.vstate, n.HWID)
	delete(a.dev.sent, n.HWID)
	a.dev.signals.RemoveNode(n.ID)
	a.dev.mu.Unlock()
	if v != nil {
		v.Stop()
	} else if bus != nil {
		bus.Send(n.HWID, devices.Command{Type: "forget"})
	}
	a.refreshSignals()
	a.nodesChanged()
	return nil
}

// AddVirtualNode starts a virtual node with some jewels. It says hello like a real one and waits
// to be adopted. It returns its id.
func (a *App) AddVirtualNode(ctx context.Context, who domain.Actor, leds int) (string, error) {
	if who.PersonID == 0 {
		return "", ErrNoPerson
	}
	if leds < 1 || leds > domain.MaxLEDs {
		return "", domain.Invalid("leds", fmt.Sprintf("a node has 1 to %d jewels", domain.MaxLEDs))
	}
	a.dev.mu.Lock()
	on := a.dev.bus != nil
	a.dev.mu.Unlock()
	if !on {
		return "", domain.Invalid("leds", "devices are turned off on this hub")
	}
	b := make([]byte, 3)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	hwid := "virtual-" + hex.EncodeToString(b)
	a.startVirtual(hwid, leds, "")
	return hwid, nil
}

// node loads a node and the bus to reach it.
func (a *App) nodeAndBus(ctx context.Context, id domain.ID) (domain.Node, deviceBus, error) {
	var n domain.Node
	err := a.read(ctx, func(tx *store.Tx) (err error) {
		n, err = tx.Node(id)
		return err
	})
	a.dev.mu.Lock()
	bus := a.dev.bus
	online := a.dev.online[n.HWID] > 0
	a.dev.mu.Unlock()
	if err == nil && (bus == nil || !online) {
		err = domain.Invalid("id", n.Name+" isn't connected")
	}
	return n, bus, err
}

// IdentifyNode makes a node blink all its jewels for a few seconds.
func (a *App) IdentifyNode(ctx context.Context, id domain.ID) error {
	n, bus, err := a.nodeAndBus(ctx, id)
	if err != nil {
		return err
	}
	return bus.Send(n.HWID, devices.Command{Type: "identify"})
}

// MapStep lights only one of a node's jewels (white), for mapping jewels to drawers; nil goes back
// to what it should show.
func (a *App) MapStep(ctx context.Context, id domain.ID, led *int) error {
	n, bus, err := a.nodeAndBus(ctx, id)
	if err != nil {
		return err
	}
	if led == nil {
		a.dev.mu.Lock()
		delete(a.dev.sent, n.HWID)
		a.dev.mu.Unlock()
		a.refreshSignals()
		return nil
	}
	if *led < 0 || *led >= n.LEDs {
		return domain.Invalid("led", fmt.Sprintf("%s has jewels 1 to %d", n.Name, n.LEDs))
	}
	a.dev.mu.Lock()
	delete(a.dev.sent, n.HWID) // whatever it showed is gone; the next state must be sent
	a.dev.mu.Unlock()
	return bus.Send(n.HWID, devices.Command{Type: "map-step", LED: led})
}

// ---- Show me ----

// Showing is the answer to Show me: how many jewels lit, and until when.
type Showing struct {
	Jewels int       `json:"jewels"`
	Until  time.Time `json:"until"`
}

func showKey(place domain.ID) string { return "show:" + place.String() }

// ShowMe lights the jewels that mark a place in the asker's color for ShowFor. With no jewels
// there yet, the place is still marked as shown (the dashboard glows it on the map).
func (a *App) ShowMe(ctx context.Context, who domain.Actor, placeID domain.ID) (Showing, error) {
	if who.PersonID == 0 {
		return Showing{}, ErrNoPerson
	}
	var sig signals.Signal
	err := a.write(ctx, who, func(tx *store.Tx) error {
		p, err := tx.Place(placeID)
		if err != nil {
			return err
		}
		person, err := tx.Person(who.PersonID)
		if err != nil {
			return err
		}
		all, err := tx.Places()
		if err != nil {
			return err
		}
		parents := make(map[domain.ID]domain.ID, len(all))
		for _, q := range all {
			parents[q.ID] = q.ParentID
		}
		nodes, err := tx.Nodes()
		if err != nil {
			return err
		}
		sig = signals.Signal{Key: showKey(p.ID), PlaceID: p.ID, PersonID: person.ID,
			Targets: devices.LEDsFor(p.ID, func(id domain.ID) domain.ID { return parents[id] }, nodes),
			Pattern: domain.Breathe, Color: person.Color, Priority: signals.PriorityFind, Until: tx.Now().Add(ShowFor)}
		_, err = tx.Log("place.shown", person.Name+" showed "+describe(tx, p), []domain.Ref{p.Ref()},
			map[string]any{"jewels": len(sig.Targets)})
		return err
	})
	if err != nil {
		return Showing{}, err
	}
	a.dev.mu.Lock()
	a.dev.signals.Put(sig)
	a.dev.mu.Unlock()
	a.refreshSignals()
	return Showing{Jewels: len(sig.Targets), Until: sig.Until}, nil
}

// StopShowing turns off Show me on a place.
func (a *App) StopShowing(ctx context.Context, who domain.Actor, placeID domain.ID) error {
	if who.PersonID == 0 {
		return ErrNoPerson
	}
	a.dev.mu.Lock()
	a.dev.signals.Remove(showKey(placeID))
	a.dev.mu.Unlock()
	a.refreshSignals()
	return nil
}

// Lit is what's being shown now.
func (a *App) Lit() Lit {
	a.dev.mu.Lock()
	defer a.dev.mu.Unlock()
	now := a.now().UTC()
	a.dev.signals.Prune(now)
	return Lit{Signals: a.dev.signals.Active(now), LEDs: a.dev.signals.LEDs(now)}
}

// refreshSignals sends every connected node that shows something different its new state,
// publishes what's lit for the dashboard, and wakes up again when the next signal ends.
func (a *App) refreshSignals() {
	var nodes []domain.Node
	a.read(context.Background(), func(tx *store.Tx) (err error) {
		nodes, err = tx.Nodes()
		return err
	})
	a.dev.mu.Lock()
	now := a.now().UTC()
	a.dev.signals.Prune(now)
	leds := a.dev.signals.LEDs(now)
	lit := Lit{Signals: a.dev.signals.Active(now), LEDs: leds}
	type send struct {
		hwid string
		cmd  devices.Command
	}
	var out []send
	for _, n := range nodes {
		cmd := devices.Command{Type: "state", LEDs: []devices.CommandLED{}}
		key := ""
		for _, l := range leds {
			if l.Node != n.ID || l.LED >= n.LEDs {
				continue
			}
			cmd.LEDs = append(cmd.LEDs, devices.CommandLED{LED: l.LED, Pattern: l.Pattern, Color: l.Color,
				MS: l.Until.Sub(now).Milliseconds()})
			key += fmt.Sprintf("%d %s %s %s;", l.LED, l.Pattern, l.Color, l.Until.Format(time.RFC3339))
		}
		if last, ok := a.dev.sent[n.HWID]; a.dev.online[n.HWID] > 0 && (!ok || last != key) && a.dev.bus != nil {
			a.dev.sent[n.HWID] = key
			out = append(out, send{n.HWID, cmd})
		}
	}
	bus := a.dev.bus
	if a.dev.timer != nil {
		a.dev.timer.Stop()
		a.dev.timer = nil
	}
	if next, ok := a.dev.signals.Next(now); ok {
		a.dev.timer = time.AfterFunc(next.Sub(now)+10*time.Millisecond, a.refreshSignals)
	}
	a.dev.mu.Unlock()
	for _, s := range out {
		if err := bus.Send(s.hwid, s.cmd); err != nil {
			a.log.Warn("sending a node its state", "node", s.hwid, "err", err)
		}
	}
	body, _ := json.Marshal(lit)
	a.live.Publish(live.Message{Topic: "signals", Type: "lit", Data: json.RawMessage(body)})
}
