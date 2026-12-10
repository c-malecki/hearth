package geom

import (
	"testing"

	"hearth/internal/domain"
)

func rect(x, y, w, h float64) domain.Geometry {
	return domain.Geometry{Shape: domain.Rect, X: x, Y: y, W: w, H: h}
}

func TestContains(t *testing.T) {
	r := rect(10, 10, 100, 50)
	e := domain.Geometry{Shape: domain.Ellipse, X: 0, Y: 0, W: 100, H: 100}
	for _, c := range []struct {
		g    domain.Geometry
		x, y float64
		want bool
	}{
		{r, 10, 10, true},   // a corner
		{r, 60, 35, true},   // the middle
		{r, 110, 60, true},  // the far corner
		{r, 111, 35, false}, // just outside
		{r, 9, 35, false},
		{e, 50, 50, true},
		{e, 50, 0, true},  // the top of the circle
		{e, 5, 5, false},  // the box's corner isn't in the circle
		{e, 15, 15, true}, // inside the curve
		{rect(0, 0, 0, 10), 0, 5, false},
	} {
		if got := Contains(c.g, c.x, c.y); got != c.want {
			t.Errorf("Contains(%+v, %v, %v) = %v", c.g, c.x, c.y, got)
		}
	}
}

func TestRoomAtPicksTheSmallestDrawnRoom(t *testing.T) {
	bedroom := rect(0, 0, 200, 150)
	closet := rect(150, 0, 50, 40)
	hall := rect(200, 0, 60, 150)
	rooms := []domain.Place{
		{ID: 1, Geometry: &bedroom},
		{ID: 2, Geometry: &closet},
		{ID: 3, Geometry: &hall},
		{ID: 4}, // not drawn yet
	}
	for _, c := range []struct {
		x, y float64
		want domain.ID
	}{
		{50, 50, 1},
		{170, 20, 2}, // in the closet, which is inside the bedroom
		{230, 100, 3},
		{500, 500, 0},
	} {
		if got := RoomAt(rooms, c.x, c.y); got != c.want {
			t.Errorf("RoomAt(%v, %v) = %v, want %v", c.x, c.y, got, c.want)
		}
	}
}

func TestTurn(t *testing.T) {
	g := rect(0, 0, 40, 20)
	g = Turn(g)
	if g.W != 20 || g.H != 40 || g.X != 10 || g.Y != -10 || g.Front != domain.Left {
		t.Fatalf("one turn: %+v", g)
	}
	for range 3 {
		g = Turn(g)
	}
	if g != (domain.Geometry{Shape: domain.Rect, X: 0, Y: 0, W: 40, H: 20, Front: domain.Bottom}) {
		t.Fatalf("four turns: %+v", g)
	}
}

func TestFootprint(t *testing.T) {
	for _, c := range []struct {
		size *domain.Size
		view domain.View
		w, h float64
	}{
		{&domain.Size{W: 40, H: 36, D: 18}, domain.FrontView, 40, 18}, // a hutch
		{&domain.Size{W: 70, H: 180}, domain.TopView, 70, 180},        // a car
		{&domain.Size{W: 48, H: 24}, domain.FrontView, 48, 4},         // a pegboard on a wall
		{nil, domain.FrontView, 36, 24},
	} {
		if w, h := Footprint(c.size, c.view); w != c.w || h != c.h {
			t.Errorf("Footprint(%+v, %s) = %v×%v, want %v×%v", c.size, c.view, w, h, c.w, c.h)
		}
	}
}
