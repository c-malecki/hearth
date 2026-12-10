package domain

// Role decides which interface a person gets: adults change items (and, from cut 2, quests); kids
// get the simple views. Changing the house's structure takes an admin (Person.Admin).
type Role string

const (
	Adult Role = "adult"
	Kid   Role = "kid"
)

// Person is someone in the household. Their color marks everything meant for them: the jewel a
// "Show me" lights, their quest markers, their name chip.
type Person struct {
	ID    ID     `json:"id"`
	Name  string `json:"name"`
	Role  Role   `json:"role"`
	Color string `json:"color"`
	Sort  int    `json:"sort"`
	// Admin people sign in to the dashboard and change the house's structure: places, layouts,
	// people and devices.
	Admin bool `json:"admin"`
	// HasPassphrase is set when an admin can sign in (read-only; the hash never leaves the store).
	HasPassphrase bool `json:"hasPassphrase"`
}

// Clean tidies the fields and checks them.
func (p *Person) Clean() error {
	var err error
	if p.Name, err = cleanName("name", p.Name, 40); err != nil {
		return err
	}
	switch p.Role {
	case "":
		p.Role = Adult
	case Adult, Kid:
	default:
		return Invalid("role", "must be adult or kid")
	}
	if p.Color, err = CleanColor("color", p.Color); err != nil {
		return err
	}
	if p.Admin && p.Role == Kid {
		return Invalid("admin", "only adults can be admins")
	}
	return nil
}
