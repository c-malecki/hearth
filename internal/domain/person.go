package domain

// Role decides which interface a person gets: adults edit everything, kids get the simple views.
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
	return nil
}
