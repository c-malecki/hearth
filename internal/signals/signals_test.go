package signals

import (
	"testing"
	"time"

	"hearth/internal/domain"
)

var t0 = time.Date(2026, 12, 12, 17, 30, 0, 0, time.UTC)

func sig(key string, prio int, color string, until time.Duration, targets ...Target) Signal {
	return Signal{Key: key, Targets: targets, Pattern: domain.Breathe, Color: color, Priority: prio, Until: t0.Add(until)}
}

func TestStrongerAndNewerWin(t *testing.T) {
	var s Set
	door := Target{Node: 1, LED: 2}
	drawer := Target{Node: 1, LED: 0}
	s.Put(sig("glow", PriorityGlow, "#aaaaaa", time.Hour, door, drawer))
	s.Put(sig("sam", PriorityFind, "#2563eb", 30*time.Second, door))
	s.Put(sig("robin", PriorityFind, "#db2777", 20*time.Second, door))

	got := s.LEDs(t0)
	if len(got) != 2 || got[0].Target != drawer || got[0].Color != "#aaaaaa" {
		t.Fatalf("leds = %+v", got)
	}
	if got[1].Target != door || got[1].Color != "#db2777" {
		t.Errorf("the door should show Robin's newer find: %+v", got[1])
	}
	// Robin's ends first: Sam's shows again, then the glow.
	if next, _ := s.Next(t0); !next.Equal(t0.Add(20 * time.Second)) {
		t.Errorf("next = %v", next)
	}
	if got := s.LEDs(t0.Add(25 * time.Second)); got[1].Color != "#2563eb" {
		t.Errorf("after Robin's: %+v", got)
	}
	if got := s.LEDs(t0.Add(time.Minute)); got[1].Color != "#aaaaaa" {
		t.Errorf("after both finds: %+v", got)
	}
}

func TestReplaceRemovePrune(t *testing.T) {
	var s Set
	a := Target{Node: 1, LED: 0}
	s.Put(sig("show:12", PriorityFind, "#2563eb", 30*time.Second, a))
	s.Put(sig("show:12", PriorityFind, "#16a34a", 30*time.Second, a)) // shown again by someone else
	if got := s.Active(t0); len(got) != 1 || got[0].Color != "#16a34a" {
		t.Fatalf("active = %+v", got)
	}
	if !s.Remove("show:12") || s.Remove("show:12") {
		t.Error("Remove should say whether there was one")
	}
	s.Put(sig("x", PriorityFind, "#2563eb", time.Second, a))
	if s.Prune(t0) || !s.Prune(t0.Add(time.Second)) || len(s.LEDs(t0)) != 0 {
		t.Error("a signal ends at its until")
	}
	if _, ok := s.Next(t0); ok {
		t.Error("nothing left to end")
	}
	s.Put(sig("y", PriorityFind, "#2563eb", time.Minute, a, Target{Node: 2, LED: 1}))
	s.RemoveNode(1)
	if got := s.LEDs(t0); len(got) != 1 || got[0].Node != 2 {
		t.Errorf("after removing node 1: %+v", got)
	}
}
