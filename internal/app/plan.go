package app

import (
	"context"
	"fmt"
	"strings"

	"hearth/internal/domain"
	"hearth/internal/geom"
	"hearth/internal/store"
)

// A level's floor plan is the level's own geometry (the plan's bounds), its drawn shapes that
// aren't places (stairs, a table), and the geometry of the rooms, containers and spots on it. The
// editor saves it all at once (SavePlan), so a drawing session is one change in the history.

// PlanPlace is one room, container or spot in a plan save: an existing one (ID) or a new one drawn
// in the editor (Key, with its kind, name and, for a container, template). A nil Geometry takes an
// existing place off the plan (it stays in the house).
type PlanPlace struct {
	ID       domain.ID        `json:"id"`
	Key      string           `json:"key"`
	Kind     domain.PlaceKind `json:"kind"`
	Name     string           `json:"name"`
	Icon     string           `json:"icon"`
	Template string           `json:"template"`
	Geometry *domain.Geometry `json:"geometry"`
	// Color, when set, is a room's new color ("" for none); nil keeps it.
	Color *string `json:"color,omitempty"`
}

// PlanChange is a whole floor plan. Places on the level that aren't listed keep their geometry.
type PlanChange struct {
	Bounds domain.Geometry    `json:"bounds"`
	Shapes []domain.PlanShape `json:"shapes"`
	Places []PlanPlace        `json:"places"`
	// Color, when set, is the floor's new color ("" for plain); nil keeps it.
	Color *string `json:"color,omitempty"`
}

// PlanResult says what a plan save did.
type PlanResult struct {
	Level domain.Place `json:"level"`
	// Added maps each new place's editor key to its id.
	Added map[string]domain.ID `json:"added"`
	// Moved lists the containers and spots that now stand in another room ("Hutch → Dining room").
	Moved []string `json:"moved"`
}

// SavePlan saves a level's floor plan. Containers and spots then belong to the drawn room their
// middle is in: dragging the hutch into the dining room on the plan moves it there. One that's
// outside every drawn room stands on the level itself, unless its room isn't drawn yet.
func (a *App) SavePlan(ctx context.Context, who domain.Actor, levelID domain.ID, ch PlanChange) (PlanResult, error) {
	if who.PersonID == 0 {
		return PlanResult{}, ErrNoPerson
	}
	res := PlanResult{Added: map[string]domain.ID{}, Moved: []string{}}
	err := a.write(ctx, who, func(tx *store.Tx) error {
		level, err := tx.Place(levelID)
		if err != nil {
			return err
		}
		if level.Kind != domain.Level {
			return domain.Invalid("bounds", fmt.Sprintf("a %s doesn't have a floor plan; its levels do", level.Kind))
		}
		bounds := ch.Bounds
		bounds.Shape, bounds.X, bounds.Y, bounds.Front = domain.Rect, 0, 0, ""
		level.Geometry, level.Shapes = &bounds, ch.Shapes
		if ch.Color != nil {
			level.Color = *ch.Color
		}
		if err := level.Clean(); err != nil {
			return err
		}
		if err := tx.SavePlace(&level); err != nil {
			return err
		}

		// What's on this floor: its rooms, and the containers and spots standing in them or on
		// the level itself (not a bin on a shelf).
		inside, err := tx.Descendants(levelID)
		if err != nil {
			return err
		}
		byID := map[domain.ID]*domain.Place{}
		var order []domain.ID // byID's places in tree order, then the new ones
		isRoom := map[domain.ID]bool{}
		for i := range inside {
			p := &inside[i]
			if p.Kind == domain.Room && p.ParentID == levelID {
				isRoom[p.ID] = true
			}
		}
		for i := range inside {
			p := &inside[i]
			switch {
			case isRoom[p.ID]:
			case (p.Kind == domain.Container || p.Kind == domain.Spot) && (p.ParentID == levelID || isRoom[p.ParentID]):
			default:
				continue
			}
			byID[p.ID] = p
			order = append(order, p.ID)
		}

		// Shapes for the places already here, then new rooms, then new containers and spots, which
		// go straight into the drawn room they stand in.
		changed := map[domain.ID]bool{}
		var added []domain.Ref
		roomsNow := func() []domain.Place {
			var rooms []domain.Place
			for _, id := range order {
				if isRoom[id] {
					rooms = append(rooms, *byID[id])
				}
			}
			return rooms
		}
		for pass := range 2 {
			var rooms []domain.Place
			if pass == 1 {
				rooms = roomsNow()
			}
			for i, pp := range ch.Places {
				field := fmt.Sprintf("places[%d]", i)
				if newRoom := pp.ID == 0 && pp.Kind == domain.Room; (pass == 0) != (pp.ID != 0 || newRoom) {
					continue
				}
				if pp.Geometry != nil {
					if err := pp.Geometry.Clean(field); err != nil {
						return err
					}
				}
				if pp.ID != 0 {
					p, ok := byID[pp.ID]
					if !ok {
						return domain.Invalid(field, "that place isn't a room, container or spot on this floor")
					}
					p.Geometry = pp.Geometry
					if pp.Color != nil && p.Kind == domain.Room {
						p.Color = *pp.Color
					}
					changed[p.ID] = true
					continue
				}
				switch pp.Kind {
				case domain.Room, domain.Container, domain.Spot:
				default:
					return domain.Invalid(field, "only rooms, containers and spots are drawn on a plan")
				}
				if pp.Key == "" || res.Added[pp.Key] != 0 {
					return domain.Invalid(field, "a new place needs its own key")
				}
				if pp.Geometry == nil {
					return domain.Invalid(field, "a new place needs its shape")
				}
				parent := levelID
				if pp.Kind != domain.Room {
					if r := geom.RoomUnder(rooms, *pp.Geometry); r != 0 {
						parent = r
					}
				}
				color := ""
				if pp.Color != nil && pp.Kind == domain.Room {
					color = *pp.Color
				}
				p, err := addPlace(tx, NewPlace{ParentID: parent, Kind: pp.Kind, Name: pp.Name, Icon: pp.Icon,
					Color: color, Template: pp.Template}, pp.Geometry)
				if err != nil {
					if ve, ok := err.(*domain.ValidationError); ok && ve.Field == "name" {
						return domain.Invalid(field, "give every new "+string(pp.Kind)+" a name")
					}
					return err
				}
				res.Added[pp.Key] = p.ID
				added = append(added, p.Ref())
				byID[p.ID] = &p
				order = append(order, p.ID)
				if p.Kind == domain.Room {
					isRoom[p.ID] = true
				}
			}
		}

		// Containers and spots belong to the drawn room they stand in.
		rooms := roomsNow()
		var moved []domain.Ref
		for _, id := range order {
			p := byID[id]
			if (p.Kind != domain.Container && p.Kind != domain.Spot) || p.Geometry == nil {
				continue
			}
			to := geom.RoomUnder(rooms, *p.Geometry)
			if to == 0 {
				if from, ok := byID[p.ParentID]; !ok || from.Geometry == nil {
					continue // on the level already, or its room isn't drawn yet: leave it
				}
				to = levelID
			}
			if to == p.ParentID {
				continue
			}
			siblings, err := tx.Children(to)
			if err != nil {
				return err
			}
			p.ParentID, p.Sort = to, len(siblings)
			changed[p.ID] = true
			where := level.Name
			if r, ok := byID[to]; ok {
				where = r.Name
			}
			res.Moved = append(res.Moved, p.Name+" → "+where)
			moved = append(moved, p.Ref(), domain.RefOf("place", to))
		}

		for _, id := range order {
			if !changed[id] {
				continue
			}
			p := byID[id]
			if err := p.Clean(); err != nil {
				return err
			}
			if err := tx.SavePlace(p); err != nil {
				return err
			}
		}
		if res.Level, err = tx.Place(levelID); err != nil {
			return err
		}
		summary := "Changed the floor plan of " + describe(tx, level)
		var notes []string
		if n := len(res.Added); n > 0 {
			notes = append(notes, fmt.Sprintf("%d added", n))
		}
		if len(res.Moved) > 0 {
			notes = append(notes, "moved "+strings.Join(res.Moved, ", "))
		}
		if len(notes) > 0 {
			summary += " (" + strings.Join(notes, "; ") + ")"
		}
		refs := append(append([]domain.Ref{level.Ref()}, added...), moved...)
		_, err = tx.Log("place.plan", summary, refs, map[string]any{"added": len(res.Added), "moved": res.Moved})
		return err
	})
	return res, err
}
