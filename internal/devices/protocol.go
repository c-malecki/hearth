package devices

import "hearth/internal/domain"

// MQTT topics. <hwid> is the board's id, which is also its MQTT client id.
//
// Pairing (a node not adopted yet connects without a username):
//
//	hearth/hello/<hwid>       node → hub   Hello, every few seconds until it has a token
//	hearth/pair/<hwid>        hub → node   Command{Type: "token"} once an admin adopts it
//
// Adopted (username <hwid>, password the token):
//
//	hearth/node/<hwid>/hello  node → hub   Hello, once on every connect
//	hearth/node/<hwid>/cmd    hub → node   Command: state, identify, map-step, forget
func HelloTopic(hwid string) string     { return "hearth/hello/" + hwid }
func PairTopic(hwid string) string      { return "hearth/pair/" + hwid }
func NodeHelloTopic(hwid string) string { return "hearth/node/" + hwid + "/hello" }
func CmdTopic(hwid string) string       { return "hearth/node/" + hwid + "/cmd" }

// Hello is what a node says about itself.
type Hello struct {
	Firmware string `json:"fw"`
	LEDs     int    `json:"leds"`
}

// Command is a message from the hub to a node.
type Command struct {
	Type string `json:"type"` // state, identify, map-step, forget, token
	// state: every jewel that's lit; any jewel not listed is off.
	LEDs []CommandLED `json:"leds,omitempty"`
	// map-step: the one jewel to light (white) while an admin maps jewels to drawers.
	LED *int `json:"led,omitempty"`
	// token: the node's password from now on.
	Token string `json:"token,omitempty"`
}

// CommandLED is one lit jewel in a state command. MS is how long it stays lit from when the node
// gets the message: nodes don't need a clock, and a lost hub never leaves a jewel lit.
type CommandLED struct {
	LED     int            `json:"led"`
	Pattern domain.Pattern `json:"pattern"`
	Color   string         `json:"color"`
	MS      int64          `json:"ms"`
}
