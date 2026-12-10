// Package geom is the floor plan's geometry: which room a container stands in, turning a shape, and
// the sizes things get when they're first drawn. It's pure: shapes in, answers out. Shapes are
// domain.Geometry boxes in inches on a level's plan, never tilted.
package geom

import "hearth/internal/domain"

// Center is the middle of a shape's box.
func Center(g domain.Geometry) (x, y float64) { return g.X + g.W/2, g.Y + g.H/2 }

// Contains reports whether the point x, y is inside the shape (on the edge counts).
func Contains(g domain.Geometry, x, y float64) bool {
	if g.W <= 0 || g.H <= 0 {
		return false
	}
	if g.Shape == domain.Ellipse {
		cx, cy := Center(g)
		dx, dy := (x-cx)/(g.W/2), (y-cy)/(g.H/2)
		return dx*dx+dy*dy <= 1+1e-9
	}
	return x >= g.X && x <= g.X+g.W && y >= g.Y && y <= g.Y+g.H
}

// Area is the shape's area in square inches.
func Area(g domain.Geometry) float64 {
	a := g.W * g.H
	if g.Shape == domain.Ellipse {
		a *= 3.141592653589793 / 4
	}
	return a
}

// RoomAt is the room whose shape holds the point, or 0 for none. Rooms without a shape don't
// count; where drawn rooms overlap (a closet drawn inside a bedroom), the smallest one wins.
func RoomAt(rooms []domain.Place, x, y float64) domain.ID {
	var best domain.ID
	bestArea := 0.0
	for _, r := range rooms {
		if r.Geometry == nil || !Contains(*r.Geometry, x, y) {
			continue
		}
		if a := Area(*r.Geometry); best == 0 || a < bestArea {
			best, bestArea = r.ID, a
		}
	}
	return best
}

// RoomUnder is the room a shape stands in: the one holding its middle (see RoomAt).
func RoomUnder(rooms []domain.Place, g domain.Geometry) domain.ID {
	x, y := Center(g)
	return RoomAt(rooms, x, y)
}

// Turn turns a shape a quarter turn clockwise about its center: its box swaps width and height,
// and its front moves to the next side (bottom → left → top → right).
func Turn(g domain.Geometry) domain.Geometry {
	cx, cy := Center(g)
	g.W, g.H = g.H, g.W
	g.X, g.Y = cx-g.W/2, cy-g.H/2
	next := map[domain.Side]domain.Side{
		domain.Bottom: domain.Left, domain.Left: domain.Top, domain.Top: domain.Right, domain.Right: domain.Bottom,
	}
	if g.Front == "" {
		g.Front = domain.Bottom
	}
	g.Front = next[g.Front]
	return g
}

// Footprint is the size a container is first drawn at on the plan, from its real size, with its
// front at the bottom: its width across, and its depth down. A container seen from above (a car, a
// toolbox) without a depth uses its layout's height, which is its length on the ground. A front
// without a depth is something on a wall (a pegboard): a few inches deep.
func Footprint(s *domain.Size, view domain.View) (w, h float64) {
	w, h = 36, 24
	if s == nil {
		return w, h
	}
	if s.W > 0 {
		w = s.W
	}
	switch {
	case s.D > 0:
		h = s.D
	case view == domain.TopView && s.H > 0:
		h = s.H
	case s.H > 0:
		h = 4
	}
	return w, h
}
