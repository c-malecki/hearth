package domain

import (
	"strings"
	"time"
)

// Item is something kept in a place: a text label with an optional count ("Box of hair ties",
// "AA batteries" × 12). Items are the bottom of the house: they hold nothing.
type Item struct {
	ID        ID        `json:"id"`
	PlaceID   ID        `json:"placeId"`
	Name      string    `json:"name"`
	Count     *int      `json:"count"` // nil: not counted
	Sort      int       `json:"sort"`
	Notes     string    `json:"notes"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// MaxCount is the largest count an item can have.
const MaxCount = 100000

// Ref is the item's ref ("item:7").
func (it *Item) Ref() Ref { return RefOf("item", it.ID) }

// Clean tidies the fields and checks them.
func (it *Item) Clean() error {
	var err error
	if it.Name, err = cleanName("name", it.Name, 80); err != nil {
		return err
	}
	if it.Count != nil && (*it.Count < 0 || *it.Count > MaxCount) {
		return Invalid("count", "a count is between 0 and 100000")
	}
	it.Notes = strings.TrimSpace(it.Notes)
	if len(it.Notes) > 2000 {
		return Invalid("notes", "keep notes under 2000 characters")
	}
	return nil
}

// CanHoldItems reports whether items may be kept in a place of this kind: a compartment, loose in a
// container, at a spot, or just in a room. Not on a whole floor or in a building.
func CanHoldItems(k PlaceKind) bool {
	return k == Compartment || k == Container || k == Room || k == Spot
}
