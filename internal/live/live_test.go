package live

import "testing"

func TestPublishReachesOnlyItsTopic(t *testing.T) {
	b := New()
	ev := b.Subscribe("events")
	node := b.Subscribe("node:1")
	b.Publish(Message{Topic: "events", Type: "event", Data: 1})
	if got := len(ev.C); got != 1 {
		t.Fatalf("events subscriber got %d messages, want 1", got)
	}
	if got := len(node.C); got != 0 {
		t.Fatalf("node subscriber got %d messages, want 0", got)
	}
	if b.Watching("node:1") != 1 || b.Watching("node:2") != 0 {
		t.Fatal("Watching counts are wrong")
	}
	b.Unsubscribe(node)
	if b.Watching("node:1") != 0 {
		t.Fatal("unsubscribed node still watching")
	}
}

func TestSlowSubscriberIsMarkedLagged(t *testing.T) {
	b := New()
	s := b.Subscribe("events")
	for i := 0; i < cap(s.C)+5; i++ {
		b.Publish(Message{Topic: "events", Data: i})
	}
	if !s.Lagged() {
		t.Fatal("expected the full subscriber to be marked lagged")
	}
	if s.Lagged() {
		t.Fatal("Lagged should clear after reading")
	}
}
