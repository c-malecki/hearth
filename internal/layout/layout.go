// Package layout works with containers' split trees (domain.Cell): checking them, finding where
// each cell sits, naming compartments by position ("Top-left drawer", "Bottom shelf") and building
// trees from templates. It's pure: no storage.
package layout

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strings"

	"hearth/internal/domain"
)

// Limits on a layout, generous for real furniture.
const (
	MaxDepth  = 8
	MaxLeaves = 150
	MaxSplit  = 24 // children of one split
)

// Rect is a cell's position inside its layout, in fractions of the whole (0..1), from the top left.
type Rect struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

// Leaf is one leaf of a layout with where it sits.
type Leaf struct {
	Cell *domain.Cell
	Path []int // child indexes from the root
	Rect Rect
}

// Validate checks a layout tree: splits are rows or cols with matching positive sizes, leaves have
// valid types and short names, and it isn't too deep or too big. No compartment appears twice.
func Validate(root *domain.Cell) error {
	if root == nil {
		return domain.Invalid("layout", "missing")
	}
	leaves := 0
	seen := map[domain.ID]bool{}
	var check func(c *domain.Cell, depth int) error
	check = func(c *domain.Cell, depth int) error {
		if depth > MaxDepth {
			return domain.Invalid("layout", fmt.Sprintf("too many levels of splitting (at most %d)", MaxDepth))
		}
		if c.IsLeaf() {
			leaves++
			if leaves > MaxLeaves {
				return domain.Invalid("layout", fmt.Sprintf("too many compartments (at most %d)", MaxLeaves))
			}
			if len(c.Children) > 0 || len(c.Sizes) > 0 {
				return domain.Invalid("layout", "a leaf cell can't have children")
			}
			if c.Type == "" {
				c.Type = domain.Open
			}
			if !validType(c.Type) {
				return domain.Invalid("layout", fmt.Sprintf("%q isn't a cell type", c.Type))
			}
			c.Name = strings.Join(strings.Fields(c.Name), " ")
			if len([]rune(c.Name)) > 60 {
				return domain.Invalid("layout", "keep compartment names to 60 characters")
			}
			if c.Type == domain.Gap {
				c.PlaceID = 0
			}
			if c.PlaceID != 0 {
				if seen[c.PlaceID] {
					return domain.Invalid("layout", "a compartment appears twice")
				}
				seen[c.PlaceID] = true
			}
			return nil
		}
		if c.Split != "rows" && c.Split != "cols" {
			return domain.Invalid("layout", fmt.Sprintf("%q isn't a split (rows or cols)", c.Split))
		}
		if len(c.Children) < 2 || len(c.Children) > MaxSplit {
			return domain.Invalid("layout", fmt.Sprintf("a split needs 2 to %d parts", MaxSplit))
		}
		if len(c.Sizes) != len(c.Children) {
			return domain.Invalid("layout", "a split needs one size per part")
		}
		for _, s := range c.Sizes {
			if !(s > 0) || math.IsInf(s, 0) {
				return domain.Invalid("layout", "sizes must be positive")
			}
		}
		c.Type, c.Name, c.PlaceID, c.Key = "", "", 0, ""
		for i := range c.Children {
			if err := check(&c.Children[i], depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	return check(root, 0)
}

func validType(t domain.CellType) bool {
	for _, c := range domain.CellTypes {
		if c == t {
			return true
		}
	}
	return false
}

// EnsureKeys gives every leaf without a key a fresh one.
func EnsureKeys(root *domain.Cell) {
	Walk(root, func(l Leaf) {
		if l.Cell.Key == "" {
			l.Cell.Key = NewKey()
		}
	})
}

// NewKey makes a short random key for a leaf.
func NewKey() string {
	b := make([]byte, 5)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Walk calls fn for every leaf, in reading order (top to bottom, then left to right within a row
// split), with its position.
func Walk(root *domain.Cell, fn func(Leaf)) {
	var walk func(c *domain.Cell, path []int, r Rect)
	walk = func(c *domain.Cell, path []int, r Rect) {
		if c.IsLeaf() {
			fn(Leaf{Cell: c, Path: append([]int(nil), path...), Rect: r})
			return
		}
		total := 0.0
		for _, s := range c.Sizes {
			total += s
		}
		at := 0.0
		for i := range c.Children {
			part := c.Sizes[i] / total
			cr := r
			if c.Split == "rows" {
				cr.Y, cr.H = r.Y+at*r.H, part*r.H
			} else {
				cr.X, cr.W = r.X+at*r.W, part*r.W
			}
			at += part
			walk(&c.Children[i], append(path, i), cr)
		}
	}
	walk(root, nil, Rect{0, 0, 1, 1})
}

// Leaves lists the leaves in reading order.
func Leaves(root *domain.Cell) []Leaf {
	var out []Leaf
	Walk(root, func(l Leaf) { out = append(out, l) })
	return out
}

// FindLeaf returns the leaf whose compartment is id, or nil.
func FindLeaf(root *domain.Cell, id domain.ID) *domain.Cell {
	var found *domain.Cell
	Walk(root, func(l Leaf) {
		if l.Cell.PlaceID == id {
			found = l.Cell
		}
	})
	return found
}

// RemoveLeaf takes the leaf for compartment id out of the tree. A split left with one part is
// replaced by that part. It reports false when the compartment isn't in the tree, or is the whole
// layout (which can't be removed).
func RemoveLeaf(root *domain.Cell, id domain.ID) bool {
	var remove func(c *domain.Cell) bool
	remove = func(c *domain.Cell) bool {
		for i := range c.Children {
			ch := &c.Children[i]
			if ch.IsLeaf() && ch.PlaceID == id {
				c.Children = append(c.Children[:i], c.Children[i+1:]...)
				c.Sizes = append(c.Sizes[:i], c.Sizes[i+1:]...)
				if len(c.Children) == 1 {
					*c = c.Children[0]
				}
				return true
			}
			if !ch.IsLeaf() && remove(ch) {
				return true
			}
		}
		return false
	}
	return remove(root)
}

// typeWord is how a cell type reads in a name.
func typeWord(t domain.CellType) string {
	switch t {
	case domain.Open:
		return "space"
	default:
		return string(t)
	}
}

// AutoNames names every storage leaf without a name of its own (and not a gap) by its type and
// position among the other unnamed leaves of the same type: "Drawer" when it's the only one, "Left door"/"Right door", "Top shelf", "Shelf 3",
// "Bottom-right bin". When positions can't tell them apart, they're numbered in reading order.
func AutoNames(root *domain.Cell) map[*domain.Cell]string {
	groups := map[domain.CellType][]Leaf{}
	var order []domain.CellType
	for _, l := range Leaves(root) {
		if l.Cell.Type == domain.Gap || l.Cell.Name != "" {
			continue
		}
		if _, ok := groups[l.Cell.Type]; !ok {
			order = append(order, l.Cell.Type)
		}
		groups[l.Cell.Type] = append(groups[l.Cell.Type], l)
	}
	out := map[*domain.Cell]string{}
	for _, t := range order {
		g := groups[t]
		word := typeWord(t)
		if len(g) == 1 {
			out[g[0].Cell] = capitalize(word)
			continue
		}
		// A leaf spanning every column of its group (a full-width drawer under two small ones) needs
		// no left/right word, and doesn't count as a column; the same goes for rows.
		cx := func(r Rect) float64 { return r.X + r.W/2 }
		cy := func(r Rect) float64 { return r.Y + r.H/2 }
		wide := spanning(g, cx, func(r Rect) (float64, float64) { return r.X, r.X + r.W })
		tall := spanning(g, cy, func(r Rect) (float64, float64) { return r.Y, r.Y + r.H })
		xs, ys := positions(g, cx, wide), positions(g, cy, tall)
		names := make([]string, len(g))
		used := map[string]bool{}
		clash := false
		for i, l := range g {
			h, v, n := "", "", 0
			if !wide[i] {
				h = horizontal(xs, cx(l.Rect))
			}
			if !tall[i] {
				v, n = vertical(ys, cy(l.Rect))
			}
			var name string
			switch {
			case n > 0 && h == "":
				name = fmt.Sprintf("%s %d", capitalize(word), n)
			case n > 0:
				clash = true
			case v != "" && h != "":
				name = capitalize(v + "-" + h + " " + word)
			case v != "":
				name = capitalize(v + " " + word)
			case h != "":
				name = capitalize(h + " " + word)
			default:
				clash = true
			}
			if used[name] {
				clash = true
			}
			used[name] = true
			names[i] = name
		}
		for i, l := range g {
			if clash {
				out[l.Cell] = fmt.Sprintf("%s %d", capitalize(word), i+1)
			} else {
				out[l.Cell] = names[i]
			}
		}
	}
	return out
}

// spanning marks the leaves that reach across every position of the group along one axis.
func spanning(g []Leaf, center func(Rect) float64, extent func(Rect) (float64, float64)) []bool {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, l := range g {
		c := center(l.Rect)
		lo, hi = math.Min(lo, c), math.Max(hi, c)
	}
	out := make([]bool, len(g))
	if hi-lo < 0.015 {
		return out
	}
	for i, l := range g {
		a, b := extent(l.Rect)
		out[i] = a <= lo+0.005 && b >= hi-0.005
	}
	return out
}

// positions lists the distinct centers (to 1% of the layout) along one axis, in order, leaving out
// the leaves marked as spanning.
func positions(g []Leaf, center func(Rect) float64, skip []bool) []float64 {
	var out []float64
	for i, l := range g {
		if skip[i] {
			continue
		}
		c := math.Round(center(l.Rect)*100) / 100
		dup := false
		for _, o := range out {
			if math.Abs(o-c) < 0.015 {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, c)
		}
	}
	sort.Float64s(out)
	return out
}

func rank(ps []float64, c float64) int {
	best, bi := math.Inf(1), 0
	for i, p := range ps {
		if d := math.Abs(p - c); d < best {
			best, bi = d, i
		}
	}
	return bi
}

// horizontal names a column among up to three: left, middle, right ("" for one column; "" also
// when there are more than three, which then fall back to numbers).
func horizontal(xs []float64, c float64) string {
	i := rank(xs, c)
	switch len(xs) {
	case 2:
		return []string{"left", "right"}[i]
	case 3:
		return []string{"left", "middle", "right"}[i]
	}
	return ""
}

// vertical names a row among up to three (top, middle, bottom). With more rows it names the top
// and bottom ones and numbers the rest: n is the number to use (0 when a word is used).
func vertical(ys []float64, c float64) (word string, n int) {
	i := rank(ys, c)
	switch len(ys) {
	case 1:
		return "", 0
	case 2:
		return []string{"top", "bottom"}[i], 0
	case 3:
		return []string{"top", "middle", "bottom"}[i], 0
	}
	switch i {
	case 0:
		return "top", 0
	case len(ys) - 1:
		return "bottom", 0
	}
	return "", i + 1
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
