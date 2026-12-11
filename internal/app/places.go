package app

import (
	"context"
	"fmt"
	"strings"

	"hearth/internal/domain"
	"hearth/internal/layout"
	"hearth/internal/store"
)

// Places lists every place in the house. The web app builds the tree from ParentID.
func (a *App) Places(ctx context.Context) ([]domain.Place, error) {
	var out []domain.Place
	err := a.read(ctx, func(tx *store.Tx) (err error) {
		out, err = tx.Places()
		return err
	})
	return out, err
}

// Templates lists the ready-made containers.
func (a *App) Templates() []layout.Template { return layout.Templates() }

// NewPlace is what's needed to add a place. A container can start from a template (its layout,
// size, view and icon); without one it's a single open space.
type NewPlace struct {
	ParentID domain.ID        `json:"parentId"`
	Kind     domain.PlaceKind `json:"kind"`
	Name     string           `json:"name"`
	Icon     string           `json:"icon"`
	Color    string           `json:"color"`
	Template string           `json:"template"`
}

// AddPlace adds a building, level, room, container or spot. Compartments come from containers'
// layouts.
func (a *App) AddPlace(ctx context.Context, who domain.Actor, np NewPlace) (domain.Place, error) {
	if who.PersonID == 0 {
		return domain.Place{}, ErrNoPerson
	}
	var p domain.Place
	err := a.write(ctx, who, func(tx *store.Tx) (err error) {
		p, err = addPlace(tx, np, nil)
		return err
	})
	return p, err
}

// addPlace adds a place (and a container's compartments) in tx, drawn on the plan at geometry when
// that isn't nil, and logs it.
func addPlace(tx *store.Tx, np NewPlace, geometry *domain.Geometry) (domain.Place, error) {
	p := domain.Place{ParentID: np.ParentID, Kind: np.Kind, Name: np.Name, Icon: np.Icon, Color: np.Color,
		Aliases: []string{}, Geometry: geometry}
	if p.Kind == domain.Compartment {
		return p, domain.Invalid("kind", "compartments come from a container's layout: split the container instead")
	}
	var tpl layout.Template
	if p.Kind == domain.Container {
		key := np.Template
		if key == "" {
			key = "blank"
		}
		var ok bool
		if tpl, ok = layout.Find(key); !ok {
			return p, domain.Invalid("template", fmt.Sprintf("there's no template %q", key))
		}
		if p.Icon == "" {
			p.Icon = tpl.Icon
		}
		p.View, p.Template = tpl.View, tpl.Key
		size := tpl.Size
		p.Size = &size
	}
	if err := p.Clean(); err != nil {
		return p, err
	}
	if err := checkParent(tx, &p); err != nil {
		return p, err
	}
	siblings, err := tx.Children(p.ParentID)
	if err != nil {
		return p, err
	}
	p.Sort = len(siblings)
	if err := tx.SavePlace(&p); err != nil {
		return p, err
	}
	if p.Kind == domain.Container {
		root, interiors := layout.Build(tpl.Root)
		if _, err := applyLayout(tx, &p, root, interiors); err != nil {
			return p, err
		}
	}
	_, err = tx.Log("place.added", "Added "+describe(tx, p), []domain.Ref{p.Ref(), domain.RefOf("place", p.ParentID)}, nil)
	return p, err
}

// checkParent makes sure p may sit in its parent.
func checkParent(tx *store.Tx, p *domain.Place) error {
	if p.ParentID == 0 {
		if !domain.CanContain("", p.Kind) {
			return domain.Invalid("parentId", fmt.Sprintf("a %s has to be inside something", p.Kind))
		}
		return nil
	}
	parent, err := tx.Place(p.ParentID)
	if err == domain.ErrNotFound {
		return domain.Invalid("parentId", "that place doesn't exist")
	}
	if err != nil {
		return err
	}
	if !domain.CanContain(parent.Kind, p.Kind) {
		return domain.Invalid("parentId", fmt.Sprintf("a %s can't go in a %s", p.Kind, parent.Kind))
	}
	return nil
}

// describe names a place with where it is, for event summaries: "Hutch in Kitchen".
func describe(tx *store.Tx, p domain.Place) string {
	if p.ParentID == 0 {
		return p.Name
	}
	parent, err := tx.Place(p.ParentID)
	if err != nil {
		return p.Name
	}
	return p.Name + " in " + parent.Name
}

// PlaceChange is the editable part of a place: everything except its layout (SaveLayout) and kind.
type PlaceChange struct {
	ParentID domain.ID        `json:"parentId"`
	Name     string           `json:"name"`
	Aliases  []string         `json:"aliases"`
	Icon     string           `json:"icon"`
	Color    string           `json:"color"`
	View     domain.View      `json:"view"`
	Size     *domain.Size     `json:"size"`
	Role     domain.PlaceRole `json:"role"`
	Notes    string           `json:"notes"`
}

// SavePlace changes a place. Changing its parent moves it (with everything inside). Renaming a
// compartment renames its leaf in the container's layout; an empty name goes back to the automatic
// one.
func (a *App) SavePlace(ctx context.Context, who domain.Actor, id domain.ID, ch PlaceChange) (domain.Place, error) {
	if who.PersonID == 0 {
		return domain.Place{}, ErrNoPerson
	}
	var p domain.Place
	err := a.write(ctx, who, func(tx *store.Tx) error {
		var err error
		if p, err = tx.Place(id); err != nil {
			return err
		}
		old := p
		p.Name, p.Aliases, p.Icon, p.Color, p.View, p.Size = ch.Name, ch.Aliases, ch.Icon, ch.Color, ch.View, ch.Size
		p.Role, p.Notes = ch.Role, ch.Notes
		if p.Aliases == nil {
			p.Aliases = []string{}
		}
		if err := p.Clean(); err != nil {
			return err
		}
		moved := ch.ParentID != old.ParentID
		if moved {
			if p.Kind == domain.Compartment {
				return domain.Invalid("parentId", "a compartment belongs to its container's layout and can't be moved")
			}
			p.ParentID = ch.ParentID
			if err := checkParent(tx, &p); err != nil {
				return err
			}
			if p.ParentID != 0 {
				inside, err := tx.IsInside(p.ParentID, p.ID)
				if err != nil {
					return err
				}
				if inside {
					return domain.Invalid("parentId", "a place can't go inside itself")
				}
			}
			siblings, err := tx.Children(p.ParentID)
			if err != nil {
				return err
			}
			p.Sort = len(siblings)
			if err := offOtherPlans(tx, &p, old.ParentID); err != nil {
				return err
			}
		}
		if p.Kind == domain.Compartment && p.Name != old.Name {
			if err := renameCompartment(tx, &p); err != nil {
				return err
			}
		}
		if err := tx.SavePlace(&p); err != nil {
			return err
		}
		summary := "Changed " + describe(tx, p)
		refs := []domain.Ref{p.Ref()}
		if moved {
			summary = "Moved " + describe(tx, p)
			refs = append(refs, domain.RefOf("place", old.ParentID), domain.RefOf("place", p.ParentID))
		}
		_, err = tx.Log("place.saved", summary, refs, nil)
		return err
	})
	return p, err
}

// levelOf is the level a place is on (the place itself when it's a level), or 0.
func levelOf(tx *store.Tx, id domain.ID) (domain.ID, error) {
	for id != 0 {
		p, err := tx.Place(id)
		if err != nil {
			return 0, err
		}
		if p.Kind == domain.Level {
			return p.ID, nil
		}
		id = p.ParentID
	}
	return 0, nil
}

// offOtherPlans takes p (and everything in it) off the floor plan when a move takes it to another
// level: its shape was drawn on the old level's plan.
func offOtherPlans(tx *store.Tx, p *domain.Place, oldParent domain.ID) error {
	from, err := levelOf(tx, oldParent)
	if err != nil {
		return err
	}
	to, err := levelOf(tx, p.ParentID)
	if err != nil || from == to {
		return err
	}
	if p.Kind != domain.Level {
		p.Geometry = nil
	}
	inside, err := tx.Descendants(p.ID)
	if err != nil {
		return err
	}
	for i := range inside {
		if q := &inside[i]; q.Geometry != nil && q.Kind != domain.Level {
			q.Geometry = nil
			if err := tx.SavePlace(q); err != nil {
				return err
			}
		}
	}
	return nil
}

// renameCompartment sets the compartment's own name on its leaf and re-applies the parent's layout,
// so automatic names stay right (and p.Name becomes the automatic one when it was cleared).
func renameCompartment(tx *store.Tx, p *domain.Place) error {
	parent, err := tx.Place(p.ParentID)
	if err != nil {
		return err
	}
	if parent.Layout == nil {
		return nil
	}
	leaf := layout.FindLeaf(parent.Layout, p.ID)
	if leaf == nil {
		return nil
	}
	leaf.Name = p.Name
	if _, err := applyLayout(tx, &parent, *parent.Layout, nil); err != nil {
		return err
	}
	fresh, err := tx.Place(p.ID)
	if err != nil {
		return err
	}
	p.Name = fresh.Name
	return nil
}

// LayoutChange is a new layout for a container (or a compartment's interior), with its view and
// size when they change along with it.
type LayoutChange struct {
	Layout domain.Cell  `json:"layout"`
	View   domain.View  `json:"view"`
	Size   *domain.Size `json:"size"`
}

// LayoutResult says what a layout change did.
type LayoutResult struct {
	Place domain.Place `json:"place"`
	// Moved counts the things (bins, boxes, items) taken out of removed compartments and put
	// straight into the container.
	Moved int `json:"moved"`
}

// SaveLayout gives a container (or a compartment) a new layout: see applyLayout.
func (a *App) SaveLayout(ctx context.Context, who domain.Actor, id domain.ID, ch LayoutChange) (LayoutResult, error) {
	if who.PersonID == 0 {
		return LayoutResult{}, ErrNoPerson
	}
	var res LayoutResult
	err := a.write(ctx, who, func(tx *store.Tx) error {
		p, err := tx.Place(id)
		if err != nil {
			return err
		}
		if p.Kind != domain.Container && p.Kind != domain.Compartment {
			return domain.Invalid("layout", fmt.Sprintf("a %s doesn't have a layout", p.Kind))
		}
		if p.Kind == domain.Compartment {
			parent, err := tx.Place(p.ParentID)
			if err != nil {
				return err
			}
			if parent.Kind == domain.Compartment {
				return domain.Invalid("layout", fmt.Sprintf("%s is already inside %s, so it can't be divided again: list what's there instead", p.Name, parent.Name))
			}
		}
		if ch.View != "" {
			p.View = ch.View
		}
		if ch.Size != nil {
			p.Size = ch.Size
		}
		if err := p.Clean(); err != nil {
			return err
		}
		if res.Moved, err = applyLayout(tx, &p, ch.Layout, nil); err != nil {
			return err
		}
		res.Place = p
		n := countStorage(p.Layout)
		summary := fmt.Sprintf("Changed the layout of %s (%d %s)", describe(tx, p), n, plural(n, "compartment", "compartments"))
		_, err = tx.Log("place.layout", summary, []domain.Ref{p.Ref()}, map[string]int{"moved": res.Moved})
		return err
	})
	return res, err
}

// ApplyTemplate replaces a container's layout with a template's (its compartments' contents are
// kept where a compartment survives, otherwise moved into the container). The size, view and
// icon follow the template.
func (a *App) ApplyTemplate(ctx context.Context, who domain.Actor, id domain.ID, key string) (LayoutResult, error) {
	if who.PersonID == 0 {
		return LayoutResult{}, ErrNoPerson
	}
	tpl, ok := layout.Find(key)
	if !ok {
		return LayoutResult{}, domain.Invalid("template", fmt.Sprintf("there's no template %q", key))
	}
	var res LayoutResult
	err := a.write(ctx, who, func(tx *store.Tx) error {
		p, err := tx.Place(id)
		if err != nil {
			return err
		}
		if p.Kind != domain.Container {
			return domain.Invalid("template", "templates are for containers")
		}
		size := tpl.Size
		p.Size, p.View, p.Template = &size, tpl.View, tpl.Key
		if p.Icon == "" {
			p.Icon = tpl.Icon
		}
		// The template's tree takes over: the old compartments are matched by nothing, so they're
		// replaced (their contents moved into the container).
		root, interiors := layout.Build(tpl.Root)
		if res.Moved, err = applyLayout(tx, &p, root, interiors); err != nil {
			return err
		}
		res.Place = p
		_, err = tx.Log("place.layout", fmt.Sprintf("Made %s a %s", describe(tx, p), strings.ToLower(tpl.Name)),
			[]domain.Ref{p.Ref()}, map[string]any{"template": tpl.Key, "moved": res.Moved})
		return err
	})
	return res, err
}

func countStorage(root *domain.Cell) int {
	if root == nil {
		return 0
	}
	n := 0
	for _, l := range layout.Leaves(root) {
		if l.Cell.Type != domain.Gap {
			n++
		}
	}
	return n
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// applyLayout makes place's compartments match the layout root:
//   - every storage leaf gets a compartment: the one it names when that's still one of place's
//     compartments, otherwise a new one;
//   - each compartment takes its leaf's name (or the automatic one), type and reading order;
//   - compartments no leaf names any more are deleted, after what's inside them (bins, boxes and,
//     from M3, items) is moved straight into place;
//   - interiors (from templates) become the layouts of the new compartments.
//
// It saves place with the finished layout and returns how many things it moved.
func applyLayout(tx *store.Tx, place *domain.Place, root domain.Cell, interiors map[string]layout.Interior) (int, error) {
	if err := layout.Validate(&root); err != nil {
		return 0, err
	}
	layout.EnsureKeys(&root)
	kids, err := tx.Children(place.ID)
	if err != nil {
		return 0, err
	}
	existing := map[domain.ID]domain.Place{}
	for _, k := range kids {
		if k.Kind == domain.Compartment {
			existing[k.ID] = k
		}
	}
	auto := layout.AutoNames(&root)
	used := map[domain.ID]bool{}
	for i, l := range layout.Leaves(&root) {
		c := l.Cell
		if c.Type == domain.Gap {
			continue
		}
		name := c.Name
		if name == "" {
			name = auto[c]
		}
		cp, ok := existing[c.PlaceID]
		if ok && !used[c.PlaceID] {
			if cp.Name != name || cp.CellType != c.Type || cp.Sort != i {
				cp.Name, cp.CellType, cp.Sort = name, c.Type, i
				if err := tx.SavePlace(&cp); err != nil {
					return 0, err
				}
			}
		} else {
			cp = domain.Place{ParentID: place.ID, Kind: domain.Compartment, Name: name, CellType: c.Type, Sort: i,
				View: domain.FrontView, Aliases: []string{}}
			if err := tx.SavePlace(&cp); err != nil {
				return 0, err
			}
			c.PlaceID = cp.ID
		}
		used[cp.ID] = true
		if in, ok := interiors[c.Key]; ok {
			cp.View = in.View
			if _, err := applyLayout(tx, &cp, in.Root, in.Interiors); err != nil {
				return 0, err
			}
		}
	}
	moved := 0
	for id := range existing {
		if used[id] {
			continue
		}
		n, err := evacuate(tx, id, place.ID)
		if err != nil {
			return 0, err
		}
		moved += n
		if err := tx.DeletePlace(id); err != nil {
			return 0, err
		}
	}
	place.Layout = &root
	if err := tx.SavePlace(place); err != nil {
		return 0, err
	}
	return moved, nil
}

// evacuate moves what's inside compartment id (and the compartments of its interior) straight into
// place to, so deleting the compartment loses nothing. It returns how many things it moved.
func evacuate(tx *store.Tx, id, to domain.ID) (int, error) {
	inside, err := tx.Descendants(id)
	if err != nil {
		return 0, err
	}
	// The compartments being removed: id and its interior's compartments.
	removed := map[domain.ID]bool{id: true}
	for changed := true; changed; {
		changed = false
		for _, p := range inside {
			if p.Kind == domain.Compartment && removed[p.ParentID] && !removed[p.ID] {
				removed[p.ID], changed = true, true
			}
		}
	}
	n := 0
	for r := range removed {
		moved, err := tx.MoveItems(r, to)
		if err != nil {
			return 0, err
		}
		n += moved
	}
	for _, p := range inside {
		if p.Kind != domain.Compartment && removed[p.ParentID] {
			// After the compartments, which are numbered in their layout's reading order.
			p.ParentID, p.Sort = to, layout.MaxLeaves+n
			if err := tx.SavePlace(&p); err != nil {
				return 0, err
			}
			n++
		}
	}
	return n, nil
}

// DeletePlace removes a place. A place with things inside is only removed with withContents (the
// error says what's inside). Removing a compartment takes its leaf out of the container's layout and
// moves its contents into the container.
func (a *App) DeletePlace(ctx context.Context, who domain.Actor, id domain.ID, withContents bool) error {
	if who.PersonID == 0 {
		return ErrNoPerson
	}
	return a.write(ctx, who, func(tx *store.Tx) error {
		p, err := tx.Place(id)
		if err != nil {
			return err
		}
		if p.Kind == domain.Compartment {
			parent, err := tx.Place(p.ParentID)
			if err != nil {
				return err
			}
			if parent.Layout == nil || !layout.RemoveLeaf(parent.Layout, id) {
				return domain.Invalid("id", "a compartment that fills its whole container can't be removed: change the layout instead")
			}
			if _, err := applyLayout(tx, &parent, *parent.Layout, nil); err != nil {
				return err
			}
			_, err = tx.Log("place.layout", "Removed "+p.Name+" from "+parent.Name, []domain.Ref{parent.Ref(), p.Ref()}, nil)
			return err
		}
		inside, err := tx.Descendants(id)
		if err != nil {
			return err
		}
		others := 0
		for _, d := range inside {
			if d.Kind != domain.Compartment {
				others++
			}
		}
		things, err := tx.CountItemsIn(id)
		if err != nil {
			return err
		}
		if (others > 0 || things > 0) && !withContents {
			var parts []string
			if others > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", others, plural(others, "place", "places")))
			}
			if things > 0 {
				parts = append(parts, fmt.Sprintf("%d %s", things, plural(things, "item", "items")))
			}
			return domain.Conflict("%s has %s inside it", p.Name, strings.Join(parts, " and "))
		}
		summary := "Removed " + describe(tx, p)
		if err := tx.DeletePlace(id); err != nil {
			return err
		}
		_, err = tx.Log("place.deleted", summary, []domain.Ref{p.Ref(), domain.RefOf("place", p.ParentID)}, map[string]any{"place": p})
		return err
	})
}

// ReorderPlaces puts parent's children (not compartments, whose order is their layout's) in the
// order given.
func (a *App) ReorderPlaces(ctx context.Context, who domain.Actor, parent domain.ID, ids []domain.ID) error {
	if who.PersonID == 0 {
		return ErrNoPerson
	}
	return a.write(ctx, who, func(tx *store.Tx) error {
		kids, err := tx.Children(parent)
		if err != nil {
			return err
		}
		mine := map[domain.ID]bool{}
		for _, k := range kids {
			if k.Kind != domain.Compartment {
				mine[k.ID] = true
			}
		}
		if len(ids) != len(mine) {
			return domain.Invalid("ids", "list every place in it exactly once")
		}
		for i, id := range ids {
			if !mine[id] {
				return domain.Invalid("ids", "list every place in it exactly once")
			}
			delete(mine, id)
			if err := tx.SetPlaceSort(id, i); err != nil {
				return err
			}
		}
		_, err = tx.Log("place.reordered", "Reordered places", []domain.Ref{domain.RefOf("place", parent)}, nil)
		return err
	})
}
