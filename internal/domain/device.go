package domain

import (
	"fmt"
	"strings"
	"time"
)

// A Node is a device the hub drives: for now, a jewel node (an ESP32 with a chain of addressable LED
// "jewels" on one container, each jewel on a drawer or door). Nodes talk to the hub over MQTT (see
// docs/developer/device-protocol.md); a virtual node is one the hub runs itself, for trying things
// out without hardware.
type Node struct {
	ID       ID     `json:"id"`
	HWID     string `json:"hwid"` // the board's own id, from its MAC ("c6-a1b2c3d4e5f6")
	Name     string `json:"name"`
	Virtual  bool   `json:"virtual"`
	LEDs     int    `json:"leds"`    // how many jewels are chained on it
	PlaceID  ID     `json:"placeId"` // the container it's installed on (0: not said yet)
	Firmware string `json:"firmware"`
	// LastSeen is when it last connected or disconnected; Online is filled in by the hub.
	LastSeen  *time.Time `json:"lastSeen"`
	Online    bool       `json:"online"`
	Segments  []Segment  `json:"segments"`
	TokenHash string     `json:"-"`
}

// A Segment says which place one LED marks: a compartment (the drawer it's on), or the container.
type Segment struct {
	LED     int `json:"led"`
	PlaceID ID  `json:"placeId"`
}

// MaxLEDs is the most jewels one node may have.
const MaxLEDs = 64

// Ref is how events refer to the node.
func (n Node) Ref() Ref { return RefOf("node", n.ID) }

// Clean tidies the fields and checks them.
func (n *Node) Clean() error {
	var err error
	if n.Name, err = cleanName("name", n.Name, 60); err != nil {
		return err
	}
	n.HWID = strings.TrimSpace(n.HWID)
	if !ValidHWID(n.HWID) {
		return Invalid("hwid", "a device id is 1 to 40 letters, digits, dashes or underscores")
	}
	if n.LEDs < 1 || n.LEDs > MaxLEDs {
		return Invalid("leds", fmt.Sprintf("a node has 1 to %d jewels", MaxLEDs))
	}
	return nil
}

// ValidHWID says whether s can be a device id: it's used in MQTT topics, so no slashes or wildcards.
func ValidHWID(s string) bool {
	if s == "" || len(s) > 40 {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

// Pattern is how a lit jewel looks.
type Pattern string

const (
	Off     Pattern = "off"
	Glow    Pattern = "glow"    // steady and dim: something here, later
	Breathe Pattern = "breathe" // slowly brighter and dimmer: it's here (Show me)
	Flash   Pattern = "flash"   // quick blinks: over here, now
)
