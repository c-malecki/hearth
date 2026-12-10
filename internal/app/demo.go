package app

import (
	"context"

	"hearth/internal/domain"
	"hearth/internal/store"
)

// demoPeople is the made-up household: two adults and two kids, each with their own color.
var demoPeople = []domain.Person{
	{Name: "Sam", Role: domain.Adult, Color: "#2563eb"},
	{Name: "Robin", Role: domain.Adult, Color: "#db2777"},
	{Name: "Kid A", Role: domain.Kid, Color: "#16a34a"},
	{Name: "Kid B", Role: domain.Kid, Color: "#9333ea"},
}

// demoPlace is one place of the demo house, with what's inside it.
type demoPlace struct {
	kind     domain.PlaceKind
	name     string
	template string
	icon     string
	aliases  []string
	inside   []demoPlace
}

func level(name, icon string, inside ...demoPlace) demoPlace {
	return demoPlace{kind: domain.Level, name: name, icon: icon, inside: inside}
}
func room(name, icon string, inside ...demoPlace) demoPlace {
	return demoPlace{kind: domain.Room, name: name, icon: icon, inside: inside}
}
func container(name, template string, aliases ...string) demoPlace {
	return demoPlace{kind: domain.Container, name: name, template: template, aliases: aliases}
}
func spot(name, icon string) demoPlace { return demoPlace{kind: domain.Spot, name: name, icon: icon} }

// demoHouse is the house the demo starts with, shaped like the real one Hearth is first built for:
// the kitchen pilot (the hutch that's also the pet pantry, the pantry, a wall of cabinets, the
// fridge), the kids' rooms, the basement, the garage with the car, and the yard.
var demoHouse = []demoPlace{
	level("Main floor", "🏠",
		room("Kitchen", "🍳",
			container("Hutch", "hutch", "pet pantry"),
			container("Pantry", "pantry"),
			container("North wall", "kitchen-wall", "kitchen cabinets"),
			container("Fridge", "fridge-french", "refrigerator"),
			spot("Cat bowl", "🐱"),
		),
		room("Living room", "🛋️", container("TV cubbies", "cubbies")),
		room("Hall closet", "🧥", container("Closet", "closet")),
	),
	level("Upstairs", "🛏️",
		room("Kid A's room", "🦖", container("Dresser", "dresser")),
		room("Kid B's room", "🦄", container("Dresser", "dresser")),
		room("Bathroom", "🛁", container("Bathroom shelves", "shelves", "medicine cabinet")),
	),
	level("Basement", "🧺",
		room("Storage", "📦", container("Storage shelves", "shelves"), container("Chest freezer", "chest-freezer")),
	),
	level("Garage", "🚗",
		room("Garage", "🔧", container("Garage rack", "shelves"), container("Pegboard", "pegboard"), container("Car", "car")),
	),
	level("Yard", "🌳", room("Shed", "🏚️", container("Shed shelves", "shelves"))),
}

// SeedDemo fills an empty database with a made-up household for trying Hearth out and for the
// end-to-end tests: four people and the demo house. Later milestones add items and virtual nodes.
func (a *App) SeedDemo(ctx context.Context) error {
	var first domain.ID
	err := a.write(ctx, domain.Actor{}, func(tx *store.Tx) error {
		for i, p := range demoPeople {
			p.Sort = i
			if err := p.Clean(); err != nil {
				return err
			}
			if err := tx.SavePerson(&p); err != nil {
				return err
			}
			if i == 0 {
				first = p.ID
			}
		}
		_, err := tx.Log("demo.seeded", "Filled in the demo household", nil, nil)
		return err
	})
	if err != nil {
		return err
	}
	who := domain.Actor{PersonID: first}
	var add func(parent domain.ID, dp demoPlace) error
	add = func(parent domain.ID, dp demoPlace) error {
		p, err := a.AddPlace(ctx, who, NewPlace{ParentID: parent, Kind: dp.kind, Name: dp.name, Icon: dp.icon, Template: dp.template})
		if err != nil {
			return err
		}
		if len(dp.aliases) > 0 {
			ch := PlaceChange{ParentID: p.ParentID, Name: p.Name, Aliases: dp.aliases, Icon: p.Icon, Color: p.Color,
				View: p.View, Size: p.Size, Role: p.Role}
			if _, err := a.SavePlace(ctx, who, p.ID, ch); err != nil {
				return err
			}
		}
		for _, in := range dp.inside {
			if err := add(p.ID, in); err != nil {
				return err
			}
		}
		return nil
	}
	for _, dp := range demoHouse {
		if err := add(0, dp); err != nil {
			return err
		}
	}
	return nil
}
