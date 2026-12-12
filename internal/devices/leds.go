// Package devices connects the hub to its device nodes: which jewels mark a place (pure), the
// messages and MQTT topics nodes speak (docs/developer/device-protocol.md), the MQTT broker the hub
// embeds, and the virtual node the hub can run for trying things without hardware.
package devices

import (
	"hearth/internal/domain"
	"hearth/internal/signals"
)

// LEDsFor is the jewels that mark a place:
//   - jewels mapped to the place itself (the left door's jewel);
//   - otherwise the jewels mapped to places inside it (all of the hutch's jewels, for the hutch);
//   - otherwise the jewels of the nearest place around it that has some (a shelf inside the left
//     door lights the left door's jewel).
//
// parent gives a place's parent (0 at the top). An empty result means nothing marks it yet.
func LEDsFor(place domain.ID, parent func(domain.ID) domain.ID, nodes []domain.Node) []signals.Target {
	at := func(match func(domain.ID) bool) []signals.Target {
		var out []signals.Target
		for _, n := range nodes {
			for _, s := range n.Segments {
				if s.LED < n.LEDs && match(s.PlaceID) {
					out = append(out, signals.Target{Node: n.ID, LED: s.LED})
				}
			}
		}
		return out
	}
	if t := at(func(p domain.ID) bool { return p == place }); len(t) > 0 {
		return t
	}
	inside := func(p domain.ID) bool {
		for seen := 0; p != 0 && seen < 32; seen++ {
			if p = parent(p); p == place {
				return true
			}
		}
		return false
	}
	if t := at(inside); len(t) > 0 {
		return t
	}
	for p, seen := parent(place), 0; p != 0 && seen < 32; p, seen = parent(p), seen+1 {
		if t := at(func(q domain.ID) bool { return q == p }); len(t) > 0 {
			return t
		}
	}
	return nil
}
