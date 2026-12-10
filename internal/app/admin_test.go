package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"hearth/internal/auth"
	"hearth/internal/domain"
	"hearth/internal/store"
)

func init() { auth.Iterations = 1000 } // fast hashes for tests

// clock is a settable test clock.
type clock struct{ t time.Time }

func (c *clock) now() time.Time      { return c.t }
func (c *clock) add(d time.Duration) { c.t = c.t.Add(d) }
func withClock(a *App) *clock {
	c := &clock{t: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
	a.SetClock(c.now)
	return c
}
func isConflict(err error) bool { var ce *domain.ConflictError; return errors.As(err, &ce) }
func isInvalid(err error, f string) bool {
	var ve *domain.ValidationError
	return errors.As(err, &ve) && ve.Field == f
}

func TestSetupOnlyOnce(t *testing.T) {
	a, _ := testApp(t) // testApp already set up Sam
	ctx := context.Background()
	if need, _ := a.SetupNeeded(ctx); need {
		t.Fatal("setup still needed after setup")
	}
	if _, _, err := a.Setup(ctx, "Robin", "#db2777", "another passphrase"); !isConflict(err) {
		t.Fatalf("a second setup: %v", err)
	}
	people, _ := a.People(ctx)
	if len(people) != 1 || !people[0].Admin || !people[0].HasPassphrase {
		t.Fatalf("people = %+v", people)
	}
}

func TestSetupPromotesSomeoneAlreadyThere(t *testing.T) {
	a, _ := testAppEmpty(t)
	ctx := context.Background()
	// A household from before admins existed.
	a.db.Write(ctx, domain.Actor{}, func(tx *store.Tx) error {
		return tx.SavePerson(&domain.Person{Name: "Sam", Role: domain.Adult, Color: "#2563eb"})
	})
	if need, _ := a.SetupNeeded(ctx); !need {
		t.Fatal("setup not needed with no admin")
	}
	if _, _, err := a.Setup(ctx, "Sam", "", "short"); !isInvalid(err, "passphrase") {
		t.Fatalf("a short passphrase: %v", err)
	}
	tok, p, err := a.Setup(ctx, "sam", "", "long enough passphrase")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Sam" || !p.Admin || tok == "" {
		t.Fatalf("setup gave %+v %q", p, tok)
	}
	if people, _ := a.People(ctx); len(people) != 1 {
		t.Fatalf("people = %+v", people)
	}
}

func TestSignInAndSessions(t *testing.T) {
	a, sam := testApp(t)
	c := withClock(a)
	ctx := context.Background()
	if _, _, err := a.SignIn(ctx, sam.PersonID, "wrong passphrase"); !errors.Is(err, ErrBadPassphrase) {
		t.Fatalf("a wrong passphrase: %v", err)
	}
	if _, _, err := a.SignIn(ctx, 99, "test passphrase"); !errors.Is(err, ErrBadPassphrase) {
		t.Fatalf("nobody: %v", err)
	}
	tok, p, err := a.SignIn(ctx, sam.PersonID, "test passphrase")
	if err != nil || p.ID != sam.PersonID {
		t.Fatalf("signing in: %v %+v", err, p)
	}
	if p, err := a.SessionPerson(ctx, tok); err != nil || p.Name != "Sam" {
		t.Fatalf("the session: %v %+v", err, p)
	}
	for _, bad := range []string{"", "nonsense"} {
		if _, err := a.SessionPerson(ctx, bad); !errors.Is(err, ErrSignIn) {
			t.Fatalf("token %q: %v", bad, err)
		}
	}
	// Using a session keeps it going; leaving it alone ends it.
	c.add(20 * 24 * time.Hour)
	if _, err := a.SessionPerson(ctx, tok); err != nil {
		t.Fatalf("after 20 days: %v", err)
	}
	c.add(20 * 24 * time.Hour)
	if _, err := a.SessionPerson(ctx, tok); err != nil {
		t.Fatalf("20 days after its last use: %v", err)
	}
	c.add(SessionLife)
	if _, err := a.SessionPerson(ctx, tok); !errors.Is(err, ErrSignIn) {
		t.Fatalf("after running out: %v", err)
	}
	tok, _, _ = a.SignIn(ctx, sam.PersonID, "test passphrase")
	if err := a.SignOut(ctx, tok); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SessionPerson(ctx, tok); !errors.Is(err, ErrSignIn) {
		t.Fatalf("after signing out: %v", err)
	}
	evs, _ := a.Events(ctx, store.EventQuery{Prefix: "admin.", Limit: 10})
	if len(evs) < 3 || evs[0].Type != "admin.signout" || evs[0].PersonID != sam.PersonID {
		t.Fatalf("admin events = %+v", evs)
	}
}

func TestLockoutAfterWrongTries(t *testing.T) {
	a, sam := testApp(t)
	c := withClock(a)
	ctx := context.Background()
	for range maxTries {
		a.SignIn(ctx, sam.PersonID, "wrong passphrase")
	}
	if _, _, err := a.SignIn(ctx, sam.PersonID, "test passphrase"); !errors.Is(err, ErrTooManyTries) {
		t.Fatalf("while locked out: %v", err)
	}
	c.add(lockout)
	if _, _, err := a.SignIn(ctx, sam.PersonID, "test passphrase"); err != nil {
		t.Fatalf("after the lockout: %v", err)
	}
}

func TestChangingAPassphraseEndsOtherSessions(t *testing.T) {
	a, sam := testApp(t)
	ctx := context.Background()
	mine, _, _ := a.SignIn(ctx, sam.PersonID, "test passphrase")
	other, _, _ := a.SignIn(ctx, sam.PersonID, "test passphrase")
	if err := a.SetPassphrase(ctx, sam, sam.PersonID, "a new passphrase", mine); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SessionPerson(ctx, mine); err != nil {
		t.Fatalf("my own session ended: %v", err)
	}
	if _, err := a.SessionPerson(ctx, other); !errors.Is(err, ErrSignIn) {
		t.Fatalf("the other session goes on: %v", err)
	}
	if _, _, err := a.SignIn(ctx, sam.PersonID, "a new passphrase"); err != nil {
		t.Fatalf("the new passphrase: %v", err)
	}
	kid, _ := a.SavePerson(ctx, sam, domain.Person{Name: "Kid A", Role: domain.Kid, Color: "#16a34a"})
	if err := a.SetPassphrase(ctx, sam, kid.ID, "kids passphrase", ""); !isInvalid(err, "passphrase") {
		t.Fatalf("a passphrase for a non-admin: %v", err)
	}
}

func TestTheLastAdminStays(t *testing.T) {
	a, sam := testApp(t)
	ctx := context.Background()
	me, _ := a.People(ctx)
	demoted := me[0]
	demoted.Admin = false
	if _, err := a.SavePerson(ctx, sam, demoted); !isConflict(err) {
		t.Fatalf("demoting the only admin: %v", err)
	}
	if err := a.DeletePerson(ctx, sam, sam.PersonID); !isConflict(err) {
		t.Fatalf("removing the only admin: %v", err)
	}
	if _, err := a.SavePerson(ctx, sam, domain.Person{Name: "Kid A", Role: domain.Kid, Color: "#16a34a", Admin: true}); !isInvalid(err, "admin") {
		t.Fatalf("a kid admin: %v", err)
	}
	robin, err := a.SavePerson(ctx, sam, domain.Person{Name: "Robin", Color: "#db2777", Admin: true})
	if err != nil || !robin.Admin || robin.HasPassphrase {
		t.Fatalf("adding Robin as admin: %v %+v", err, robin)
	}
	tok, _, _ := a.SignIn(ctx, sam.PersonID, "test passphrase")
	p, err := a.SavePerson(ctx, sam, demoted)
	if err != nil || p.Admin || p.HasPassphrase {
		t.Fatalf("demoting Sam with Robin an admin: %v %+v", err, p)
	}
	if _, err := a.SessionPerson(ctx, tok); !errors.Is(err, ErrSignIn) {
		t.Fatalf("Sam's session after demotion: %v", err)
	}
}

func TestMakeAdminFromTheCommandLine(t *testing.T) {
	a, _ := testAppEmpty(t)
	ctx := context.Background()
	p, err := a.MakeAdmin(ctx, "Sam", "from the terminal")
	if err != nil || !p.Admin || p.Role != domain.Adult {
		t.Fatalf("making a new admin: %v %+v", err, p)
	}
	again, err := a.MakeAdmin(ctx, "SAM", "a fresh passphrase")
	if err != nil || again.ID != p.ID {
		t.Fatalf("resetting: %v %+v", err, again)
	}
	if _, _, err := a.SignIn(ctx, p.ID, "a fresh passphrase"); err != nil {
		t.Fatalf("signing in after a reset: %v", err)
	}
}
