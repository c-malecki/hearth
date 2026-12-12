package devices

import (
	"encoding/json"
	"sync"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"

	"hearth/internal/domain"
)

// IdentifyFor is how long a node blinks when asked to identify itself.
const IdentifyFor = 3 * time.Second

// VirtualLED is one lit jewel of a virtual node.
type VirtualLED struct {
	LED     int            `json:"led"`
	Pattern domain.Pattern `json:"pattern"`
	Color   string         `json:"color"`
}

// VirtualState is what a virtual node's jewels show: its mode ("" normally, "identify" while it
// blinks, "map" while one jewel is lit for mapping) and the lit jewels.
type VirtualState struct {
	Mode string       `json:"mode"`
	LEDs []VirtualLED `json:"leds"`
}

// Virtual is a jewel node the hub runs itself. It's an MQTT client that behaves exactly like the
// real firmware will: it says hello until an admin adopts it, reconnects with the token it's
// given, and lights its (imaginary) jewels as commanded. Its jewels are reported through onChange.
type Virtual struct {
	HWID     string
	LEDs     int
	addr     string
	onChange func(VirtualState)

	mu       sync.Mutex
	token    string
	client   paho.Client
	lit      map[int]litLED
	mode     string
	mapLED   int
	timer    *time.Timer
	stopHelo chan struct{}
	stopped  bool
}

type litLED struct {
	pattern domain.Pattern
	color   string
	until   time.Time
}

// VirtualFirmware is the firmware version virtual nodes report.
const VirtualFirmware = "virtual-1"

// StartVirtual starts a virtual node connecting to the broker at addr. With no token it pairs
// first; with one, it signs straight in.
func StartVirtual(addr, hwid string, leds int, token string, onChange func(VirtualState)) *Virtual {
	v := &Virtual{HWID: hwid, LEDs: leds, addr: addr, onChange: onChange, token: token, lit: map[int]litLED{}}
	go v.run()
	return v
}

// Stop disconnects it for good.
func (v *Virtual) Stop() {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.stopped = true
	v.disconnectLocked()
	if v.timer != nil {
		v.timer.Stop()
	}
}

func (v *Virtual) run() {
	v.mu.Lock()
	token := v.token
	v.mu.Unlock()
	if token == "" {
		v.pair()
	} else {
		v.signIn(token)
	}
}

func (v *Virtual) options() *paho.ClientOptions {
	return paho.NewClientOptions().AddBroker("tcp://" + v.addr).SetClientID(v.HWID).
		SetCleanSession(true).SetKeepAlive(30 * time.Second).SetConnectTimeout(5 * time.Second).
		SetConnectRetry(true).SetConnectRetryInterval(time.Second).SetMaxReconnectInterval(5 * time.Second)
}

func (v *Virtual) disconnectLocked() {
	if v.stopHelo != nil {
		close(v.stopHelo)
		v.stopHelo = nil
	}
	if v.client != nil {
		c := v.client
		v.client = nil
		go c.Disconnect(100)
	}
}

// pair says hello every two seconds until a token arrives on its pairing topic.
func (v *Virtual) pair() {
	hello, _ := json.Marshal(Hello{Firmware: VirtualFirmware, LEDs: v.LEDs})
	stop := make(chan struct{})
	opts := v.options().SetOnConnectHandler(func(c paho.Client) {
		c.Subscribe(PairTopic(v.HWID), 1, func(_ paho.Client, m paho.Message) {
			var cmd Command
			if json.Unmarshal(m.Payload(), &cmd) != nil || cmd.Type != "token" || cmd.Token == "" {
				return
			}
			v.mu.Lock()
			if v.stopped {
				v.mu.Unlock()
				return
			}
			v.token = cmd.Token
			v.disconnectLocked()
			v.mu.Unlock()
			go v.signIn(cmd.Token)
		})
	})
	c := paho.NewClient(opts)
	v.mu.Lock()
	if v.stopped {
		v.mu.Unlock()
		return
	}
	v.client, v.stopHelo = c, stop
	v.mu.Unlock()
	c.Connect()
	go func() {
		t := time.NewTicker(2 * time.Second)
		defer t.Stop()
		for {
			if c.IsConnectionOpen() {
				c.Publish(HelloTopic(v.HWID), 0, false, hello)
			}
			select {
			case <-stop:
				return
			case <-t.C:
			}
		}
	}()
}

// signIn connects as an adopted node and obeys its commands.
func (v *Virtual) signIn(token string) {
	hello, _ := json.Marshal(Hello{Firmware: VirtualFirmware, LEDs: v.LEDs})
	opts := v.options().SetUsername(v.HWID).SetPassword(token).SetAutoReconnect(true).
		SetOnConnectHandler(func(c paho.Client) {
			c.Subscribe(CmdTopic(v.HWID), 1, func(_ paho.Client, m paho.Message) { v.command(m.Payload()) })
			c.Publish(NodeHelloTopic(v.HWID), 1, false, hello)
		})
	c := paho.NewClient(opts)
	v.mu.Lock()
	if v.stopped {
		v.mu.Unlock()
		return
	}
	v.client = c
	v.mu.Unlock()
	c.Connect()
}

func (v *Virtual) command(payload []byte) {
	var cmd Command
	if json.Unmarshal(payload, &cmd) != nil {
		return
	}
	v.mu.Lock()
	now := time.Now()
	switch cmd.Type {
	case "state":
		v.mode = ""
		v.lit = map[int]litLED{}
		for _, l := range cmd.LEDs {
			if l.LED >= 0 && l.LED < v.LEDs && l.Pattern != domain.Off && l.MS > 0 {
				v.lit[l.LED] = litLED{pattern: l.Pattern, color: l.Color, until: now.Add(time.Duration(l.MS) * time.Millisecond)}
			}
		}
	case "identify":
		v.mode = "identify"
		time.AfterFunc(IdentifyFor, func() {
			v.mu.Lock()
			if v.mode == "identify" {
				v.mode = ""
			}
			v.mu.Unlock()
			v.emit()
		})
	case "map-step":
		if cmd.LED != nil {
			v.mode, v.mapLED = "map", *cmd.LED
		}
	case "forget":
		// Removed from the hub: back to pairing, like a real board after a reset.
		v.token, v.mode, v.lit = "", "", map[int]litLED{}
		v.disconnectLocked()
		if !v.stopped {
			go v.pair()
		}
	}
	v.scheduleLocked(now)
	v.mu.Unlock()
	v.emit()
}

// scheduleLocked wakes the node when its next lit jewel runs out.
func (v *Virtual) scheduleLocked(now time.Time) {
	if v.timer != nil {
		v.timer.Stop()
	}
	var next time.Time
	for _, l := range v.lit {
		if next.IsZero() || l.until.Before(next) {
			next = l.until
		}
	}
	if !next.IsZero() {
		v.timer = time.AfterFunc(next.Sub(now)+5*time.Millisecond, func() {
			v.mu.Lock()
			v.scheduleLocked(time.Now())
			v.mu.Unlock()
			v.emit()
		})
	}
}

// State is what its jewels show now.
func (v *Virtual) State() VirtualState {
	v.mu.Lock()
	defer v.mu.Unlock()
	st := VirtualState{Mode: v.mode, LEDs: []VirtualLED{}}
	switch v.mode {
	case "identify":
		for i := range v.LEDs {
			st.LEDs = append(st.LEDs, VirtualLED{LED: i, Pattern: domain.Flash, Color: "#ffffff"})
		}
	case "map":
		st.LEDs = append(st.LEDs, VirtualLED{LED: v.mapLED, Pattern: domain.Glow, Color: "#ffffff"})
	default:
		now := time.Now()
		for i := range v.LEDs {
			if l, ok := v.lit[i]; ok && l.until.After(now) {
				st.LEDs = append(st.LEDs, VirtualLED{LED: i, Pattern: l.pattern, Color: l.color})
			}
		}
	}
	return st
}

func (v *Virtual) emit() {
	if v.onChange != nil {
		v.onChange(v.State())
	}
}
