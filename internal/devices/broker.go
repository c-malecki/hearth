package devices

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"

	mqtt "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/listeners"
	"github.com/mochi-mqtt/server/v2/packets"

	"hearth/internal/domain"
)

// Handler is what the broker asks of the hub.
type Handler interface {
	// Authenticate checks an adopted node's token.
	Authenticate(hwid, token string) bool
	// Hello is a node saying what it is; adopted says whether it signed in with its token.
	Hello(hwid string, h Hello, adopted bool)
	// Connected and Disconnected follow an adopted node's connection.
	Connected(hwid string)
	Disconnected(hwid string)
}

// Broker is the MQTT broker the hub embeds: nodes connect to it over the network, and the hub
// itself publishes and subscribes through the broker's inline client.
type Broker struct {
	srv  *mqtt.Server
	addr string
}

// StartBroker listens for nodes on addr ("0.0.0.0:1883").
func StartBroker(addr string, h Handler, log *slog.Logger) (*Broker, error) {
	srv := mqtt.New(&mqtt.Options{InlineClient: true, Logger: log.With("part", "mqtt")})
	if err := srv.AddHook(&hook{h: h}, nil); err != nil {
		return nil, err
	}
	if err := srv.AddListener(listeners.NewTCP(listeners.Config{ID: "tcp", Address: addr})); err != nil {
		return nil, err
	}
	hello := func(adopted bool) mqtt.InlineSubFn {
		return func(_ *mqtt.Client, _ packets.Subscription, pk packets.Packet) {
			// hearth/hello/<hwid> or hearth/node/<hwid>/hello: the id is the third part either way.
			hwid := strings.Split(pk.TopicName, "/")[2]
			var m Hello
			if json.Unmarshal(pk.Payload, &m) == nil && domain.ValidHWID(hwid) {
				h.Hello(hwid, m, adopted)
			}
		}
	}
	if err := srv.Subscribe("hearth/hello/+", 1, hello(false)); err != nil {
		return nil, err
	}
	if err := srv.Subscribe("hearth/node/+/hello", 2, hello(true)); err != nil {
		return nil, err
	}
	if err := srv.Serve(); err != nil {
		return nil, err
	}
	return &Broker{srv: srv, addr: addr}, nil
}

// Addr is where the broker listens.
func (b *Broker) Addr() string { return b.addr }

// Send sends an adopted node a command.
func (b *Broker) Send(hwid string, c Command) error { return b.publish(CmdTopic(hwid), c) }

// Pair sends a node that isn't adopted yet its token.
func (b *Broker) Pair(hwid string, c Command) error { return b.publish(PairTopic(hwid), c) }

func (b *Broker) publish(topic string, c Command) error {
	body, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return b.srv.Publish(topic, body, false, 1)
}

// Close stops the broker.
func (b *Broker) Close() error { return b.srv.Close() }

// hook signs nodes in and keeps each to its own topics.
type hook struct {
	mqtt.HookBase
	h Handler
}

func (k *hook) ID() string { return "hearth" }

func (k *hook) Provides(b byte) bool {
	return bytes.Contains([]byte{mqtt.OnConnectAuthenticate, mqtt.OnACLCheck, mqtt.OnSessionEstablished,
		mqtt.OnDisconnect}, []byte{b})
}

// adopted says whether a client signed in as an adopted node (with a username and token).
func adopted(cl *mqtt.Client) bool { return len(cl.Properties.Username) > 0 }

func (k *hook) OnConnectAuthenticate(cl *mqtt.Client, pk packets.Packet) bool {
	id := pk.Connect.ClientIdentifier
	if !domain.ValidHWID(id) {
		return false
	}
	user := string(pk.Connect.Username)
	if user == "" {
		return true // pairing: it may only say hello and wait for its token
	}
	return user == id && k.h.Authenticate(id, string(pk.Connect.Password))
}

func (k *hook) OnACLCheck(cl *mqtt.Client, topic string, write bool) bool {
	if cl.Net.Inline {
		return true
	}
	id := cl.ID
	switch {
	case !adopted(cl) && write:
		return topic == HelloTopic(id)
	case !adopted(cl):
		return topic == PairTopic(id)
	case write:
		return topic == NodeHelloTopic(id)
	default:
		return topic == CmdTopic(id)
	}
}

func (k *hook) OnSessionEstablished(cl *mqtt.Client, _ packets.Packet) {
	if adopted(cl) && !cl.Net.Inline {
		k.h.Connected(cl.ID)
	}
}

func (k *hook) OnDisconnect(cl *mqtt.Client, _ error, _ bool) {
	if adopted(cl) && !cl.Net.Inline {
		k.h.Disconnected(cl.ID)
	}
}
