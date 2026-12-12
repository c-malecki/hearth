package layout

import (
	"math"
	"slices"
	"testing"

	"hearth/internal/domain"
)

func names(t *testing.T, root domain.Cell) []string {
	t.Helper()
	if err := Validate(&root); err != nil {
		t.Fatal(err)
	}
	auto := AutoNames(&root)
	var out []string
	for _, l := range Leaves(&root) {
		if l.Cell.Type == domain.Gap {
			continue
		}
		out = append(out, auto[l.Cell])
	}
	return out
}

func build(t TCell) domain.Cell {
	c, _ := Build(t)
	return c
}

func eq(a, b []string) bool {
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

func TestAutoNames(t *testing.T) {
	cases := []struct {
		name string
		root TCell
		want []string
	}{
		{"one drawer", leaf(domain.Drawer), []string{"Drawer"}},
		{"hutch", rows([]float64{1, 2.5},
			cols(even(2), leaf(domain.Drawer), leaf(domain.Drawer)),
			cols(even(2), leaf(domain.Door), leaf(domain.Door))),
			[]string{"Left drawer", "Right drawer", "Left door", "Right door"}},
		{"three shelves", shelves(3), []string{"Top shelf", "Middle shelf", "Bottom shelf"}},
		{"five shelves", shelves(5), []string{"Top shelf", "Shelf 2", "Shelf 3", "Shelf 4", "Bottom shelf"}},
		{"2x2 bins", rows(even(2), cols(even(2), leaf(domain.Bin), leaf(domain.Bin)), cols(even(2), leaf(domain.Bin), leaf(domain.Bin))),
			[]string{"Top-left bin", "Top-right bin", "Bottom-left bin", "Bottom-right bin"}},
		{"3x3 cubbies", rows(even(3), repeat(3, cols(even(3), repeat(3, leaf(domain.Cubby))...))...),
			[]string{"Top-left cubby", "Top-middle cubby", "Top-right cubby", "Middle-left cubby", "Middle-middle cubby",
				"Middle-right cubby", "Bottom-left cubby", "Bottom-middle cubby", "Bottom-right cubby"}},
		{"4x3 hooks fall back to numbers", rows(even(3), repeat(3, cols(even(4), repeat(4, leaf(domain.Hook))...))...),
			[]string{"Hook 1", "Hook 2", "Hook 3", "Hook 4", "Hook 5", "Hook 6", "Hook 7", "Hook 8", "Hook 9", "Hook 10", "Hook 11", "Hook 12"}},
		{"gaps get no name", rows(even(3), leaf(domain.Door), gap("Counter"), leaf(domain.Door)), []string{"Top door", "Bottom door"}},
		{"dresser: full-width drawers get no left/right", rows([]float64{0.8, 1, 1, 1},
			cols(even(2), leaf(domain.Drawer), leaf(domain.Drawer)), leaf(domain.Drawer), leaf(domain.Drawer), leaf(domain.Drawer)),
			[]string{"Top-left drawer", "Top-right drawer", "Drawer 2", "Drawer 3", "Bottom drawer"}},
		{"types are named separately", cols(even(3), leaf(domain.Door), leaf(domain.Drawer), leaf(domain.Door)),
			[]string{"Left door", "Drawer", "Right door"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := names(t, build(c.root)); !eq(got, c.want) {
				t.Errorf("got %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestWalkRects(t *testing.T) {
	root := build(rows([]float64{1, 3}, leaf(domain.Drawer), cols([]float64{1, 1}, leaf(domain.Door), leaf(domain.Door))))
	ls := Leaves(&root)
	if len(ls) != 3 {
		t.Fatalf("%d leaves", len(ls))
	}
	want := []Rect{{0, 0, 1, 0.25}, {0, 0.25, 0.5, 0.75}, {0.5, 0.25, 0.5, 0.75}}
	for i, l := range ls {
		r := l.Rect
		if math.Abs(r.X-want[i].X)+math.Abs(r.Y-want[i].Y)+math.Abs(r.W-want[i].W)+math.Abs(r.H-want[i].H) > 1e-9 {
			t.Errorf("leaf %d rect %+v, want %+v", i, r, want[i])
		}
	}
	if p := ls[2].Path; len(p) != 2 || p[0] != 1 || p[1] != 1 {
		t.Errorf("path %v", p)
	}
}

func TestValidate(t *testing.T) {
	bad := []struct {
		name string
		root domain.Cell
	}{
		{"unknown split", domain.Cell{Split: "diagonal", Sizes: []float64{1, 1}, Children: []domain.Cell{{}, {}}}},
		{"sizes don't match", domain.Cell{Split: "rows", Sizes: []float64{1}, Children: []domain.Cell{{}, {}}}},
		{"zero size", domain.Cell{Split: "rows", Sizes: []float64{1, 0}, Children: []domain.Cell{{}, {}}}},
		{"one child", domain.Cell{Split: "rows", Sizes: []float64{1}, Children: []domain.Cell{{}}}},
		{"bad type", domain.Cell{Type: "trapdoor"}},
		{"compartment twice", domain.Cell{Split: "cols", Sizes: []float64{1, 1}, Children: []domain.Cell{{PlaceID: 4}, {PlaceID: 4}}}},
	}
	for _, c := range bad {
		if err := Validate(&c.root); err == nil {
			t.Errorf("%s: no error", c.name)
		}
	}
	// A leaf without a type is open space, and a gap never keeps a compartment.
	ok := domain.Cell{Split: "rows", Sizes: []float64{1, 1}, Children: []domain.Cell{{}, {Type: domain.Gap, PlaceID: 9}}}
	if err := Validate(&ok); err != nil {
		t.Fatal(err)
	}
	if ok.Children[0].Type != domain.Open || ok.Children[1].PlaceID != 0 {
		t.Errorf("not cleaned: %+v", ok.Children)
	}
}

func TestRemoveLeafCollapsesSplits(t *testing.T) {
	root := domain.Cell{Split: "rows", Sizes: []float64{1, 2}, Children: []domain.Cell{
		{Type: domain.Drawer, PlaceID: 1},
		{Split: "cols", Sizes: []float64{1, 1}, Children: []domain.Cell{{Type: domain.Door, PlaceID: 2}, {Type: domain.Door, PlaceID: 3}}},
	}}
	if !RemoveLeaf(&root, 3) {
		t.Fatal("not removed")
	}
	// The cols split had one part left, so it became that door.
	if len(root.Children) != 2 || !root.Children[1].IsLeaf() || root.Children[1].PlaceID != 2 {
		t.Fatalf("root = %+v", root)
	}
	if RemoveLeaf(&root, 99) {
		t.Fatal("removed a compartment that isn't there")
	}
}

func TestEveryTemplateIsValid(t *testing.T) {
	seen := map[string]bool{}
	for _, tp := range Templates() {
		if seen[tp.Key] {
			t.Errorf("duplicate template key %q", tp.Key)
		}
		seen[tp.Key] = true
		if !slices.Contains(Groups, tp.Group) {
			t.Errorf("%s: unknown group %q", tp.Key, tp.Group)
		}
		root, inner := Build(tp.Root)
		if err := Validate(&root); err != nil {
			t.Errorf("%s: %v", tp.Key, err)
		}
		for _, in := range inner {
			r := in.Root
			if err := Validate(&r); err != nil {
				t.Errorf("%s interior: %v", tp.Key, err)
			}
			if len(in.Interiors) > 0 {
				t.Errorf("%s: an interior has interiors of its own (only one level is allowed)", tp.Key)
			}
		}
		if tp.Size.W <= 0 || tp.Size.H <= 0 {
			t.Errorf("%s: no size", tp.Key)
		}
	}
	h, _ := Find("hutch")
	_, inner := Build(h.Root)
	if len(inner) != 2 {
		t.Errorf("the hutch's doors should open onto shelves: %d interiors", len(inner))
	}
}

func TestNamedLeavesDontAffectAutoNames(t *testing.T) {
	root := build(rows(even(3), named(domain.Drawer, "Junk drawer"), leaf(domain.Drawer), leaf(domain.Drawer)))
	auto := AutoNames(&root)
	ls := Leaves(&root)
	if _, ok := auto[ls[0].Cell]; ok {
		t.Error("a named leaf got an automatic name")
	}
	if auto[ls[1].Cell] != "Top drawer" || auto[ls[2].Cell] != "Bottom drawer" {
		t.Errorf("got %q, %q", auto[ls[1].Cell], auto[ls[2].Cell])
	}
	f, _ := Find("fridge-french")
	fr := build(f.Root)
	got := []string{}
	fa := AutoNames(&fr)
	for _, l := range Leaves(&fr) {
		if n, ok := fa[l.Cell]; ok {
			got = append(got, n)
		}
	}
	if !eq(got, []string{"Top shelf", "Middle shelf", "Bottom shelf"}) {
		t.Errorf("fridge's main shelves: %q", got)
	}
}

func TestKitchenWallNames(t *testing.T) {
	w, _ := Find("kitchen-wall")
	root := build(w.Root)
	auto := AutoNames(&root)
	var got []string
	for _, l := range Leaves(&root) {
		if n, ok := auto[l.Cell]; ok {
			got = append(got, n)
		}
	}
	if !eq(got, []string{"Top drawer", "Drawer 2", "Drawer 3", "Bottom drawer"}) {
		t.Errorf("the drawer stack = %q", got)
	}
}
