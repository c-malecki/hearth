package layout

import "hearth/internal/domain"

// Template is a ready-made container: a front (or top) layout, a typical size, and the inner
// layouts of compartments that open onto more (a hutch door onto its shelves).
type Template struct {
	Key         string      `json:"key"`
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Icon        string      `json:"icon"`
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
func shelves(n int) TCell { return rows(even(n), repeat(n, leaf(domain.Shelf))...) }

// Templates is the list the editor offers, most common first.
func Templates() []Template {
	return []Template{
		{
			Key: "hutch", Name: "Hutch", Icon: "🗄️", View: domain.FrontView, Size: domain.Size{W: 40, H: 36, D: 18},
			Description: "Two drawers over two doors, each door opening onto two shelves.",
			Root: rows([]float64{1, 2.5},
				cols(even(2), leaf(domain.Drawer), leaf(domain.Drawer)),
				cols(even(2), with(leaf(domain.Door), shelves(2)), with(leaf(domain.Door), shelves(2))),
			),
		},
		{
			Key: "shelves", Name: "Shelves", Icon: "📚", View: domain.FrontView, Size: domain.Size{W: 36, H: 72, D: 14},
			Description: "Open shelves: a bookcase or a pantry. Five shelves to start.",
			Root:        shelves(5),
		},
		{
			Key: "pantry", Name: "Pantry closet", Icon: "🥫", View: domain.FrontView, Size: domain.Size{W: 30, H: 84, D: 18},
			Description: "A pantry behind one door, with five shelves inside.",
			Root:        with(named(domain.Door, "Pantry door"), shelves(5)),
		},
		{
			Key: "dresser", Name: "Dresser", Icon: "🧺", View: domain.FrontView, Size: domain.Size{W: 48, H: 36, D: 18},
			Description: "Two small drawers on top, three wide drawers below.",
			Root: rows([]float64{0.8, 1, 1, 1},
				cols(even(2), leaf(domain.Drawer), leaf(domain.Drawer)),
				leaf(domain.Drawer), leaf(domain.Drawer), leaf(domain.Drawer),
			),
		},
		{
			Key: "fridge-french", Name: "Fridge (French door)", Icon: "🧊", View: domain.FrontView, Size: domain.Size{W: 36, H: 70, D: 30},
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
			Key: "fridge-top", Name: "Fridge (freezer on top)", Icon: "🧊", View: domain.FrontView, Size: domain.Size{W: 30, H: 66, D: 30},
			Description: "A freezer door over a fridge door, each with its shelves inside.",
			Root: rows([]float64{1, 2.4},
				with(named(domain.Door, "Freezer"), shelves(2)),
				with(named(domain.Door, "Fridge"), rows([]float64{1, 1, 1, 0.8},
					leaf(domain.Shelf), leaf(domain.Shelf), leaf(domain.Shelf),
					cols(even(2), named(domain.Drawer, "Left crisper"), named(domain.Drawer, "Right crisper")))),
			),
		},
		{
			Key: "fridge-side", Name: "Fridge (side by side)", Icon: "🧊", View: domain.FrontView, Size: domain.Size{W: 36, H: 70, D: 30},
			Description: "A freezer door beside a fridge door, each with its shelves inside.",
			Root: cols([]float64{1, 1.4},
				with(named(domain.Door, "Freezer"), shelves(5)),
				with(named(domain.Door, "Fridge"), rows([]float64{1, 1, 1, 0.8},
					leaf(domain.Shelf), leaf(domain.Shelf), leaf(domain.Shelf),
					cols(even(2), named(domain.Drawer, "Left crisper"), named(domain.Drawer, "Right crisper")))),
			),
		},
		{
			Key: "chest-freezer", Name: "Chest freezer", Icon: "❄️", View: domain.TopView, Size: domain.Size{W: 42, H: 22, D: 34},
			Description: "Seen from above: a hanging basket and the open space under it.",
			Root:        cols([]float64{1, 1.8}, named(domain.Bin, "Basket"), named(domain.Open, "Main space")),
		},
		{
			Key: "kitchen-wall", Name: "Kitchen wall", Icon: "🍳", View: domain.FrontView, Size: domain.Size{W: 120, H: 90, D: 24},
			Description: "A wall of cabinets: four upper doors, the counter, and lower doors and drawers around the sink.",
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
			Key: "closet", Name: "Closet", Icon: "🚪", View: domain.FrontView, Size: domain.Size{W: 48, H: 96, D: 24},
			Description: "A shelf on top, the hanging space, and the floor.",
			Root: rows([]float64{0.5, 2, 0.6},
				named(domain.Shelf, "Top shelf"), named(domain.Open, "Hanging space"), named(domain.Open, "Floor")),
		},
		{
			Key: "cubbies", Name: "Cube shelf", Icon: "🔲", View: domain.FrontView, Size: domain.Size{W: 44, H: 44, D: 15},
			Description: "A 3×3 cube organizer: nine cubbies.",
			Root:        rows(even(3), repeat(3, cols(even(3), repeat(3, leaf(domain.Cubby))...))...),
		},
		{
			Key: "pegboard", Name: "Pegboard", Icon: "🔧", View: domain.FrontView, Size: domain.Size{W: 48, H: 24},
			Description: "A board of hooks: three rows of four.",
			Root:        rows(even(3), repeat(3, cols(even(4), repeat(4, leaf(domain.Hook))...))...),
		},
		{
			Key: "toolbox", Name: "Toolbox or tray", Icon: "🧰", View: domain.TopView, Size: domain.Size{W: 20, H: 10},
			Description: "Seen from above: a tray of six bins.",
			Root:        rows(even(2), repeat(2, cols(even(3), repeat(3, leaf(domain.Bin))...))...),
		},
		{
			Key: "car", Name: "Car", Icon: "🚗", View: domain.TopView, Size: domain.Size{W: 70, H: 180},
			Description: "Seen from above: glovebox, console, door pockets, back seat and trunk.",
			Root: rows([]float64{0.6, 1, 1.2, 1.3},
				cols([]float64{1, 1}, named(domain.Bin, "Glovebox"), named(domain.Bin, "Driver door pocket")),
				named(domain.Bin, "Center console"),
				named(domain.Open, "Back seat"),
				named(domain.Open, "Trunk"),
			),
		},
		{
			Key: "blank", Name: "Blank", Icon: "⬜", View: domain.FrontView, Size: domain.Size{W: 36, H: 36},
			Description: "One open space. Split it however the real thing is built.",
			Root:        leaf(domain.Open),
		},
	}
}
