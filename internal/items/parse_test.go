package items

import "testing"

func TestParseLine(t *testing.T) {
	for _, c := range []struct {
		in    string
		name  string
		count int // -1: none
	}{
		{"Box of hair ties", "Box of hair ties", -1},
		{"AA batteries × 12", "AA batteries", 12},
		{"AA batteries x12", "AA batteries", 12},
		{"AA batteries X 12", "AA batteries", 12},
		{"AA batteries (12)", "AA batteries", 12},
		{"12 AA batteries", "AA batteries", 12},
		{"12x AA batteries", "AA batteries", 12},
		{"  - cat   treats ", "cat treats", -1},
		{"Box", "Box", -1},
		{"x12", "x12", -1},           // just a count: a name, not a count
		{"Room 101", "Room 101", -1}, // a number at the end isn't a count without ×
		{"3M hooks", "3M hooks", -1},
		{"2 3M hooks", "3M hooks", 2},
	} {
		name, count := ParseLine(c.in)
		got := -1
		if count != nil {
			got = *count
		}
		if name != c.name || got != c.count {
			t.Errorf("ParseLine(%q) = %q, %d; want %q, %d", c.in, name, got, c.name, c.count)
		}
	}
}

func TestLines(t *testing.T) {
	if got := Lines("flour\n\n sugar \nbaking soda"); len(got) != 3 || got[1] != "sugar" {
		t.Errorf("lines = %q", got)
	}
	if got := Lines("flour, sugar, baking soda"); len(got) != 3 || got[2] != "baking soda" {
		t.Errorf("commas = %q", got)
	}
}
