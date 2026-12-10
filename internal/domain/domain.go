// Package domain holds Hearth's records and the rules each one must follow on its own (a person
// has a name and a valid color, a container's layout is a well-formed split tree, …). It has no
// storage or HTTP code.
package domain

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ID is a record's id. 0 means none: NULL in SQLite, null in JSON.
type ID int64

func (id ID) MarshalJSON() ([]byte, error) {
	if id == 0 {
		return []byte("null"), nil
	}
	return strconv.AppendInt(nil, int64(id), 10), nil
}

func (id *ID) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*id = 0
		return nil
	}
	var n int64
	if err := json.Unmarshal(b, &n); err != nil {
		return errors.New("an id must be a whole number or null")
	}
	*id = ID(n)
	return nil
}

func (id ID) Value() (driver.Value, error) {
	if id == 0 {
		return nil, nil
	}
	return int64(id), nil
}

func (id *ID) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*id = 0
	case int64:
		*id = ID(v)
	default:
		return fmt.Errorf("domain.ID: can't scan %T", src)
	}
	return nil
}

func (id ID) String() string { return strconv.FormatInt(int64(id), 10) }

// Actor is who is making a change: the person picked on the device ("who's using this?"). The
// zero Actor is the system itself (seeding, a migration, a virtual node reporting an event).
type Actor struct {
	PersonID ID
}

// ErrNotFound means the record asked for doesn't exist.
var ErrNotFound = errors.New("not found")

// ValidationError is a problem with what was sent, tied to one field when it can be.
type ValidationError struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return e.Field + ": " + e.Message
}

// Invalid makes a ValidationError.
func Invalid(field, message string) error { return &ValidationError{Field: field, Message: message} }

// ConflictError means the change clashes with something that exists (a duplicate name, …).
type ConflictError struct{ Message string }

func (e *ConflictError) Error() string { return e.Message }

// Conflict makes a ConflictError.
func Conflict(format string, args ...any) error {
	return &ConflictError{Message: fmt.Sprintf(format, args...)}
}

var colorRE = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// CleanColor lowercases a #rrggbb color and checks it.
func CleanColor(field, c string) (string, error) {
	c = strings.ToLower(strings.TrimSpace(c))
	if !colorRE.MatchString(c) {
		return "", Invalid(field, "must be a color like #3b82f6")
	}
	return c, nil
}

// cleanName trims a name and checks it's there and not too long.
func cleanName(field, name string, max int) (string, error) {
	name = strings.Join(strings.Fields(name), " ")
	if name == "" {
		return "", Invalid(field, "enter a name")
	}
	if len([]rune(name)) > max {
		return "", Invalid(field, fmt.Sprintf("keep it to %d characters", max))
	}
	return name, nil
}
