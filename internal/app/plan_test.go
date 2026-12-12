package app

import (
	"context"
	"testing"

	"hearth/internal/domain"
)

func box(x, y, w, h float64) *domain.Geometry {
	return &domain.Geometry{Shape: domain.Rect, X: x, Y: y, W: w, H: h}
}

func TestDrawingAFloorPlan(t *testing.T) {
	a, sam := testApp(t)
	ctx := context.Background()
	house := mustAdd(t, a, sam, NewPlace{Kind: domain.Building, Name: "House"})
	main := mustAdd(t, a, sam, NewPlace{ParentID: house.ID, Kind: domain.Level, Name: "Main floor"})
	kitchen := mustAdd(t, a, sam, NewPlace{ParentID: main.ID, Kind: domain.Room, Name: "Kitchen"})
	dining := mustAdd(t, a, sam, NewPlace{ParentID: main.ID, Kind: domain.Room, Name: "Dining room"})
	bedroom := mustAdd(t, a, sam, NewPlace{ParentID: main.ID, Kind: domain.Room, Name: "Bedroom"}) // never drawn
	hutch := mustAdd(t, a, sam, NewPlace{ParentID: kitchen.ID, Kind: domain.Container, Name: "Hutch", Template: "hutch"})
	dresser := mustAdd(t, a, sam, NewPlace{ParentID: bedroom.ID, Kind: domain.Container, Name: "Dresser", Template: "dresser"})

	res, err := a.SavePlan(ctx, sam, main.ID, PlanChange{
		Bounds: domain.Geometry{W: 480, H: 360},
		Shapes: []domain.PlanShape{
			{Key: "s1", Label: "Stairs", Geometry: *box(400, 0, 40, 120)},
			{Key: "s2", Label: "Couch", Solid: true, Geometry: *box(200, 200, 84, 36)},
		},
		Places: []PlanPlace{
			{ID: kitchen.ID, Geometry: box(0, 0, 180, 144)},
			{ID: dining.ID, Geometry: box(180, 0, 180, 144)},
			{ID: hutch.ID, Geometry: box(20, 100, 48, 18)},
			{Key: "n1", Kind: domain.Container, Name: "Pantry", Template: "pantry", Geometry: box(100, 0, 36, 24)},
			{Key: "n2", Kind: domain.Spot, Name: "Cat bowl", Geometry: &domain.Geometry{Shape: domain.Ellipse, X: 300, Y: 120, W: 18, H: 18}},
			{Key: "n3", Kind: domain.Room, Name: "Hall", Geometry: box(0, 144, 360, 60)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Added) != 3 || res.Level.Geometry.W != 480 || len(res.Level.Shapes) != 2 {
		t.Fatalf("result = %+v", res)
	}
	if lv := place(t, a, main.ID); lv.Shapes[0].Solid || !lv.Shapes[1].Solid {
		t.Errorf("only the couch should be solid: %+v", lv.Shapes)
	}
	if p := place(t, a, res.Added["n1"]); p.ParentID != kitchen.ID || p.Template != "pantry" {
		t.Errorf("the new pantry is in %d (template %q), want the kitchen", p.ParentID, p.Template)
	}
	if p := place(t, a, res.Added["n2"]); p.ParentID != dining.ID {
		t.Errorf("the cat bowl is in %d, want the dining room", p.ParentID)
	}
	if p := place(t, a, res.Added["n3"]); p.ParentID != main.ID || p.Kind != domain.Room {
		t.Errorf("the hall = %+v", p)
	}
	if len(res.Moved) != 0 {
		t.Errorf("moved = %v", res.Moved)
	}

	// Dragging the hutch into the dining room moves it there, with what's inside.
	res, err = a.SavePlan(ctx, sam, main.ID, PlanChange{Bounds: domain.Geometry{W: 480, H: 360},
		Places: []PlanPlace{{ID: hutch.ID, Geometry: box(250, 20, 48, 18)}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Moved) != 1 || res.Moved[0] != "Hutch → Dining room" {
		t.Fatalf("moved = %v", res.Moved)
	}
	if p := place(t, a, hutch.ID); p.ParentID != dining.ID || p.Geometry.X != 250 {
		t.Fatalf("the hutch = %+v", p)
	}
	// The plan save didn't forget the stairs or the kitchen's shape (they weren't sent again).
	if p := place(t, a, kitchen.ID); p.Geometry == nil {
		t.Error("the kitchen lost its shape")
	}

	// Outside every drawn room: on the level itself. A container in a room that isn't drawn yet
	// stays in it.
	res, err = a.SavePlan(ctx, sam, main.ID, PlanChange{Bounds: domain.Geometry{W: 480, H: 360},
		Places: []PlanPlace{{ID: hutch.ID, Geometry: box(400, 300, 48, 18)}, {ID: dresser.ID, Geometry: box(400, 220, 40, 20)}}})
	if err != nil {
		t.Fatal(err)
	}
	if p := place(t, a, hutch.ID); p.ParentID != main.ID {
		t.Errorf("the hutch outside the rooms is in %d", p.ParentID)
	}
	if p := place(t, a, dresser.ID); p.ParentID != bedroom.ID || p.Geometry == nil {
		t.Errorf("the dresser = %+v", p)
	}

	// Taking a room off the plan keeps it in the house.
	if _, err := a.SavePlan(ctx, sam, main.ID, PlanChange{Bounds: domain.Geometry{W: 480, H: 360},
		Places: []PlanPlace{{ID: dining.ID}}}); err != nil {
		t.Fatal(err)
	}
	if p := place(t, a, dining.ID); p.Geometry != nil {
		t.Error("the dining room is still drawn")
	}
}

func TestPlanMistakes(t *testing.T) {
	a, sam := testApp(t)
	ctx := context.Background()
	house := mustAdd(t, a, sam, NewPlace{Kind: domain.Building, Name: "House"})
	main := mustAdd(t, a, sam, NewPlace{ParentID: house.ID, Kind: domain.Level, Name: "Main floor"})
	up := mustAdd(t, a, sam, NewPlace{ParentID: house.ID, Kind: domain.Level, Name: "Upstairs"})
	attic := mustAdd(t, a, sam, NewPlace{ParentID: up.ID, Kind: domain.Room, Name: "Attic"})
	kitchen := mustAdd(t, a, sam, NewPlace{ParentID: main.ID, Kind: domain.Room, Name: "Kitchen"})
	hutch := mustAdd(t, a, sam, NewPlace{ParentID: kitchen.ID, Kind: domain.Container, Name: "Hutch", Template: "hutch"})
	shelf := place(t, a, hutch.ID+1) // a compartment of the hutch
	bounds := domain.Geometry{W: 480, H: 360}

	for _, c := range []struct {
		name  string
		level domain.ID
		ch    PlanChange
		field string
	}{
		{"a building has no plan", house.ID, PlanChange{Bounds: bounds}, "bounds"},
		{"tiny bounds", main.ID, PlanChange{Bounds: domain.Geometry{W: 0, H: 10}}, "geometry"},
		{"a room on another floor", main.ID, PlanChange{Bounds: bounds, Places: []PlanPlace{{ID: attic.ID, Geometry: box(0, 0, 10, 10)}}}, "places[0]"},
		{"a compartment", main.ID, PlanChange{Bounds: bounds, Places: []PlanPlace{{ID: shelf.ID, Geometry: box(0, 0, 10, 10)}}}, "places[0]"},
		{"a new place without a name", main.ID, PlanChange{Bounds: bounds, Places: []PlanPlace{{Key: "n1", Kind: domain.Room, Geometry: box(0, 0, 10, 10)}}}, "places[0]"},
		{"a new level", main.ID, PlanChange{Bounds: bounds, Places: []PlanPlace{{Key: "n1", Kind: domain.Level, Name: "X", Geometry: box(0, 0, 10, 10)}}}, "places[0]"},
		{"a bad shape", main.ID, PlanChange{Bounds: bounds, Places: []PlanPlace{{ID: kitchen.ID, Geometry: &domain.Geometry{Shape: "star", W: 5, H: 5}}}}, "places[0]"},
		{"repeated shape keys", main.ID, PlanChange{Bounds: bounds, Shapes: []domain.PlanShape{{Key: "a", Geometry: *box(0, 0, 5, 5)}, {Key: "a", Geometry: *box(0, 0, 5, 5)}}}, "shapes"},
	} {
		_, err := a.SavePlan(ctx, sam, c.level, c.ch)
		if !isInvalid(err, c.field) {
			t.Errorf("%s: %v, want invalid %s", c.name, err, c.field)
		}
	}
}

func TestMovingToAnotherFloorTakesThingsOffThePlan(t *testing.T) {
	a, sam := testApp(t)
	ctx := context.Background()
	house := mustAdd(t, a, sam, NewPlace{Kind: domain.Building, Name: "House"})
	main := mustAdd(t, a, sam, NewPlace{ParentID: house.ID, Kind: domain.Level, Name: "Main floor"})
	up := mustAdd(t, a, sam, NewPlace{ParentID: house.ID, Kind: domain.Level, Name: "Upstairs"})
	den := mustAdd(t, a, sam, NewPlace{ParentID: main.ID, Kind: domain.Room, Name: "Den"})
	shelves := mustAdd(t, a, sam, NewPlace{ParentID: den.ID, Kind: domain.Container, Name: "Shelves", Template: "shelves"})
	if _, err := a.SavePlan(ctx, sam, main.ID, PlanChange{Bounds: domain.Geometry{W: 300, H: 300},
		Places: []PlanPlace{{ID: den.ID, Geometry: box(0, 0, 200, 200)}, {ID: shelves.ID, Geometry: box(10, 10, 36, 12)}}}); err != nil {
		t.Fatal(err)
	}
	d := place(t, a, den.ID)
	if _, err := a.SavePlace(ctx, sam, den.ID, PlaceChange{ParentID: up.ID, Name: d.Name, Aliases: d.Aliases}); err != nil {
		t.Fatal(err)
	}
	if place(t, a, den.ID).Geometry != nil || place(t, a, shelves.ID).Geometry != nil {
		t.Error("the den and its shelves are still drawn where they were on the main floor")
	}
}

func TestBuildingsHoldFloors(t *testing.T) {
	for _, c := range []struct {
		parent, child domain.PlaceKind
		want          bool
	}{
		{"", domain.Building, true},
		{domain.Building, domain.Level, true},
		{"", domain.Level, true}, // an area such as the yard
		{domain.Building, domain.Room, false},
		{domain.Level, domain.Container, true}, // on the plan, in no room
		{domain.Level, domain.Spot, true},
		{domain.Building, domain.Building, false},
	} {
		if got := domain.CanContain(c.parent, c.child); got != c.want {
			t.Errorf("CanContain(%q, %q) = %v", c.parent, c.child, got)
		}
	}
}

func TestSavePlanOpeningsAndColors(t *testing.T) {
	a, sam := testApp(t)
	ctx := context.Background()
	house := mustAdd(t, a, sam, NewPlace{Kind: domain.Building, Name: "House"})
	main := mustAdd(t, a, sam, NewPlace{ParentID: house.ID, Kind: domain.Level, Name: "Main floor"})
	kitchen := mustAdd(t, a, sam, NewPlace{ParentID: main.ID, Kind: domain.Room, Name: "Kitchen"})
	wood, sage, blue := "#a16207", "#15803d", "#1d4ed8"

	res, err := a.SavePlan(ctx, sam, main.ID, PlanChange{
		Bounds: domain.Geometry{W: 480, H: 360},
		Color:  &wood,
		Shapes: []domain.PlanShape{
			// A door can't be solid or round: it's a gap in a wall.
			{Key: "d1", Kind: domain.ShapeDoor, Solid: true, Geometry: domain.Geometry{Shape: domain.Ellipse, X: 60, Y: 141, W: 36, H: 6}},
			{Key: "w1", Kind: domain.ShapeWindow, Label: "Over the sink", Geometry: *box(-3, 30, 6, 48)},
		},
		Places: []PlanPlace{
			{ID: kitchen.ID, Geometry: box(0, 0, 180, 144), Color: &sage},
			{Key: "n1", Kind: domain.Room, Name: "Den", Geometry: box(180, 0, 120, 144), Color: &blue},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	lv := place(t, a, main.ID)
	if lv.Color != wood {
		t.Errorf("floor color = %q", lv.Color)
	}
	if d := lv.Shapes[0]; d.Kind != domain.ShapeDoor || d.Solid || d.Shape != domain.Rect {
		t.Errorf("door = %+v", d)
	}
	if w := lv.Shapes[1]; w.Kind != domain.ShapeWindow || w.Label != "Over the sink" {
		t.Errorf("window = %+v", w)
	}
	if k := place(t, a, kitchen.ID); k.Color != sage {
		t.Errorf("kitchen color = %q", k.Color)
	}
	if d := place(t, a, res.Added["n1"]); d.Color != blue {
		t.Errorf("den color = %q", d.Color)
	}

	// A save without colors (the House view's) keeps them.
	if _, err := a.SavePlan(ctx, sam, main.ID, PlanChange{Bounds: domain.Geometry{W: 480, H: 360}, Shapes: lv.Shapes,
		Places: []PlanPlace{{ID: kitchen.ID, Geometry: box(0, 0, 180, 150)}}}); err != nil {
		t.Fatal(err)
	}
	if lv := place(t, a, main.ID); lv.Color != wood || len(lv.Shapes) != 2 {
		t.Errorf("after a plain save: color %q, %d shapes", lv.Color, len(lv.Shapes))
	}
	if k := place(t, a, kitchen.ID); k.Color != sage {
		t.Errorf("kitchen color after a plain save = %q", k.Color)
	}

	_, err = a.SavePlan(ctx, sam, main.ID, PlanChange{Bounds: domain.Geometry{W: 480, H: 360},
		Shapes: []domain.PlanShape{{Key: "x", Kind: "skylight", Geometry: *box(0, 0, 10, 10)}}})
	if !isInvalid(err, "shapes") {
		t.Errorf("an unknown shape kind: err = %v", err)
	}
}
