package app

import (
	"context"
	"fmt"
	"hearth/internal/auth"
	"hearth/internal/devices"

	"hearth/internal/domain"
	"hearth/internal/geom"
	"hearth/internal/store"
)

// DemoPassphrase signs Sam, the demo household's admin, in to the dashboard.
const DemoPassphrase = "hearth-demo"

// demoPeople is the made-up household: two adults (Sam is the admin) and two kids, each with their
// own color.
var demoPeople = []domain.Person{
	{Name: "Sam", Role: domain.Adult, Color: "#2563eb", Admin: true},
	{Name: "Robin", Role: domain.Adult, Color: "#db2777"},
	{Name: "Kid A", Role: domain.Kid, Color: "#16a34a"},
	{Name: "Kid B", Role: domain.Kid, Color: "#9333ea"},
}

// demoPlace is one place of the demo house, with what's inside it and where it's drawn.
type demoPlace struct {
	kind     domain.PlaceKind
	name     string
	template string
	icon     string
	aliases  []string
	inside   []demoPlace
	bounds   [2]float64         // a level's plan: width and height, inches
	shapes   []domain.PlanShape // a level's drawn shapes that aren't places
	box      *domain.Geometry   // a room's shape
	at       *[3]float64        // a container's or spot's top-left corner and quarter turns
	color    string             // a level's floor color
}

func building(name, icon string, inside ...demoPlace) demoPlace {
	return demoPlace{kind: domain.Building, name: name, icon: icon, inside: inside}
}

// floor is a level with a plan w by h inches (a floor of a building, or an area at the top).
func floor(name, icon string, w, h float64, shapes []domain.PlanShape, inside ...demoPlace) demoPlace {
	return demoPlace{kind: domain.Level, name: name, icon: icon, bounds: [2]float64{w, h}, shapes: shapes, inside: inside}
}
func room(name, icon string, x, y, w, h float64, inside ...demoPlace) demoPlace {
	return demoPlace{kind: domain.Room, name: name, icon: icon, inside: inside,
		box: &domain.Geometry{Shape: domain.Rect, X: x, Y: y, W: w, H: h}}
}
func container(name, template string, aliases ...string) demoPlace {
	return demoPlace{kind: domain.Container, name: name, template: template, aliases: aliases}
}
func spot(name, icon string) demoPlace { return demoPlace{kind: domain.Spot, name: name, icon: icon} }

// stands puts a container or spot on the plan with its top-left corner at x, y, after turning it a
// quarter turn clockwise `turns` times (its front starts at the bottom).
func (d demoPlace) stands(x, y float64, turns int) demoPlace {
	d.at = &[3]float64{x, y, float64(turns)}
	return d
}

// shape is a drawn shape that isn't a place.
func shape(key, label string, s domain.Shape, x, y, w, h float64) domain.PlanShape {
	return domain.PlanShape{Key: key, Label: label, Geometry: domain.Geometry{Shape: s, X: x, Y: y, W: w, H: h}}
}

// opening is a doorway or window along a wall: across from x, y for length inches when
// horizontal, else down. The wall line runs through its middle.
func opening(key string, kind domain.ShapeKind, x, y, length float64, horizontal bool) domain.PlanShape {
	g := domain.Geometry{Shape: domain.Rect, X: x, Y: y - 3, W: length, H: 6}
	if !horizontal {
		g = domain.Geometry{Shape: domain.Rect, X: x - 3, Y: y, W: 6, H: length}
	}
	return domain.PlanShape{Key: key, Kind: kind, Geometry: g}
}

// colored gives a level's floor a color.
func colored(c string, dp demoPlace) demoPlace {
	dp.color = c
	return dp
}

// solid is a shape drawn opaque: furniture that takes up the floor.
func solid(p domain.PlanShape) domain.PlanShape {
	p.Solid = true
	return p
}

// demoHouse is the house the demo starts with, shaped like the real one Hearth is first built for:
// the kitchen pilot (the hutch that's also the pet pantry, the pantry, a wall of cabinets, the
// fridge), the kids' rooms, the basement, the garage with the car, and the yard. Its floors are
// drawn (inches; 12 to the foot).
var demoHouse = []demoPlace{
	building("House", "🏠",
		floor("Basement", "🧺", 480, 288, []domain.PlanShape{
			shape("s1", "Furnace", domain.Rect, 312, 24, 48, 48),
			shape("s2", "Stairs", domain.Rect, 420, 96, 48, 120),
		},
			room("Storage", "📦", 0, 0, 288, 192,
				container("Storage shelves", "shelves").stands(12, 0, 0),
				container("Chest freezer", "chest-freezer").stands(230, 150, 0),
			),
		),
		colored("#b7791f", floor("Main floor", "🛋️", 576, 264, []domain.PlanShape{
			solid(shape("s1", "Island", domain.Rect, 72, 84, 72, 36)),
			solid(shape("s2", "Couch", domain.Rect, 300, 180, 96, 36)),
			shape("s3", "Coffee table", domain.Ellipse, 318, 110, 60, 36),
			shape("s4", "Stairs", domain.Rect, 492, 96, 48, 120),
			opening("d1", domain.ShapeDoor, 216, 120, 36, false), // kitchen to living room
			opening("d2", domain.ShapeDoor, 420, 240, 36, true),  // the front door
			opening("d3", domain.ShapeDoor, 498, 60, 30, true),   // the hall closet
			opening("w1", domain.ShapeWindow, 90, 192, 36, true), // over the cat bowl
			opening("w2", domain.ShapeWindow, 240, 0, 60, true),  // the living room's
		},
			room("Kitchen", "🍳", 0, 0, 216, 192,
				container("North wall", "kitchen-wall", "kitchen cabinets").stands(48, 0, 0),
				container("Coffee cabinet", "kitchen-cabinet", "coffee station").stands(0, 30, 3),
				container("Fridge", "fridge-french", "refrigerator").stands(174, 0, 0),
				container("Hutch", "hutch", "pet pantry").stands(0, 96, 3),
				container("Pantry", "pantry").stands(150, 174, 2),
				spot("Cat bowl", "🐱").stands(60, 150, 0),
			),
			room("Living room", "🛋️", 216, 0, 264, 240,
				container("TV cubbies", "cubbies").stands(326, 0, 0),
				spot("Remote basket", "🎮").stands(339, 189, 0),
			),
			room("Hall closet", "🧥", 480, 0, 72, 60, container("Closet", "closet").stands(492, 0, 0)),
		)),
		floor("Upstairs", "🛏️", 576, 264, []domain.PlanShape{
			shape("s1", "Stairs", domain.Rect, 492, 120, 48, 120),
		},
			room("Kid A's room", "🦖", 0, 0, 192, 168, container("Dresser", "dresser").stands(72, 0, 0)),
			room("Kid B's room", "🦄", 192, 0, 192, 168, container("Dresser", "dresser").stands(264, 0, 0)),
			room("Bathroom", "🛁", 384, 0, 120, 96,
				container("Bathroom shelves", "shelves", "medicine cabinet").stands(490, 30, 1)),
		),
	),
	floor("Garage", "🚗", 288, 288, []domain.PlanShape{
		shape("s1", "Garage door", domain.Rect, 72, 280, 144, 8),
	},
		container("Garage rack", "shelves").stands(0, 60, 3),
		container("Pegboard", "pegboard").stands(120, 0, 0),
		container("Car", "car").stands(110, 80, 0),
	),
	floor("Yard", "🌳", 480, 360, []domain.PlanShape{
		shape("s1", "Patio", domain.Rect, 0, 0, 168, 96),
		shape("s2", "Garden", domain.Ellipse, 60, 168, 144, 96),
	},
		room("Shed", "🏚️", 360, 0, 120, 96, container("Shed shelves", "shelves").stands(400, 0, 0)),
	),
}

// demoItems are what's kept where in the demo house: a path of place names (the first one unique in
// the house), and the items as they'd be typed.
var demoItems = []struct {
	path  []string
	lines []string
}{
	{[]string{"Hutch", "Left drawer"}, []string{"Cat brush", "Nail clippers"}},
	{[]string{"Hutch", "Right drawer"}, []string{"Band-aids x20", "First aid tape"}},
	{[]string{"Hutch", "Left door", "Bottom shelf"}, []string{"Cat food x2"}},
	{[]string{"Hutch", "Left door", "Top shelf"}, []string{"Cat treats"}},
	{[]string{"TV cubbies", "Top-left cubby"}, []string{"Board games x4", "Box of hair ties"}},
	{[]string{"Garage rack", "Top shelf"}, []string{"Duct tape", "Painter's tape", "Cat food"}},
	{[]string{"North wall", "Upper cabinet 1"}, []string{"Scotch tape", "AA batteries x12"}},
	{[]string{"Hall closet"}, []string{"Vacuum"}},
	{[]string{"Cat bowl"}, []string{"Water bowl", "Food scoop"}},
	{[]string{"Car", "Glovebox"}, []string{"Ice scraper", "Tire gauge"}},
}

// SeedDemo fills an empty database with a made-up household for trying Hearth out and for the
// end-to-end tests: four people (Sam is the admin, with DemoPassphrase) and the demo house. Later milestones add items and virtual nodes.
func (a *App) SeedDemo(ctx context.Context) error {
	hash, err := hashPassphrase(DemoPassphrase)
	if err != nil {
		return err
	}
	var first domain.ID
	err = a.write(ctx, domain.Actor{}, func(tx *store.Tx) error {
		for i, p := range demoPeople {
			p.Sort = i
			if err := p.Clean(); err != nil {
				return err
			}
			if err := tx.SavePerson(&p); err != nil {
				return err
			}
			if i == 0 {
				first = p.ID
				if err := tx.SetPassHash(p.ID, hash); err != nil {
					return err
				}
			}
		}
		_, err := tx.Log("demo.seeded", "Filled in the demo household", nil, nil)
		return err
	})
	if err != nil {
		return err
	}
	who := domain.Actor{PersonID: first}
	plans := map[domain.ID]*PlanChange{}
	var levels []domain.ID
	var add func(parent, level domain.ID, dp demoPlace) error
	add = func(parent, level domain.ID, dp demoPlace) error {
		p, err := a.AddPlace(ctx, who, NewPlace{ParentID: parent, Kind: dp.kind, Name: dp.name, Icon: dp.icon, Template: dp.template})
		if err != nil {
			return err
		}
		if len(dp.aliases) > 0 {
			ch := PlaceChange{ParentID: p.ParentID, Name: p.Name, Aliases: dp.aliases, Icon: p.Icon, Color: p.Color,
				View: p.View, Size: p.Size, Role: p.Role}
			if _, err := a.SavePlace(ctx, who, p.ID, ch); err != nil {
				return err
			}
		}
		switch {
		case dp.kind == domain.Level:
			level = p.ID
			levels = append(levels, p.ID)
			plans[p.ID] = &PlanChange{Bounds: domain.Geometry{W: dp.bounds[0], H: dp.bounds[1]}, Shapes: dp.shapes}
			if dp.color != "" {
				plans[p.ID].Color = &dp.color
			}
		case dp.box != nil:
			plans[level].Places = append(plans[level].Places, PlanPlace{ID: p.ID, Geometry: dp.box})
		case dp.at != nil:
			w, h := 18.0, 18.0
			s := domain.Ellipse
			if dp.kind == domain.Container {
				w, h = geom.Footprint(p.Size, p.View)
				s = domain.Rect
			}
			g := domain.Geometry{Shape: s, W: w, H: h, Front: domain.Bottom}
			if dp.kind != domain.Container {
				g.Front = ""
			}
			for range int(dp.at[2]) {
				g = geom.Turn(g)
			}
			g.X, g.Y = dp.at[0], dp.at[1]
			plans[level].Places = append(plans[level].Places, PlanPlace{ID: p.ID, Geometry: &g})
		}
		for _, in := range dp.inside {
			if err := add(p.ID, level, in); err != nil {
				return err
			}
		}
		return nil
	}
	for _, dp := range demoHouse {
		if err := add(0, 0, dp); err != nil {
			return err
		}
	}
	for _, id := range levels {
		res, err := a.SavePlan(ctx, who, id, *plans[id])
		if err != nil {
			return err
		}
		if len(res.Moved) > 0 {
			return fmt.Errorf("demo plan: %v drawn outside their rooms", res.Moved)
		}
	}
	all, err := a.Places(ctx)
	if err != nil {
		return err
	}
	for _, di := range demoItems {
		var at domain.ID
		for i, name := range di.path {
			found := false
			for _, p := range all {
				if p.Name == name && (i == 0 || p.ParentID == at) {
					at, found = p.ID, true
					break
				}
			}
			if !found {
				return fmt.Errorf("demo items: no %q in %v", name, di.path)
			}
		}
		if _, err := a.AddItems(ctx, who, at, di.lines); err != nil {
			return err
		}
	}
	return a.seedJewels(ctx, who, all)
}

// seedJewels adds a virtual jewel node on the hutch, adopted, with a jewel on each drawer and door.
// The hub starts it (with a fresh token) when it runs with devices on.
func (a *App) seedJewels(ctx context.Context, who domain.Actor, all []domain.Place) error {
	var hutch domain.ID
	for _, p := range all {
		if p.Name == "Hutch" && p.Kind == domain.Container {
			hutch = p.ID
		}
	}
	jewels := []string{"Left drawer", "Right drawer", "Left door", "Right door"}
	_, hash, err := auth.NewToken()
	if err != nil {
		return err
	}
	return a.write(ctx, who, func(tx *store.Tx) error {
		n := domain.Node{HWID: "virtual-hutch", Name: "Hutch jewels", Virtual: true, LEDs: len(jewels), PlaceID: hutch,
			Firmware: devices.VirtualFirmware, TokenHash: hash}
		if err := n.Clean(); err != nil {
			return err
		}
		if err := tx.SaveNode(&n); err != nil {
			return err
		}
		for led, name := range jewels {
			found := false
			for _, p := range all {
				if p.Name == name && p.ParentID == hutch {
					if err := tx.SetSegment(n.ID, led, p.ID); err != nil {
						return err
					}
					found = true
				}
			}
			if !found {
				return fmt.Errorf("demo jewels: the hutch has no %s", name)
			}
		}
		return nil
	})
}
