package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"sort"
	"testing"

	"hearth/internal/domain"
	"hearth/internal/layout"
	"hearth/internal/store"
)

// testApp is an App on a fresh database with one person, Sam, the admin, picked.
func testApp(t *testing.T) (*App, domain.Actor) {
	t.Helper()
	a, _ := testAppEmpty(t)
	_, sam, err := a.Setup(context.Background(), "Sam", "#2563eb", "test passphrase")
	if err != nil {
		t.Fatal(err)
	}
	return a, domain.Actor{PersonID: sam.ID}
}

// testAppEmpty is an App on a fresh database with nobody in it.
func testAppEmpty(t *testing.T) (*App, string) {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "hearth.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	a, err := New(context.Background(), db, dir, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return a, dir
}

func mustAdd(t *testing.T, a *App, who domain.Actor, np NewPlace) domain.Place {
	t.Helper()
	p, err := a.AddPlace(context.Background(), who, np)
	if err != nil {
		t.Fatalf("adding %s: %v", np.Name, err)
	}
	return p
}

// childNames lists the names of a place's children, in order.
func childNames(t *testing.T, a *App, id domain.ID) []string {
	t.Helper()
	all, err := a.Places(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var kids []domain.Place
	for _, p := range all {
		if p.ParentID == id {
			kids = append(kids, p)
		}
	}
	sort.SliceStable(kids, func(i, j int) bool { return kids[i].Sort < kids[j].Sort })
	out := []string{}
	for _, k := range kids {
		out = append(out, k.Name)
	}
	return out
}

func place(t *testing.T, a *App, id domain.ID) domain.Place {
	t.Helper()
	var p domain.Place
	err := a.read(context.Background(), func(tx *store.Tx) (err error) {
		p, err = tx.Place(id)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func same(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// kitchen makes Main floor › Kitchen and returns the kitchen.
func kitchen(t *testing.T, a *App, who domain.Actor) domain.Place {
	main := mustAdd(t, a, who, NewPlace{Kind: domain.Level, Name: "Main floor"})
	return mustAdd(t, a, who, NewPlace{ParentID: main.ID, Kind: domain.Room, Name: "Kitchen"})
}

func TestTemplateMakesCompartmentsAndInteriors(t *testing.T) {
	a, who := testApp(t)
	k := kitchen(t, a, who)
	hutch := mustAdd(t, a, who, NewPlace{ParentID: k.ID, Kind: domain.Container, Name: "Hutch", Template: "hutch"})
	if got := childNames(t, a, hutch.ID); !same(got, []string{"Left drawer", "Right drawer", "Left door", "Right door"}) {
		t.Fatalf("hutch compartments = %q", got)
	}
	if hutch.Icon == "" || hutch.Size == nil || hutch.Size.W != 40 || hutch.Template != "hutch" {
		t.Errorf("template details not applied: %+v", hutch)
	}
	// Every storage leaf names its compartment.
	for _, l := range layout.Leaves(hutch.Layout) {
		if l.Cell.PlaceID == 0 {
			t.Errorf("leaf %v has no compartment", l.Path)
		}
	}
	// The doors open onto two shelves each.
	leftDoor := layout.Leaves(hutch.Layout)[2].Cell.PlaceID
	if got := childNames(t, a, leftDoor); !same(got, []string{"Top shelf", "Bottom shelf"}) {
		t.Errorf("left door's interior = %q", got)
	}
}

func TestRemovingACompartmentMovesItsContentsUp(t *testing.T) {
	ctx := context.Background()
	a, who := testApp(t)
	k := kitchen(t, a, who)
	shelf := mustAdd(t, a, who, NewPlace{ParentID: k.ID, Kind: domain.Container, Name: "Pantry", Template: "shelves"})
	var kept []domain.ID
	for _, l := range layout.Leaves(shelf.Layout)[1:] {
		kept = append(kept, l.Cell.PlaceID)
	}
	top := layout.Leaves(shelf.Layout)[0].Cell.PlaceID
	snacks, err := a.AddItems(ctx, who, top, []string{"Snack bin", "Crackers x3"})
	if err != nil {
		t.Fatal(err)
	}

	// Take the top shelf out of the layout.
	root := *shelf.Layout
	if !layout.RemoveLeaf(&root, top) {
		t.Fatal("not removed")
	}
	res, err := a.SaveLayout(ctx, who, shelf.ID, LayoutChange{Layout: root})
	if err != nil {
		t.Fatal(err)
	}
	if res.Moved != 2 {
		t.Errorf("moved %d, want 2", res.Moved)
	}
	for _, it := range snacks {
		if got := item(t, a, it.ID).PlaceID; got != shelf.ID {
			t.Errorf("%s is in %d, want the pantry itself (%d)", it.Name, got, shelf.ID)
		}
	}
	// Four shelves are left, renamed by position.
	if got := childNames(t, a, shelf.ID); !same(got, []string{"Top shelf", "Shelf 2", "Shelf 3", "Bottom shelf"}) {
		t.Errorf("pantry = %q", got)
	}
	// The surviving shelves kept their compartments.
	for _, l := range layout.Leaves(res.Place.Layout) {
		found := false
		for _, id := range kept {
			if id == l.Cell.PlaceID {
				found = true
			}
		}
		if !found {
			t.Errorf("shelf %d is new; it should have kept its compartment", l.Cell.PlaceID)
		}
	}
}

func TestSplittingKeepsTheCompartmentInTheFirstPart(t *testing.T) {
	ctx := context.Background()
	a, who := testApp(t)
	k := kitchen(t, a, who)
	box := mustAdd(t, a, who, NewPlace{ParentID: k.ID, Kind: domain.Container, Name: "Junk drawer organizer"})
	first := box.Layout.PlaceID
	if first == 0 {
		t.Fatal("a blank container should have one compartment")
	}
	root := domain.Cell{Split: "cols", Sizes: []float64{1, 1, 1}, Children: []domain.Cell{
		{Type: domain.Bin, PlaceID: first}, {Type: domain.Bin}, {Type: domain.Bin},
	}}
	res, err := a.SaveLayout(ctx, who, box.ID, LayoutChange{Layout: root, View: domain.TopView})
	if err != nil {
		t.Fatal(err)
	}
	if res.Place.View != domain.TopView {
		t.Error("view not changed")
	}
	ls := layout.Leaves(res.Place.Layout)
	if ls[0].Cell.PlaceID != first || ls[1].Cell.PlaceID == 0 || ls[2].Cell.PlaceID == 0 {
		t.Errorf("compartments = %d, %d, %d", ls[0].Cell.PlaceID, ls[1].Cell.PlaceID, ls[2].Cell.PlaceID)
	}
	if got := childNames(t, a, box.ID); !same(got, []string{"Left bin", "Middle bin", "Right bin"}) {
		t.Errorf("names = %q", got)
	}
}

func TestRenamingACompartment(t *testing.T) {
	ctx := context.Background()
	a, who := testApp(t)
	k := kitchen(t, a, who)
	d := mustAdd(t, a, who, NewPlace{ParentID: k.ID, Kind: domain.Container, Name: "Dresser", Template: "dresser"})
	ls := layout.Leaves(d.Layout)
	top := place(t, a, ls[0].Cell.PlaceID)
	if _, err := a.SavePlace(ctx, who, top.ID, PlaceChange{ParentID: d.ID, Name: "Socks", Aliases: []string{"sock drawer"}}); err != nil {
		t.Fatal(err)
	}
	// The other top drawer is now the only unnamed one in its row… and the leaf remembers the name.
	if got := childNames(t, a, d.ID); got[0] != "Socks" {
		t.Errorf("names = %q", got)
	}
	if leaf := layout.FindLeaf(place(t, a, d.ID).Layout, top.ID); leaf == nil || leaf.Name != "Socks" {
		t.Errorf("leaf = %+v", leaf)
	}
	// Clearing the name goes back to the automatic one.
	if _, err := a.SavePlace(ctx, who, top.ID, PlaceChange{ParentID: d.ID, Name: ""}); err != nil {
		t.Fatal(err)
	}
	if got := place(t, a, top.ID).Name; got != "Top-left drawer" {
		t.Errorf("automatic name = %q", got)
	}
}

func TestMovesAndDeletes(t *testing.T) {
	ctx := context.Background()
	a, who := testApp(t)
	k := kitchen(t, a, who)
	main := place(t, a, k.ParentID)
	garage := mustAdd(t, a, who, NewPlace{Kind: domain.Level, Name: "Garage"})
	g := mustAdd(t, a, who, NewPlace{ParentID: garage.ID, Kind: domain.Room, Name: "Garage"})
	shelf := mustAdd(t, a, who, NewPlace{ParentID: k.ID, Kind: domain.Container, Name: "Rack", Template: "shelves"})

	// Containers move between rooms…
	if _, err := a.SavePlace(ctx, who, shelf.ID, PlaceChange{ParentID: g.ID, Name: "Rack"}); err != nil {
		t.Fatal(err)
	}
	// …but not into themselves, and kinds must fit.
	inner := layout.Leaves(shelf.Layout)[0].Cell.PlaceID
	var ve *domain.ValidationError
	if _, err := a.SavePlace(ctx, who, shelf.ID, PlaceChange{ParentID: inner, Name: "Rack"}); !errors.As(err, &ve) {
		t.Errorf("moving into itself: %v", err)
	}
	if _, err := a.SavePlace(ctx, who, k.ID, PlaceChange{ParentID: g.ID, Name: "Kitchen"}); !errors.As(err, &ve) {
		t.Errorf("a room in a room: %v", err)
	}
	if _, err := a.AddPlace(ctx, who, NewPlace{ParentID: shelf.ID, Kind: domain.Compartment, Name: "x"}); !errors.As(err, &ve) {
		t.Errorf("adding a compartment directly: %v", err)
	}
	// Deleting a room with things in it needs withContents.
	var ce *domain.ConflictError
	if err := a.DeletePlace(ctx, who, g.ID, false); !errors.As(err, &ce) {
		t.Fatalf("deleting a full room: %v", err)
	}
	if err := a.DeletePlace(ctx, who, g.ID, true); err != nil {
		t.Fatal(err)
	}
	all, _ := a.Places(ctx)
	for _, p := range all {
		if p.ID == shelf.ID || p.ID == inner {
			t.Errorf("%s survived its room", p.Name)
		}
	}
	// Removing one compartment takes its leaf out of the layout.
	hutch := mustAdd(t, a, who, NewPlace{ParentID: k.ID, Kind: domain.Container, Name: "Hutch", Template: "hutch"})
	drawer := layout.Leaves(hutch.Layout)[0].Cell.PlaceID
	if err := a.DeletePlace(ctx, who, drawer, false); err != nil {
		t.Fatal(err)
	}
	if got := childNames(t, a, hutch.ID); !same(got, []string{"Drawer", "Left door", "Right door"}) {
		t.Errorf("hutch after removing a drawer = %q", got)
	}
	// Reordering levels.
	if err := a.ReorderPlaces(ctx, who, 0, []domain.ID{garage.ID, main.ID}); err != nil {
		t.Fatal(err)
	}
	if got := childNames(t, a, 0); !same(got, []string{"Garage", "Main floor"}) {
		t.Errorf("levels = %q", got)
	}
}

func TestDemoHouse(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "hearth.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a, _ := New(ctx, db, dir, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err := a.SeedDemo(ctx); err != nil {
		t.Fatal(err)
	}
	all, _ := a.Places(ctx)
	var hutch *domain.Place
	for i := range all {
		if all[i].Name == "Hutch" {
			hutch = &all[i]
		}
	}
	if hutch == nil || len(hutch.Aliases) != 1 || hutch.Aliases[0] != "pet pantry" {
		t.Fatalf("hutch = %+v", hutch)
	}
	if got := childNames(t, a, 0); !same(got, []string{"House", "Garage", "Yard"}) {
		t.Errorf("the top = %q", got)
	}
	// Every floor is drawn, with everything on it in its place (SeedDemo checks nothing moved).
	for _, p := range all {
		switch {
		case p.Kind == domain.Level && (p.Geometry == nil || len(p.Shapes) == 0):
			t.Errorf("%s has no plan", p.Name)
		case (p.Kind == domain.Room || p.Kind == domain.Spot) && p.Geometry == nil:
			t.Errorf("%s isn't drawn", p.Name)
		}
	}
	if hutch.Geometry == nil || hutch.Geometry.Front != domain.Right || hutch.Geometry.W != 18 {
		t.Errorf("the hutch stands at %+v, want 18 wide facing right", hutch.Geometry)
	}
}
