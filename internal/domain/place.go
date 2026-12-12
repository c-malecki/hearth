package domain

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// PlaceKind is what sort of place something is. Places form one tree:
//
//	building (the house)
//	└─ level (a floor: Main floor, Upstairs; or, at the top, an area: Garage, Yard)
//	   ├─ room (Kitchen) ─ spot (the cat bowl: a point on the floor plan)
//	   │  └─ container (Hutch, Fridge, the car)
//	   └─ container, spot (on the floor plan but in no room: the garage's rack)
//	      └─ …
//
// Below a container, at most two levels of compartments, and then only items:
//
//	container
//	└─ compartment (a drawer, door or shelf, from the container's layout)
//	   └─ compartment (inside a door: its shelves, from the door's own layout; not divided again)
type PlaceKind string

const (
	Building    PlaceKind = "building"
	Level       PlaceKind = "level"
	Room        PlaceKind = "room"
	Container   PlaceKind = "container"
	Compartment PlaceKind = "compartment"
	Spot        PlaceKind = "spot"
)

// CanContain reports whether a place of kind child may sit directly in one of kind parent.
// parent "" means the top of the tree.
func CanContain(parent, child PlaceKind) bool {
	switch child {
	case Building:
		return parent == ""
	case Level:
		return parent == "" || parent == Building
	case Room:
		return parent == Level
	case Spot:
		return parent == Room || parent == Level
	case Container:
		// Containers are furniture: they stand in a room or on a floor. What's inside them is items.
		return parent == Room || parent == Level
	case Compartment:
		return parent == Container || parent == Compartment
	}
	return false
}

// View is how a layout is seen: from the front (a hutch, a fridge) or from above (a chest
// freezer, a drawer's organizer tray, a toolbox).
type View string

const (
	FrontView View = "front"
	TopView   View = "top"
)

// CellType is what a leaf of a layout is.
type CellType string

const (
	Drawer CellType = "drawer"
	Door   CellType = "door"
	Shelf  CellType = "shelf"
	Bin    CellType = "bin"
	Cubby  CellType = "cubby"
	Hook   CellType = "hook"
	Open   CellType = "open" // open space: a closet's hanging area, a fridge's main shelf space
	Gap    CellType = "gap"  // not storage: a counter, a sink, a panel. Gets no compartment.
)

// CellTypes lists the types in the order the editor offers them.
var CellTypes = []CellType{Drawer, Door, Shelf, Bin, Cubby, Hook, Open, Gap}

func validCellType(t CellType) bool {
	for _, c := range CellTypes {
		if c == t {
			return true
		}
	}
	return false
}

// Cell is a node of a layout's split tree. A cell either splits into children (rows stacked top to
// bottom, or cols side by side, sized by the relative Sizes) or is a leaf: one drawer, door, shelf…
// Each leaf except a gap has a compartment place (PlaceID) where things can be put.
type Cell struct {
	Split    string    `json:"split,omitempty"` // "rows" or "cols"; empty for a leaf
	Sizes    []float64 `json:"sizes,omitempty"`
	Children []Cell    `json:"children,omitempty"`

	Key     string   `json:"key,omitempty"`     // a leaf's stable id within the layout
	Type    CellType `json:"type,omitempty"`    // a leaf's type
	Name    string   `json:"name,omitempty"`    // a leaf's own name; empty means automatic ("Top-left drawer")
	PlaceID ID       `json:"placeId,omitempty"` // a leaf's compartment
}

// IsLeaf reports whether the cell doesn't split.
func (c *Cell) IsLeaf() bool { return c.Split == "" }

// Size is a place's real size in inches (all optional). A container's width and height give its
// front's shape.
type Size struct {
	W float64 `json:"w"`
	H float64 `json:"h"`
	D float64 `json:"d"`
}

// Shape is a floor-plan shape: a rectangle or an ellipse (a circle when it's as wide as it's tall).
type Shape string

const (
	Rect    Shape = "rect"
	Ellipse Shape = "ellipse"
)

// Side is a side of a floor-plan shape, as seen on the plan (top is north on the page).
type Side string

const (
	Bottom Side = "bottom"
	Left   Side = "left"
	Top    Side = "top"
	Right  Side = "right"
)

// MaxPlan is the largest floor plan, in inches (200 feet).
const MaxPlan = 2400

// Geometry is where something is on its level's floor plan: a shape in the box X, Y (its top-left
// corner), W wide and H tall, in inches from the plan's top-left corner. Shapes are never tilted,
// so turning a container swaps W and H and moves its Front (the side its doors open toward).
type Geometry struct {
	Shape Shape   `json:"shape"`
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
	Front Side    `json:"front,omitempty"`
}

// Clean checks a geometry and rounds it to a tenth of an inch.
func (g *Geometry) Clean(field string) error {
	switch g.Shape {
	case "":
		g.Shape = Rect
	case Rect, Ellipse:
	default:
		return Invalid(field, "the shape must be rect or ellipse")
	}
	switch g.Front {
	case "", Bottom, Left, Top, Right:
	default:
		return Invalid(field, "the front must be bottom, left, top or right")
	}
	r := func(v float64) float64 { return math.Round(v*10) / 10 }
	g.X, g.Y, g.W, g.H = r(g.X), r(g.Y), r(g.W), r(g.H)
	if g.W < 1 || g.H < 1 || g.W > MaxPlan || g.H > MaxPlan {
		return Invalid(field, "a shape is between 1 inch and 200 feet each way")
	}
	if g.X < -MaxPlan || g.Y < -MaxPlan || g.X > 2*MaxPlan || g.Y > 2*MaxPlan {
		return Invalid(field, "that's too far off the plan")
	}
	return nil
}

// ShapeKind says what a drawn shape is: an object on the floor (the default), or an opening in a
// room's wall.
type ShapeKind string

const (
	ShapeObject ShapeKind = ""
	ShapeDoor   ShapeKind = "door"   // a doorway: a gap in the wall
	ShapeWindow ShapeKind = "window" // a window: nothing tall goes against it
)

// PlanShape is something drawn on a level's plan that isn't a place: stairs, a couch, a doorway, a
// window. A doorway or window lies along a wall: long one way, a wall's thickness the other.
type PlanShape struct {
	Key   string    `json:"key"`
	Kind  ShapeKind `json:"kind,omitempty"`
	Label string    `json:"label"`
	Color string    `json:"color"`
	// Solid shapes are drawn opaque, for furniture that takes up the floor (a couch).
	Solid bool `json:"solid,omitempty"`
	Geometry
}

// MaxPlanShapes is how many drawn shapes one level may have.
const MaxPlanShapes = 200

// CleanShapes checks a level's drawn shapes.
func CleanShapes(in []PlanShape) ([]PlanShape, error) {
	if len(in) > MaxPlanShapes {
		return nil, Invalid("shapes", fmt.Sprintf("at most %d shapes on one plan", MaxPlanShapes))
	}
	out := make([]PlanShape, 0, len(in))
	keys := map[string]bool{}
	for _, s := range in {
		s.Key = strings.TrimSpace(s.Key)
		if s.Key == "" || len(s.Key) > 20 || keys[s.Key] {
			return nil, Invalid("shapes", "every shape needs its own key")
		}
		keys[s.Key] = true
		switch s.Kind {
		case ShapeObject, ShapeDoor, ShapeWindow:
		default:
			return nil, Invalid("shapes", "a shape is an object, a door or a window")
		}
		if s.Kind != ShapeObject {
			s.Solid, s.Shape = false, Rect
		}
		s.Label = strings.Join(strings.Fields(s.Label), " ")
		if len([]rune(s.Label)) > 40 {
			return nil, Invalid("shapes", "keep a shape's label to 40 characters")
		}
		if s.Color != "" {
			var err error
			if s.Color, err = CleanColor("shapes", s.Color); err != nil {
				return nil, err
			}
		}
		if err := s.Geometry.Clean("shapes"); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// PlaceRole marks a place's purpose for answers: "overstock" places hold spares, so "where is the
// cat food?" names the place in use first and the spares after.
type PlaceRole string

const (
	UsePlace       PlaceRole = ""
	OverstockPlace PlaceRole = "overstock"
)

// Place is any place in the house: a building, level, room, container, compartment or spot.
type Place struct {
	ID       ID        `json:"id"`
	ParentID ID        `json:"parentId"`
	Kind     PlaceKind `json:"kind"`
	Name     string    `json:"name"`
	Aliases  []string  `json:"aliases"`
	Icon     string    `json:"icon"`
	Color    string    `json:"color"`
	Sort     int       `json:"sort"`

	View     View     `json:"view"`
	CellType CellType `json:"cellType,omitempty"` // a compartment's type (from its layout leaf)
	Layout   *Cell    `json:"layout"`             // a container's (or a compartment's interior) split tree

	// Geometry is where a room, container or spot is on its level's plan; a level's is the plan's
	// own bounds. Nil when it isn't on a plan (yet).
	Geometry *Geometry `json:"geometry"`
	// Shapes are a level's drawn shapes that aren't places.
	Shapes []PlanShape `json:"shapes,omitempty"`
	Size   *Size       `json:"size"`

	Role       PlaceRole  `json:"role"`
	Notes      string     `json:"notes"`
	Template   string     `json:"template"`
	VerifiedAt *time.Time `json:"verifiedAt"`
	UpdatedAt  time.Time  `json:"updatedAt"`
}

// Ref is the place's ref ("place:12").
func (p *Place) Ref() Ref { return RefOf("place", p.ID) }

// Clean tidies the fields and checks the ones that don't depend on other places. A compartment
// may have an empty name: it then gets an automatic one from its position.
func (p *Place) Clean() error {
	switch p.Kind {
	case Building, Level, Room, Container, Compartment, Spot:
	default:
		return Invalid("kind", "must be building, level, room, container, compartment or spot")
	}
	if p.Kind == Compartment {
		p.Name = strings.Join(strings.Fields(p.Name), " ")
		if len([]rune(p.Name)) > 60 {
			return Invalid("name", "keep it to 60 characters")
		}
	} else {
		var err error
		if p.Name, err = cleanName("name", p.Name, 60); err != nil {
			return err
		}
	}
	var err error
	if p.Aliases, err = cleanAliases(p.Aliases); err != nil {
		return err
	}
	p.Icon = strings.TrimSpace(p.Icon)
	if len([]rune(p.Icon)) > 4 {
		return Invalid("icon", "use one emoji")
	}
	if p.Color != "" {
		if p.Color, err = CleanColor("color", p.Color); err != nil {
			return err
		}
	}
	switch p.View {
	case "":
		p.View = FrontView
	case FrontView, TopView:
	default:
		return Invalid("view", "must be front or top")
	}
	if p.Size != nil {
		for _, v := range []float64{p.Size.W, p.Size.H, p.Size.D} {
			if v < 0 || v > 2400 {
				return Invalid("size", "sizes are inches, between 0 and 2400")
			}
		}
		if p.Size.W == 0 && p.Size.H == 0 && p.Size.D == 0 {
			p.Size = nil
		}
	}
	if p.Geometry != nil {
		if p.Kind == Building || p.Kind == Compartment {
			return Invalid("geometry", fmt.Sprintf("a %s isn't drawn on a floor plan", p.Kind))
		}
		if err := p.Geometry.Clean("geometry"); err != nil {
			return err
		}
	}
	if len(p.Shapes) > 0 && p.Kind != Level {
		return Invalid("shapes", "only a level's plan has drawn shapes")
	}
	if p.Shapes, err = CleanShapes(p.Shapes); err != nil {
		return err
	}
	switch p.Role {
	case UsePlace, OverstockPlace:
	default:
		return Invalid("role", "must be empty or overstock")
	}
	p.Notes = strings.TrimSpace(p.Notes)
	if len(p.Notes) > 2000 {
		return Invalid("notes", "keep notes under 2000 characters")
	}
	if p.Kind != Container && p.Kind != Compartment && p.Layout != nil {
		return Invalid("layout", fmt.Sprintf("a %s doesn't have a layout", p.Kind))
	}
	return nil
}

// cleanAliases trims, de-duplicates (ignoring case) and checks other names for a place or item.
func cleanAliases(in []string) ([]string, error) {
	out := []string{}
	seen := map[string]bool{}
	for _, a := range in {
		a = strings.Join(strings.Fields(a), " ")
		if a == "" || seen[strings.ToLower(a)] {
			continue
		}
		if len([]rune(a)) > 40 {
			return nil, Invalid("aliases", "keep each other name to 40 characters")
		}
		seen[strings.ToLower(a)] = true
		out = append(out, a)
	}
	if len(out) > 20 {
		return nil, Invalid("aliases", "at most 20 other names")
	}
	return out, nil
}
