package devices

import (
	"testing"

	"hearth/internal/domain"
	"hearth/internal/signals"
)

func TestLEDsFor(t *testing.T) {
	// The hutch (1) has a left drawer (2), a left door (3) with a top shelf (4) inside, and a right
	// door (5). Its node has a jewel on the drawer and one on the left door; the pantry (9) has none.
	parents := map[domain.ID]domain.ID{1: 100, 2: 1, 3: 1, 4: 3, 5: 1, 9: 100}
	parent := func(id domain.ID) domain.ID { return parents[id] }
	nodes := []domain.Node{{ID: 7, LEDs: 4, Segments: []domain.Segment{{LED: 0, PlaceID: 2}, {LED: 2, PlaceID: 3},
		{LED: 9, PlaceID: 5}}}} // LED 9 is past the node's end: ignored
	tests := []struct {
		place domain.ID
		want  []signals.Target
	}{
		{3, []signals.Target{{Node: 7, LED: 2}}},                    // its own jewel
		{1, []signals.Target{{Node: 7, LED: 0}, {Node: 7, LED: 2}}}, // the hutch: all of its jewels
		{4, []signals.Target{{Node: 7, LED: 2}}},                    // a shelf inside the door: the door's
		{5, nil},                                                    // the right door's only jewel is past the end
		{9, nil},
	}
	for _, tt := range tests {
		got := LEDsFor(tt.place, parent, nodes)
		if len(got) != len(tt.want) {
			t.Errorf("place %d: %v, want %v", tt.place, got, tt.want)
			continue
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("place %d: %v, want %v", tt.place, got, tt.want)
			}
		}
	}
}
