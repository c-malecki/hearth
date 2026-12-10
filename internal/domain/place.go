package domain

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// PlaceKind is what sort of place something is. Places form one tree:
//
//	level (a floor or an area: Main floor, Garage, Yard)
//	└─ room (Kitchen) ─ spot (the cat bowl: a point on the floor plan)
//	   └─ container (Hutch, Fridge, the car)
//	      └─ compartment (a drawer, door or shelf, from the container's layout)
//	         ├─ compartment (inside a door: its shelves, from the door's own layout)
//	         └─ container (a bin sitting on a shelf; a box can also sit loose in a container)
type PlaceKind string

const (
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
	case Level:
		return parent == ""
	case Room:
		return parent == Level
	case Spot:
		return parent == Room
	case Container:
		return parent == Room || parent == Compartment || parent == Container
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

// Fit is where a container's front sits in its photo: a rectangle in fractions of the photo's
// width and height, so the layout's grid can be drawn over the real cabinet.
type Fit struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// PlaceRole marks a place's purpose for answers: "overstock" places hold spares, so "where is the
// cat food?" names the place in use first and the spares after.
type PlaceRole string

const (
	UsePlace       PlaceRole = ""
	OverstockPlace PlaceRole = "overstock"
)

// Place is any place in the house: a level, room, container, compartment or spot.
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

	Geometry json.RawMessage `json:"geometry,omitempty"` // floor-plan shape (rooms, containers, spots)
	Size     *Size           `json:"size"`
	PhotoID  ID              `json:"photoId"`
	PhotoFit *Fit            `json:"photoFit"`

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
	case Level, Room, Container, Compartment, Spot:
	default:
		return Invalid("kind", "must be level, room, container, compartment or spot")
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
	if p.PhotoFit != nil {
		f := p.PhotoFit
		if f.W <= 0 || f.H <= 0 || f.X < 0 || f.Y < 0 || f.X+f.W > 1.0001 || f.Y+f.H > 1.0001 {
			return Invalid("photoFit", "must be a rectangle inside the photo")
		}
	}
	if p.PhotoID == 0 {
		p.PhotoFit = nil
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
