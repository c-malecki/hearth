package app

import (
	"context"
	"testing"

	"hearth/internal/domain"
	"hearth/internal/layout"
	"hearth/internal/store"
)

func item(t *testing.T, a *App, id domain.ID) domain.Item {
	t.Helper()
	var it domain.Item
	err := a.read(context.Background(), func(tx *store.Tx) (err error) {
		it, err = tx.Item(id)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return it
}

func TestItems(t *testing.T) {
	ctx := context.Background()
	a, who := testApp(t)
	k := kitchen(t, a, who)
	hutch := mustAdd(t, a, who, NewPlace{ParentID: k.ID, Kind: domain.Container, Name: "Hutch", Template: "hutch"})
	drawers := layout.Leaves(hutch.Layout)
	left, right := drawers[0].Cell.PlaceID, drawers[1].Cell.PlaceID

	added, err := a.AddItems(ctx, who, left, []string{"Box of hair ties", "", "AA batteries x12"})
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 2 || added[1].Name != "AA batteries" || *added[1].Count != 12 || added[0].Count != nil || added[1].Sort != 1 {
		t.Fatalf("added = %+v", added)
	}

	// Change the count and notes, then move it to the other drawer.
	n := 10
	it, err := a.SaveItem(ctx, who, added[1].ID, ItemChange{PlaceID: left, Name: "AA batteries", Count: &n, Notes: "the good ones"})
	if err != nil || *it.Count != 10 || it.Notes != "the good ones" {
		t.Fatalf("saved %+v %v", it, err)
	}
	if it, err = a.SaveItem(ctx, who, it.ID, ItemChange{PlaceID: right, Name: it.Name, Count: it.Count}); err != nil || it.PlaceID != right {
		t.Fatalf("moved %+v %v", it, err)
	}
	evs, _ := a.Events(ctx, store.EventQuery{Ref: it.Ref(), Limit: 10})
	if len(evs) != 3 || evs[0].Type != "item.moved" || evs[0].Summary != "Moved AA batteries to Right drawer in Hutch" {
		t.Errorf("events = %+v", evs)
	}

	// Items go in compartments, containers, rooms and spots, not floors.
	level := place(t, a, k.ParentID)
	for _, c := range []struct {
		place domain.ID
		ok    bool
	}{{hutch.ID, true}, {k.ID, true}, {level.ID, false}} {
		_, err := a.AddItems(ctx, who, c.place, []string{"Thing"})
		if (err == nil) != c.ok {
			t.Errorf("adding to %d: %v", c.place, err)
		}
	}
	if _, err := a.AddItems(ctx, who, left, []string{" ", ""}); !isInvalid(err, "lines") {
		t.Errorf("nothing to add: %v", err)
	}
	if _, err := a.SaveItem(ctx, who, it.ID, ItemChange{PlaceID: level.ID, Name: "AA batteries"}); !isInvalid(err, "placeId") {
		t.Errorf("moving onto a floor: %v", err)
	}

	// Removing the hutch asks first, counting the items.
	err = a.DeletePlace(ctx, who, hutch.ID, false)
	if !isConflict(err) || err.Error() != "Hutch has 3 items inside it" {
		t.Errorf("removing the hutch: %v", err)
	}
	if err := a.DeleteItem(ctx, who, added[0].ID); err != nil {
		t.Fatal(err)
	}
	// Left: the batteries, the thing loose in the hutch and the one in the kitchen.
	if all, _ := a.Items(ctx); len(all) != 3 {
		t.Errorf("items = %+v", all)
	}
	// Removing the hutch with its contents takes its items too.
	if err := a.DeletePlace(ctx, who, hutch.ID, true); err != nil {
		t.Fatal(err)
	}
	if all, _ := a.Items(ctx); len(all) != 1 || all[0].PlaceID != k.ID {
		t.Errorf("after removing the hutch: %+v", all)
	}
}

func TestNoContainersInsideContainers(t *testing.T) {
	ctx := context.Background()
	a, who := testApp(t)
	k := kitchen(t, a, who)
	hutch := mustAdd(t, a, who, NewPlace{ParentID: k.ID, Kind: domain.Container, Name: "Hutch", Template: "hutch"})
	drawer := layout.Leaves(hutch.Layout)[0].Cell.PlaceID
	for _, parent := range []domain.ID{hutch.ID, drawer} {
		if _, err := a.AddPlace(ctx, who, NewPlace{ParentID: parent, Kind: domain.Container, Name: "Box"}); !isInvalid(err, "parentId") {
			t.Errorf("a box in %d: %v", parent, err)
		}
	}
	// A door's shelves can't be divided again.
	var door, shelf domain.ID
	for _, c := range places(t, a) {
		if c.Name == "Left door" && c.ParentID == hutch.ID {
			door = c.ID
		}
	}
	for _, c := range places(t, a) {
		if c.Name == "Top shelf" && c.ParentID == door {
			shelf = c.ID
		}
	}
	if _, err := a.SaveLayout(ctx, who, shelf, LayoutChange{Layout: domain.Cell{Split: "cols", Sizes: []float64{1, 1},
		Children: []domain.Cell{{Type: domain.Bin}, {Type: domain.Bin}}}}); !isInvalid(err, "layout") {
		t.Errorf("dividing a shelf inside a door: %v", err)
	}
	if _, err := a.SaveLayout(ctx, who, drawer, LayoutChange{Layout: domain.Cell{Split: "cols", Sizes: []float64{1, 1},
		Children: []domain.Cell{{Type: domain.Bin}, {Type: domain.Bin}}}}); err != nil {
		t.Errorf("dividing a drawer: %v", err)
	}
}

func places(t *testing.T, a *App) []domain.Place {
	t.Helper()
	all, err := a.Places(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return all
}
