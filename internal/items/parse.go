// Package items has the pure logic for items: reading what someone typed into a name and a count.
package items

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	// "AA batteries × 12", "AA batteries x12", "AA batteries *12", "AA batteries (12)"
	trailing = regexp.MustCompile(`(?i)^(.*?)\s*(?:[×x*]\s*(\d+)|\((\d+)\))$`)
	// "12 AA batteries", "12x AA batteries", "12 × AA batteries"
	leading = regexp.MustCompile(`(?i)^(\d+)\s*(?:[×x*]\s+|\s)(.+)$`)
)

// ParseLine reads one typed line as an item's name and count (nil when it has none). Empty lines
// give an empty name.
func ParseLine(line string) (name string, count *int) {
	line = strings.Join(strings.Fields(line), " ")
	line = strings.TrimLeft(line, "-•* ")
	if m := trailing.FindStringSubmatch(line); m != nil && strings.TrimSpace(m[1]) != "" {
		n := m[2]
		if n == "" {
			n = m[3]
		}
		if c, err := strconv.Atoi(n); err == nil {
			return strings.TrimSpace(m[1]), &c
		}
	}
	if m := leading.FindStringSubmatch(line); m != nil {
		if c, err := strconv.Atoi(m[1]); err == nil {
			return strings.TrimSpace(m[2]), &c
		}
	}
	return line, nil
}

// Lines splits pasted text into item lines: one per line, or comma-separated on one line.
func Lines(text string) []string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		parts := []string{l}
		if !strings.Contains(text, "\n") {
			parts = strings.Split(l, ",")
		}
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}
