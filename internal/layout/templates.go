package layout

import "hearth/internal/domain"

// Template is a ready-made container: a front (or top) layout, a typical size, and the inner
// layouts of compartments that open onto more (a hutch door onto its shelves).
type Template struct {
	Key         string      `json:"key"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Icon        string      `json:"icon"`
	Group       string      `json:"group"`
	View        domain.View `json:"view"`
	Size        domain.Size `json:"size"`
	Root        TCell       `json:"root"`
}

// TCell is a template's cell: a domain.Cell that can also carry the inner layout of the compartment
// it becomes.
type TCell struct {
	Split        string          `json:"split,omitempty"`
	Sizes        []float64       `json:"sizes,omitempty"`
	Children     []TCell         `json:"children,omitempty"`
	Type         domain.CellType `json:"type,omitempty"`
	Name         string          `json:"name,omitempty"`
	Interior     *TCell          `json:"interior,omitempty"`
	InteriorView domain.View     `json:"interiorView,omitempty"`
}

// Interior is a compartment's own layout to create once the compartment exists.
type Interior struct {
	Root domain.Cell
	View domain.View
	// Interiors of the interior's compartments, by leaf key (templates rarely nest this deep).
	Interiors map[string]Interior
}

// Build turns a template cell into a layout tree with fresh leaf keys, plus the interiors to give
// the compartments of keyed leaves once they exist.
func Build(t TCell) (domain.Cell, map[string]Interior) {
	inner := map[string]Interior{}
	var build func(t TCell) domain.Cell
	build = func(t TCell) domain.Cell {
		if t.Split == "" {
			c := domain.Cell{Key: NewKey(), Type: t.Type, Name: t.Name}
			if t.Interior != nil {
				root, nested := Build(*t.Interior)
				v := t.InteriorView
				if v == "" {
					v = domain.FrontView
				}
				inner[c.Key] = Interior{Root: root, View: v, Interiors: nested}
			}
			return c
		}
		c := domain.Cell{Split: t.Split, Sizes: append([]float64(nil), t.Sizes...)}
		for _, ch := range t.Children {
			c.Children = append(c.Children, build(ch))
		}
		return c
	}
	return build(t), inner
}

// Find returns the template with this key.
func Find(key string) (Template, bool) {
	for _, t := range Templates() {
		if t.Key == key {
			return t, true
		}
	}
	return Template{}, false
}

// --- building blocks ----------------------------------------------------------------------------

func leaf(t domain.CellType) TCell            { return TCell{Type: t} }
func named(t domain.CellType, n string) TCell { return TCell{Type: t, Name: n} }
func gap(n string) TCell                      { return TCell{Type: domain.Gap, Name: n} }
func with(c TCell, interior TCell) TCell      { c.Interior = &interior; return c }
func withTop(c TCell, interior TCell) TCell {
	c = with(c, interior)
	c.InteriorView = domain.TopView
	return c
}
func rows(sizes []float64, cs ...TCell) TCell {
	return TCell{Split: "rows", Sizes: sizes, Children: cs}
}
func cols(sizes []float64, cs ...TCell) TCell {
	return TCell{Split: "cols", Sizes: sizes, Children: cs}
}
func even(n int) []float64 {
	s := make([]float64, n)
	for i := range s {
		s[i] = 1
	}
	return s
}
func repeat(n int, c TCell) []TCell {
	out := make([]TCell, n)
	for i := range out {
		out[i] = c
	}
	return out
}
func shelves(n int) TCell {
	if n == 1 {
		return leaf(domain.Shelf)
	}
	return rows(even(n), repeat(n, leaf(domain.Shelf))...)
}
func drawers(n int) TCell { return rows(even(n), repeat(n, leaf(domain.Drawer))...) }

// doors is a pair of doors, each opening onto n shelves (or onto open space when n is 0).
func doors(n int) TCell {
	d := leaf(domain.Door)
	if n > 0 {
		d = with(d, shelves(n))
	}
	return cols(even(2), d, d)
}

// The groups the gallery sorts templates into, in order.
const (
	Kitchen  = "Kitchen"
	Living   = "Living & dining"
	Bedrooms = "Bedrooms & closets"
	Bath     = "Bathroom & laundry"
	Garage   = "Garage & storage"
	Other    = "Other"
)

// Groups lists the template groups in the order the gallery shows them.
var Groups = []string{Kitchen, Living, Bedrooms, Bath, Garage, Other}

func sz(w, h, d float64) domain.Size { return domain.Size{W: w, H: h, D: d} }

// Templates is the list the editor offers, by group, most common first within each. Interiors are
// one level deep (a door onto shelves), matching the depth rule in app.SaveLayout.
func Templates() []Template {
	return []Template{
		// --- Kitchen ---
		{
			Key: "kitchen-cabinet", Name: "Kitchen cabinet", Icon: "🍽️", Group: Kitchen, View: domain.FrontView, Size: sz(30, 84, 24),
			Description: "One cabinet stack: a wall cabinet with three shelves over the counter, a drawer, and two doors below.",
			Root: rows([]float64{30, 14, 8, 30},
				with(named(domain.Door, "Upper cabinet"), shelves(3)),
				gap("Counter"),
				leaf(domain.Drawer),
				doors(2),
			),
		},
		{
			Key: "kitchen-cabinet-wide", Name: "Kitchen cabinet, wide", Icon: "🍽️", Group: Kitchen, View: domain.FrontView, Size: sz(36, 84, 24),
			Description: "A wide cabinet stack: two wall doors over the counter, two drawers, and two doors below.",
			Root: rows([]float64{30, 14, 8, 30},
				cols(even(2), with(named(domain.Door, "Upper left door"), shelves(3)), with(named(domain.Door, "Upper right door"), shelves(3))),
				gap("Counter"),
				cols(even(2), leaf(domain.Drawer), leaf(domain.Drawer)),
				doors(2),
			),
		},
		{
			Key: "base-cabinet", Name: "Base cabinet", Icon: "🗄️", Group: Kitchen, View: domain.FrontView, Size: sz(30, 36, 24),
			Description: "Under the counter: a drawer over two doors, each opening onto two shelves.",
			Root:        rows([]float64{1, 5}, leaf(domain.Drawer), doors(2)),
		},
		{
			Key: "wall-cabinet", Name: "Wall cabinet", Icon: "🗄️", Group: Kitchen, View: domain.FrontView, Size: sz(30, 30, 12),
			Description: "On the wall: two doors, each opening onto three shelves.",
			Root:        doors(3),
		},
		{
			Key: "sink-cabinet", Name: "Sink cabinet", Icon: "🚰", Group: Kitchen, View: domain.FrontView, Size: sz(36, 36, 24),
			Description: "The sink's false front over two doors with open space behind them.",
			Root:        rows([]float64{1, 5}, gap("Sink front"), doors(0)),
		},
		{
			Key: "drawer-stack", Name: "Drawer stack", Icon: "🗃️", Group: Kitchen, View: domain.FrontView, Size: sz(18, 36, 24),
			Description: "A shallow top drawer (utensils) over three deep ones.",
			Root:        rows([]float64{0.7, 1, 1, 1}, drawers(4).Children...),
		},
		{
			Key: "corner-cabinet", Name: "Corner cabinet", Icon: "🔄", Group: Kitchen, View: domain.FrontView, Size: sz(36, 36, 36),
			Description: "A corner door opening onto a lazy Susan's two turntables.",
			Root: with(named(domain.Door, "Corner door"),
				rows(even(2), named(domain.Shelf, "Top turntable"), named(domain.Shelf, "Bottom turntable"))),
		},
		{
			Key: "stove", Name: "Stove", Icon: "🔥", Group: Kitchen, View: domain.FrontView, Size: sz(30, 36, 26),
			Description: "The cooktop, the oven, and the storage drawer under it.",
			Root:        rows([]float64{0.6, 3, 1}, gap("Cooktop"), named(domain.Door, "Oven"), named(domain.Drawer, "Storage drawer")),
		},
		{
			Key: "pantry-cabinet", Name: "Pantry cabinet", Icon: "🥫", Group: Kitchen, View: domain.FrontView, Size: sz(24, 84, 24),
			Description: "A tall cabinet: two upper doors over two lower doors, all with shelves.",
			Root: rows([]float64{1, 1.6},
				cols(even(2), with(named(domain.Door, "Upper left door"), shelves(2)), with(named(domain.Door, "Upper right door"), shelves(2))),
				cols(even(2), with(named(domain.Door, "Lower left door"), shelves(3)), with(named(domain.Door, "Lower right door"), shelves(3))),
			),
		},
		{
			Key: "pantry", Name: "Pantry closet", Icon: "🥫", Group: Kitchen, View: domain.FrontView, Size: sz(30, 84, 18),
			Description: "A pantry behind one door, with five shelves inside.",
			Root:        with(named(domain.Door, "Pantry door"), shelves(5)),
		},
		{
			Key: "kitchen-wall", Name: "Kitchen wall", Icon: "🍳", Group: Kitchen, View: domain.FrontView, Size: sz(120, 90, 24),
			Description: "A whole wall of cabinets as one: four upper doors, the counter, and lower doors and drawers around the sink.",
			Root: rows([]float64{30, 24, 36},
				cols(even(4), named(domain.Door, "Upper cabinet 1"), named(domain.Door, "Upper cabinet 2"),
					named(domain.Door, "Upper cabinet 3"), named(domain.Door, "Upper cabinet 4")),
				gap("Counter"),
				cols([]float64{1, 1, 1.4, 1, 1},
					rows([]float64{1, 3}, named(domain.Drawer, "Left drawer"), named(domain.Door, "Corner cabinet")),
					named(domain.Door, "Cabinet left of the sink"),
					gap("Sink"),
					named(domain.Door, "Cabinet right of the sink"),
					rows(even(4), repeat(4, leaf(domain.Drawer))...),
				),
			),
		},
		{
			Key: "fridge-french", Name: "Fridge (French door)", Icon: "🧊", Group: Kitchen, View: domain.FrontView, Size: sz(36, 70, 30),
			Description: "Seen open: door shelves on both sides, three shelves, two crispers, the freezer drawer.",
			Root: cols([]float64{0.22, 1, 0.22},
				rows(even(3), named(domain.Shelf, "Left door, top"), named(domain.Shelf, "Left door, middle"), named(domain.Shelf, "Left door, bottom")),
				rows([]float64{1, 1, 1, 0.8, 1.3},
					leaf(domain.Shelf), leaf(domain.Shelf), leaf(domain.Shelf),
					cols(even(2), named(domain.Drawer, "Left crisper"), named(domain.Drawer, "Right crisper")),
					withTop(named(domain.Drawer, "Freezer drawer"), cols(even(2), leaf(domain.Bin), leaf(domain.Bin))),
				),
				rows(even(3), named(domain.Shelf, "Right door, top"), named(domain.Shelf, "Right door, middle"), named(domain.Shelf, "Right door, bottom")),
			),
		},
		{
			Key: "fridge-bottom", Name: "Fridge (freezer on bottom)", Icon: "🧊", Group: Kitchen, View: domain.FrontView, Size: sz(33, 70, 30),
			Description: "A fridge door with shelves and crispers over a freezer drawer with two bins.",
			Root: rows([]float64{2.4, 1},
				with(named(domain.Door, "Fridge"), rows([]float64{1, 1, 1, 0.8},
					leaf(domain.Shelf), leaf(domain.Shelf), leaf(domain.Shelf),
					cols(even(2), named(domain.Drawer, "Left crisper"), named(domain.Drawer, "Right crisper")))),
				withTop(named(domain.Drawer, "Freezer drawer"), cols(even(2), leaf(domain.Bin), leaf(domain.Bin))),
			),
		},
		{
			Key: "fridge-top", Name: "Fridge (freezer on top)", Icon: "🧊", Group: Kitchen, View: domain.FrontView, Size: sz(30, 66, 30),
			Description: "A freezer door over a fridge door, each with its shelves inside.",
			Root: rows([]float64{1, 2.4},
				with(named(domain.Door, "Freezer"), shelves(2)),
				with(named(domain.Door, "Fridge"), rows([]float64{1, 1, 1, 0.8},
					leaf(domain.Shelf), leaf(domain.Shelf), leaf(domain.Shelf),
					cols(even(2), named(domain.Drawer, "Left crisper"), named(domain.Drawer, "Right crisper")))),
			),
		},
		{
			Key: "fridge-side", Name: "Fridge (side by side)", Icon: "🧊", Group: Kitchen, View: domain.FrontView, Size: sz(36, 70, 30),
			Description: "A freezer door beside a fridge door, each with its shelves inside.",
			Root: cols([]float64{1, 1.4},
				with(named(domain.Door, "Freezer"), shelves(5)),
				with(named(domain.Door, "Fridge"), rows([]float64{1, 1, 1, 0.8},
					leaf(domain.Shelf), leaf(domain.Shelf), leaf(domain.Shelf),
					cols(even(2), named(domain.Drawer, "Left crisper"), named(domain.Drawer, "Right crisper")))),
			),
		},
		{
			Key: "hutch", Name: "Hutch", Icon: "🗄️", Group: Kitchen, View: domain.FrontView, Size: sz(40, 36, 18),
			Description: "Two drawers over two doors, each door opening onto two shelves.",
			Root: rows([]float64{1, 2.5},
				cols(even(2), leaf(domain.Drawer), leaf(domain.Drawer)),
				doors(2),
			),
		},

		// --- Living & dining ---
		{
			Key: "shelves", Name: "Shelves", Icon: "📚", Group: Living, View: domain.FrontView, Size: sz(36, 72, 14),
			Description: "Open shelves: a bookcase or a rack. Five shelves to start.",
			Root:        shelves(5),
		},
		{
			Key: "bookcase-doors", Name: "Bookcase with doors", Icon: "📚", Group: Living, View: domain.FrontView, Size: sz(36, 72, 14),
			Description: "Three open shelves over two doors, each opening onto a shelf.",
			Root:        rows([]float64{3, 1.4}, shelves(3), doors(1)),
		},
		{
			Key: "cubbies", Name: "Cube shelf", Icon: "🔲", Group: Living, View: domain.FrontView, Size: sz(44, 44, 15),
			Description: "A 3×3 cube organizer: nine cubbies.",
			Root:        rows(even(3), repeat(3, cols(even(3), repeat(3, leaf(domain.Cubby))...))...),
		},
		{
			Key: "tv-stand", Name: "TV stand", Icon: "📺", Group: Living, View: domain.FrontView, Size: sz(60, 24, 18),
			Description: "A door on each side, each opening onto a shelf, with open shelves in the middle.",
			Root: cols([]float64{1, 1.4, 1},
				with(leaf(domain.Door), shelves(2)), shelves(2), with(leaf(domain.Door), shelves(2))),
		},
		{
			Key: "sideboard", Name: "Sideboard", Icon: "🍷", Group: Living, View: domain.FrontView, Size: sz(60, 34, 18),
			Description: "A buffet: three drawers over three doors.",
			Root: rows([]float64{1, 3},
				cols(even(3), repeat(3, leaf(domain.Drawer))...),
				cols(even(3), repeat(3, leaf(domain.Door))...)),
		},
		{
			Key: "entry-bench", Name: "Entry bench", Icon: "🧥", Group: Living, View: domain.FrontView, Size: sz(48, 72, 16),
			Description: "Coat hooks, a shelf above them, the seat, and shoe cubbies underneath.",
			Root: rows([]float64{1, 2, 1.2, 2},
				named(domain.Shelf, "Top shelf"),
				cols(even(4), repeat(4, leaf(domain.Hook))...),
				gap("Seat"),
				cols(even(3), repeat(3, leaf(domain.Cubby))...),
			),
		},

		// --- Bedrooms & closets ---
		{
			Key: "dresser", Name: "Dresser", Icon: "🧺", Group: Bedrooms, View: domain.FrontView, Size: sz(48, 36, 18),
			Description: "Two small drawers on top, three wide drawers below.",
			Root: rows([]float64{0.8, 1, 1, 1},
				cols(even(2), leaf(domain.Drawer), leaf(domain.Drawer)),
				leaf(domain.Drawer), leaf(domain.Drawer), leaf(domain.Drawer),
			),
		},
		{
			Key: "dresser-six", Name: "Dresser (six drawers)", Icon: "🧺", Group: Bedrooms, View: domain.FrontView, Size: sz(60, 32, 18),
			Description: "A low, wide dresser: three rows of two drawers.",
			Root:        rows(even(3), repeat(3, cols(even(2), leaf(domain.Drawer), leaf(domain.Drawer)))...),
		},
		{
			Key: "chest-of-drawers", Name: "Chest of drawers", Icon: "🧺", Group: Bedrooms, View: domain.FrontView, Size: sz(34, 48, 18),
			Description: "A tall dresser: five drawers.",
			Root:        drawers(5),
		},
		{
			Key: "nightstand", Name: "Nightstand", Icon: "🛏️", Group: Bedrooms, View: domain.FrontView, Size: sz(20, 26, 16),
			Description: "A drawer over an open shelf.",
			Root:        rows([]float64{1, 1.5}, leaf(domain.Drawer), named(domain.Shelf, "Shelf")),
		},
		{
			Key: "wardrobe", Name: "Wardrobe", Icon: "👔", Group: Bedrooms, View: domain.FrontView, Size: sz(40, 72, 22),
			Description: "Two doors over two drawers: shelves behind the left door, hanging space behind the right.",
			Root: rows([]float64{4, 1},
				cols(even(2),
					with(leaf(domain.Door), shelves(4)),
					with(leaf(domain.Door), rows([]float64{1, 4}, named(domain.Shelf, "Top shelf"), named(domain.Open, "Hanging space")))),
				cols(even(2), leaf(domain.Drawer), leaf(domain.Drawer)),
			),
		},
		{
			Key: "closet", Name: "Closet", Icon: "🚪", Group: Bedrooms, View: domain.FrontView, Size: sz(48, 96, 24),
			Description: "A shelf on top, the hanging space, and the floor.",
			Root: rows([]float64{0.5, 2, 0.6},
				named(domain.Shelf, "Top shelf"), named(domain.Open, "Hanging space"), named(domain.Open, "Floor")),
		},
		{
			Key: "closet-organizer", Name: "Closet with organizer", Icon: "🚪", Group: Bedrooms, View: domain.FrontView, Size: sz(72, 96, 24),
			Description: "A top shelf, two hanging rods, a tower of six shelves, and the floor.",
			Root: rows([]float64{0.5, 3, 0.5},
				named(domain.Shelf, "Top shelf"),
				cols([]float64{2, 1},
					rows(even(2), named(domain.Open, "Upper rod"), named(domain.Open, "Lower rod")),
					shelves(6)),
				named(domain.Open, "Floor"),
			),
		},
		{
			Key: "toy-bins", Name: "Toy bin organizer", Icon: "🧸", Group: Bedrooms, View: domain.FrontView, Size: sz(34, 30, 16),
			Description: "Three rows of pull-out bins: three, three and two.",
			Root: rows(even(3),
				cols(even(3), repeat(3, leaf(domain.Bin))...),
				cols(even(3), repeat(3, leaf(domain.Bin))...),
				cols(even(2), repeat(2, leaf(domain.Bin))...)),
		},
		{
			Key: "desk", Name: "Desk", Icon: "🖥️", Group: Bedrooms, View: domain.FrontView, Size: sz(48, 30, 24),
			Description: "Three drawers beside a center drawer over the knee space.",
			Root: cols([]float64{1, 2},
				drawers(3),
				rows([]float64{1, 4}, named(domain.Drawer, "Center drawer"), gap("Knee space"))),
		},

		// --- Bathroom & laundry ---
		{
			Key: "vanity", Name: "Bathroom vanity", Icon: "🪥", Group: Bath, View: domain.FrontView, Size: sz(36, 34, 21),
			Description: "Three drawers beside the sink's false front and two doors under it.",
			Root: cols([]float64{1, 2},
				drawers(3),
				rows([]float64{1, 4}, gap("Sink front"), doors(0))),
		},
		{
			Key: "medicine-cabinet", Name: "Medicine cabinet", Icon: "💊", Group: Bath, View: domain.FrontView, Size: sz(16, 24, 4),
			Description: "A mirror door opening onto three shelves.",
			Root:        with(named(domain.Door, "Mirror door"), shelves(3)),
		},
		{
			Key: "linen-closet", Name: "Linen closet", Icon: "🛁", Group: Bath, View: domain.FrontView, Size: sz(24, 84, 18),
			Description: "One door with five shelves inside: towels, sheets, spares.",
			Root:        with(named(domain.Door, "Closet door"), shelves(5)),
		},
		{
			Key: "laundry", Name: "Laundry area", Icon: "🧺", Group: Bath, View: domain.FrontView, Size: sz(60, 84, 24),
			Description: "A wall cabinet of two doors over the washer and the dryer.",
			Root: rows([]float64{1, 1.6},
				doors(2),
				cols(even(2), gap("Washer"), gap("Dryer"))),
		},

		// --- Garage & storage ---
		{
			Key: "tote-shelving", Name: "Tote shelving", Icon: "📦", Group: Garage, View: domain.FrontView, Size: sz(48, 72, 24),
			Description: "Four shelves of two totes each: one bin per tote, for seasonal storage.",
			Root:        rows(even(4), repeat(4, cols(even(2), leaf(domain.Bin), leaf(domain.Bin)))...),
		},
		{
			Key: "garage-cabinet", Name: "Garage cabinet", Icon: "🗄️", Group: Garage, View: domain.FrontView, Size: sz(36, 72, 18),
			Description: "Two tall doors, each opening onto four shelves.",
			Root:        doors(4),
		},
		{
			Key: "workbench", Name: "Workbench", Icon: "🪚", Group: Garage, View: domain.FrontView, Size: sz(60, 72, 24),
			Description: "A pegboard over the work surface, with three drawers and open space under it.",
			Root: rows([]float64{3, 0.4, 3},
				rows(even(2), repeat(2, cols(even(4), repeat(4, leaf(domain.Hook))...))...),
				gap("Work surface"),
				cols([]float64{1, 2}, drawers(3), named(domain.Open, "Under the bench")),
			),
		},
		{
			Key: "tool-chest", Name: "Tool chest", Icon: "🧰", Group: Garage, View: domain.FrontView, Size: sz(26, 40, 18),
			Description: "A lid tray over six drawers.",
			Root:        rows([]float64{1, 1, 1, 1, 1, 1, 1}, append([]TCell{named(domain.Bin, "Lid tray")}, repeat(6, leaf(domain.Drawer))...)...),
		},
		{
			Key: "pegboard", Name: "Pegboard", Icon: "🔧", Group: Garage, View: domain.FrontView, Size: sz(48, 24, 0),
			Description: "A board of hooks: three rows of four.",
			Root:        rows(even(3), repeat(3, cols(even(4), repeat(4, leaf(domain.Hook))...))...),
		},
		{
			Key: "toolbox", Name: "Toolbox or tray", Icon: "🧰", Group: Garage, View: domain.TopView, Size: sz(20, 10, 0),
			Description: "Seen from above: a tray of six bins.",
			Root:        rows(even(2), repeat(2, cols(even(3), repeat(3, leaf(domain.Bin))...))...),
		},
		{
			Key: "upright-freezer", Name: "Upright freezer", Icon: "❄️", Group: Garage, View: domain.FrontView, Size: sz(28, 64, 28),
			Description: "One door opening onto five shelves.",
			Root:        with(named(domain.Door, "Freezer door"), shelves(5)),
		},
		{
			Key: "chest-freezer", Name: "Chest freezer", Icon: "❄️", Group: Garage, View: domain.TopView, Size: sz(42, 22, 34),
			Description: "Seen from above: a hanging basket and the open space under it.",
			Root:        cols([]float64{1, 1.8}, named(domain.Bin, "Basket"), named(domain.Open, "Main space")),
		},
		{
			Key: "car", Name: "Car", Icon: "🚗", Group: Garage, View: domain.TopView, Size: sz(70, 180, 0),
			Description: "Seen from above: glovebox, console, door pockets, back seat and trunk.",
			Root: rows([]float64{0.6, 1, 1.2, 1.3},
				cols([]float64{1, 1}, named(domain.Bin, "Glovebox"), named(domain.Bin, "Driver door pocket")),
				named(domain.Bin, "Center console"),
				named(domain.Open, "Back seat"),
				named(domain.Open, "Trunk"),
			),
		},

		// --- Other ---
		{
			Key: "file-cabinet", Name: "File cabinet", Icon: "🗂️", Group: Other, View: domain.FrontView, Size: sz(15, 28, 22),
			Description: "Three file drawers.",
			Root:        drawers(3),
		},
		{
			Key: "hook-rail", Name: "Hook rail", Icon: "🪝", Group: Other, View: domain.FrontView, Size: sz(36, 6, 0),
			Description: "A row of five hooks: coats, bags, keys, leashes.",
			Root:        cols(even(5), repeat(5, leaf(domain.Hook))...),
		},
		{
			Key: "blank", Name: "Blank", Icon: "⬜", Group: Other, View: domain.FrontView, Size: sz(36, 36, 0),
			Description: "One open space. Split it however the real thing is built.",
			Root:        leaf(domain.Open),
		},
	}
}
