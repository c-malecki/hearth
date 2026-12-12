package app

import (
	"context"
	"net"
	"testing"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"

	"hearth/internal/devices"
	"hearth/internal/domain"
	"hearth/internal/store"
)

func freeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// eventually waits up to five seconds for ok.
func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestJewelsRoundTrip(t *testing.T) {
	a, sam := testApp(t)
	ctx := context.Background()
	hutch := mustAdd(t, a, sam, NewPlace{Kind: domain.Container, Name: "Hutch", Template: "hutch",
		ParentID: mustAdd(t, a, sam, NewPlace{Kind: domain.Level, Name: "Main floor"}).ID})
	var leftDoor domain.Place
	a.read(ctx, func(tx *store.Tx) error {
		kids, _ := tx.Children(hutch.ID)
		for _, k := range kids {
			if k.Name == "Left door" {
				leftDoor = k
			}
		}
		return nil
	})
	if leftDoor.ID == 0 {
		t.Fatal("the hutch has no left door")
	}

	addr := freeAddr(t)
	stop, err := a.StartDevices(ctx, addr)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()

	// A virtual node says hello and waits; Sam adopts it onto the hutch.
	hwid, err := a.AddVirtualNode(ctx, sam, 4)
	if err != nil {
		t.Fatal(err)
	}
	list := func() NodeList {
		l, err := a.Nodes(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	eventually(t, "the hello", func() bool { l := list(); return len(l.Waiting) == 1 && l.Waiting[0].HWID == hwid })
	if _, err := a.AdoptNode(ctx, sam, NodeAdopt{HWID: "someone-else", Name: "X"}); !isInvalid(err, "hwid") {
		t.Errorf("adopting a device that isn't waiting: %v", err)
	}
	n, err := a.AdoptNode(ctx, sam, NodeAdopt{HWID: hwid, Name: "Hutch jewels", PlaceID: hutch.ID})
	if err != nil {
		t.Fatal(err)
	}
	eventually(t, "the node to sign in with its token", func() bool { l := list(); return len(l.Nodes) == 1 && l.Nodes[0].Online })
	if l := list(); len(l.Waiting) != 0 || !l.Nodes[0].Virtual || l.Nodes[0].Firmware != devices.VirtualFirmware {
		t.Errorf("after adopting: %+v", l)
	}

	// Its third jewel is on the left door. Show me lights it in Sam's color; Clear turns it off.
	if _, err := a.MapLED(ctx, sam, n.ID, 2, leftDoor.ID); err != nil {
		t.Fatal(err)
	}
	other := mustAdd(t, a, sam, NewPlace{Kind: domain.Container, Name: "Pantry", Template: "pantry", ParentID: hutch.ParentID})
	if _, err := a.MapLED(ctx, sam, n.ID, 1, other.ID); !isInvalid(err, "placeId") {
		t.Errorf("mapping a jewel to another container: %v", err)
	}
	jewels := func() []devices.VirtualLED {
		l := list()
		if l.Nodes[0].Jewels == nil {
			return nil
		}
		return l.Nodes[0].Jewels.LEDs
	}
	got, err := a.ShowMe(ctx, sam, leftDoor.ID)
	if err != nil || got.Jewels != 1 {
		t.Fatalf("show me = %+v, %v", got, err)
	}
	eventually(t, "the jewel to light", func() bool {
		j := jewels()
		return len(j) == 1 && j[0].LED == 2 && j[0].Color == "#2563eb" && j[0].Pattern == domain.Breathe
	})
	if lit := a.Lit(); len(lit.Signals) != 1 || lit.Signals[0].PlaceID != leftDoor.ID || len(lit.LEDs) != 1 {
		t.Errorf("lit = %+v", lit)
	}
	if err := a.StopShowing(ctx, sam, leftDoor.ID); err != nil {
		t.Fatal(err)
	}
	eventually(t, "the jewel to go off", func() bool { return len(jewels()) == 0 })

	// Nobody else can listen in or sign in as it.
	spy := paho.NewClient(paho.NewClientOptions().AddBroker("tcp://" + addr).SetClientID("spy"))
	if tok := spy.Connect(); tok.Wait() && tok.Error() != nil {
		t.Fatal(tok.Error())
	}
	heard := make(chan struct{}, 1)
	spy.Subscribe(devices.CmdTopic(hwid), 1, func(paho.Client, paho.Message) { heard <- struct{}{} }).Wait()
	a.ShowMe(ctx, sam, leftDoor.ID)
	select {
	case <-heard:
		t.Error("an anonymous client heard the node's commands")
	case <-time.After(300 * time.Millisecond):
	}
	spy.Disconnect(10)
	fake := paho.NewClient(paho.NewClientOptions().AddBroker("tcp://" + addr).SetClientID(hwid).
		SetUsername(hwid).SetPassword("not the token"))
	if tok := fake.Connect(); tok.Wait() && tok.Error() == nil {
		t.Error("signed in with the wrong token")
		fake.Disconnect(10)
	}

	// Removing it stops it.
	if err := a.RemoveNode(ctx, sam, n.ID); err != nil {
		t.Fatal(err)
	}
	if l := list(); len(l.Nodes) != 0 {
		t.Errorf("after removing: %+v", l)
	}
}

func TestShowMeWithoutJewels(t *testing.T) {
	a, sam := testApp(t)
	ctx := context.Background()
	shed := mustAdd(t, a, sam, NewPlace{Kind: domain.Level, Name: "Shed"})
	got, err := a.ShowMe(ctx, sam, shed.ID)
	if err != nil || got.Jewels != 0 {
		t.Fatalf("show me = %+v, %v", got, err)
	}
	// Still marked as shown, so the dashboard can glow it.
	if lit := a.Lit(); len(lit.Signals) != 1 || lit.Signals[0].Color != "#2563eb" {
		t.Errorf("lit = %+v", lit)
	}
	if _, err := a.ShowMe(ctx, domain.Actor{}, shed.ID); err != ErrNoPerson {
		t.Errorf("without a person: %v", err)
	}
}
